package sim

import (
	"fmt"
	"math"
	"slices"
)

// Worlds of alien species, who can be ruled, and uplift. See
// docs/design/life.md#alien-worlds.

const (
	noOwner PolityID = -1 // Colony.Owner of one that is gone: its ID stays taken

	outpostPeople = 1e8 // people of a new colony of interstellar aliens
	nativeWorld   = 0.9 // habitability that a species finds on its home world

	foreignRule = 15 // loyalty lost by a world of another species
	noHumans    = 15 // the same as long as no colony of ours of humans is on that world

	// What a point of a trait changes on a world of ours with another species;
	// humans have 0.
	socialIndustry  = 0.1  // sociality: share of industry
	horizonResearch = 0.1  // time horizon: share of research
	expansionBirths = 0.2  // expansion: share of births
	riskStrength    = 0.25 // risk: share of the strength of those who defend it
	hierarchyOrder  = 5    // hierarchy: stability
	xenophobiaLoyal = 5    // xenophobia: loyalty lost
	ruledStability  = 50   // most stability of a world just conquered
	conquestInsight = 0.5  // information about a species from taking one of its worlds

	// Uplift (human).
	upliftIndustrial = 1.5e6 // research points it takes for an industrial species
	upliftPrimitive  = 3e6   // for a pre-industrial one
	upliftTrait      = 0.25  // added for each point of a trait that has to change
)

// alienRun reports whether aliens live at colony c under a government of
// aliens, or nobody at all since it is gone. The rules of our economy leave it
// alone: it only grows.
func (w *World) alienRun(c *Colony) bool {
	return c.Owner == noOwner || c.Species != 0 && c.Owner > 0 && w.polity(c.Owner).Level >= 4
}

// Gone reports whether nothing is left of colony c but its number.
func (c *Colony) Gone() bool { return c.Owner == noOwner }

// speciesOf returns the species that lives at colony c, or nil for humans.
func (w *World) speciesOf(c *Colony) *Species {
	if c.Species == 0 {
		return nil
	}
	return &w.polity(c.Species).Species
}

// trait returns psychology trait i of those who live at colony c, -2 to 2.
func (w *World) trait(c *Colony, i int) float64 {
	if s := w.speciesOf(c); s != nil {
		return float64(s.Psych[i])
	}
	return 0
}

// humansOnly returns an error if another species lives at colony c. Species
// live apart (human): no one moves between their colonies.
func (w *World) humansOnly(c *Colony) error {
	if s := w.speciesOf(c); s != nil {
		return fmt.Errorf("%s is a world of the %s, not of humans", c.Name, s.Name)
	}
	return nil
}

// NativeColony returns the colony of another species on the surface of body b,
// or nil.
func (w *World) NativeColony(b BodyID) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Type == Surface && c.Species != 0 })
}

// sharesNot returns why humans cannot settle on body b, which other species
// hold, or nil. Only those without spaceflight cannot keep them away.
func (w *World) sharesNot(b BodyID) error {
	c := w.NativeColony(b)
	if c == nil || c.Owner == 0 {
		return nil
	}
	if p := w.polity(c.Owner); p.Level != 4 && p.Level != 5 || p.War {
		return fmt.Errorf("%s belongs to the %s", w.Bodies[b].Name, p.Name)
	}
	return nil
}

// settleAliens gives alien polity p its colony in system id once the bodies
// there exist: on its home world, or on the most habitable world that nobody
// has. It does nothing if there is one already.
func (w *World) settleAliens(p *Polity, id SystemID) {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID && w.SystemOf(c.Body) == id {
			return
		}
	}
	sys, home := &w.Systems[id], id == p.HomeSystem
	at := p.Home
	if !home {
		at = NoBody
		for b := sys.FirstBody; b < sys.FirstBody+BodyID(sys.NumBodies); b++ {
			if w.Bodies[b].Kind.IsSolid() && w.SurfaceColony(b) == nil && w.NativeColony(b) == nil &&
				(at == NoBody || w.Bodies[b].Habitability > w.Bodies[at].Habitability) {
				at = b
			}
		}
	}
	if at == NoBody {
		return
	}
	c := Colony{ID: ColonyID(len(w.Colonies)), Name: alienName(w.Bodies[at].Name, p), Body: at, Type: Surface, Owner: p.ID, Species: p.ID,
		Faction: p.Faction, Stability: p.Stability, Loyalty: 100, Natives: 1, Construction: Automatic}
	people := float64(outpostPeople)
	if home {
		people = float64(p.Population)
	}
	people = min(people, peoplePerEarth*w.Bodies[at].area())
	c.Pops, c.Infrastructure = []Pop{{Species: p.Species.Name, Size: int64(people)}}, people
	c.Facilities[Fortifications] = p.Level >= 5
	for _, t := range []FacilityType{Shipyard, Refinery, DefenseLaser, Munitions} {
		c.Facilities[t] = p.Level >= 6
	}
	c.Facilities[Relay] = p.Level >= 7
	w.Colonies = append(w.Colonies, c)
}

