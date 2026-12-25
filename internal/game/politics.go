package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// politicsScreen (F6) shows the policies and the state of every world.
// TODO(M15.7): the screen of docs/interface.md#politics-screen-f6.
type politicsScreen struct {
	g      *Game
	scroll float64 // rows scrolled in the column under the mouse
}

// items lays out the screen. top is the scroll, clamped to the longer column.
func (s *politicsScreen) items() (its []item, top float64) {
	g, w := s.g, s.g.world
	cols := splitShares(g.frame.main.Inset(g.p.Pad()), []float64{0.5, 0.5}, g.p.Pad())

	l := g.rowsIn(cols[0])
	s.answers(l)
	l.head("Policies", "")
	from := len(l.its)
	for id := range sim.NumPolicies {
		if !w.PolicyAvailable(id) {
			continue
		}
		on := w.Policies[id]
		state := "off"
		if on {
			state = "on"
		}
		l.add(item{r: l.next(), text: fmt.Sprintf("%s: %s", title(id.String()), state), on: on,
			cmd: sim.SetPolicy{Policy: id, On: !on}, tip: policyTip(id)})
	}
	top = l.scroll(from, s.scroll, cols[0].Y+cols[0].H)
	its = l.its

	l = g.rowsIn(cols[1])
	l.head("Worlds: faction in power, stability, loyalty", "")
	for i := range w.Colonies {
		c, age := w.KnownColony(&w.Colonies[i])
		if c.Owner != 0 {
			l.line(c.Name+": seceded", "", nil)
			continue
		}
		known := ""
		if age > 0 {
			known = " (no contact, " + formatAge(age) + ")"
		}
		l.line(fmt.Sprintf("%s: %v%s", c.Name, c.Faction, known), "Limits the targets: "+sim.FactionLimits(c.Faction)+".", nil)
		causes := func(parts []sim.Cause) {
			for _, p := range parts {
				l.line(fmt.Sprintf("    %+.0f %s", p.Value, p.Name), "", nil)
			}
		}
		l.line(fmt.Sprintf("  Stability %.0f, %v", c.Stability, c.Unrest), stabilityTip, nil)
		causes(w.StabilityBreakdown(c))
		l.line(fmt.Sprintf("  Loyalty %.0f, %s", c.Loyalty, sim.LoyaltyWord(c.Loyalty)), loyaltyTip, nil)
		causes(w.LoyaltyBreakdown(c))
	}
	return append(its, l.its...), max(top, l.scroll(1, s.scroll, cols[1].Y+cols[1].H))
}

// answers lists what waits for an answer of the player's.
func (s *politicsScreen) answers(l *rowList) {
	w := s.g.world
	l.button("Answers: "+w.PoliticsAuto.String(), politicsAutoTip, sim.SetPoliticsMode{Mode: (w.PoliticsAuto + 1) % 3})
	demands, returns := w.Demands(), w.Returns()
	if len(demands)+len(returns) == 0 {
		return
	}
	l.head("Waiting for an answer", "")
	ask := func(text, tip string, until sim.Time, yes, no string, onYes, onNo sim.Command) {
		l.line(fmt.Sprintf("%s (%s left)", text, formatAge(until-w.Time)), tip, nil)
		r := splitShares(l.next(), []float64{0.5, 0.5}, 2*s.g.scale)
		l.add(item{r: r[0], text: yes, cmd: onYes}, item{r: r[1], text: no, cmd: onNo})
	}
	for _, c := range demands {
		ask(c.Name+" demands independence", "Granted: it becomes an independent state at peace. Denied, or no answer: its loyalty falls by up to 20 for ten years.", c.DemandUntil,
			"Grant", "Deny", sim.AnswerDemand{Colony: c.ID, Grant: true}, sim.AnswerDemand{Colony: c.ID})
	}
	for _, p := range returns {
		ask("The "+p.Name+" offers to return", "Its worlds keep their factions in power. No answer counts as a refusal; it may offer again after 5 years.", p.ReturnUntil,
			"Accept", "Refuse", sim.AnswerReturn{Polity: p.ID, Accept: true}, sim.AnswerReturn{Polity: p.ID})
	}
	if w.PoliticsAuto == sim.Advised {
		l.button("Accept proposals: deny demands, accept returns", "", sim.AcceptPoliticsProposals{})
	}
}

const politicsAutoTip = "Automatic: denies demands for independence and accepts states that want to return. Advised: proposes the same. Manual: leaves it to you. Never changes policies."

