package sim

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// percent formats a share as tech-list.md does: +10%, −15%.
func percent(v float64) string {
	sign := "+"
	if v < 0 {
		sign = "−"
	}
	return fmt.Sprintf("%s%.0f%%", sign, 100*math.Abs(v))
}

// modText returns how tech-list.md writes an effect of v on m.
func modText(m Modifier, v float64) string {
	p, size := percent(v), fmt.Sprintf("%.0f%%", 100*math.Abs(v))
	switch m {
	case ModLifeSupport:
		return p + " life support output"
	case ModIndulgences:
		return p + " indulgence output"
	case ModIndulgenceNeed:
		if v < 0 {
			return size + " fewer indulgences"
		}
		return p + " indulgences needed"
	case ModIndustry:
		return p + " industry"
	case ModResearch:
		return p + " research"
	case ModLabor:
		if v < 0 {
			return "workers change jobs " + size + " slower"
		}
		return "workers change jobs " + size + " faster"
	case ModFacilityCost:
		return "facilities cost " + size + " less"
	case ModShipbuilding:
		if v == 1 {
			return "ships are built twice as fast"
		}
		return "ships and habitats are built " + size + " faster"
	case ModGravityStrain:
		return p + " gravity strain"
	case ModSurvey:
		return p + " survey speed"
	case ModDetection:
		return fmt.Sprintf("detection range +%g", v)
	case ModDrive:
		return p + " thrust and exhaust velocity of sublight drives"
	case ModExhaust:
		return p + " exhaust velocity of sublight drives"
	case ModHullNeed:
		return size + " fewer hulls"
	case ModReactor:
		if v >= 1 {
			return fmt.Sprintf("nuclear reactor modules make %g times the power", 1+v)
		}
		return p + " power of nuclear reactor modules"
	case ModSolar:
		return p + " power of solar reactor modules"
	case ModPowerUse:
		return "modules use " + size + " less power"
	case ModFirepower:
		return p + " firepower of ships"
	case ModRelayRange:
		return "relay modules reach " + size + " farther"
	case ModTerraforming:
		return p + " terraforming speed"
	case ModWorkforce:
		return p + " working share"
	case ModOutdoors:
		return p + " population limit of worlds"
	}
	return fmt.Sprintf("modifier %v", m)
}

// points formats points as the documents do: +5, −10.
func points(v float64) string { return strings.TrimSuffix(percent(v/100), "%") }

// priceTexts returns how tech-list.md writes a policy's points and who forbids
// it.
func priceTexts(p *PolicyInfo) (texts []string) {
	if p.Stability != 0 {
		texts = append(texts, "stability "+points(p.Stability))
	}
	if p.SeatStability != 0 {
		texts = append(texts, "stability "+points(p.SeatStability)+" in the capital")
	}
	if p.Loyalty != 0 {
		texts = append(texts, "loyalty "+points(p.Loyalty))
	}
	for _, f := range p.Banned {
		texts = append(texts, "forbidden by "+f.String())
	}
	return texts
}