// alienName names a colony of polity p's species on body name: humans may live
// there too.
func alienName(name string, p *Polity) string { return name + " (" + p.Species.Name + ")" }

// settleAll settles the aliens of every system whose bodies exist. Saves from
// before aliens had colonies need it.
func (w *World) settleAll() {
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Level < 4 {
			continue
		}
		for _, s := range p.Systems {
			if w.Systems[s].Generated {
				w.settleAliens(p, s)
			}
		}
		if p.Contact == Contacted && p.Info == 0 {
			p.Info = 1 // they talked before it took information
		}
	}
}

// growAliens runs a month of births on the worlds of alien polity p, which fill
// up like ours (human), counts its people, and keeps up the fleets that guard its
// home world.
func (w *World) growAliens(p *Polity) {
	grown := func(n, most float64) int64 {
		if p.Level < 5 || most <= 0 {
			return int64(n)
		}
		return int64(n + n*popGrowth*max(0, 1-n/most))
	}
	if p.Home == NoBody { // nobody has seen their world
		p.Population = min(grown(float64(p.Population), peoplePerEarth), peoplePerEarth)
		return
	}
	p.Population = 0
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID && w.alienRun(c) {
			c.Pops[0].Size = grown(float64(c.Pops[0].Size), c.maxPeople(w))
			p.Population += c.Population()
		}
	}
	if p.Level >= 6 && !p.War && w.fleetCount(p.ID) < homeFleets {
		w.Fleets = append(w.Fleets, newFleet(p))
	}
}

// lacks returns how many points the traits of s are short of those of a species
// that others can rule (human): not too xenophobic, hierarchical, and able to
// cooperate on a large scale.
func (s *Species) lacks() int {
	return max(0, s.Psych[Xenophobia]-1) + max(0, 1-s.Psych[Hierarchy]) + max(0, -s.Psych[Sociality])
}

// CanRule returns why the species at colony c cannot be ruled by us, or nil.
func (w *World) CanRule(c *Colony) error {
	s := w.speciesOf(c)
	switch {
	case s == nil:
		return nil
	case s.Psych[Xenophobia] > 1:
		return fmt.Errorf("the %s fear others too much to be ruled by them", s.Name)
	case s.Psych[Hierarchy] == 0: // PsychText calls it moderate
		return fmt.Errorf("the %s have too little sense of rank to obey a foreign ruler", s.Name)
	case s.Psych[Hierarchy] < 0:
		return fmt.Errorf("the %s know no rank and obey no ruler", s.Name)
	case s.Psych[Sociality] < 0:
		return fmt.Errorf("the %s do not cooperate enough to be ruled", s.Name)
	case w.polity(c.Species).Info < 1:
		return fmt.Errorf("we cannot talk to the %s yet", s.Name)
	}
	return nil
}

// defy has the people of colony c, whose defenders have just fallen, fight on
// because they cannot be ruled. Only without them is the world at peace (human).
func (w *World) defy(c *Colony, why error) {
	c.GarrisonLoss = 0
	c.standDown()
	if !c.Defiant {
		w.event(EventCombat, c.ID, false, "Our troops beat the defenders of %s, but new ones rise: %v. As long as they live there, the world will not be ours", c.Name, why)
	}
	c.Defiant = true
}

// subdue makes colony c, which belongs to another species, work for us.
func (w *World) subdue(c *Colony) {
	c.Natives, c.Defiant = 1, false
	c.Infrastructure = max(c.Infrastructure, float64(c.Population()))
	c.Stability = min(c.Stability, ruledStability)
	c.Milestone = milestoneBelow(c.Population())
	w.startJobs(c)
}

