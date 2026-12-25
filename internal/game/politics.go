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
		if w.PolicyBanned(id) {
			l.add(item{r: l.next(), text: fmt.Sprintf("%s: forbidden by the %v", title(id.String()), w.Ruling()), dim: true, tip: policyTip(id)})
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

// policyTip lists a policy's effects, its price, who forbids it and what it
// switches off.
func policyTip(id sim.PolicyID) string {
	var lines []string
	if s := policyEffects[id]; s != "" {
		lines = append(lines, s)
	}
	info := &sim.Policies[id]
	var points []string
	for _, p := range []struct {
		name string
		v    float64
	}{{"stability", info.Stability}, {"stability in the capital", info.SeatStability}, {"loyalty", info.Loyalty}} {
		if p.v != 0 {
			points = append(points, p.name+" "+signed(p.v))
		}
	}
	if len(points) > 0 {
		lines = append(lines, title(strings.Join(points, ", "))+".")
	}
	for _, f := range info.Banned {
		lines = append(lines, fmt.Sprintf("Forbidden by %v in power in the capital.", f))
	}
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

// policyEffects says what each policy does, beside its stability and loyalty.
var policyEffects = [sim.NumPolicies]string{
	sim.PolicySafety:             "Machine uprisings and antimatter accidents ×0.5; the bonuses of the technologies and facilities behind them ×0.5.",
	sim.PolicyPronatalism:        "Births ×1.5. Working share ×0.95.",
	sim.PolicyWombs:              "Fertility at least 0.5.",
	sim.PolicyPredictivePolicing: "Policing by fortifications ×2.",
	sim.PolicyFiveYearPlans:      "Industry +25%. Indulgence output ×0.8.",
	sim.PolicyFederation:         "",
	sim.PolicyHeritage:           "Decadence grows half as fast.",
	sim.PolicySurveillance:       "Policing by fortifications ×2. Chance of a coup ×0.5.",
	sim.PolicyBasicIncome:        "Indulgences needed +20%. Working share ×0.95.",
	sim.PolicyFrontierMyth:       "Colonies under 100 million people: births ×1.5.",
	sim.PolicySocialCredit:       "",
	sim.PolicyCharteredCompanies: "Industry +25% outside the capital.",
	sim.PolicyLiquidDemocracy:    "Loyalty lost to another faction in power ×0.5.",
	sim.PolicyAssemblies:         "Workers change jobs at ×0.75.",
	sim.PolicyCognitiveLiberty:   "",
	sim.PolicyLongevity:          "Deaths ×0.7. Births ×0.85.",
	sim.PolicySymbionts:          "Colonies on worlds with alien life: births ×1.25, life support output ×1.25.",
	sim.PolicyAgeless:            "Deaths ×0.25. Births ×0.5.",
	sim.PolicyNavy:               "Ship firepower ×1.25. Industry output ×0.95.",
	sim.PolicyDeterrence:         "Aliens declare war 75% less often while our ships have 1,000 firepower or more in all. Relations settle 5 lower.",
	sim.PolicyMobilization:       "Ship construction speed ×2, industry ×1.25, indulgence output ×0.5. Ends with the last war.",
	sim.PolicySecureComms:        "Chance of a coup ×0.5.",
	sim.PolicyDataCommons:        "Research +10%.",
	sim.PolicyLedgers:            "",
	sim.PolicyUploads:            "Deaths ×0.75. Working share ×1.1.",
	sim.PolicyMinisters:          "Industry and research ×1.1.",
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

// signed formats points as +5 or −5.
func signed(v float64) string {
	if v < 0 {
		return fmt.Sprintf("−%.0f", -v)
	}
	return fmt.Sprintf("+%.0f", v)
}