// TestTechList compares the technologies and their effects with
// docs/tech-list.md.
func TestTechList(t *testing.T) {
	data, err := os.ReadFile("../../docs/tech-list.md")
	if err != nil {
		t.Fatal(err)
	}
	entry := regexp.MustCompile(`(?m)^(\d+)\. (.+?)(?: \((start|core)\))?: (.+)\.$`)
	sections := strings.Split(string(data), "\n## ")[1:]
	if len(sections) != int(NumFields) {
		t.Fatalf("%d fields, want %d", len(sections), NumFields)
	}
	for f, section := range sections {
		if name, _, _ := strings.Cut(section, "\n"); !strings.EqualFold(name, Field(f).String()) {
			t.Fatalf("field %d is %q", f, name)
		}
		entries := entry.FindAllStringSubmatch(section, -1)
		if len(entries) != len(Lines[f]) {
			t.Fatalf("%v: %d technologies listed, want %d", Field(f), len(entries), len(Lines[f]))
		}
		for i, e := range entries {
			tech := &Techs[Lines[f][i]]
			mark, text := e[3], e[4]
			if e[1] != strconv.Itoa(i+1) || !strings.EqualFold(e[2], tech.Name) {
				t.Errorf("%v %d: listed as %s. %s, the game has %s", Field(f), i+1, e[1], e[2], tech.Name)
				continue
			}
			if (mark == "core") != tech.Core || (mark == "start") != slices.Contains(StartingTechs, tech.ID) {
				t.Errorf("%s: listed as %q, core %v", tech.Name, mark, tech.Core)
			}

			var want []string // what the list must say
			rules := false    // has effects that are not in a table
			for _, e := range tech.Effects {
				switch e.Kind {
				case Modify:
					want = append(want, modText(e.Modifier, e.Value))
				case UnlockFacility:
					want = append(want, e.Facility.String()+" facility")
				case UnlockComponent:
					want = append(want, e.Name)
				case UnlockAction:
					rules = true
				case UnlockPolicy:
					want = append(want, e.Name+" policy")
					p := slices.IndexFunc(Policies[:], func(p PolicyInfo) bool { return p.Name == e.Name })
					if p < 0 || p == int(PolicySafety) {
						continue // its numbers are in politics.md
					}
					for _, e := range Policies[p].Effects {
						want = append(want, modText(e.Modifier, e.Value))
					}
					want = append(want, priceTexts(&Policies[p])...)
				}
			}
			for _, s := range want {
				if !strings.Contains(strings.ToLower(text), strings.ToLower(s)) {
					t.Errorf("%s: %q is not in %q", tech.Name, s, text)
				}
			}
			// The other way round: a part of the list with none of them is a
			// rule of its own, a danger or a remark.
			for _, part := range strings.Split(text, "; ") {
				part = strings.ToLower(part)
				known := slices.ContainsFunc(want, func(s string) bool { return strings.Contains(part, strings.ToLower(s)) })
				if !known && !rules && !strings.Contains(text, "policy (") {
					t.Errorf("%s: nothing in the game for %q", tech.Name, part)
				}
			}
		}
	}
}

// TestOneSource checks that every module, facility and habitat comes from
// one technology, or from none if it is there from the start.
func TestOneSource(t *testing.T) {
	sources := func(kind EffectKind, match func(e Effect) bool) (ids []TechID) {
		for _, tech := range Techs {
			for _, e := range tech.Effects {
				if e.Kind == kind && match(e) {
					ids = append(ids, tech.ID)
				}
			}
		}
		return ids
	}
	check := func(what string, ids []TechID, tech TechID) {
		if tech == NoTech && len(ids) != 0 || tech != NoTech && !slices.Equal(ids, []TechID{tech}) {
			t.Errorf("%s: unlocked by %v, want %v", what, ids, tech)
		}
	}
	for _, c := range ShipComponents {
		check(c.Name, sources(UnlockComponent, func(e Effect) bool { return e.Name == c.Name }), c.Tech)
	}
	for _, h := range Habitats[Surface+1:] {
		check(h.Name, sources(UnlockAction, func(e Effect) bool { return e.Name == h.Name }), h.Tech)
	}
	for f := range NumFacilityTypes {
		n := len(sources(UnlockFacility, func(e Effect) bool { return e.Facility == f }))
		if start := f == Shipyard || f == Refinery || f == Fortifications || f == Munitions; start != (n == 0) || n > 1 {
			t.Errorf("%v: unlocked by %d technologies", f, n)
		}
	}
	sources(UnlockComponent, func(e Effect) bool {
		if !slices.ContainsFunc(ShipComponents[:], func(c Component) bool { return c.Name == e.Name }) {
			t.Errorf("no module %q", e.Name)
		}
		return false
	})
}
