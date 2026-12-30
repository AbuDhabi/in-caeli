package sim

import "fmt"

// Worlds that want to leave the polity, and those that want to come back. See
// docs/design/politics.md#independence and #coming-back.

const (
	resentfulLevel  = 30 // loyalty below which a world may demand independence and joins rebellions
	rebelliousLevel = 15 // loyalty below which it may declare it

	demandChance  = 0.02     // of a resentful world, a month
	declareIndep  = 0.05     // of a rebellious world, a month
	joinChance    = 0.5      // of each other disloyal world to join a declaration
	demandPause   = 5 * Year // least time between demands of a world
	answerTime    = Year     // for the player to answer a demand or an offer
	grantRelation = 20       // relation with a world that was let go

	returnPause  = 5 * Year // time between offers of a polity to return
	returnYears  = 0.015    // willingness lost per year apart
	returnPeople = 1        // willingness lost by a polity as populous as the player's
)

// restless reports whether colony c may demand or declare independence if it
// is disloyal enough. The capital may too (human), but not our last world.
func (w *World) restless(c *Colony) bool {
	return c.Owner == 0 && c.Silent == nil && c.Uprising == nil && c.CivilWar == nil && c.Population() > 0 && !c.Outpost && w.governed() > 1
}

// governed returns how many worlds with people the player has in contact.
func (w *World) governed() int {
	n := 0
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Silent == nil && c.Population() > 0 {
			n++
		}
	}
	return n
}

// independenceStep runs monthly: disloyal worlds demand or declare
// independence, polities that lost contact offer to return, and automation
// answers.
func (w *World) independenceStep() {
	r := w.rand()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if !w.restless(c) {
			c.DemandUntil = 0
			continue
		}
		if c.DemandUntil != 0 && w.Time >= c.DemandUntil {
			w.deny(c, false)
		}
		switch {
		case c.Loyalty < rebelliousLevel:
			if r.Float64() < declareIndep {
				w.rebel(c)
			}
		case c.Loyalty < resentfulLevel && c.DemandUntil == 0 && w.Time >= c.NextDemand:
			if r.Float64() < demandChance {
				c.DemandUntil, c.NextDemand = w.Time+answerTime, w.Time+demandPause
				w.event(EventSecession, c.ID, false, "%s demands independence. Without an answer within a year the demand counts as denied", c.Name)
			}
		}
	}

	linked := w.contactNetwork(nil, -1).systems
	for i := range w.Polities {
		p := &w.Polities[i]
		near := p.linked(linked)
		if p.ReturnUntil != 0 && (p.War || !near || w.Time >= p.ReturnUntil) {
			p.ReturnUntil = 0
			w.event(EventLogistics, -1, false, "The %s no longer offers to return", p.Name)
		}
		if !p.LostContact || p.War || p.Contact != Contacted || w.Time < p.NextReturn || !near {
			continue
		}
		p.NextReturn = w.Time + returnPause
		if r.Float64() < w.willingness(p) {
			p.ReturnUntil = w.Time + answerTime
			w.event(EventSecession, -1, false, "The %s offers to return to our polity", p.Name)
		}
	}
	if w.PoliticsAuto == Automatic {
		w.answerAll()
	}
}

// linked reports whether one of p's systems is among systems.
func (p *Polity) linked(systems map[SystemID]bool) bool {
	for _, s := range p.Systems {
		if systems[s] {
			return true
		}
	}
	return false
}

// rebel has colony c declare independence. Other disloyal worlds may join, as
// long as one stays; together they are one polity at war with the player.
func (w *World) rebel(c *Colony) {
	rebels, left := []*Colony{c}, w.governed()-1
	for i := range w.Colonies {
		if o := &w.Colonies[i]; o != c && left > 1 && w.restless(o) && o.Loyalty < resentfulLevel && w.rand().Float64() < joinChance {
			rebels, left = append(rebels, o), left-1
		}
	}
	w.rebellion(rebels...)
}

