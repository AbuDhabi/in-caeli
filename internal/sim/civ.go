package sim

import (
	"math"
)

// Psychology traits of a sapient species, each -2 to +2
// (docs/design/life.md#sapient-species-psychology).
const (
	Sociality = iota
	Hierarchy
	Risk
	Xenophobia
	Horizon
	Expansion

	NumPsych
)

var psychNames = [NumPsych][3]string{
	{"sociality", "solitary", "hive-like"},
	{"hierarchy", "egalitarian", "rigid rank"},
	{"risk", "cautious", "bold"},
	{"xenophobia", "curious about others", "fearful of others"},
	{"time horizon", "short-term", "very long-term"},
	{"expansion", "content at home", "driven to expand"},
}

// PsychText describes trait i at value v (-2 to +2).
func PsychText(i, v int) string {
	switch {
	case v <= -1:
		return psychNames[i][1]
	case v >= 1:
		return psychNames[i][2]
	}
	return "moderate " + psychNames[i][0]
}

// Species is a sapient species.
type Species struct {
	Name        string
	Description string
	Ecology     string // the niche its ancestors filled
	Psych       [NumPsych]int
	Limit       string // what keeps it from reaching space on its own, or ""
	Needs       Needs  // the conditions it is made for; zero until its home world exists
}

// ContactState is what the player and a polity know of each other.
type ContactState uint8

const (
	NoContact ContactState = iota
	Found                  // the player has seen them; they do not know the player
	Contacted              // both sides know each other
)

// Attitude is a polity's stance toward the player.
type Attitude uint8

const (
	Friendly Attitude = iota
	Neutral
	Wary
	Hostile
)

var attitudeNames = []string{"friendly", "neutral", "wary", "hostile"}

func (a Attitude) String() string { return attitudeNames[a] }

// Polity is a computer-controlled state: an alien civilization or a
// seceded part of the player's. Alien polities are abstract, but their people
// live in colonies, which only grow; seceded colonies run on their own
// automation. See docs/design/life.md#alien-worlds.
type Polity struct {
	ID         PolityID
	Name       string
	Species    Species  // empty for human polities
	Level      int      // biosphere level 4 to 7; -1 for human polities
	TechLead   float64  // years of research ahead of the player at the start; may be negative
	HomeSystem SystemID //
	Home       BodyID   // home world, or NoBody until its system is generated
	Systems    []SystemID
	Population int64
	Faction    Faction // in power
	Stability  float64 // 0 to 100

	Contact   ContactState
	Attitude  Attitude
	Relation  float64 // -100 to 100; sets the attitude
	NextClaim Time    // interstellar polities expand at this time
	Info      float64 // what we know about their species, 0 to 1, where we can talk to them
	Hail      bool    // we try to talk to them
	Uplifting bool    // our colony on their world works on their uplift
	Uplift    float64 // research points done of it

	Left        Time // when this human polity left the player's
	LostContact bool // it left by losing contact, so it may offer to return
	Rebelled    bool // it declared independence
	ReturnUntil Time // its offer to return must be answered by then; 0 without one
	NextReturn  Time // no offer before

	PeaceUntil Time // its offer of peace must be answered by then; 0 without one
	NextPeace  Time // no offer before

	War       bool    // at war with the player
	Reserve   float64 // firepower points saved toward the next fleet
	Lost      float64 // points of their forces destroyed in this war
	Inflicted float64 // points of the player's forces they destroyed in this war
}

// PolityAt returns the polity that holds system id, or nil.
func (w *World) PolityAt(id SystemID) *Polity {
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Level < 4 {
			continue
		}
		for _, s := range p.Systems {
			if s == id {
				return p
			}
		}
	}
	return nil
}

