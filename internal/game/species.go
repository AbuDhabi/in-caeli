package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// speciesScreen (F8) lists the bodies with known or suspected life and
// offers the biosphere policies. Alien species and contacts come in M9.
type speciesScreen struct{ g *Game }

func (s *speciesScreen) items() []item {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	y := area.Y
	row := func() ui.Rect { r := ui.Rect{X: area.X, Y: y, W: area.W, H: p.RowHeight()}; y += rowH; return r }
	its := []item{{r: row(), text: "Known and suspected life"}}
	n := 0
	for i := range w.Bodies {
		id := sim.BodyID(i)
		sv := w.SurveyOf(id)
		if sv.Life == sim.LifeUnknown || id == w.Home || y > area.Y+area.H-2*rowH {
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
		if pol.Contact == sim.NoContact || y > area.Y+area.H-rowH {
			continue
		}
		if len(pol.Systems) == 0 {
			continue // we took their last world back
		}
		known++
		for _, l := range polityLines(w, pol) {
			its = append(its, item{r: row(), text: l, dim: true})
		}
		if pol.Contact == sim.Contacted && pol.Level != sim.MachineLevel { // machines do not talk
			r := row()
			r.W = area.W / 4
			if pol.War {
				its = append(its, item{r: r, text: "Offer peace", cmd: sim.OfferPeace{Polity: pol.ID}, tip: "Accepted if their relation with us, plus how the war goes for them, is good enough."})
			} else {
				its = append(its, item{r: r, text: "Declare war", cmd: sim.DeclareWar{Polity: pol.ID}, tip: fmt.Sprintf("Relation -%.0f. If they have starships, their fleets may attack our colonies.", w.WarCost())})
			}
		}
	}
	if known == 0 {
		its = append(its, item{r: row(), text: "No other civilization is known.", dim: true})
	}
	return its
}

func (s *speciesScreen) Update() error {
	s.g.updateItems(s.items())
	return nil
}

func (s *speciesScreen) Draw(dst *ebiten.Image) { s.g.drawItems(dst, s.items()) }

// bioPolicyTips explains the policies for confirmed life.
var bioPolicyTips = [sim.NumBioPolicies]string{
	sim.BioNone:      "No policy.",
	sim.BioStudy:     "Needs xenobiology and a colony there. 20 research points a day per biosphere level; studied after 12 months.",
	sim.BioProtect:   "Leaves the life alone. Every world is a little more stable for each of the first three protected biospheres.",
	sim.BioExploit:   "Needs a colony there. Life support +5% per level, doubled for studied life with useful compounds. Every world is a little less stable for each of the first three exploited biospheres. Gene drives double the gain and end that price.",
	sim.BioSterilize: "Needs atmospheric processors. Destroys the biosphere at once. Every world becomes much less stable for a while.",
}

// polityLines describes what the player knows about a polity.
func polityLines(w *sim.World, p *sim.Polity) []string {
	war := ""
	if p.War {
		war = fmt.Sprintf(" AT WAR: they lost %.0f points of forces, we lost %.0f.", p.Lost, p.Inflicted)
	}
	if p.Level == sim.MachineLevel {
		return []string{fmt.Sprintf("%s: they rose and killed the people of %s. They make no peace; only landed troops end this war.", p.Name, w.Bodies[p.Home].Name)}
	}
	if p.Level < 4 {
		lines := []string{
			fmt.Sprintf("%s: a human state that %s. Ruled by %v, %v toward us.", p.Name, whyLeft(p), p.Faction, p.Attitude),
			"  Worlds: " + strings.Join(worldsOf(w, p), ", "),
		}
		if p.War {
			lines = append(lines, " "+war)
		}
		return lines
	}
	head := fmt.Sprintf("%s (%s): %s, home %s", p.Name, p.Species.Name, sim.LevelName(p.Level), w.Systems[p.HomeSystem].Name)
	if p.Contact == sim.Found {
		lines := []string{head + ". They do not know of us.", "  " + p.Species.Description}
		if w.TraitsKnown(p) {
			lines = append(lines, "  "+traitText(p))
		}
		return lines
	}
	return []string{
		fmt.Sprintf("%s. Ruled by %v, %s, %v toward us.%s", head, p.Faction, plural(len(p.Systems), "system"), p.Attitude, war),
		"  " + p.Species.Description,
		"  " + traitText(p),
	}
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
