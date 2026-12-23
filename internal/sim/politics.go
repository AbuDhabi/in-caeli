package sim

// FactionKind is an interest group. See docs/design/politics.md#factions.
type FactionKind uint8

const (
	Labor FactionKind = iota
	Industrialists
	MilitaryFaction
	Scientists
	Clergy
	Colonists

	NumFactionKinds
)

var factionNames = [NumFactionKinds]string{"labor", "industrialists", "military", "scientists", "clergy", "colonists"}

func (k FactionKind) String() string { return factionNames[k] }

// baseSize is each faction's share of the home world's residents. Colonists
// are the residents of other colonies; the rest shrink to make room.
var baseSize = [NumFactionKinds]float64{Labor: 0.45, Industrialists: 0.1, MilitaryFaction: 0.1, Scientists: 0.1, Clergy: 0.25}

// Faction is an interest group.
type Faction struct {
	Kind         FactionKind
	Size         float64 // share of residents, 0 to 1
	Power        float64 // share of political power, 0 to 1
	Satisfaction float64 // 0 to 100
	Loyalty      float64 // loyalty to the government, 0 to 100
	Fatigue      float64 // recent government actions aimed at it; see actions.go
	Suppressed   Time    // power is halved until this time
}

// GovForm is a form of government.
type GovForm uint8

const (
	Republic GovForm = iota
	Oligarchy
	Junta
	Monarchy
	Technocracy
	Theocracy

	NumGovForms
)

var govFormNames = [NumGovForms]string{"republic", "oligarchy", "junta", "monarchy", "technocracy", "theocracy"}

func (f GovForm) String() string { return govFormNames[f] }

// formPower multiplies each faction's size into its power under a form:
// the selectorate and winning coalition of docs/design/politics.md.
var formPower = [NumGovForms][NumFactionKinds]float64{
	Republic:    {1, 1, 1, 1, 1, 1},
	Oligarchy:   {0.3, 6, 1.5, 1, 1, 0.5},
	Junta:       {0.3, 1.5, 8, 0.5, 1, 0.5},
	Monarchy:    {0.5, 1.5, 2, 1, 3, 0.5},
	Technocracy: {0.5, 1.5, 1, 6, 0.5, 1},
	Theocracy:   {0.8, 1, 1, 0.3, 6, 0.8},
}

// Trait is a leader trait. Each shifts some factions' satisfaction.
type Trait uint8

const (
	Hawk Trait = iota
	Dove
	Technophile
	Traditionalist
	Populist
	Elitist
	Reformer
	Corrupt

	NumTraits
)

var traitNames = [NumTraits]string{"hawk", "dove", "technophile", "traditionalist", "populist", "elitist", "reformer", "corrupt"}

func (t Trait) String() string { return traitNames[t] }

// traitSatisfaction is how much each trait adds to each faction's
// satisfaction target.
var traitSatisfaction = [NumTraits][NumFactionKinds]float64{
	Hawk:           {MilitaryFaction: 15, Scientists: -5},
	Dove:           {MilitaryFaction: -15, Labor: 5},
	Technophile:    {Scientists: 15, Clergy: -10},
	Traditionalist: {Clergy: 15, Scientists: -10},
	Populist:       {Labor: 15, Industrialists: -10},
	Elitist:        {Industrialists: 15, Labor: -10},
	Reformer:       {Colonists: 10, Labor: 5, MilitaryFaction: -5},
	Corrupt:        {Industrialists: 5, Labor: -10, Colonists: -5},
}

// Satisfaction returns what trait t adds to each faction's satisfaction
// target.
func (t Trait) Satisfaction() [NumFactionKinds]float64 { return traitSatisfaction[t] }

// Leader is the head of the visible government.
type Leader struct {
	Name   string
	Traits []Trait
	Since  Time
	Terms  int // elections won
}

// Government is the visible regime. See docs/design/politics.md.
type Government struct {
	Form     GovForm
	Leader   Leader
	Support  float64 // the winning coalition's loyalty, power-weighted, 0 to 100
	Reform   GovForm // form a reform is pushing toward
	Progress float64 // reform progress, 0 to 100
	Fatigue  float64 // recent reforms and leader changes; see actions.go
}

