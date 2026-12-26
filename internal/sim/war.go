package sim

import (
	"fmt"
	"math"
)

// War rules. See docs/design/ships.md#conflict.
const (
	declareChance    = 0.05  // monthly chance a hostile spacefaring polity declares war, at risk 0
	WarRelationCost  = 30    // relation lost by declaring war
	peaceRelation    = -10   // an AI polity makes peace once its relation reaches this
	peaceThreshold   = -40   // a peace offer is accepted when relation + peaceScoreWeight x score reaches this
	peaceScoreWeight = 50    //
	fleetPerBillion  = 10    // firepower points a polity at war adds to its reserve per billion people per month
	fleetSize        = 100   // firepower points in one new fleet
	fleetHPPerPoint  = 5     // fleet hit points per firepower point
	fleetMarines     = 20000 // marines an interstellar fleet carries
	invasionShare    = 0.25  // share of the new fleets of a large interstellar polity that bring armies
	invasionPeople   = 2e9   // people of the polity behind each army they bring
	invasionArmies   = 5     // the most armies in one fleet
	fleetSpeed       = 0.2   // ly/day for alien fleets
	maxFleets        = 10    // a polity stops building fleets at this many
	raidRange        = 40    // ly from their territory that interstellar fleets attack
)

// Fleet is an alien polity's force: abstract, like the polity itself.
type Fleet struct {
	Polity  PolityID
	Name    string
	Attack  float64 // firepower points before the technology factor
	HP      float64 // points left
	Marines float64 `json:"Troops"` // soldiers of marine battalions; under its old name in saves
	Army    float64 // soldiers of armies
	Fired   int     // hours its missiles have fired since it was last at home
	System  SystemID
	Body    BodyID // where it is, or NoBody while travelling or in an ungenerated system
	Target  BodyID // where it is going, or NoBody
	Arrive  Time   // when it reaches Target
}

// polity returns the polity with id, or nil.
func (w *World) polity(id PolityID) *Polity {
	if id <= 0 || int(id) > len(w.Polities) {
		return nil
	}
	return &w.Polities[id-1]
}

// alienFactor multiplies p's firepower and troops: its technology lead.
func alienFactor(p *Polity) float64 { return max(0.2, 1+p.TechLead/50) }

// PlayerFactor multiplies the player's firepower and troops: +10% per
// known military technology, multiplied together (decision, human).
func (w *World) PlayerFactor() float64 {
	f := 1.0
	for i := range Techs {
		if Techs[i].Field == Military && w.Research.Known[i] {
			f *= 1.1
		}
	}
	return f
}

// Wars returns how many polities are at war with the player.
func (w *World) Wars() int {
	n := 0
	for i := range w.Polities {
		if w.Polities[i].War {
			n++
		}
	}
	return n
}

// warScore is above 0 when p has lost more than it destroyed, from -1 to 1.
func warScore(p *Polity) float64 {
	return (p.Lost - p.Inflicted) / (p.Lost + p.Inflicted + 1)
}

func (w *World) startWar(p *Polity) {
	p.War, p.Lost, p.Inflicted, p.Reserve = true, 0, 0, 0
}

func (w *World) endWar(p *Polity) {
	p.War = false
	kept := w.Fleets[:0]
	for _, f := range w.Fleets {
		if f.Polity != p.ID {
			kept = append(kept, f)
		}
	}
	w.Fleets = kept
	if w.Wars() == 0 && w.Policies[PolicyMobilization] {
		w.Policies[PolicyMobilization] = false
		w.event(EventWar, -1, false, "The last war is over: total mobilization ends")
	}
}

// DeclareWar declares war on a polity the player has met.
type DeclareWar struct{ Polity PolityID }

func (c DeclareWar) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || p.Contact != Contacted {
		return fmt.Errorf("no contact with polity %d", c.Polity)
	}
	if p.War {
		return fmt.Errorf("already at war with the %s", p.Name)
	}
	w.startWar(p)
	p.Relation = max(-100, p.Relation-w.WarCost())
	p.Attitude = attitudeFor(p.Relation)
	w.event(EventWar, -1, false, "We declared war on the %s", p.Name)
	return nil
}