// remove takes colony c off its body for good.
func (w *World) remove(c *Colony) {
	p := w.polity(c.Owner)
	c.kill(c.Population())
	c.standDown()
	c.Queue, c.Proposals, c.Uprising, c.CivilWar, c.Machines = nil, nil, nil, nil, 0
	c.Facilities = [NumFacilityTypes]bool{}
	c.Construction, c.Blockaded, c.TowedBy, c.DemandUntil, c.Silent = Manual, false, 0, 0, nil
	c.Owner = noOwner
	if p != nil && w.regroup(p) == nil && p.War {
		w.endWar(p)
	}
}

// extinct ends the colony c of another species after the last of them died.
// Everyone at home is appalled if we killed them.
func (w *World) extinct(c *Colony) {
	s, b, killed := w.speciesOf(c), &w.Bodies[c.Body], c.Owner != 0
	w.remove(c)
	b.Biosphere = min(b.Biosphere, Complex)
	w.event(EventLifeFound, -1, false, "The last of the %s on %s are dead", s.Name, b.Name)
	if killed {
		w.outrage(biosphereKilled)
	}
}

// SetUplift starts or stops the uplift of a species without spaceflight.
type SetUplift struct {
	Polity PolityID
	On     bool
}

func (c SetUplift) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil {
		return fmt.Errorf("no polity %d", c.Polity)
	}
	if c.On {
		if err := w.CanUplift(p); err != nil {
			return err
		}
	}
	p.Uplifting = c.On
	return nil
}

// CanUplift returns why polity p cannot be uplifted now, or nil: that takes a
// colony of ours on their world (human).
func (w *World) CanUplift(p *Polity) error {
	switch {
	case p.Level != 4 && p.Level != 5 || len(p.Systems) == 0:
		return fmt.Errorf("the %s need no uplift", p.Name)
	case p.War:
		return fmt.Errorf("we are at war with the %s", p.Name)
	case p.Info < 1:
		return fmt.Errorf("we cannot talk to the %s yet", p.Species.Name)
	case w.uplifter(p) == nil:
		return fmt.Errorf("uplift needs a colony of ours on the world of the %s", p.Species.Name)
	}
	return nil
}

// uplifter returns our colony on the home world of p that can uplift it, or
// nil.
func (w *World) uplifter(p *Polity) *Colony {
	if p.Home == NoBody {
		return nil
	}
	if c := w.SurfaceColony(p.Home); c != nil && c.Owner == 0 && c.Population() > 0 {
		return c
	}
	return nil
}

// UpliftCost returns the research points that the uplift of p takes. The
// farther its species is from one that can be ruled, the more.
func UpliftCost(p *Polity) float64 {
	cost := float64(upliftPrimitive)
	if p.Level == 5 {
		cost = upliftIndustrial
	}
	return cost * (1 + upliftTrait*float64(p.Species.lacks()))
}

// upliftStep runs daily: our colony on the world of each species in uplift
// spends its research on that. It returns the colonies that do.
func (w *World) upliftStep() []ColonyID {
	var busy []ColonyID
	for i := range w.Polities {
		p := &w.Polities[i]
		if !p.Uplifting || w.CanUplift(p) != nil {
			continue
		}
		c := w.uplifter(p)
		busy = append(busy, c.ID)
		if p.Uplift += w.ResearchPoints(c); p.Uplift >= UpliftCost(p) {
			w.join(p)
		}
	}
	return busy
}

// join makes the uplifted species of p part of our polity. What stood in the
// way of that has changed over the years (human: their society is molded, too).
func (w *World) join(p *Polity) {
	ps := &p.Species.Psych
	ps[Xenophobia], ps[Hierarchy], ps[Sociality] = min(ps[Xenophobia], 1), max(ps[Hierarchy], 1), max(ps[Sociality], 0)
	p.Uplifting = false
	c := w.NativeColony(p.Home)
	c.Owner, c.Faction, c.Stability = 0, w.Ruling(), 100
	w.subdue(c)
	c.Loyalty = w.LoyaltyTarget(c)
	w.regroup(p)
	w.event(EventContact, c.ID, false, "The uplift of the %s is complete: %s joins our polity with %s people", p.Species.Name, w.Bodies[c.Body].Name, formatPeople(c.Population()))
}