// policyTip lists a policy's effects and what it switches off.
func policyTip(id sim.PolicyID) string {
	lines := []string{policyEffects[id]}
	if ex := sim.Policies[id].Excludes; len(ex) > 0 {
		names := make([]string, len(ex))
		for i, p := range ex {
			names[i] = p.String()
		}
		lines = append(lines, "Turning it on switches off "+strings.Join(names, " and ")+".")
	}
	return strings.Join(lines, "\n")
}

const loyaltyTip = "Of the government there to the capital, 0 to 100, moving 5% of the way to the sum below each month."

const stabilityTip = "0 to 100, moving toward the sum below. Strikes below 50, riots below 35, insurgency below 20, anarchy below 10; output 90%, 75%, 50%, 30%."

// noEffect marks the policies that only had effects on the old politics.
// TODO(M15.6): their new effects, and the prices of all policies.
const noEffect = "No effect yet."

// policyEffects says what each policy does.
var policyEffects = [sim.NumPolicies]string{
	sim.PolicySafety:             "Machine uprisings and antimatter accidents ×0.5; the bonuses of the technologies and facilities behind them ×0.5.",
	sim.PolicyPronatalism:        "Births ×1.5. Working share ×0.95.",
	sim.PolicyWombs:              "Fertility at least 0.5.",
	sim.PolicyPredictivePolicing: "Policing by fortifications ×2.",
	sim.PolicyFiveYearPlans:      "Industry +25%. Indulgence output ×0.8.",
	sim.PolicyFederation:         noEffect,
	sim.PolicyHeritage:           "Decadence grows half as fast.",
	sim.PolicySurveillance:       "Policing by fortifications ×2. Chance of a coup ×0.5.",
	sim.PolicyBasicIncome:        "Indulgences needed +20%. Working share ×0.95.",
	sim.PolicyFrontierMyth:       "Colonies under 100 million people: births ×1.5.",
	sim.PolicySocialCredit:       "Every colony: stability +10.",
	sim.PolicyCharteredCompanies: "Industry +25% outside the capital.",
	sim.PolicyLiquidDemocracy:    noEffect,
	sim.PolicyAssemblies:         noEffect,
	sim.PolicyCognitiveLiberty:   noEffect,
	sim.PolicyLongevity:          "Deaths ×0.7. Births ×0.85.",
	sim.PolicySymbionts:          "Colonies on worlds with alien life: births ×1.25, life support output ×1.25.",
	sim.PolicyAgeless:            "Deaths ×0.25. Births ×0.5.",
	sim.PolicyNavy:               "Ship firepower ×1.25. Industry output ×0.95.",
	sim.PolicyDeterrence:         "Aliens declare war 75% less often while our ships have 1,000 firepower or more in all. Relations settle 5 lower.",
	sim.PolicyMobilization:       "Ship construction speed ×2, industry ×1.25, indulgence output ×0.5. Stability −15 everywhere. Ends with the last war.",
	sim.PolicySecureComms:        "Chance of a coup ×0.5.",
	sim.PolicyDataCommons:        "Research +10%.",
	sim.PolicyLedgers:            noEffect,
	sim.PolicyUploads:            "Deaths ×0.75. Working share ×1.1.",
	sim.PolicyMinisters:          noEffect,
}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func (s *politicsScreen) Update() error {
	its, top := s.items()
	s.scroll = max(0, top-s.g.in.Wheel)
	s.g.updateItems(its)
	return nil
}

func (s *politicsScreen) Draw(dst *ebiten.Image) {
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

// lossScreen shows the end summary.
type lossScreen struct{ g *Game }

func (s *lossScreen) lines() []string {
	l := s.g.world.Lost
	return []string{
		"The polity is gone",
		"It ended because " + l.Cause + ".",
		fmt.Sprintf("Years survived: %.1f", l.Years),
		"Peak population: " + formatPeople(l.PeakPopulation),
		fmt.Sprintf("Technologies found: %d", l.Technologies),
		fmt.Sprintf("Star systems reached: %d", l.Systems),
	}
}

func (s *lossScreen) rows() []ui.Rect { return s.g.column(520*s.g.scale, len(s.lines())+1) }

func (s *lossScreen) Update() error {
	rs := s.rows()
	if s.g.in.Clicked(rs[len(rs)-1]) {
		s.g.world, s.g.overlay = nil, s.g.mainMenu()
	}
	return nil
}

func (s *lossScreen) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	rs := s.rows()
	last := rs[len(rs)-1]
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: last.Y + last.H - rs[0].Y}.Inset(-2*p.Pad()))
	for i, l := range s.lines() {
		clr := colorText
		if i == 0 {
			clr = ui.ColorUrgent
		}
		p.Label(dst, l, rs[i].X, rs[i].Y, clr)
	}
	p.Button(dst, last, "Main menu", last.Contains(in.X, in.Y), false)
}
