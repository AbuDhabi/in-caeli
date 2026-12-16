package sim

import "testing"

// lifeWorld is solarWorld with microbes on Mars (bodies: Sun 0, Earth 1,
// Mars 2). anomaly sets an anomalous atmosphere; alive puts life there.
func lifeWorld(anomaly, alive bool) *World {
	w := solarWorld()
	m := &w.Bodies[2]
	if anomaly {
		m.Anomaly = "free oxygen alongside methane"
	}
	if alive {
		m.Biosphere, m.Life = Microbial, &Life{Solvent: "water", Description: "Microbes.", Compounds: true}
	}
	w.startSurveys()
	return w
}

// survey runs a survey ship at Mars until it stops working.
func surveyMars(w *World) {
	w.Colonies[0].Stock[Propellant] = 1e5
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	w.Ships[len(w.Ships)-1].Body = 2
	for range 200 {
		w.surveyStep()
	}
}

func TestLifeKnowledge(t *testing.T) {
	tests := []struct {
		name           string
		anomaly, alive bool
		xenobiology    bool
		start, orbital LifeKnowledge
		landed         bool
		text           string
	}{
		{"life seen from afar", true, true, true, LifeAnomaly, LifeProbable, true, "microbial life"},
		{"false positive", true, false, true, LifeAnomaly, LifeAnomaly, true, "No life; the anomaly has an abiotic cause"},
		{"hidden life", false, true, true, LifeUnknown, LifeProbable, true, "microbial life"},
		{"hidden life without xenobiology", false, true, false, LifeUnknown, LifeUnknown, false, "Unknown"},
		{"dead world", false, false, true, LifeUnknown, LifeUnknown, false, "Unknown"},
	}
	for _, tt := range tests {
		w := lifeWorld(tt.anomaly, tt.alive)
		w.Research.Known[TechXenobiology] = tt.xenobiology
		if got := w.Surveys[2].Life; got != tt.start {
			t.Errorf("%s: starts at %v, want %v", tt.name, got, tt.start)
		}
		w.Surveys[2].Level = OrbitalSurvey
		w.updateLife(2)
		if got := w.Surveys[2].Life; got != tt.orbital {
			t.Errorf("%s: after orbit %v, want %v", tt.name, got, tt.orbital)
		}
		w.Surveys[2].Level = Observed
		surveyMars(w)
		if landed := w.Surveys[2].Level == LandedSurvey; landed != tt.landed {
			t.Errorf("%s: landed %v, want %v", tt.name, landed, tt.landed)
		}
		if got := w.LifeText(2); got != tt.text {
			t.Errorf("%s: shows %q, want %q", tt.name, got, tt.text)
		}
	}
}

func TestSurveyAutomationLands(t *testing.T) {
	w := lifeWorld(true, true)
	w.Surveys[2].Level = OrbitalSurvey
	if w.surveyDone(2) {
		t.Error("an anomaly needs a landing")
	}
	w.Surveys[2].Level = LandedSurvey
	w.updateLife(2)
	if !w.surveyDone(2) || w.Surveys[2].Life != LifeConfirmed {
		t.Error("landed body not done")
	}
}

func TestColonyConfirmsLife(t *testing.T) {
	w := lifeWorld(false, true)
	applyNow(w, FoundColony{Ship: shipAtMars(w, 2, Stockpile{})})
	if w.Surveys[2].Level != LandedSurvey || w.Surveys[2].Life != LifeConfirmed {
		t.Error("colonists did not confirm the life on their world")
	}
}

func TestBioPolicies(t *testing.T) {
	w := lifeWorld(true, true)
	w.startPolitics()
	if applyNow(w, SetBioPolicy{Body: 2, Policy: BioProtect}) == nil {
		t.Error("policy for unconfirmed life accepted")
	}
	w.Surveys[2].Level = LandedSurvey
	w.updateLife(2)
	if applyNow(w, SetBioPolicy{Body: 2, Policy: BioStudy}) == nil {
		t.Error("study without a colony accepted")
	}

	base := [NumFactionKinds]float64{}
	for k := range NumFactionKinds {
		base[k] = w.SatisfactionTarget(k)
	}
	if err := applyNow(w, SetBioPolicy{Body: 2, Policy: BioProtect}); err != nil {
		t.Fatal(err)
	}
	if w.SatisfactionTarget(Scientists) != min(base[Scientists]+bioFactionEach, 100) {
		t.Error("protection does not please scientists")
	}

	applyNow(w, FoundColony{Ship: shipAtMars(w, 2, Stockpile{})})
	c := &w.Colonies[1]
	w.Research.Known[TechXenobiology] = true
	if err := applyNow(w, SetBioPolicy{Body: 2, Policy: BioStudy}); err != nil {
		t.Fatal(err)
	}
	w.produce(c)
	if c.ResearchPoints < studyPoints {
		t.Errorf("study gives %g research points", c.ResearchPoints)
	}
	for range studyMonths {
		w.studyStep()
	}
	if w.Surveys[2].Life != LifeStudied {
		t.Error("not studied after a year")
	}

	applyNow(w, SetBioPolicy{Body: 2, Policy: BioExploit})
	before := c.Stock[Biomass]
	w.lifeProduction(c)
	if got := c.Stock[Biomass] - before; got != exploitYield*Microbial*compoundsFactor {
		t.Errorf("exploiting studied life with compounds: %g t, want %g", got, float64(exploitYield*Microbial*compoundsFactor))
	}
	if w.SatisfactionTarget(Industrialists) < base[Industrialists] {
		t.Error("exploitation does not please industrialists")
	}

	if applyNow(w, SetBioPolicy{Body: 2, Policy: BioSterilize}) == nil {
		t.Error("sterilize without atmospheric processors")
	}
	w.Research.Known[TechAtmosphericProcessors] = true
	sci := w.Politics.Factions[Scientists].Satisfaction
	if err := applyNow(w, SetBioPolicy{Body: 2, Policy: BioSterilize}); err != nil {
		t.Fatal(err)
	}
	if w.Bodies[2].Biosphere != 0 || w.Politics.Factions[Scientists].Satisfaction != max(sci-sterilizeAnger, 0) {
		t.Error("sterilizing")
	}
	if applyNow(w, SetBioPolicy{Body: 2, Policy: BioProtect}) == nil {
		t.Error("policy for destroyed life accepted")
	}
}
