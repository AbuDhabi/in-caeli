package sim

import (
	"math"
	"slices"
	"strings"
)

// Faction is a political movement. One of them is in power on every world and
// limits how its workers can be allocated. See docs/design/politics.md#factions.
type Faction uint8

const (
	Populists Faction = iota
	Militarists
	Moralists
	// The others have to rise first, see factionsStep and UnlockFaction.
	Transhumanists
	Xenophobes
	Hedonists
	Luddites
	Uprights
	Technocrats
	Algocrats

	NumFactions
	BaseFactions = Transhumanists // how many are there from the start (human)
)

var factionNames = [NumFactions]string{"populists", "militarists", "moralists", "transhumanists", "xenophobes",
	"hedonists", "luddites", "uprights", "technocrats", "algocrats"}

func (f Faction) String() string { return factionNames[f] }

const militaristIndulgence = 0.5 // most of the need for indulgences that militarists allow

// laborFactor is how freely workers change jobs under each faction.
var laborFactor = [NumFactions]float64{Populists: 0.75, Militarists: 1.25, Moralists: 1, Transhumanists: 1,
	Xenophobes: 1, Hedonists: 1, Luddites: 1, Uprights: 1, Technocrats: 1, Algocrats: 1}

// Government is the central government, which sits in the capital above the
// local governments of all worlds, that of the capital too (human).
type Government struct {
	Faction  Faction // in power
	NextCoup Time    // no coup attempt against it before this
}

// SetStartFaction puts f in power in the central government and on the home
// world of a new game (start.faction).
func (w *World) SetStartFaction(f Faction) {
	c := w.Capital()
	c.Faction, w.Central.Faction = f, f
	c.Target = w.AutoTarget(c)
	c.Share = c.Target
}

// Ruling returns the faction in power in the central government.
func (w *World) Ruling() Faction { return w.Central.Faction }

// FactionRisen reports whether faction f exists and may seek power.
func (w *World) FactionRisen(f Faction) bool { return f < BaseFactions || w.Risen[f] }

// raise makes faction f exist from now on, because of why.
func (w *World) raise(f Faction, why string) {
	if !w.FactionRisen(f) {
		w.Risen[f] = true
		w.event(EventRegimeChange, -1, false, "%s: a new faction, the %v, may seek power from now on", why, f)
	}
}

// raiseKnown makes the factions exist that the technologies known unlock.
func (w *World) raiseKnown() {
	for id, known := range w.Research.Known {
		for _, e := range Techs[id].Effects {
			if known && e.Kind == UnlockFaction {
				w.Risen[slices.Index(factionNames[:], e.Name)] = true
			}
		}
	}
}

// lifeShare returns the share of colony c's workers that its required life
// support takes, with that of a magnetic field and the margin of automation.
func (w *World) lifeShare(c *Colony) float64 {
	return min(1, targetMargin*(w.JobNeed(c, JobLifeSupport)+w.fieldNeed(c)))
}

// JobLimits returns the lowest and the highest target the faction in power
// at colony c allows for job j, while the others stay at targets t.
func (w *World) JobLimits(c *Colony, t [NumJobs]float64, j Job) (lo, hi float64) {
	hi = 1
	if w.Adrift(c) {
		return lo, hi
	}
	need := func(j Job) float64 { return min(1, w.JobNeed(c, j)) }
	switch c.Faction {
	case Populists:
		switch {
		case j == JobLifeSupport:
			lo = need(j)
		case j == JobIndulgences && !math.IsInf(w.JobNeed(c, j), 1):
			lo = min(need(j), 1-need(JobLifeSupport)) // life support comes first
		}
	case Militarists:
		if j == JobIndulgences {
			hi = min(1, militaristIndulgence*w.JobNeed(c, j))
		}
	case Moralists:
		switch j {
		case JobIndulgences:
			hi = need(j)
		case JobResearch:
			hi = t[JobLifeSupport]
		}
	case Hedonists:
		life := w.lifeShare(c)
		hi = [NumJobs]float64{JobLifeSupport: life, JobIndulgences: 1 - life}[j]
		lo = hi
	case Luddites:
		if j == JobResearch {
			hi = 0
		}
	case Technocrats:
		life := w.lifeShare(c)
		switch j {
		case JobLifeSupport:
			hi = max(life, t[JobResearch])
		case JobResearch:
			lo = max(t[JobIndulgences], t[JobIndustry], t[JobPatronage])
			if t[JobLifeSupport] > life {
				lo = max(lo, t[JobLifeSupport])
			}
		default:
			hi = t[JobResearch]
		}
	}
	return lo, hi
}

