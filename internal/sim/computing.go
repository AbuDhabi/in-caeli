package sim

import (
	"fmt"
	"math"
)

// Rules of the Computing technologies. See docs/design/technology.md and
// docs/design/economy.md#facility-table.

// automatedOf lists the facility types that work without staff and the
// types they stand in for. The automated mine is older and has its own
// table entry, made to the same pattern.
var automatedOf = [...][2]FacilityType{
	{AutomatedMine, Mine},
	{AutomatedFactory, Factory},
	{AutomatedLab, ResearchLab},
	{AutomatedYard, ConstructionYard},
	{AutomatedNuclearPlant, NuclearPlant},
	{AutomatedSolarPlant, SolarPlant},
	{AutomatedRenewablePlant, RenewablePlant},
}

// Automated facilities against the ones they stand in for.
const (
	automatedPower      = 5     // times the power use
	automatedOutput     = 0.5   // share of the output of a power plant
	automatedComponents = 2     // times the components to build
	automatedChips      = 100e3 // t more electronics to build
)

// Automated facilities copy the full type, without staff.
func init() {
	for _, a := range automatedOf[1:] {
		f := Facilities[a[1]]
		f.Name = "automated " + f.Name
		f.Workers = 0
		f.Power *= automatedPower
		f.Output *= automatedOutput
		var cost []Amount
		chips := automatedChips
		for _, c := range f.Cost {
			switch c.Resource {
			case Components:
				c.Tonnes *= automatedComponents
			case Electronics:
				chips += c.Tonnes
				continue
			}
			cost = append(cost, c)
		}
		f.Cost = append(cost, Amount{Electronics, chips})
		Facilities[a[0]] = f
	}
}

// manned returns the facility type an automated one stands in for; any
// other type returns itself.
func (f FacilityType) manned() FacilityType {
	for _, a := range automatedOf {
		if a[0] == f {
			return a[1]
		}
	}
	return f
}

// automated returns the version of facility type t without staff, if its
// technology is known.
func (w *World) automated(t FacilityType) (FacilityType, bool) {
	for _, a := range automatedOf {
		if a[1] == t {
			return a[0], w.FacilityAvailable(a[0])
		}
	}
	return t, false
}

// countBoth returns how many facilities of type t c has, any product, with
// the automated ones, and which of the two types it has more of.
func (c *Colony) countBoth(t FacilityType) (n int, most FacilityType) {
	n, most = c.countType(t), t
	for _, a := range automatedOf {
		if a[1] == t {
			if k := c.countType(a[0]); k > 0 {
				if k > n {
					most = a[0]
				}
				n += k
			}
		}
	}
	return n, most
}

// StaffNeed returns the share of their staff that facilities need after
// technology. The cuts multiply (decision, human), so they are not summed
// in Research.Mods like other modifiers.
func (w *World) StaffNeed() float64 {
	need := 1.0
	for id := range Techs {
		if !w.Research.Known[id] {
			continue
		}
		for _, e := range Techs[id].Effects {
			if e.Kind == Modify && e.Modifier == ModStaff {
				need *= 1 + e.Value*w.bonusKept(TechID(id))
			}
		}
	}
	return need
}

// bonusKept returns the share of technology id's bonuses in effect: safety
// regulation keeps only part of the dangerous technologies' ones.
func (w *World) bonusKept(id TechID) float64 {
	if w.policyOn(PolicySafety) {
		for _, d := range dangerous {
			if d.Tech == id {
				return safetyBonus
			}
		}
	}
	return 1
}

// Policies of the Computing technologies.
const (
	secureCoup        = 0.5  // coup chance multiplier under secure communications
	secureScientists  = 5    // scientists' satisfaction target lost under it
	commonsResearch   = 0.1  // research bonus of the private data commons
	commonsIndustry   = 10   // industrialists' satisfaction target lost under it
	ledgerIndustry    = 5    // industrialists' satisfaction target lost under transparent ledgers
	uploadDeaths      = 0.75 // death multiplier with uploaded minds
	uploadWork        = 1.1  // working share multiplier with them
	uploadClergy      = 20   // the clergy's satisfaction target lost with them
	ministersScience  = 10   // scientists' satisfaction target gained under AI ministers
	ministersLabor    = 10   // labor's satisfaction target lost under them
	quantumNetEach    = 0.02 // research bonus of the quantum internet per colony in contact
	quantumNetMax     = 0.2
	codebreakerFactor = 1.2 // firepower multiplier against alien fleets
)

