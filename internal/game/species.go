package game

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// speciesScreen (F8) lists the bodies with known or suspected life and
// offers the biosphere policies. Alien species and contacts come in M9.
type speciesScreen struct {
	g      *Game
	scroll float64 // rows
}

// items returns what of the list is in view, and how many rows it can scroll.
func (s *speciesScreen) items() ([]item, float64) {
	its, rowH := s.all()
	area := s.g.frame.main.Inset(s.g.p.Pad())
	most := 0.0
	if len(its) > 0 {
		most = max(0, math.Ceil((its[len(its)-1].r.Y+rowH-area.Y-area.H)/rowH))
	}
	top := min(s.scroll, most)
	for i := range its {
		its[i].r.Y -= top * rowH
	}
	return slices.DeleteFunc(its, func(it item) bool { return it.r.Y < area.Y-1 || it.r.Y+it.r.H > area.Y+area.H+1 }), most
}

// all returns the whole list from the top of the screen down, and the height
// of its rows.
func (s *speciesScreen) all() ([]item, float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	cw, _ := p.Measure("0")
	y := area.Y
	row := func() ui.Rect { r := ui.Rect{X: area.X, Y: y, W: area.W, H: p.RowHeight()}; y += rowH; return r }
	its := []item{{r: row(), text: "Known and suspected life"}}
	n := 0
	for i := range w.Bodies {
		id := sim.BodyID(i)
		sv := w.SurveyOf(id)
		if sv.Life == sim.LifeUnknown || id == w.Home {
			continue
		}
		n++
		text := fmt.Sprintf("%s: %s", w.Bodies[i].Name, w.LifeText(id))
		if sv.Policy != sim.BioNone {
			text += fmt.Sprintf("  [%v]", sv.Policy)
		}
		its = append(its, item{r: row(), text: text, dim: true, do: func() { g.selected, g.ship, g.ships = id, 0, nil },
			tip: "Click to show the body in the details panel."})
		if sv.Life < sim.LifeConfirmed || w.Bodies[i].Biosphere < sim.Microbial || sv.Policy == sim.BioSterilize {
			continue
		}
		r := row()
		bw := r.W / 5
		for k, pol := range []sim.BioPolicy{sim.BioNone, sim.BioStudy, sim.BioProtect, sim.BioExploit, sim.BioSterilize} {
			label := "Leave alone"
			if pol != sim.BioNone {
				label = title(pol.String())
			}
			its = append(its, item{r: ui.Rect{X: r.X + float64(k)*bw, Y: r.Y, W: bw - p.Pad()/2, H: r.H},
				text: label, on: sv.Policy == pol, cmd: sim.SetBioPolicy{Body: id, Policy: pol}, tip: bioPolicyTips[pol]})
		}
	}
	if n == 0 {
		its = append(its, item{r: row(), text: "No signs of life beyond the home world yet.", dim: true})
	}

	y += rowH / 2
	its = append(its, item{r: row(), text: "Civilizations"})
	known := 0
	for i := range w.Polities {
		pol := &w.Polities[i]
		if pol.Contact == sim.NoContact {
			continue
		}
		if len(pol.Systems) == 0 {
			continue // we took their last world back
		}
		known++
		for _, l := range polityLines(w, pol) {
			indent := l[:len(l)-len(strings.TrimLeft(l, " "))]
			for i, part := range wrap(strings.TrimLeft(l, " "), max(20, int(area.W/cw)-6)) {
				if i == 1 {
					indent += "  "
				}
				its = append(its, item{r: row(), text: indent + part, dim: true})
			}
		}
		if buttons := polityButtons(w, pol); len(buttons) > 0 {
			r := row()
			r.W = area.W / 4
			for _, b := range buttons {
				b.r = ui.Rect{X: r.X, Y: r.Y, W: r.W - p.Pad()/2, H: r.H}
				its = append(its, b)
				r.X += r.W
			}
		}
	}
	if known == 0 {
		its = append(its, item{r: row(), text: "No other civilization is known.", dim: true})
	}
	return its, rowH
}