// limited returns the targets nearest to t that the faction in power at
// colony c allows. Workers a job has too many of go to industry; those it
// lacks come from the jobs that cover no need, then from what the other need has
// beyond its own.
func (w *World) limited(c *Colony, t [NumJobs]float64) [NumJobs]float64 {
	var lo [NumJobs]float64
	switch c.Faction {
	case Hedonists: // they leave no choice
		for j := range NumJobs {
			lo[j], _ = w.JobLimits(c, t, j)
		}
		return lo
	case Technocrats:
		return researchFirst(t, w.lifeShare(c))
	}
	for _, j := range []Job{JobLifeSupport, JobIndulgences, JobResearch} {
		var hi float64
		lo[j], hi = w.JobLimits(c, t, j)
		if t[j] > hi {
			t[JobIndustry] += t[j] - hi
			t[j] = hi
		}
	}
	for _, j := range []Job{JobLifeSupport, JobIndulgences} {
		lack := lo[j] - t[j]
		if lack <= 0 {
			continue
		}
		t[j] = lo[j]
		if free := freeShare(t); free > 0 {
			keep := max(0, 1-lack/free)
			for _, f := range freeJobs {
				t[f] *= keep
			}
			lack = max(0, lack-free)
		}
		t[JobLifeSupport+JobIndulgences-j] -= lack // the other need
	}
	return t
}

// researchFirst returns targets t with no job above research, except life
// support up to life. What the others have above gives way to research until
// they are level.
func researchFirst(t [NumJobs]float64, life float64) [NumJobs]float64 {
	cut := func(level float64) [NumJobs]float64 {
		out, rest := t, 1.0
		for j := range NumJobs {
			top := level
			if j == JobLifeSupport {
				top = max(level, life)
			}
			if j != JobResearch {
				out[j] = min(t[j], top)
				rest -= out[j]
			}
		}
		out[JobResearch] = max(0, rest)
		return out
	}
	lo, hi := t[JobResearch], 1.0
	if out := cut(lo); out[JobResearch] <= lo+1e-12 {
		return t // nothing above it
	}
	for range 50 {
		if mid := (lo + hi) / 2; cut(mid)[JobResearch] >= mid {
			lo = mid
		} else {
			hi = mid
		}
	}
	return cut(lo)
}

// TargetWith returns colony c's job targets with job j set to share, as far
// as the faction in power allows. See Colony.WithTarget.
func (w *World) TargetWith(c *Colony, j Job, share float64) [NumJobs]float64 {
	lo, hi := w.JobLimits(c, c.Target, j)
	return w.limited(c, c.WithTarget(j, min(max(share, lo), hi)))
}

// FactionLimits says what faction f limits, for the UI.
func FactionLimits(f Faction) string { return factionLimits[f] }

var factionLimits = [NumFactions]string{
	Populists:   "life support and indulgences not below the need",
	Militarists: "indulgences not above 50% of the need",
	Moralists:   "indulgences not above the need, research not above life support",
	Hedonists:   "all workers whom life support does not need in indulgences",
	Luddites:    "no research",
	Technocrats: "no job above research, except the life support that is needed",
}

// FactionMood says what else changes the loyalty of a world under faction f,
// for the UI. It is empty for most.
func FactionMood(f Faction) string { return factionMoods[f] }