// computingSatisfaction returns what the Computing policies add to faction
// k's satisfaction target.
func (w *World) computingSatisfaction(k FactionKind) float64 {
	t := 0.0
	add := func(p PolicyID, f FactionKind, v float64) {
		if k == f && w.policyOn(p) {
			t += v
		}
	}
	add(PolicySecureComms, Scientists, -secureScientists)
	add(PolicyDataCommons, Industrialists, -commonsIndustry)
	add(PolicyLedgers, Industrialists, -ledgerIndustry)
	add(PolicyUploads, Clergy, -uploadClergy)
	add(PolicyMinisters, Scientists, ministersScience)
	add(PolicyMinisters, Labor, -ministersLabor)
	return t
}

// TraitSatisfaction returns what leader trait t adds to each faction's
// satisfaction target: nothing under AI ministers, and under transparent
// ledgers a corrupt leader only pleases (decision, human).
func (w *World) TraitSatisfaction(t Trait) [NumFactionKinds]float64 {
	if w.policyOn(PolicyMinisters) {
		return [NumFactionKinds]float64{}
	}
	s := traitSatisfaction[t]
	if t == Corrupt && w.policyOn(PolicyLedgers) {
		for k := range s {
			s[k] = max(s[k], 0)
		}
	}
	return s
}

// CorruptionHurts reports whether a corrupt leader costs stability.
func (w *World) CorruptionHurts() bool {
	return !w.policyOn(PolicyMinisters) && !w.policyOn(PolicyLedgers)
}

// deathFactor multiplies deaths: uploaded minds die less.
func (w *World) deathFactor() float64 {
	if w.policyOn(PolicyUploads) {
		return uploadDeaths
	}
	return 1
}

// Unemployment (decision, human).
const (
	idleTolerated = 0.25 // share of the workers without work that labor accepts
	idleAnger     = 40   // labor's satisfaction target lost per share of idle workers above that
)

// Idle returns the share of the player's workers that no facility needs.
func (w *World) Idle() float64 {
	free, all := 0.0, 0.0
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 {
			free += max(0, w.freeWorkers(c))
			all += float64(c.Population()) * w.workShare(c)
		}
	}
	if all == 0 {
		return 0
	}
	return free / all
}

// IdleAnger returns what unemployment takes from labor's satisfaction target.
func (w *World) IdleAnger() float64 { return idleAnger * max(0, w.Idle()-idleTolerated) }

// ResearchModifier returns the multiplier of research points: technologies,
// the private data commons and the quantum internet, each multiplying the
// others (decision, human).
func (w *World) ResearchModifier() float64 {
	m := w.Modifier(ModResearch)
	if w.policyOn(PolicyDataCommons) {
		m *= 1 + commonsResearch
	}
	return m * (1 + w.quantumNet())
}

// quantumNet returns the research bonus of the quantum internet: for each
// colony whose relays are in contact with the capital's.
func (w *World) quantumNet() float64 {
	if !w.Research.Known[TechQuantumInternet] {
		return 0
	}
	n := 0
	net := w.relayNet()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		reach := w.relayReach(c)
		if c.Owner != 0 || c == w.capital() || reach == 0 {
			continue
		}
		p := w.bodyPlace(c.Body, w.Time)
		for _, o := range net {
			if distance(p, o.p) <= min(reach, o.r) {
				n++
				break
			}
		}
	}
	return min(quantumNetEach*float64(n), quantumNetMax)
}

// Codebreaking reports whether the player reads alien fleets' orders.
func (w *World) Codebreaking() bool { return w.Research.Known[TechCryptanalysis] }

