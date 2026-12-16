package sim

// Regime change rules. See docs/design/politics.md#regime-change.
const (
	successionChance   = 0.004 // monarch's death per month
	reshuffleSupport   = 25    // oligarchy, junta, theocracy: leader replaced below this support
	coupSupport        = 35    // spontaneous coups need support below this
	revolutionLevel    = 25    // mean stability below which revolution builds
	revolutionMonths   = 3
	newRegimeSupport   = 60
	successorInfluence = 0.8 // share of cabal influence a successor in the same regime keeps
)

// changeRegime installs a new government of form with a new leader. The
// cabal's influence over the new government is gov (0 to 100).
func (w *World) changeRegime(form GovForm, cause string, gov float64) {
	p := &w.Politics
	old := p.Government.Form
	p.Government = Government{Form: form, Support: newRegimeSupport, Influence: gov, Leader: w.newLeader()}
	p.NextVote = w.Time + termLength
	p.LowMonths = 0
	w.updateFactionSizes()
	w.event(EventRegimeChange, -1, false, "Regime change by %s: the %v is now a %v led by %s",
		cause, old, form, describeLeader(p.Government.Leader))
}

// newLeaderSameForm replaces the leader without changing the form.
func (w *World) newLeaderSameForm(cause string) {
	g := &w.Politics.Government
	g.Leader = w.newLeader()
	g.Support = newRegimeSupport
	g.Influence *= successorInfluence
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
	if g.Form != Junta && g.Support < coupSupport && r.Float64() < (coupSupport-g.Support)/100*mil.Power*2 {
		w.changeRegime(Junta, "a military coup", mil.Influence)
		return
	}

	if w.meanStability() < revolutionLevel {
		p.LowMonths++
	} else {
		p.LowMonths = 0
	}
	if p.LowMonths >= revolutionMonths {
		w.changeRegime(w.revolutionForm(), "revolution", g.Influence/2)
	}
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