var factionMoods = [NumFactions]string{
	Transhumanists: "less loyal for each policy they want that we know and do not use",
	Xenophobes:     "less loyal for each alien people we know and are at peace with, more so if relations are good, for each alien world we rule and each biosphere we protect",
	Luddites:       "less loyal for an automated factory and an automated research lab on their world",
	Uprights:       "more loyal, but less so with patronage",
	Algocrats:      "less loyal for each policy they want that we know and do not use, more loyal for each automated facility on their world",
}

// FactionNames lists factions in words: "moralists, xenophobes and luddites".
func FactionNames(fs []Faction) string {
	names := make([]string, len(fs))
	for i, f := range fs {
		names[i] = f.String()
	}
	if n := len(names) - 1; n > 0 {
		return strings.Join(names[:n], ", ") + " and " + names[n]
	}
	return strings.Join(names, "")
}

// Loyalty of a local government by its faction, points.
const (
	policyLoyalty   = 5  // for each policy on that it wants, lost for each that it rejects
	demandLoyalty   = 5  // lost by transhumanists and algocrats for each they want that is off
	alienLoyalty    = 5  // lost by xenophobes for each alien people, world or biosphere tolerated
	friendLoyalty   = 10 // lost on top for an alien people at relation 100
	alienLoyaltyMax = 40 // most lost to aliens
	dangerLoyalty   = 10 // lost by luddites for each dangerous facility on their world
	uprightLoyalty  = 10 // gained by uprights
	machineLoyalty  = 5  // gained by algocrats for each automated facility on their world
)

// demanded returns how many policies the faction f wants that are known but
// off.
func (w *World) demanded(f Faction) (n int) {
	for p := range NumPolicies {
		if slices.Contains(Policies[p].Wanted, f) && w.PolicyAvailable(p) && !w.Policies[p] {
			n++
		}
	}
	return n
}

// tolerated returns the loyalty that xenophobes lose to the aliens we leave in
// peace.
func (w *World) tolerated() float64 {
	sum := 0.0
	for i := range w.Polities {
		if p := &w.Polities[i]; p.Level >= 4 && p.Contact != NoContact && !p.War && len(p.Systems) > 0 {
			sum += alienLoyalty + friendLoyalty*max(0, p.Relation)/100
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Species != 0 && c.Population() > 0 {
			sum += alienLoyalty
		}
	}
	protected, _ := w.biospheres()
	return min(alienLoyaltyMax, sum+alienLoyalty*float64(protected))
}

// dangers returns how many facilities colony c has whose machines can rise up.
func (c *Colony) dangers() (n int) {
	for i := range uprisingSources {
		if c.Has(uprisingSources[i].Facility) {
			n++
		}
	}
	return n
}

// automated returns how many automated facilities colony c has.
func (c *Colony) automated() int {
	n := c.dangers()
	if c.Has(AutomatedMine) {
		n++
	}
	return n
}

// ideology adds the parts of colony c's loyalty target that come from what
// the faction in power there wants.
func (w *World) ideology(c *Colony, add func(string, float64)) {
	f := c.Faction
	wanted, rejected := 0.0, 0.0
	for p := range NumPolicies {
		if !w.policyOn(p) {
			continue
		}
		if slices.Contains(Policies[p].Wanted, f) {
			wanted += policyLoyalty
		}
		if slices.Contains(Policies[p].Banned, f) {
			rejected += policyLoyalty
		}
	}
	add("policies they want", wanted)
	add("policies they reject", -rejected)
	switch f {
	case Transhumanists, Algocrats:
		add("policies they want and lack", -demandLoyalty*float64(w.demanded(f)))
	case Xenophobes:
		if c.Species == 0 { // aliens do not mind themselves
			add("aliens tolerated", -w.tolerated())
		}
	case Luddites:
		add("dangerous facilities", -dangerLoyalty*float64(c.dangers()))
	case Uprights:
		add("honest government", uprightLoyalty)
	}
	if f == Algocrats {
		add("automated facilities", machineLoyalty*float64(c.automated()))
	}
}