// Politics is the player polity's political state.
type Politics struct {
	Government Government
	Factions   []Faction // indexed by FactionKind
	Candidates []Leader  // people the government could appoint as leader
	Auto       PoliticsAutomation
	LowMonths  int // months in a row with mean stability below the revolution level
	NextVote   Time
}

// Active reports whether politics runs; worlds without factions (tests,
// old saves) have no politics.
func (p *Politics) Active() bool { return len(p.Factions) == int(NumFactionKinds) }

// Starting politics.
const (
	startSatisfaction  = 60
	startLoyalty       = 60
	termLength         = 4 * Year
	satisfactionPull   = 0.2 // share of the gap to its target satisfaction closes each month
	loyaltyPull        = 0.1 // share of the gap to satisfaction loyalty closes each month
	coalitionThreshold = 0.5 // power share the winning coalition must hold
	maxTerms           = 2   // terms a republic's or technocracy's leader may serve
)

// startPolitics sets up the starting society: a republic with a new leader.
func (w *World) startPolitics() {
	p := &w.Politics
	p.Factions = make([]Faction, NumFactionKinds)
	for k := range NumFactionKinds {
		p.Factions[k] = Faction{Kind: k, Satisfaction: startSatisfaction, Loyalty: startLoyalty}
	}
	p.Government = Government{Form: Republic, Leader: w.newLeader()}
	p.NextVote = w.Time + termLength
	w.fillCandidates()
	w.updateFactionSizes()
	w.updateSupport()
}

// SetStartForm sets the government form of a new game (start.government).
func (w *World) SetStartForm(f GovForm) {
	w.Politics.Government.Form = f
	w.updateFactionSizes()
	w.updateSupport()
}

// newLeader makes a leader with a random name and 2 or 3 different traits.
func (w *World) newLeader() Leader {
	r := w.rand()
	first := []string{"Ada", "Bram", "Chen", "Dara", "Emil", "Farah", "Goran", "Hana", "Idris", "Jun", "Kira", "Lev", "Mara", "Nils", "Oona", "Pavel", "Rhea", "Sami", "Tomas", "Vera"}
	last := []string{"Okafor", "Lindqvist", "Moreau", "Tanaka", "Haddad", "Novak", "Silva", "Kowalski", "Ibarra", "Reyes", "Volkov", "Achterberg", "Mensah", "Castell", "Iyer", "Brandt"}
	l := Leader{Name: first[r.IntN(len(first))] + " " + last[r.IntN(len(last))], Since: w.Time}
	for _, i := range r.Perm(int(NumTraits))[:2+r.IntN(2)] {
		l.Traits = append(l.Traits, Trait(i))
	}
	return l
}

// updateFactionSizes sets sizes from the population (colonists live outside
// the capital) and power from the government form.
func (w *World) updateFactionSizes() {
	p := &w.Politics
	total, colonists := 0.0, 0.0
	capital := w.capital()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			continue
		}
		n := float64(c.Population())
		total += n
		if c != capital {
			colonists += n
		}
	}
	share := 0.0
	if total > 0 {
		share = colonists / total
	}
	sum := 0.0
	for k := range NumFactionKinds {
		f := &p.Factions[k]
		f.Size = baseSize[k] * (1 - share)
		if k == Colonists {
			f.Size = share
		}
		f.Power = f.Size * formPower[p.Government.Form][k]
		if f.Suppressed > w.Time {
			f.Power /= 2
		}
		sum += f.Power
	}
	for k := range p.Factions {
		if sum > 0 {
			p.Factions[k].Power /= sum
		}
	}
}

