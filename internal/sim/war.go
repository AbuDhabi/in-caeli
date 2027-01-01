package sim

import (
	"fmt"
	"math"
	"slices"
)

// War rules. See docs/design/ships.md#conflict.
const (
	declareChance    = 0.05     // monthly chance a hostile spacefaring polity declares war, at risk 0
	WarRelationCost  = 30       // relation lost by declaring war
	peaceRelation    = -10      // an AI polity wants peace once its relation reaches this
	peaceScore       = 0.5      // or the score of the war is above this
	peacePause       = 2 * Year // time between its offers of peace
	peaceThreshold   = -40      // a peace offer is accepted when relation + peaceScoreWeight x score reaches this
	peaceScoreWeight = 50       //
	fleetPerBillion  = 10       // firepower points a polity at war adds to its reserve per billion people per month
	fleetShips       = 3        // warships in a new fleet
	fleetMarines     = 20000    // marines an interstellar fleet brings, on transports that stay out of battles
	homeFleets       = 2        // fleets that guard the home world of spacefarers, also in peace
	invasionShare    = 0.25     // share of the new fleets of a large interstellar polity that bring armies
	invasionPeople   = 2e9      // people of the polity behind each army they bring
	invasionArmies   = 5        // the most armies in one fleet
	fleetSpeed       = 0.2      // ly/day for alien fleets
	maxFleets        = 10       // a polity stops building fleets at this many
	raidRange        = 40       // ly from their territory that interstellar fleets attack
)

// Fleet is an alien polity's force: warships of one design.
type Fleet struct {
	Polity  PolityID
	Name    string
	Stats   ClassStats // of each of its warships
	HP      float64    // points left of all of them together
	Marines float64    `json:"Troops"` // soldiers of marine battalions; under its old name in saves
	Army    float64    // soldiers of armies
	Fired   int        // hours its missiles have fired since it was last at home
	System  SystemID
	Body    BodyID // where it is, or NoBody while travelling or in an ungenerated system
	Target  BodyID // where it is going, or NoBody
	Arrive  Time   // when it reaches Target
}

// Ships returns how many warships f has left.
func (f *Fleet) Ships() int { return int(math.Ceil(f.HP / f.Stats.HP)) }

// Attack returns the firepower points of f before the technology factor.
func (f *Fleet) Attack() float64 { return float64(f.Ships()) * f.Stats.Attack }

// ready reports whether f has weapons of index i that are not out of missiles.
func (f *Fleet) ready(i int) bool {
	salvos := weapon(i).Salvos
	return f.Stats.Weapons[i] > 0 && (salvos == 0 || f.Fired < salvos)
}

// newFleet returns a fleet that polity p has just built at its home world.
func newFleet(p *Polity) Fleet {
	cl := alienClass(p)
	st := cl.Stats()
	return Fleet{Polity: p.ID, Name: p.Species.Name + " fleet", Stats: st, HP: fleetShips * st.HP, System: p.HomeSystem, Body: p.Home, Target: NoBody}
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
	p.PeaceUntil, p.NextPeace = 0, 0
	if p.Level == 7 { // now it matters what they have in the systems they claim
		for _, s := range slices.Clone(p.Systems) {
			_ = w.EnsureSystem(s) // without a generator there is nothing to find
		}
	}
}

func (w *World) endWar(p *Polity) {
	p.War, p.PeaceUntil = false, 0
	kept, home := w.Fleets[:0], 0
	for _, f := range w.Fleets {
		if f.Polity == p.ID && len(p.Systems) > 0 && f.Body == p.Home && f.Body != NoBody && home < homeFleets {
			home++ // the others disband
			kept = append(kept, f)
		}
		if f.Polity != p.ID {
			kept = append(kept, f)
		}
	}
	w.Fleets = kept
	if w.Wars() == 0 && w.Policies[PolicyMobilization] {
		w.Policies[PolicyMobilization] = false
		w.event(EventWarNews, -1, false, "The last war is over: total mobilization ends")
	}
}

// DeclareWar declares war on a polity the player has found. That takes no
// talking to it.
type DeclareWar struct{ Polity PolityID }

func (c DeclareWar) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || p.Contact == NoContact || len(p.Systems) == 0 {
		return fmt.Errorf("no contact with polity %d", c.Polity)
	}
	if p.War {
		return fmt.Errorf("already at war with the %s", p.Name)
	}
	w.meet(p, "we declared war on them")
	w.startWar(p)
	p.Relation = max(-100, p.Relation-w.WarCost())
	p.Attitude = attitudeFor(p.Relation)
	w.event(EventWarNews, -1, false, "We declared war on the %s", p.Name)
	return nil
}

// OfferPeace offers peace to a polity at war with the player. It is
// accepted when the polity's relation and the war's course allow it, or when
// they offer it themselves.
type OfferPeace struct{ Polity PolityID }