// Alien AI and contact rules.
const (
	popGrowth        = 0.001 // per month for industrial and later civilizations
	expandRange      = 20    // ly, how far interstellar civilizations claim systems
	expandYears      = 30    // years between claims at expansion 0; halves per trait point
	borderContact    = 10    // ly from a player colony at which interstellar territory makes contact
	radioRange       = 25    // ly per sensor technology at which industrial emissions are heard
	relationPull     = 0.05  // share of the gap to the base relation closed each month
	regimeStability  = 20    // below this the faction in power falls
	stabilityDrift   = 3     // stability random walk per month
	stabilityRestore = 0.05  // pull back toward 70 each month
)

// baseRelation is where a polity's relation with the player settles: from
// its xenophobia and sociality, minus a penalty when its territory is near
// the player's and it is driven to expand, plus narrative warfare and
// minus deterrence.
func (w *World) baseRelation(p *Polity) float64 {
	r := 0.0
	if w.Research.Known[TechNarrativeWarfare] {
		r = narrativeRelation
	}
	if p.Level < 4 {
		return r - 20 // a seceded colony
	}
	ps := p.Species.Psych
	r += -15*float64(ps[Xenophobia]) + 5*float64(ps[Sociality])
	if ps[Expansion] > 0 && w.nearestPlayerSystem(p) < expandRange {
		r -= 10 * float64(ps[Expansion])
	}
	if w.policyOn(PolicyDeterrence) {
		r -= deterrenceRelation
	}
	return r
}

// attitudeFor maps a relation to an attitude.
func attitudeFor(r float64) Attitude {
	switch {
	case r >= 20:
		return Friendly
	case r >= -10:
		return Neutral
	case r >= -30:
		return Wary
	}
	return Hostile
}

// playerSystems returns the systems with a player colony.
func (w *World) playerSystems() []SystemID {
	var ids []SystemID
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 {
			ids = append(ids, w.SystemOf(c.Body))
		}
	}
	return ids
}

// nearestPlayerSystem returns the distance from p's territory to the
// nearest player colony system, ly.
func (w *World) nearestPlayerSystem(p *Polity) float64 {
	d := math.Inf(1)
	for _, a := range p.Systems {
		for _, b := range w.playerSystems() {
			d = min(d, w.SystemDistance(a, b))
		}
	}
	return d
}

// meet records contact with p.
func (w *World) meet(p *Polity, how string) {
	if p.Contact == Contacted {
		return
	}
	defer w.raise(Xenophobes, "Aliens found")
	p.Contact = Contacted
	w.learnOf(p, infoTheirs)
	p.Relation = w.baseRelation(p)
	if w.Research.Known[TechXenosociology] {
		p.Relation += contactRelation
	}
	p.Attitude = attitudeFor(p.Relation)
	w.event(EventContact, -1, false, "First contact with the %s (%s): %s. They seem %v.",
		p.Species.Name, p.Name, how, p.Attitude)
}

// detect records that the player has found p without p knowing.
func (w *World) detect(p *Polity, how string) {
	if p.Contact != NoContact {
		return
	}
	defer w.raise(Xenophobes, "Aliens found")
	p.Contact = Found
	w.event(EventContact, -1, false, "Discovered the %s, a %s civilization: %s", p.Species.Name, LevelName(p.Level), how)
}

