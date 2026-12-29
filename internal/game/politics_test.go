package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/gen"
	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

func TestPolicyTip(t *testing.T) {
	w := &sim.World{}
	for _, tt := range []struct {
		id   sim.PolicyID
		want string
	}{
		{sim.PolicyWombs, "Fertility at least 0.5.\nStability −.\nForbidden by moralists in the central government; worlds they rule are less loyal with it."},
		{sim.PolicyPronatalism, "Births ×1.5. Working share ×0.95.\nWorlds ruled by militarists and moralists are more loyal with it."},
		{sim.PolicyCognitiveLiberty, "Stability +, loyalty +.\nForbidden by militarists in the central government; worlds they rule are less loyal with it.\nTurning it on switches off total surveillance and social credit."},
	} {
		if got := policyTip(w, tt.id); got != tt.want {
			t.Errorf("%v: tip %q, want %q", tt.id, got, tt.want)
		}
	}
	for id := range sim.NumPolicies {
		if policyTip(w, id) == "" {
			t.Errorf("%v has no tooltip", id)
		}
	}
}

// Every policy can be reached by scrolling, inside the main view.
func TestPolicyList(t *testing.T) {
	g := &Game{scale: 1, frame: layoutFrame(1280, 720, 1), world: gen.NewWorld(1, gen.DefaultOptions())}
	g.p = ui.Painter{Scale: 1}
	for i := range g.world.Research.Known {
		g.world.Research.Known[i] = true
	}
	g.world.Polities = append(g.world.Polities, sim.Polity{War: true}) // for total mobilization
	g.world.Central.Faction = sim.Moralists
	s := &politicsScreen{g: g}
	seen, banned := map[sim.PolicyID]bool{}, map[sim.PolicyID]bool{}
	for row := range int(sim.NumPolicies) {
		s.scroll[1] = float64(row)
		its, _ := s.items()
		for _, it := range its {
			for id := range sim.NumPolicies {
				if it.text == title(id.String())+": forbidden by the moralists" {
					banned[id] = it.cmd == nil
				}
			}
			if c, ok := it.cmd.(sim.SetPolicy); ok && it.r.Y+it.r.H <= g.frame.main.Y+g.frame.main.H {
				seen[c.Policy] = true
			}
		}
	}
	for id := range sim.NumPolicies {
		if seen[id] == g.world.PolicyBanned(id) || banned[id] != g.world.PolicyBanned(id) {
			t.Errorf("%v: button %v, forbidden %v", id, seen[id], banned[id])
		}
	}
}

func TestSpeciesTraitsAtFirstSight(t *testing.T) {
	w := &sim.World{Systems: make([]sim.System, 1)}
	p := &sim.Polity{Contact: sim.Found, Level: 5, Home: sim.NoBody}
	traits := traitText(p)
	shown := func() bool {
		return slices.ContainsFunc(polityLines(w, p), func(l string) bool { return strings.Contains(l, traits) })
	}
	if shown() {
		t.Error("traits shown before contact")
	}
	if w.Research.Known[sim.TechXenosociology] = true; !shown() {
		t.Error("xenosociology does not show the traits")
	}
}

// F8 shows more about a species the more we know, offers what can be done about
// it, and scrolls in a long list.
func TestCivilizationsOnSpeciesScreen(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.frame = layoutFrame(1280, 720, 1)
	w := g.world
	w.Research.Known[sim.TechXenosociology] = false
	s := &speciesScreen{g: g}
	for i := range w.Polities {
		w.Polities[i].Contact, w.Polities[i].Level = sim.Found, 5
	}
	p := &w.Polities[0]
	shown := func(text string) bool {
		its, _ := s.all()
		return slices.ContainsFunc(its, func(it item) bool { return strings.Contains(it.text, text) })
	}
	if shown("They number") || shown("Psychology") || !shown("Known about them: 0%") || !shown("Call them: off") || !shown("Declare war") {
		t.Error("wrong things shown of a species just found")
	}
	for i := range w.Polities {
		w.Polities[i].Info = sim.InfoTraits
	}
	if !shown("They number") || !shown("Psychology") {
		t.Error("not enough shown of a species half known")
	}
	p.Info, p.War = 1, true
	p.Species.Psych = [sim.NumPsych]int{}
	if !shown("Offer peace") || !shown("No uplift") {
		t.Error("no diplomacy with full information")
	}
	p.Species.Psych[sim.Xenophobia] = 2
	if shown("Offer peace") || !shown("No diplomacy") {
		t.Error("offers peace to those who fear any agreement")
	}
	area := g.frame.main.Inset(g.p.Pad())
	all, _ := s.all()
	seen := 0
	for s.scroll = 0; ; s.scroll++ {
		its, most := s.items()
		for _, it := range its {
			if it.r.Y < area.Y-1 || it.r.Y+it.r.H > area.Y+area.H+1 {
				t.Fatalf("%q outside of the screen", it.text)
			}
			if tw, _ := g.p.Measure(it.text); tw > area.W {
				t.Errorf("too wide: %q", it.text)
			}
		}
		if s.scroll == 0 {
			seen = len(its)
		}
		if s.scroll >= most {
			if last := its[len(its)-1]; last.text != all[len(all)-1].text {
				t.Errorf("the end of the list is out of reach: %q", last.text)
			}
			break
		}
	}
	if seen == len(all) {
		t.Skip("the list is too short to scroll")
	}
}

// Demands for independence and offers to return can be answered on F6.
func TestAnswersOnPoliticsScreen(t *testing.T) {
	g := &Game{scale: 1, frame: layoutFrame(1280, 720, 1), world: gen.NewWorld(1, gen.DefaultOptions())}
	g.p = ui.Painter{Scale: 1}
	w := g.world
	w.Colonies[0].DemandUntil = sim.Year // the screen does not care that it is the capital
	w.Polities = append(w.Polities, sim.Polity{ID: sim.PolityID(len(w.Polities) + 1), Name: "Free State", ReturnUntil: sim.Year},
		sim.Polity{ID: sim.PolityID(len(w.Polities) + 2), Name: "Foes", War: true, PeaceUntil: sim.Year})
	id := w.Polities[len(w.Polities)-2].ID
	its, _ := (&politicsScreen{g: g}).items()
	for _, want := range []sim.Command{sim.AnswerDemand{Grant: true}, sim.AnswerDemand{}, sim.AnswerReturn{Polity: id, Accept: true}, sim.AnswerReturn{Polity: id},
		sim.AnswerPeace{Polity: id + 1, Accept: true}, sim.AnswerPeace{Polity: id + 1}, sim.AcceptPoliticsProposals{}} {
		if !slices.ContainsFunc(its, func(it item) bool { return it.cmd == want }) {
			t.Errorf("no button for %#v", want)
		}
	}
}