// OfferPeace offers peace to a polity at war with the player. It is
// accepted when the polity's relation and the war's course allow it.
type OfferPeace struct{ Polity PolityID }

func (c OfferPeace) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || !p.War {
		return fmt.Errorf("not at war with polity %d", c.Polity)
	}
	if p.Level == MachineLevel || p.Relation+peaceScoreWeight*warScore(p) < w.peaceLevel() {
		return fmt.Errorf("the %s refuse peace", p.Name)
	}
	w.endWar(p)
	w.event(EventWar, -1, false, "The %s accepted peace", p.Name)
	return nil
}

// warStep runs monthly: hostile polities may declare war, polities at war
// build fleets and send them, and may make peace.
func (w *World) warStep() {
	r := w.rand()
	declare := declareChance * declareFactors[w.Aliens]
	if w.policyOn(PolicyDeterrence) && w.Deterred() {
		declare *= deterrenceWar
	}
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Contact != Contacted || p.Level < 6 {
			continue
		}
		if !p.War {
			if p.Attitude == Hostile && r.Float64() < declare*(1+0.5*float64(p.Species.Psych[Risk])) {
				w.startWar(p)
				w.event(EventWar, -1, false, "The %s declared war on us", p.Name)
			}
			continue
		}
		if p.Relation >= peaceRelation || warScore(p) > 0.5 {
			w.endWar(p)
			w.event(EventWar, -1, false, "The %s made peace with us", p.Name)
			continue
		}
		if w.fleetCount(p.ID) < maxFleets {
			p.Reserve += fleetPerBillion * fleetFactors[w.Aliens] * float64(p.Population) / 1e9
		}
		for p.Reserve >= fleetSize {
			p.Reserve -= fleetSize
			f := Fleet{Polity: p.ID, Name: fmt.Sprintf("%s fleet", p.Species.Name), Attack: fleetSize,
				HP: fleetSize * fleetHPPerPoint, System: p.HomeSystem, Body: p.Home, Target: NoBody}
			if p.Level == 7 {
				f.Marines = fleetMarines
				if armies := math.Floor(float64(p.Population) / invasionPeople); armies >= 1 && r.Float64() < invasionShare {
					f.Name = fmt.Sprintf("%s invasion fleet", p.Species.Name)
					f.Army = min(armies, invasionArmies) * ArmySize
				}
			}
			w.Fleets = append(w.Fleets, f)
		}
	}
	w.sendFleets()
}

// sendFleets sends idle interstellar fleets to the most populous player
// colony within raidRange of their polity's territory. Spacefaring (level
// 6) fleets stay home and defend.
func (w *World) sendFleets() {
	for i := range w.Fleets {
		f := &w.Fleets[i]
		p := w.polity(f.Polity)
		if f.Target == NoBody && f.System == p.HomeSystem {
			f.Fired = 0
		}
		if p.Level < 7 || f.Target != NoBody || (f.Body != NoBody && p.War && w.ownAt(f.Body, nil) != nil) {
			continue
		}
		var best *Colony
		for j := range w.Colonies {
			c := &w.Colonies[j]
			if c.Owner != 0 || (best != nil && c.Population() <= best.Population()) {
				continue
			}
			sys := w.SystemOf(c.Body)
			for _, s := range p.Systems {
				if w.SystemDistance(s, sys) <= raidRange {
					best = c
					break
				}
			}
		}
		if best == nil {
			continue
		}
		sys := w.SystemOf(best.Body)
		d := w.SystemDistance(f.System, sys)
		f.Body, f.Target, f.System = NoBody, best.Body, sys
		f.Arrive = w.Time + Time(math.Ceil(d/fleetSpeed*float64(Day)/float64(Hour)))*Hour
		if w.Codebreaking() {
			w.event(EventCombat, best.ID, false, "Decoded orders: a %s is on its way to %s and arrives on %v", f.Name, w.Bodies[f.Target].Name, f.Arrive)
		}
	}
}

// fleetCount returns how many fleets polity id has.
func (w *World) fleetCount(id PolityID) int {
	n := 0
	for i := range w.Fleets {
		if w.Fleets[i].Polity == id {
			n++
		}
	}
	return n
}
