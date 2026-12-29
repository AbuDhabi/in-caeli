package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// politicsScreen (F6) shows the government, the policies and the state of
// every world, a column each.
type politicsScreen struct {
	g      *Game
	scroll [2]float64 // rows scrolled in the first two columns
	table  ui.TableView
	clicks clicks
}

// politicsShares are the widths of the columns.
var politicsShares = []float64{0.3, 0.27, 0.43}

func (s *politicsScreen) columns() []ui.Rect {
	pad := s.g.p.Pad()
	return splitShares(s.g.frame.main.Inset(pad), politicsShares, 2*pad)
}

// items lays out the first two columns. top is their scroll, clamped.
func (s *politicsScreen) items() (its []item, top [2]float64) {
	cols := s.columns()
	for i, fill := range []func(*rowList){s.government, s.policies} {
		l := s.g.rowsIn(cols[i])
		fill(l)
		top[i] = l.scroll(1, s.scroll[i], cols[i].Y+cols[i].H)
		its = append(its, l.its...)
	}
	return its, top
}

// government says who rules and what that forbids, what waits for an answer
// and which factions there are.
func (s *politicsScreen) government(l *rowList) {
	w := s.g.world
	c := w.Capital()
	if c == nil {
		l.head("No government", "")
		return
	}
	text := func(t, tip string) {
		for _, line := range wrap(t, governmentChars) {
			l.line(line, tip, nil)
		}
	}
	l.head("Central government", "Above the local governments of all worlds. They are loyal to it or not.")
	text("In power: "+w.Ruling().String(), fmt.Sprintf("Local governments of another faction are less loyal.\nThe likeliest to attempt a coup: the %v.", w.LikelyCoup(c, w.Ruling())))
	text("Seat: "+c.Name, "The capital: the home world, or our most populous world if that is lost. How stable it is, and how much patronage its local government gets, decide how likely a coup against the central government is.")
	text("Local government there: "+c.Faction.String(), "The capital has a local government like every world, with its own faction and loyalty.\n"+factionTipOf(w, c))
	var banned []string
	for id := range sim.NumPolicies {
		if w.PolicyAvailable(id) && w.PolicyBanned(id) {
			banned = append(banned, id.String())
		}
	}
	forbidden := "They forbid none of the policies we know."
	if len(banned) > 0 {
		forbidden = "They forbid " + strings.Join(banned, ", ") + "."
	}
	text(forbidden, "On every world. After a coup in the central government the new faction ends the policies it forbids.")
	s.answers(l)
	l.head("Factions", "Those that exist, with the worlds where each is in power. More may rise with new technologies and events.")
	var worlds [sim.NumFactions]int
	for _, id := range s.g.ownColonies() {
		if c, _ := w.KnownColony(&w.Colonies[id]); c.Owner == 0 && c.Population() > 0 {
			worlds[c.Faction]++
		}
	}
	for f := range sim.NumFactions {
		if w.FactionRisen(f) {
			l.line(fmt.Sprintf("%s: %d", title(f.String()), worlds[f]), factionText(w, f), nil)
		}
	}
}

// governmentChars is how many characters of text fit in the first column.
const governmentChars = 40

// policies lists the policies whose technology is known.
func (s *politicsScreen) policies(l *rowList) {
	w := s.g.world
	l.head("Policies", "They hold for the whole polity.")
	for id := range sim.NumPolicies {
		if !w.PolicyAvailable(id) {
			continue
		}
		if w.PolicyBanned(id) {
			l.add(item{r: l.next(), text: fmt.Sprintf("%s: forbidden by the %v", title(id.String()), w.Ruling()), dim: true, clr: ui.ColorDim, tip: policyTip(w, id)})
			continue
		}
		on := w.Policies[id]
		state := "off"
		if on {
			state = "on"
		}
		l.add(item{r: l.next(), text: fmt.Sprintf("%s: %s", title(id.String()), state), on: on,
			cmd: sim.SetPolicy{Policy: id, On: !on}, tip: policyTip(w, id)})
	}
}

// worlds is the table in the third column, with the colony of each row.
func (s *politicsScreen) worlds() (ui.Table, []sim.ColonyID) {
	w := s.g.world
	t := ui.Table{Columns: []string{"World", "In power", "Stability", "Loyalty", "Contact"}, Widths: []float64{1.9, 1.2, 1.2, 1.2, 1.2},
		Tips:   []string{"Click selects its body; double click opens it on F4.", "The faction in power there.", stabilityTip, loyaltyTip, "Without contact: how old the row is."},
		SortBy: map[int][]float64{}}
	var ids []sim.ColonyID
	for _, id := range s.g.ownColonies() {
		c, age := w.KnownColony(&w.Colonies[id])
		contact := "yes"
		if age > 0 {
			contact = "no, " + formatAge(age)
		}
		ids = append(ids, id)
		t.Rows = append(t.Rows, append(append([]string{c.Name}, worldWords(c)...), contact))
		t.SortBy[2], t.SortBy[3] = append(t.SortBy[2], c.Stability), append(t.SortBy[3], c.Loyalty)
	}
	t.CellTip = func(row, col int) string {
		c, _ := w.KnownColony(&w.Colonies[ids[row]])
		return worldTip(w, c, col-1)
	}
	return t, ids
}

