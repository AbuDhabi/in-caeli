package sim

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestPolicyDocs compares the policies with the table in politics.md.
func TestPolicyDocs(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/politics.md")
	if err != nil {
		t.Fatal(err)
	}
	words := map[Modifier]string{ModIndustry: "industry", ModResearch: "research", ModIndulgenceNeed: "indulgences needed",
		ModWorkforce: "working share", ModLabor: "workers change jobs", ModShipbuilding: "twice as fast"}
	_, table, _ := strings.Cut(string(data), "| Policy | From |")
	table, _, _ = strings.Cut(table, "\n\n")
	rows := regexp.MustCompile(`(?m)^\| ([A-Z].*) \|$`).FindAllStringSubmatch(table, -1)
	if len(rows) != int(NumPolicies) {
		t.Fatalf("%d policies in the table, want %d", len(rows), NumPolicies)
	}
	for _, row := range rows {
		cells := strings.Split(row[1], "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		id := slices.IndexFunc(Policies[:], func(p PolicyInfo) bool { return strings.EqualFold(p.Name, cells[0]) })
		if id < 0 || len(cells) != 6 {
			t.Errorf("%s: no such policy, or %d cells", cells[0], len(cells))
			continue
		}
		p := &Policies[id]
		stability, loyalty, banned := "", "", ""
		if p.Stability != 0 {
			stability = points(p.Stability)
		}
		if p.SeatStability != 0 {
			stability = points(p.SeatStability) + " in the capital"
		}
		if p.Loyalty != 0 {
			loyalty = points(p.Loyalty)
		}
		if len(p.Banned) > 0 {
			banned = p.Banned[0].String()
		}
		if want := []string{stability, loyalty, banned}; !slices.Equal(cells[3:], want) || len(p.Banned) > 1 {
			t.Errorf("%s: the table has %q, the game %q", p.Name, cells[3:], want)
		}
		from := "start"
		if len(p.Techs) == 1 {
			from = Techs[p.Techs[0]].Name
		} else if len(p.Techs) > 1 {
			from = "any dangerous technology"
		}
		if !strings.HasPrefix(cells[1], from) {
			t.Errorf("%s: from %q, the game has %q", p.Name, cells[1], from)
		}
		for _, e := range p.Effects {
			factor := "×" + strconv.FormatFloat(1+e.Value, 'g', 4, 64)
			if e.Modifier == ModShipbuilding {
				factor = "twice"
			}
			if w := words[e.Modifier]; w == "" || !strings.Contains(cells[2], w) || !strings.Contains(cells[2], factor) {
				t.Errorf("%s: %q lacks %s %s", p.Name, cells[2], w, factor)
			}
		}
	}
}

// loyaltyPart returns the part named name of colony c's loyalty target.
func loyaltyPart(w *World, c *Colony, name string) float64 {
	for _, p := range w.LoyaltyBreakdown(c) {
		if p.Name == name {
			return p.Value
		}
	}
	return 0
}

// TestPolicyPrices checks the points of every policy at home and in a colony.
func TestPolicyPrices(t *testing.T) {
	for p := range NumPolicies {
		w, home, mars := societyWorld()
		w.Polities = []Polity{{ID: 1, War: true}} // for total mobilization
		enact(t, w, p)
		info := &Policies[p]
		if h, m := partOf(w, home, p.String()), partOf(w, mars, p.String()); h != info.Stability+info.SeatStability || m != info.Stability {
			t.Errorf("%v: stability %+g at home, %+g on Mars", p, h, m)
		}
		if h, m := loyaltyPart(w, home, p.String()), loyaltyPart(w, mars, p.String()); h != info.Loyalty || m != info.Loyalty {
			t.Errorf("%v: loyalty %+g at home, %+g on Mars", p, h, m)
		}
	}
}

// TestBannedPolicies checks that a coup in the central government, and only
// there, ends the policies its new faction forbids.
func TestBannedPolicies(t *testing.T) {
	w, home, mars := societyWorld()
	for _, id := range []TechID{TechFederalCharter, TechCulturalPreservation, TechSocialCredit} {
		w.learn(id)
	}
	if w.Ruling() != Populists || w.Apply(SetPolicy{Policy: PolicySocialCredit, On: true}) == nil {
		t.Error("populists allowed social credit")
	}
	for _, p := range []PolicyID{PolicyFederation, PolicyHeritage} {
		if err := w.Apply(SetPolicy{Policy: p, On: true}); err != nil {
			t.Fatal(err)
		}
	}
	w.coup(mars, Militarists, true)
	w.coup(home, Militarists, true)
	if w.coupStep(); !w.Policies[PolicyFederation] {
		t.Error("local coups ended the federation")
	}
	w.centralCoup(Militarists, true)
	if w.Policies[PolicyFederation] || !w.Policies[PolicyHeritage] || !has(w, "forbid federation") {
		t.Errorf("after the coup: federation %v, heritage programs %v", w.Policies[PolicyFederation], w.Policies[PolicyHeritage])
	}
	if w.Apply(SetPolicy{Policy: PolicyFederation, On: true}) == nil {
		t.Error("militarists allowed the federation")
	}
	if err := w.Apply(SetPolicy{Policy: PolicySocialCredit, On: true}); err != nil {
		t.Error(err)
	}
}

// TestPoliticalTechs checks the technologies that change stability and loyalty.
func TestPoliticalTechs(t *testing.T) {
	for _, tt := range []struct {
		tech   TechID
		part   string
		factor float64
	}{
		{TechPlanetaryAdministration, "distance", 0.5},
		{TechMemeticEngineering, "natives", 0.5},
		{TechDigitalGovernment, "grudge", 0.5 / 0.75}, // a quarter of ten years ago
	} {
		w, _, mars := societyWorld()
		w.Time = 100 * Year
		mars.Natives, mars.GrudgeUntil = 0.8, w.Time+grudgeTime*3/4
		before := loyaltyPart(w, mars, tt.part)
		if w.learn(tt.tech); before == 0 || !near(loyaltyPart(w, mars, tt.part), tt.factor*before) {
			t.Errorf("%s: %s %g, was %g; want ×%g", Techs[tt.tech].Name, tt.part, loyaltyPart(w, mars, tt.part), before, tt.factor)
		}
	}

	w, home, mars := societyWorld()
	w.Time = 100 * Year
	mars.NextCoup = w.Time - Year/2 + coupPause
	if got := partOf(w, mars, "coup"); !near(got, -15) {
		t.Errorf("half a year after a coup %g, want -15", got)
	}
	if w.learn(TechDigitalGovernment); !near(partOf(w, mars, "coup"), -10) {
		t.Errorf("with digital government %g, want -10", partOf(w, mars, "coup"))
	}
	w.learn(TechMediaAnalytics)
	if h, m := partOf(w, home, "mass media analytics"), partOf(w, mars, "mass media analytics"); h != 5 || m != 5 {
		t.Errorf("mass media analytics: %g at home, %g on Mars, want 5", h, m)
	}

	mars.Faction = Militarists
	enact(t, w, PolicyLiquidDemocracy)
	w.Central.Faction = Populists
	if got := loyaltyPart(w, mars, "another faction in power"); got != -10 {
		t.Errorf("liquid democracy: another faction costs %g, want -10", got)
	}
}

// TestLastingRelays checks that nothing destroys a relay with multiplexed
// entanglement.
func TestLastingRelays(t *testing.T) {
	for _, known := range []bool{false, true} {
		w, _, mars := societyWorld()
		if known {
			w.learn(TechRelayBandwidth)
		}
		lost := false
		for _, destroy := range []func(){
			func() { w.wreck(mars, 1) },
			func() { w.wreckOne(mars, 1) },
			func() { w.endWorld(mars, "test") },
		} {
			only(mars, Relay)
			destroy()
			lost = lost || !mars.Has(Relay)
			if !known && mars.Has(Relay) {
				t.Error("the relay stands without the technology")
			}
		}
		if lost == known {
			t.Errorf("technology %v: relay lost %v", known, lost)
		}
		only(mars, Relay, Shipyard)
		if f, ok := w.wreckOne(mars, 1); known && (!ok || f != Shipyard) {
			t.Errorf("wreckOne took the %v (%v)", f, ok)
		}
	}
}