// learnOf adds information about p's species, up to all it takes to talk to
// them.
func (w *World) learnOf(p *Polity, info float64) {
	if p.Info >= 1 || p.Level < 4 {
		return
	}
	if p.Info = math.Min(1, p.Info+info); p.Info < 1 {
		return
	}
	p.Hail = false
	if why := p.Undiplomatic(); why != "" {
		w.event(EventContact, -1, false, "We understand the %s well enough to talk to them, but %s", p.Species.Name, why)
	} else {
		w.event(EventContact, -1, false, "We understand the %s well enough to talk to them", p.Species.Name)
	}
}

// Information about a species (human), a share of what it takes to talk to it
// that is won in a month.
const (
	infoSystem  = 0.02 // with a ship or colony of ours in a system of theirs
	infoOrbit   = 0.05 // or at one of their worlds instead
	infoTalk    = 0.05 // more by trying to talk to them
	infoTheirs  = 0.01 // what spacefarers who know of us learn about us
	infoCapture = 0.2  // at once for a captured warship

	InfoPeople = 0.25 // shows how many they are and what they look like
	InfoTraits = 0.5  // shows how they think
)

// radioAge is for how many years people as advanced as we were at the start had
// been using radio.
const radioAge = 200

// Hail starts or stops attempts to talk to a species. It shows them that we
// exist.
type Hail struct {
	Polity PolityID
	On     bool
}

func (c Hail) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || p.Level < 4 || p.Contact == NoContact {
		return fmt.Errorf("nobody to talk to")
	}
	p.Hail = c.On
	return nil
}

// Watching returns whether a ship or colony of ours that is in contact is in
// one of p's systems, and whether it is at one of p's worlds.
func (w *World) Watching(p *Polity) (system, world bool) {
	see := func(b BodyID) {
		if slices.Contains(p.Systems, w.SystemOf(b)) {
			system = true
			world = world || w.biggest(b, func(c *Colony) bool { return c.Owner == p.ID }) != nil
		}
	}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Silent == nil {
			see(s.Body)
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Silent == nil {
			see(c.Body)
		}
	}
	return system, world
}

// study runs monthly: we learn about polity p, which we have found, until we
// can talk to it.
func (w *World) study(p *Polity) {
	if p.Info >= 1 {
		return
	}
	system, world := w.Watching(p)
	gain := 0.0
	switch {
	case world:
		gain = infoOrbit
	case system:
		gain = infoSystem
	}
	// Those without radio hear only those who live on their world.
	if p.Hail && (system && p.Level >= 5 || w.uplifter(p) != nil) {
		w.meet(p, "they heard our calls")
		gain += infoTalk
	}
	if p.Contact == Contacted && p.Level >= 6 {
		gain += infoTheirs
	}
	w.learnOf(p, gain)
}

// Undiplomatic returns why p's species makes no agreements with others, or ""
// (human).
func (p *Polity) Undiplomatic() string {
	switch {
	case p.Level < 4:
	case p.Species.Psych[Xenophobia] == 2:
		return "they fear others too much for any agreement"
	case p.Species.Psych[Sociality] == -2:
		return "they keep to themselves and make no agreements"
	}
	return ""
}

// CanTalk returns why there is no diplomacy with p, or nil.
func (p *Polity) CanTalk() error {
	switch why := p.Undiplomatic(); {
	case p.Level == MachineLevel:
		return fmt.Errorf("machines do not talk")
	case p.Level >= 4 && p.Info < 1:
		return fmt.Errorf("we cannot talk to the %s yet", p.Species.Name)
	case why != "":
		return fmt.Errorf("the %s: %s", p.Species.Name, why)
	}
	return nil
}

// Limit returns what keeps p's species from ever reaching space on its own
// (human), or "".
func (w *World) Limit(p *Polity) string {
	ps := &p.Species.Psych
	switch {
	case p.Level != 4 && p.Level != 5:
		return ""
	case p.Species.Limit != "":
		return p.Species.Limit
	case p.Home != NoBody && w.Bodies[p.Home].Gravity() > escapeGravity:
		return "chemical rockets cannot leave their heavy world"
	case ps[Sociality] == -2:
		return "they are too solitary to work together on anything large"
	case ps[Horizon] == -2:
		return "they have no patience for long projects"
	case ps[Expansion] == -2:
		return "they see no reason to leave their world"
	}
	return ""
}

const escapeGravity = 1.5 // Earth's is 1; above it chemical rockets are impractical
