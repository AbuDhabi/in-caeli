package game

import (
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestUprisingTexts(t *testing.T) {
	w := &sim.World{Bodies: []sim.Body{{Name: "Earth"}}}
	w.Colonies = []sim.Colony{{Pops: []sim.Pop{{Size: 1e9}},
		Uprising: &sim.Uprising{Tech: sim.TechStrongAI, Source: sim.ResearchLab, Machines: 2e6, Held: 0.4, Days: 12}}}
	text, tip := uprisingText(w, &w.Colonies[0])
	if !strings.Contains(text, "40%") || !strings.Contains(tip, "day 12") || !strings.Contains(tip, "2,000,000") || !strings.Contains(tip, "ours 1,000,000") {
		t.Errorf("%q, %q", text, tip)
	}
	p := &sim.Polity{Name: "Earth machines", Level: sim.MachineLevel, War: true}
	if got := polityLines(w, p); len(got) != 1 || !strings.Contains(got[0], "people of Earth") {
		t.Errorf("polity lines %q", got)
	}
}