func (s *speciesScreen) Update() error {
	its, most := s.items()
	s.scroll = min(s.scroll, most)
	if s.g.frame.main.Contains(s.g.in.X, s.g.in.Y) {
		s.scroll = min(max(0, s.scroll-s.g.in.Wheel), most)
	}
	s.g.updateItems(its)
	return nil
}

func (s *speciesScreen) Draw(dst *ebiten.Image) {
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

// bioPolicyTips explains the policies for confirmed life.
var bioPolicyTips = [sim.NumBioPolicies]string{
	sim.BioNone:      "No policy.",
	sim.BioStudy:     "Needs xenobiology and a colony there. 20 research points a day per biosphere level; studied after 12 months.",
	sim.BioProtect:   "Leaves the life alone. Every world is a little more stable for each of the first three protected biospheres.",
	sim.BioExploit:   "Needs a colony there. Life support +5% per level, doubled for studied life with useful compounds. Every world is a little less stable for each of the first three exploited biospheres. Gene drives double the gain and end that price.",
	sim.BioSterilize: "Needs atmospheric processors. Destroys the biosphere at once. Every world becomes much less stable for a while.",
}

// sharedWorlds warns of the colonies that would fight on the ground at once in a
// war with p, since they are on one world.
func sharedWorlds(w *sim.World, p *sim.Polity) string {
	text := ""
	for i := range w.Colonies {
		ours := &w.Colonies[i]
		if ours.Owner != 0 || ours.Type != sim.Surface {
			continue
		}
		for c := range w.ColoniesAt(ours.Body) {
			if c.Owner == p.ID && c.Type == sim.Surface {
				text += "\nWe share " + w.Bodies[c.Body].Name + " with them: the colonies there fight at once until one falls. " + groundOdds(w, ours, c)
			}
		}
	}
	return text
}

// polityButtons returns what the player can do about polity p.
func polityButtons(w *sim.World, p *sim.Polity) []item {
	var its []item
	switch {
	case p.Level == sim.MachineLevel: // they do not talk
		return nil
	case !p.War:
		its = append(its, item{text: "Declare war", cmd: sim.DeclareWar{Polity: p.ID}, tip: fmt.Sprintf("Relation -%.0f. If they have starships, their fleets may attack our colonies.", w.WarCost()) + sharedWorlds(w, p)})
	case p.PeaceUntil != 0:
		its = append(its, item{text: "Accept peace", cmd: sim.AnswerPeace{Polity: p.ID, Accept: true}, tip: "They offer it. The war goes on until you accept."})
	case p.CanTalk() == nil:
		its = append(its, item{text: "Offer peace", cmd: sim.OfferPeace{Polity: p.ID}, tip: "Accepted if their relation with us, plus how the war goes for them, is good enough."})
	}
	if p.Level >= 4 && p.Info < 1 {
		its = append(its, item{text: "Call them: " + onOff(p.Hail), on: p.Hail, cmd: sim.Hail{Polity: p.ID, On: !p.Hail},
			tip: "On: our ships and colonies in their systems try to talk to them, which teaches us more. It also tells them that we exist. Those without radio hear only a colony of ours on their world."})
	}
	if p.Uplifting || w.CanUplift(p) == nil {
		its = append(its, item{text: "Uplift: " + onOff(p.Uplifting), on: p.Uplifting, cmd: sim.SetUplift{Polity: p.ID, On: !p.Uplifting},
			tip: "On: all research points of our colony on their world go into raising their technology and changing their society. When it is done, they join our polity, with traits that let them be ruled."})
	}
	return its
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// polityLines describes what the player knows about a polity.
func polityLines(w *sim.World, p *sim.Polity) []string {
	war := ""
	if p.War {
		war = fmt.Sprintf(" AT WAR: they lost %.0f points of forces, we lost %.0f.", p.Lost, p.Inflicted)
		if p.PeaceUntil != 0 {
			war += " They offer peace."
		}
	}
	if p.Level == sim.MachineLevel {
		return []string{fmt.Sprintf("%s: they rose and killed the people of %s. They make no peace; only landed troops end this war.", p.Name, w.Bodies[p.Home].Name)}
	}
	if p.Level < 4 {
		lines := []string{
			fmt.Sprintf("%s: a state that %s. Ruled by %v, %v toward us.", p.Name, whyLeft(p), p.Faction, p.Attitude),
			"  Worlds: " + strings.Join(worldsOf(w, p), ", "),
		}
		if p.War {
			lines = append(lines, " "+war)
		}
		return lines
	}
	head := fmt.Sprintf("%s (%s): %s, home %s", p.Name, p.Species.Name, sim.LevelName(p.Level), w.Systems[p.HomeSystem].Name)
	if p.Contact == sim.Found {
		head += ". They do not know of us." + war
	} else {
		head += fmt.Sprintf(". %s, %v toward us.%s", title(plural(len(p.Systems), "system")), p.Attitude, war)
	}
	lines := []string{head}
	if p.Info >= sim.InfoPeople {
		lines = append(lines, fmt.Sprintf("  %s They number %s.", p.Species.Description, formatPeople(p.Population)))
	}
	if w.TraitsKnown(p) {
		lines = append(lines, fmt.Sprintf("  Psychology: %s. Ruled by %v.", traitText(p), p.Faction))
	}
	if w.TraitsKnown(p) && p.Species.Needs != (sim.Needs{}) {
		n := p.Species.Needs
		lines = append(lines, fmt.Sprintf("  They are at home at %.0f K, %.2g g and %.2g atm, and fight ×%.2g as well as humans.", n.Temperature, n.Gravity, n.Pressure, w.Prowess(p.ID)))
	}
	if limit := w.Limit(p); limit != "" && p.Info >= sim.InfoTraits {
		lines = append(lines, "  They will never reach space on their own: "+limit+".")
	}
	if p.Info < 1 {
		how := "a ship or colony of ours in their systems teaches us more, most at one of their worlds; so does a captured ship or world"
		if system, world := w.Watching(p); world {
			how = "we watch one of their worlds"
		} else if system {
			how = "we watch from their system; at one of their worlds we would learn more"
		}
		return append(lines, fmt.Sprintf("  Known about them: %.0f%% of what it takes to talk to them; %s.", 100*p.Info, how))
	}
	if why := p.Undiplomatic(); why != "" {
		lines = append(lines, "  No diplomacy: "+why+".")
	}
	if p.Uplift > 0 || p.Uplifting {
		lines = append(lines, fmt.Sprintf("  Uplift: %s of %s research points.", formatPoints(p.Uplift), formatPoints(sim.UpliftCost(p))))
	} else if err := w.CanUplift(p); err != nil && (p.Level == 4 || p.Level == 5) {
		lines = append(lines, "  No uplift: "+err.Error()+".")
	}
	return append(lines, "  "+ruleText(w, p))
}

// ruleText says what conquering p's worlds would lead to.
func ruleText(w *sim.World, p *sim.Polity) string {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID && c.Species == p.ID {
			if err := w.CanRule(c); err != nil {
				return "Conquest: " + err.Error() + ". Only without them would their worlds be at peace."
			}
		}
	}
	return "Conquest: they would obey us as rulers."
}

// whyLeft says when and why p left the player's polity.
func whyLeft(p *sim.Polity) string {
	year := fmt.Sprintf("year %d", p.Left.Date().Year)
	switch {
	case p.Rebelled:
		return "declared independence in " + year
	case p.LostContact:
		return "left when contact was lost, in " + year
	case p.Left > 0:
		return "was granted independence in " + year
	}
	return "seceded"
}

// worldsOf returns the names of p's worlds.
func worldsOf(w *sim.World, p *sim.Polity) []string {
	var names []string
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == p.ID {
			names = append(names, c.Name)
		}
	}
	return names
}

// traitText describes the psychology of p's species.
func traitText(p *sim.Polity) string {
	var traits []string
	for i, v := range p.Species.Psych {
		traits = append(traits, sim.PsychText(i, v))
	}
	return strings.Join(traits, ", ")
}

// plural returns "1 system" or "3 systems".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