// rebellion makes colonies cs one polity at war with the player.
func (w *World) rebellion(cs ...*Colony) {
	p := w.secede(cs...)
	p.Rebelled = true
	w.startWar(p)
	p.Relation -= WarRelationCost
	p.Attitude = attitudeFor(p.Relation)
	w.event(EventWar, -1, false, "The %s is at war with us", p.Name)
}

// grant lets colony c go in peace.
func (w *World) grant(c *Colony) {
	p := w.secede(c)
	p.Relation = grantRelation
	p.Attitude = attitudeFor(p.Relation)
}

// deny refuses colony c's demand for independence, which costs its loyalty.
func (w *World) deny(c *Colony, auto bool) {
	c.DemandUntil, c.GrudgeUntil = 0, w.Time+grudgeTime
	w.event(EventLogistics, c.ID, auto, "%s: its demand for independence was denied", c.Name)
}

// willingness returns the chance that p, which lost contact, offers to return:
// lower the longer it was apart and the more people it has.
func (w *World) willingness(p *Polity) float64 {
	people := 0.0
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID {
			people += float64(c.Population())
		}
	}
	years := float64(w.Time-p.Left) / float64(Year)
	return min(max(1-returnYears*years-returnPeople*people/max(1, float64(w.PlayerPopulation())), 0), 1)
}

// takeBack makes the colonies of p, which offered to return, the player's.
// Those out of contact hear nothing of it and stay on their own.
func (w *World) takeBack(p *Polity, auto bool) {
	p.ReturnUntil = 0
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID && c.Silent == nil {
			c.Owner = 0
			c.Loyalty = w.LoyaltyTarget(c)
			w.event(EventColonyFounded, c.ID, auto, "%s has returned to our polity", c.Name)
		}
	}
	w.regroup(p)
}

// Demands returns the colonies that wait for an answer to their demand for
// independence.
func (w *World) Demands() []*Colony {
	var cs []*Colony
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.DemandUntil != 0 && c.Owner == 0 && c.Silent == nil {
			cs = append(cs, c)
		}
	}
	return cs
}

// Returns returns the polities that wait for an answer to their offer to
// return.
func (w *World) Returns() []*Polity {
	var ps []*Polity
	for i := range w.Polities {
		if p := &w.Polities[i]; p.ReturnUntil != 0 && !p.War {
			ps = append(ps, p)
		}
	}
	return ps
}

// answerAll gives the answers of the politics automation: no world leaves,
// all may return, and peace is welcome.
func (w *World) answerAll() {
	for _, c := range w.Demands() {
		w.deny(c, true)
	}
	for _, p := range w.Returns() {
		w.takeBack(p, true)
	}
	for _, p := range w.PeaceOffers() {
		w.acceptPeace(p, true)
	}
}

// AnswerDemand grants or denies colony Colony's demand for independence.
type AnswerDemand struct {
	Colony ColonyID
	Grant  bool
}

func (c AnswerDemand) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if col.DemandUntil == 0 {
		return fmt.Errorf("%s demands nothing", col.Name)
	}
	if c.Grant {
		if !w.restless(col) {
			return fmt.Errorf("%s is the last world we govern", col.Name)
		}
		w.grant(col)
	} else {
		w.deny(col, false)
	}
	return nil
}

func (c AnswerDemand) target(*World) (ColonyID, ShipID) { return c.Colony, 0 }

// AnswerReturn accepts or refuses polity Polity's offer to return.
type AnswerReturn struct {
	Polity PolityID
	Accept bool
}

func (c AnswerReturn) apply(w *World) error {
	p := w.polity(c.Polity)
	if p == nil || p.ReturnUntil == 0 || p.War {
		return fmt.Errorf("polity %d offers nothing", c.Polity)
	}
	if c.Accept {
		w.takeBack(p, false)
	} else {
		p.ReturnUntil = 0
	}
	return nil
}

// SetPoliticsMode sets the politics automation mode.
type SetPoliticsMode struct{ Mode AutoMode }

func (c SetPoliticsMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.PoliticsAuto = c.Mode
	return nil
}

// AcceptPoliticsProposals gives the answers that automation proposes in
// Advised mode.
type AcceptPoliticsProposals struct{}

func (AcceptPoliticsProposals) apply(w *World) error {
	w.answerAll()
	return nil
}
