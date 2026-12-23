package sim

// Regime change rules. See docs/design/politics.md#regime-change.
const (
	successionChance = 0.004 // monarch's death per month
	reshuffleSupport = 25    // oligarchy, junta, theocracy: leader replaced below this support
	revolutionLevel  = 25    // mean stability below which revolution builds
	revolutionMonths = 3
	winnerLoyalty    = 70 // loyalty of the faction that brought a coup or revolution
)

// changeRegime installs a new government of form with a new leader. The
// player steers the new government at once.
func (w *World) changeRegime(form GovForm, cause string) {
	p := &w.Politics
	old := p.Government.Form
	p.Government = Government{Form: form, Leader: w.newLeader()}
	p.NextVote = w.Time + termLength
	p.LowMonths = 0
	w.updateFactionSizes()
	w.updateSupport()
	w.event(EventRegimeChange, -1, false, "Regime change by %s: the %v is now a %v led by %s",
		cause, old, form, describeLeader(p.Government.Leader))
}

// newLeaderSameForm replaces the leader without changing the form.
func (w *World) newLeaderSameForm(cause string) {
	g := &w.Politics.Government
	g.Leader = w.newLeader()
	w.event(EventLeaderChange, -1, false, "New leader by %s: %s", cause, describeLeader(g.Leader))
}

// regimeStep runs the monthly regime checks: elections, succession,
// reshuffles, coups and revolutions.
func (w *World) regimeStep() {
	p := &w.Politics
	g := &p.Government
	r := w.rand()
	switch g.Form {
	case Republic, Technocracy:
		if w.Time >= p.NextVote {
			p.NextVote += termLength
			g.Leader.Terms++
			switch {
			case g.Leader.Terms >= maxTerms:
				w.newLeaderSameForm("election (term limit)")
			case g.Support >= 50:
				w.event(EventLeaderChange, -1, false, "%s was re-elected", g.Leader.Name)
			default:
				w.newLeaderSameForm("election")
			}
		}
	case Monarchy:
		if r.Float64() < successionChance {
			w.newLeaderSameForm("succession")
		}
	default:
		if g.Support < reshuffleSupport {
			w.newLeaderSameForm("a palace reshuffle")
		}
	}

	mil := &p.Factions[MilitaryFaction]
	if g.Form != Junta && r.Float64() < w.CoupChance() {
		w.changeRegime(Junta, "a military coup")
		mil.Loyalty = winnerLoyalty
		return
	}

	if w.meanStability() < revolutionLevel {
		p.LowMonths++
	} else {
		p.LowMonths = 0
	}
	if p.LowMonths >= revolutionMonths {
		form := w.revolutionForm()
		w.changeRegime(form, "revolution")
		for k := range p.Factions {
			if formOf[k] == form {
				p.Factions[k].Loyalty = max(p.Factions[k].Loyalty, winnerLoyalty)
			}
		}
		w.updateSupport()
	}
}

// CoupChance returns the monthly chance of a military coup: from a
// military less loyal than coupLoyalty, its power, and a running reform.
func (w *World) CoupChance() float64 {
	p := &w.Politics
	mil, g := &p.Factions[MilitaryFaction], &p.Government
	if g.Form == Junta || mil.Loyalty >= coupLoyalty {
		return 0
	}
	chance := (coupLoyalty - mil.Loyalty) / 100 * mil.Power * 2 * (1 + reformCoupFactor*g.Progress/100)
	if w.policyOn(PolicySurveillance) {
		chance *= surveillanceCoup
	}
	if w.policyOn(PolicySecureComms) {
		chance *= secureCoup
	}
	return chance
}

// meanStability returns the population-weighted mean stability of the
// player's colonies.
func (w *World) meanStability() float64 {
	sum, n := 0.0, 0.0
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner == 0 {
			pop := float64(c.Population())
			sum += c.Stability * pop
			n += pop
		}
	}
	if n == 0 {
		return 100
	}
	return sum / n
}

// formOf is the form each faction wants.
var formOf = [NumFactionKinds]GovForm{Labor: Republic, Industrialists: Oligarchy, MilitaryFaction: Junta,
	Scientists: Technocracy, Clergy: Theocracy, Colonists: Republic}

// revolutionForm returns the form wanted by the faction with the largest
// grievance (size times dissatisfaction) whose form is not the current one.
func (w *World) revolutionForm() GovForm {
	p := &w.Politics
	best, bestG := Republic, -1.0
	for _, f := range p.Factions {
		g := f.Size * (100 - f.Satisfaction)
		if formOf[f.Kind] != p.Government.Form && g > bestG {
			best, bestG = formOf[f.Kind], g
		}
	}
	return best
}