func (c OfferPeace) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || !p.War {
		return fmt.Errorf("not at war with polity %d", c.Polity)
	}
	if err := p.CanTalk(); err != nil {
		return err
	}
	if p.PeaceUntil == 0 && p.Relation+peaceScoreWeight*warScore(p) < w.peaceLevel() {
		return fmt.Errorf("the %s refuse peace", p.Name)
	}
	w.endWar(p)
	w.event(EventWarNews, -1, false, "The %s accepted peace", p.Name)
	return nil
}

// PeaceOffers returns the polities that wait for an answer to their offer of
// peace.
func (w *World) PeaceOffers() []*Polity {
	var ps []*Polity
	for i := range w.Polities {
		if p := &w.Polities[i]; p.War && p.PeaceUntil != 0 {
			ps = append(ps, p)
		}
	}
	return ps
}

// AnswerPeace accepts or refuses polity Polity's offer of peace.
type AnswerPeace struct {
	Polity PolityID
	Accept bool
}

func (c AnswerPeace) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || !p.War || p.PeaceUntil == 0 {
		return fmt.Errorf("polity %d offers no peace", c.Polity)
	}
	if c.Accept {
		w.acceptPeace(p, false)
	} else {
		p.PeaceUntil = 0
	}
	return nil
}

// acceptPeace ends the war with p, which offered it.
func (w *World) acceptPeace(p *Polity, auto bool) {
	w.endWar(p)
	w.event(EventWarNews, -1, auto, "We accepted the peace that the %s offered", p.Name)
}

// seekPeace has p, at war, offer peace if it wants that, or withdraw its offer.
// The war goes on until the player accepts (decision, human). Those we cannot
// talk to can offer nothing: they stop once they dislike us less, and seekPeace
// reports that the war is over.
func (w *World) seekPeace(p *Polity) bool {
	fear, calm := p.Species.Psych[Xenophobia] == 2, p.Relation >= peaceRelation
	if p.CanTalk() != nil {
		if fear || !calm {
			return false
		}
		w.endWar(p)
		w.event(EventWarNews, -1, false, "The %s no longer attack us, though we cannot ask them why", p.Name)
		return true
	}
	wants := !fear && (calm || warScore(p) > peaceScore)
	switch {
	case p.PeaceUntil != 0 && (!wants || w.Time >= p.PeaceUntil):
		p.PeaceUntil = 0
		w.event(EventLogistics, -1, false, "The %s no longer offers peace", p.Name)
	case wants && p.PeaceUntil == 0 && w.Time >= p.NextPeace:
		p.PeaceUntil, p.NextPeace = w.Time+answerTime, w.Time+peacePause
		w.event(EventWar, -1, false, "The %s offers peace. The war goes on until we accept; without an answer within a year the offer lapses", p.Name)
	}
	return false
}

// warStep runs monthly: hostile polities may declare war, polities at war
// build fleets and send them, and may seek peace.
func (w *World) warStep() {
	r := w.rand()
	declare := declareChance * declareFactors[w.Aliens]
	if w.policyOn(PolicyDeterrence) && w.Deterred() {
		declare *= deterrenceWar
	}
	for i := range w.Polities {
		p := &w.Polities[i]
		if p.Contact != Contacted || p.Level < 6 || p.Gone() {
			continue
		}
		if !p.War {
			if p.Attitude == Hostile && r.Float64() < declare*(1+0.5*float64(p.Species.Psych[Risk])) {
				w.startWar(p)
				w.event(EventWar, -1, false, "The %s declared war on us", p.Name)
			}
			continue
		}
		if w.seekPeace(p) {
			continue
		}
		if w.fleetCount(p.ID) < maxFleets {
			p.Reserve += fleetPerBillion * fleetFactors[w.Aliens] * float64(p.Population) / 1e9
		}
		for w.fleetCount(p.ID) < maxFleets {
			f := newFleet(p)
			if p.Reserve < f.Attack() {
				break
			}
			p.Reserve -= f.Attack()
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
// colony within raidRange of their polity's territory, but for those that guard
// the home world. Spacefaring (level 6) fleets stay home and defend.
func (w *World) sendFleets() {
	home := map[PolityID]int{}
	for i := range w.Fleets {
		f := &w.Fleets[i]
		p := w.polity(f.Polity)
		if f.Target == NoBody && f.System == p.HomeSystem && home[p.ID] < homeFleets {
			home[p.ID]++
			f.Fired = 0
			continue
		}
		if f.Target == NoBody && f.System == p.HomeSystem {
			f.Fired = 0
		}
		if p.Level < 7 || !p.War || f.Target != NoBody || (f.Body != NoBody && p.War && w.ownAt(f.Body, nil) != nil) {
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