// contactStep checks every way the player can find or meet a polity, and what
// we learn about those we have found. It runs monthly.
func (w *World) contactStep() {
	sensors := w.detectionSteps()
	visited := map[SystemID]bool{}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Silent == nil { // others cannot tell
			visited[w.SystemOf(s.Body)] = true
		}
	}
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Level < 4 || len(p.Systems) == 0 {
			continue
		}
		if p.Contact != NoContact {
			w.study(p)
		}
		// Pre-industrial: a landed survey of their world.
		if p.Home != NoBody && w.SurveyOf(p.Home).Level >= LandedSurvey {
			if p.Level == 4 {
				w.detect(p, "a survey found them on "+w.Bodies[p.Home].Name)
			} else {
				w.meet(p, "our survey party landed on their world")
			}
		}
		// Industrial and later: a ship notices them; from afar, radio emissions
		// that have had the time to get to us.
		if p.Level >= 5 && visited[p.HomeSystem] {
			w.detect(p, "our ship saw the lights of their cities in "+w.Systems[p.HomeSystem].Name)
		}
		if p.Level >= 5 && sensors > 0 {
			age := radioAge + p.TechLead + float64(w.Time)/float64(Year)
			for _, s := range w.playerSystems() {
				if w.SystemDistance(s, p.HomeSystem) <= min(age, radioRange*sensors) {
					w.detect(p, "radio emissions from "+w.Systems[p.HomeSystem].Name)
					break
				}
			}
		}
		// Spacefaring and later: our ships in their space.
		if p.Level >= 6 {
			for _, s := range p.Systems {
				if visited[s] {
					w.meet(p, "our ship met theirs at "+w.Systems[s].Name)
					break
				}
			}
		}
		// Interstellar: they come to us.
		if p.Level == 7 && w.nearestPlayerSystem(p) <= borderContact {
			w.meet(p, "their ships arrived near our colonies")
		}
	}
}

// civStep runs the monthly alien AI: growth, expansion, stability and
// regime changes, relations.
func (w *World) civStep() {
	r := w.rand()
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Level == MachineLevel || p.Level >= 4 && len(p.Systems) == 0 {
			continue // no politics and no change of mind, or gone
		}
		if p.Level >= 4 {
			w.growAliens(p)
		}
		p.Stability += stabilityDrift*(2*r.Float64()-1) + stabilityRestore*(70-p.Stability)
		p.Stability = min(max(p.Stability, 0), 100)
		if p.Stability < regimeStability {
			old := p.Faction
			p.Faction = (p.Faction + 1 + Faction(r.IntN(int(BaseFactions)-1))) % BaseFactions
			p.Stability = 60
			if p.Contact != NoContact {
				w.event(EventContact, -1, false, "%s: the %v fell; the %v are in power now", p.Name, old, p.Faction)
			}
		}
		if p.Level == 7 && p.NextClaim == 0 {
			p.NextClaim = w.Time + expandInterval(p)
		}
		if p.Level == 7 && w.Time >= p.NextClaim {
			w.expand(p)
			p.NextClaim = w.Time + expandInterval(p)
		}
		if p.Contact == Contacted {
			p.Relation += relationPull * (w.baseRelation(p) - p.Relation)
			if a := attitudeFor(p.Relation); a != p.Attitude {
				w.event(EventContact, -1, false, "The %s are now %v toward us", p.Name, a)
				p.Attitude = a
			}
		}
	}
}

// expandInterval is the time between an interstellar polity's claims.
func expandInterval(p *Polity) Time {
	return Time(expandYears * float64(Year) / math.Pow(2, float64(p.Species.Psych[Expansion])))
}

// expand claims the free system nearest to p's territory within
// expandRange: not held by a polity, without player colonies, not the
// player's home.
func (w *World) expand(p *Polity) {
	taken := map[SystemID]bool{w.HomeSystem(): true}
	for _, s := range w.playerSystems() {
		taken[s] = true
	}
	for i := range w.Polities {
		for _, s := range w.Polities[i].Systems {
			taken[s] = true
		}
	}
	best, bestD := SystemID(-1), math.Inf(1)
	for i := range w.Systems {
		id := SystemID(i)
		if taken[id] {
			continue
		}
		for _, s := range p.Systems {
			if d := w.SystemDistance(s, id); d <= expandRange && d < bestD {
				best, bestD = id, d
			}
		}
	}
	if best >= 0 {
		p.Systems = append(p.Systems, best)
		if w.Systems[best].Generated {
			w.settleAliens(p, best)
		}
		if p.Contact == Contacted {
			w.event(EventContact, -1, false, "The %s claimed %s", p.Name, w.Systems[best].Name)
		}
	}
}
