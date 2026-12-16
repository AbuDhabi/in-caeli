package sim

import "testing"

// civWorld is twoSystems with a civilization of the given level at Far b,
// 5 ly from home.
func civWorld(level int) (*World, *Polity) {
	w := twoSystems()
	w.Polities = []Polity{{ID: 1, Name: "Far Union", Species: Species{Name: "Farfolk"}, Level: level,
		HomeSystem: 1, Home: NoBody, Systems: []SystemID{1}, Population: 1e9, Stability: 70}}
	GenerateSystem = func(w *World, id SystemID) []Body {
		return []Body{
			{ID: 0, Name: "Far", Kind: KindStar, Parent: NoBody, Mass: SolarMass},
			{ID: 1, Name: "Far b", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: SolarGM}, Biosphere: level, Life: &Life{}},
		}
	}
	w.EnsureSystem(1)
	return w, &w.Polities[0]
}

func TestContact(t *testing.T) {
	// Pre-industrial: a landing finds them; they do not notice.
	w, p := civWorld(4)
	if p.Home != w.Systems[1].FirstBody+1 {
		t.Fatal("home world not linked")
	}
	w.Surveys[p.Home].Level = LandedSurvey
	w.contactStep()
	if p.Contact != Found {
		t.Errorf("level 4 after landing: %v", p.Contact)
	}

	// Industrial: radio, once there is a sensor technology.
	w, p = civWorld(5)
	w.contactStep()
	if p.Contact != NoContact {
		t.Error("heard without sensors")
	}
	w.Research.Known[TechSurveyTelescopes] = true
	w.contactStep()
	if p.Contact != Found {
		t.Errorf("level 5 with sensors at 5 ly: %v", p.Contact)
	}

	// Spacefaring: a ship in their system.
	w, p = civWorld(6)
	s := scout(w)
	s.Body = p.Home
	w.contactStep()
	if p.Contact != Contacted {
		t.Errorf("level 6 with a ship there: %v", p.Contact)
	}

	// Interstellar: they come to us within 10 ly.
	w, p = civWorld(7)
	w.contactStep()
	if p.Contact != Contacted {
		t.Errorf("level 7 at 5 ly: %v", p.Contact)
	}
	w, p = civWorld(7)
	w.Systems[1].X = 50
	w.contactStep()
	if p.Contact != NoContact {
		t.Error("level 7 at 50 ly made contact")
	}
}

func TestAttitude(t *testing.T) {
	tests := []struct {
		xeno, social, expansion int
		want                    Attitude
	}{
		{-2, 2, 0, Friendly},
		{0, 0, 0, Neutral},
		{2, 0, 0, Wary},
		{2, -2, 0, Hostile},
		{0, 0, 2, Wary}, // near us and driven to expand
	}
	for _, tt := range tests {
		w, p := civWorld(7)
		p.Species.Psych[Xenophobia], p.Species.Psych[Sociality], p.Species.Psych[Expansion] = tt.xeno, tt.social, tt.expansion
		w.contactStep()
		if p.Attitude != tt.want {
			t.Errorf("%+v: %v (relation %g)", tt, p.Attitude, p.Relation)
		}
	}
}

func TestCivGrowthAndExpansion(t *testing.T) {
	w, p := civWorld(5)
	w.civStep()
	if p.Population != 1e9+1e6 {
		t.Errorf("population %d", p.Population)
	}

	w, p = civWorld(7)
	w.Systems = append(w.Systems,
		System{ID: 2, Name: "Free", X: 13},
		System{ID: 3, Name: "Held", X: 10},
		System{ID: 4, Name: "Too far", X: 40})
	w.Polities = append(w.Polities, Polity{ID: 2, Level: 7, Systems: []SystemID{3}, HomeSystem: 3, Home: NoBody})
	p = &w.Polities[0]
	w.expand(p)
	if len(p.Systems) != 2 || p.Systems[1] != 2 {
		t.Errorf("claimed %v, want the free system 2", p.Systems)
	}
	w.expand(p)
	if len(p.Systems) != 2 {
		t.Errorf("claimed %v beyond range or held systems", p.Systems)
	}
	p.NextClaim = 0
	w.civStep()
	if p.NextClaim != w.Time+expandInterval(p) {
		t.Error("first claim not scheduled")
	}
}

func TestCannotColonizeAlienHome(t *testing.T) {
	w, p := civWorld(4)
	w.launch(&w.Colonies[0], &w.Classes[5], w.Classes[5].Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = p.Home
	if applyNow(w, FoundColony{Ship: s.ID}) == nil {
		t.Error("colonized an alien home world")
	}
}

func TestSecededColonyOwnPolicy(t *testing.T) {
	w := politicsWorld()
	id := shipAtMars(w, 2, Stockpile{})
	applyNow(w, FoundColony{Ship: id})
	mars := &w.Colonies[1]
	mars.Construction.Priority = [NumCategories]float64{CatResearch: 9}
	w.secede(mars)
	w.Politics.Government.Influence = 10 // the player's government ignores the cabal
	if w.constructionPriority(mars) != mars.Construction.Priority || mars.Construction.Mode != Automatic {
		t.Error("seceded colony does not follow its own policy")
	}
	if p := w.Polities[0]; p.Level != -1 || p.Contact != Contacted {
		t.Errorf("seceded polity %+v", p)
	}
}