// Coalition returns the factions in the winning coalition: the most
// powerful ones until they hold more than half the power.
func (p *Politics) Coalition() []FactionKind {
	order := make([]FactionKind, 0, NumFactionKinds)
	for k := range NumFactionKinds {
		order = append(order, k)
	}
	// Stable insertion sort by power, highest first; ties keep kind order.
	for i := 1; i < len(order); i++ {
		for j := i; j > 0 && p.Factions[order[j]].Power > p.Factions[order[j-1]].Power; j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	sum := 0.0
	for i, k := range order {
		sum += p.Factions[k].Power
		if sum > coalitionThreshold {
			return order[:i+1]
		}
	}
	return order
}

// InCoalition reports whether faction k is in the winning coalition.
func (p *Politics) InCoalition(k FactionKind) bool {
	for _, c := range p.Coalition() {
		if c == k {
			return true
		}
	}
	return false
}

// SatisfactionTarget returns what faction k's satisfaction moves toward
// this month, from its demands and the leader's traits.
func (w *World) SatisfactionTarget(k FactionKind) float64 {
	share := focusShares(w.Research.Focus)
	var t float64
	switch k {
	case Labor:
		t = 100 * w.needsMet(false)
	case Industrialists:
		t = 80
		if c := w.capital(); c != nil {
			for r := range NumResources {
				if c.Short[r] {
					t -= 25
				}
			}
		}
	case MilitaryFaction:
		t = 35 + 100*share[Military] + min(float64(w.ownedCount(Defense))/10, 20)
	case Scientists:
		t = 30 + 60*(share[Physics]+share[Computing]+share[Biology])
	case Clergy:
		t = 70 - 60*share[Biology]
	case Colonists:
		t = 100 * w.needsMet(true)
	}
	for _, tr := range w.Politics.Government.Leader.Traits {
		t += traitSatisfaction[tr][k]
	}
	t += w.bioSatisfaction(k)
	t += w.policySatisfaction(k)
	return min(max(t, 0), 100)
}

// needsMet returns the population-weighted mean of the needs met last
// month over the player's colonies (only those outside the capital if
// outside is set). With nobody there it returns 1.
func (w *World) needsMet(outside bool) float64 {
	capital := w.capital()
	sum, n := 0.0, 0.0
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || (outside && c == capital) {
			continue
		}
		for _, p := range c.Pops {
			m := 0.0
			for _, v := range p.Needs {
				m += v
			}
			sum += float64(p.Size) * m / float64(NumNeeds)
			n += float64(p.Size)
		}
	}
	if n == 0 {
		return 1
	}
	return sum / n
}

// ownedCount returns how many facilities of type t the player has.
func (w *World) ownedCount(t FacilityType) int {
	n := 0
	for i := range w.Colonies {
		if w.Colonies[i].Owner == 0 {
			n += w.Colonies[i].Count(t, 0)
		}
	}
	return n
}

// politicsStep runs the monthly political step.
func (w *World) politicsStep() {
	p := &w.Politics
	if !p.Active() {
		return
	}
	w.updateFactionSizes()
	for k := range p.Factions {
		f := &p.Factions[k]
		f.Satisfaction += satisfactionPull * (w.SatisfactionTarget(FactionKind(k)) - f.Satisfaction)
		f.Loyalty += loyaltyPull * (f.Satisfaction - f.Loyalty)
		f.Fatigue = max(f.Fatigue-w.FatigueDecay(), 0)
	}
	g := &p.Government
	g.Fatigue = max(g.Fatigue-w.FatigueDecay(), 0)
	w.updateSupport()
	w.stabilityStep()
	w.regimeStep()
	w.secessionStep()
	w.automatePolitics()
}

// coalitionMean returns the power-weighted mean of v over the coalition.
func (w *World) coalitionMean(v func(*Faction) float64) float64 {
	p := &w.Politics
	sum, n := 0.0, 0.0
	for _, k := range p.Coalition() {
		f := &p.Factions[k]
		sum += v(f) * f.Power
		n += f.Power
	}
	if n == 0 {
		return 0
	}
	return sum / n
}

// describeLeader returns a leader's name and traits for the event log.
func describeLeader(l Leader) string {
	s := l.Name + " ("
	for i, t := range l.Traits {
		if i > 0 {
			s += ", "
		}
		s += t.String()
	}
	return s + ")"
}

// updateSupport sets the government's support: the coalition's loyalty.
func (w *World) updateSupport() {
	w.Politics.Government.Support = w.coalitionMean(func(f *Faction) float64 { return f.Loyalty })
}

// fillCandidates tops the list of possible leaders up to numCandidates.
func (w *World) fillCandidates() {
	p := &w.Politics
	for len(p.Candidates) < numCandidates {
		p.Candidates = append(p.Candidates, w.newLeader())
	}
}

// LoyaltyOutput is the output share of the facilities faction k runs: full
// at loyalty 50 and up, half at 0.
func (w *World) LoyaltyOutput(k FactionKind) float64 {
	p := &w.Politics
	if !p.Active() {
		return 1
	}
	return min(1, 0.5+p.Factions[k].Loyalty/100)
}