// answers lists what waits for an answer of the player's.
func (s *politicsScreen) answers(l *rowList) {
	w := s.g.world
	l.head("Waiting for an answer", "Worlds that demand independence, and states that offer to return or offer peace.")
	l.button("Answers: "+w.PoliticsAuto.String(), politicsAutoTip, sim.SetPoliticsMode{Mode: (w.PoliticsAuto + 1) % 3})
	demands, returns, peace := w.Demands(), w.Returns(), w.PeaceOffers()
	if len(demands)+len(returns)+len(peace) == 0 {
		l.line("Nothing", "", nil)
		return
	}
	ask := func(name, what, tip string, until sim.Time, yes, no string, onYes, onNo sim.Command) {
		l.line(name, tip, nil)
		l.line("  "+what+", "+formatAge(until-w.Time)+" left", tip, nil)
		r := splitShares(l.next(), []float64{0.5, 0.5}, 2*s.g.scale)
		l.add(item{r: r[0], text: yes, cmd: onYes}, item{r: r[1], text: no, cmd: onNo})
	}
	for _, c := range demands {
		seat := ""
		if c == w.Capital() {
			seat = "\nThis is the capital: if it leaves, the central government moves to our most populous other world."
		}
		ask(c.Name, "demands independence", "Granted: it becomes an independent state at peace. Denied, or no answer: its loyalty falls, and recovers over ten years."+seat, c.DemandUntil,
			"Grant", "Deny", sim.AnswerDemand{Colony: c.ID, Grant: true}, sim.AnswerDemand{Colony: c.ID})
	}
	for _, p := range returns {
		ask(p.Name, "offers to return", "Its worlds keep their factions in power. No answer counts as a refusal; it may offer again after 5 years.", p.ReturnUntil,
			"Accept", "Refuse", sim.AnswerReturn{Polity: p.ID, Accept: true}, sim.AnswerReturn{Polity: p.ID})
	}
	for _, p := range peace {
		ask(p.Name, "offers peace", "The war goes on until you accept. Refused or not answered, it may offer again two years after this offer.", p.PeaceUntil,
			"Accept", "Refuse", sim.AnswerPeace{Polity: p.ID, Accept: true}, sim.AnswerPeace{Polity: p.ID})
	}
	if w.PoliticsAuto == sim.Advised {
		l.button("Accept proposals", "Deny every demand, accept every return and every peace.", sim.AcceptPoliticsProposals{})
	}
}

const politicsAutoTip = "Automatic: denies demands for independence and accepts states that want to return, and peace. Advised: proposes the same. Manual: leaves it to you. Never changes policies."

// policyTip lists a policy's effects, its price, who forbids it and what it
// switches off.
func policyTip(w *sim.World, id sim.PolicyID) string {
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
			points = append(points, p.name+" "+mark(p.v))
		}
	}
	if len(points) > 0 {
		lines = append(lines, title(strings.Join(points, ", "))+".")
	}
	if fs := risen(w, info.Banned); len(fs) > 0 {
		lines = append(lines, fmt.Sprintf("Forbidden by %s in the central government; worlds they rule are less loyal with it.", sim.FactionNames(fs)))
	}
	if fs := risen(w, info.Wanted); len(fs) > 0 {
		lines = append(lines, fmt.Sprintf("Worlds ruled by %s are more loyal with it.", sim.FactionNames(fs)))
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

// risen returns those of factions fs that exist.
func risen(w *sim.World, fs []sim.Faction) []sim.Faction {
	return slices.DeleteFunc(slices.Clone(fs), func(f sim.Faction) bool { return !w.FactionRisen(f) })
}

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
	g := s.g
	its, top := s.items()
	cols := s.columns()
	for i := range s.scroll {
		s.scroll[i] = top[i]
		if cols[i].Contains(g.in.X, g.in.Y) {
			s.scroll[i] = max(0, top[i]-g.in.Wheel)
		}
	}
	g.updateItems(its)

	t, ids := s.worlds()
	s.table.Update(&g.p, cols[2], &t, g.in, g.keys)
	if tip := g.p.Tip(cols[2], &t, &s.table, g.in.X, g.in.Y); tip != "" {
		g.itemTip = tip
	}
	g.typing = g.typing || s.table.Focused
	if i := g.clickedRow(cols[2], &t, &s.table); i >= 0 && i < len(ids) {
		g.pickColony(&s.clicks, ids[i])
	}
	return nil
}

func (s *politicsScreen) Draw(dst *ebiten.Image) {
	its, _ := s.items()
	s.g.drawItems(dst, its)
	t, _ := s.worlds()
	s.g.p.Table(dst, s.columns()[2], t, &s.table)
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
