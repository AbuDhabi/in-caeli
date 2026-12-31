package game

import (
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestUprisingTexts(t *testing.T) {
	w := &sim.World{Bodies: []sim.Body{{Name: "Earth"}}}
	w.Colonies = []sim.Colony{{Pops: []sim.Pop{{Size: 1e9}},
		Uprising: &sim.Uprising{Source: sim.AutomatedLab, Machines: 2e6, Held: 0.4, Days: 12}}}
	text, tip := uprisingText(w, &w.Colonies[0])
	if !strings.Contains(text, "40%") || !strings.Contains(tip, "day 12") || !strings.Contains(tip, "2,000,000") || !strings.Contains(tip, "ours 1,000,000") {
		t.Errorf("%q, %q", text, tip)
	}
	c := &w.Colonies[0]
	c.Uprising, c.CivilWar = nil, &sim.CivilWar{Faction: sim.Moralists, Held: 0.25, Days: 7}
	text, tip = civilWarText(w, c)
	if !strings.Contains(text, "25%") || !strings.Contains(tip, "Moralists against the populists in power, day 7") || !strings.Contains(tip, "rebels 250,000, ours 750,000") {
		t.Errorf("%q, %q", text, tip)
	}
	p := &sim.Polity{Name: "Earth machines", Level: sim.MachineLevel, War: true}
	if got := polityLines(w, p); len(got) != 1 || !strings.Contains(got[0], "people of Earth") {
		t.Errorf("polity lines %q", got)
	}
}

func TestGroundWarTexts(t *testing.T) {
	w := &sim.World{Bodies: []sim.Body{{Name: "Earth"}}}
	w.Polities = []sim.Polity{{ID: 1, Name: "Far Realm", Level: 5, Species: sim.Species{Name: "Farfolk"}}}
	w.Colonies = []sim.Colony{{Name: "Earth", Pops: []sim.Pop{{Size: 1e9}}},
		{ID: 1, Name: "Earth (Farfolk)", Owner: 1, Species: 1, Pops: []sim.Pop{{Size: 2e9}}}}
	c, p := &w.Colonies[0], &w.Polities[0]
	if text, _ := groundWarText(w, c); text != "" {
		t.Errorf("at peace: %q", text)
	}
	if tip := sharedWorlds(w, p); !strings.Contains(tip, "We share Earth") || !strings.Contains(tip, "Earth 1,000,000, Earth (Farfolk) unknown") {
		t.Errorf("before the war: %q", tip)
	}
	p.War, p.Info = true, 1
	if text, tip := groundWarText(w, c); text != "Ground war with Earth (Farfolk)" || !strings.Contains(tip, "Earth 1,000,000, Earth (Farfolk) 2,000,000") {
		t.Errorf("%q, %q", text, tip)
	}
}