// rawTonnes returns the raw resources that t tonnes of r take to make from
// scratch, t.
func rawTonnes(r Resource, t float64) float64 {
	for _, f := range []FacilityType{Refinery, Factory} {
		if rec, ok := Facilities[f].Recipes[r]; ok {
			raw := 0.0
			for _, in := range rec.Inputs {
				raw += rawTonnes(in.Resource, in.Tonnes*t/rec.Output)
			}
			return raw
		}
	}
	return t
}

// CloneRaw returns the raw resources a ship of these stats takes from a
// belt to copy itself, with full propellant tanks, t.
func (s *ClassStats) CloneRaw() float64 {
	raw := rawTonnes(Propellant, s.Propellant/tonne)
	for r, t := range s.Cost {
		raw += rawTonnes(Resource(r), t)
	}
	return raw
}

// cloneRate returns how fast ship s builds its copy, shipyard-days per day.
func (w *World) cloneRate(s *Ship) float64 {
	return yardSpeed(s.Stats.Replicate) * w.Modifier(ModConstruction) * w.Modifier(ModShipbuilding) * w.ShipPower(s)
}

// CloneDays returns how many days ship s takes to copy itself where it is.
func (w *World) CloneDays(s *Ship) float64 { return s.Stats.Work / w.cloneRate(s) }

// CanClone reports why ship s cannot copy itself now, or nil.
func (w *World) CanClone(s *Ship) error {
	switch {
	case s.Stats.Replicate == 0:
		return fmt.Errorf("%s has no von Neumann module", s.Name)
	case !s.Stats.Automated:
		return fmt.Errorf("%s needs an autonomous probe core: nobody would crew the copy", s.Name)
	case s.Trip != nil || !w.Bodies[s.Body].Kind.IsBelt():
		return fmt.Errorf("%s is not at an asteroid or comet belt", s.Name)
	case s.Task.Kind == TaskClone:
		return fmt.Errorf("%s is already copying itself", s.Name)
	case s.Task.Kind != TaskNone:
		return fmt.Errorf("%s has another job", s.Name)
	case w.cloneRate(s) <= 0:
		return fmt.Errorf("%s has no power", s.Name)
	}
	return nil
}

// CloneShip has a ship with a von Neumann module build one copy of itself
// from the belt it is at.
type CloneShip struct{ Ship ShipID }

func (c CloneShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if err := w.CanClone(s); err != nil {
		return err
	}
	b := &w.Bodies[s.Body]
	if _, ok := b.excavate(s.Stats.CloneRaw()); !ok {
		return fmt.Errorf("%s has too little left to build a ship from", b.Name)
	}
	s.Task, s.Cloned = Task{Kind: TaskClone}, 0
	return nil
}

// cloneStep runs daily: ships that copy themselves work on the copy, and
// one that has left its belt gives it up, with the material in it.
func (w *World) cloneStep() {
	for i := range w.Ships { // copies launched here wait for the next day
		s := &w.Ships[i]
		if s.Task.Kind != TaskClone {
			continue
		}
		if s.Trip != nil {
			s.Task = Task{}
			w.event(EventOrderFailed, -1, false, "%s left its unfinished copy behind", s.Name)
			continue
		}
		if s.Cloned += w.cloneRate(s); s.Cloned < s.Stats.Work {
			continue
		}
		s.Task = Task{}
		w.NextShip++
		n := Ship{ID: w.NextShip, Name: shipName(s.Class, w.NextShip), Class: s.Class, Stats: s.Stats,
			Body: s.Body, Propellant: s.Stats.Propellant, HP: s.Stats.HP, Manual: s.Manual}
		w.event(EventShipBuilt, -1, false, "%s built a copy of itself at %s: %s", s.Name, w.Bodies[s.Body].Name, n.Name)
		w.Ships = append(w.Ships, n)
	}
}

// CloneProgress returns the share of its copy that ship s has finished.
func (s *Ship) CloneProgress() float64 { return math.Min(1, s.Cloned/s.Stats.Work) }
