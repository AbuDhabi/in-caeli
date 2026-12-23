package sim

import "fmt"

// Abundance is the life.abundance setting: how likely a candidate body is
// to carry life. See docs/design/life.md.
type Abundance uint8

const (
	RareLife Abundance = iota // the default
	VeryRareLife
	CommonLife

	NumAbundances
)

var abundanceNames = [NumAbundances]string{"rare", "very rare", "common"}

func (a Abundance) String() string { return abundanceNames[a] }

// Chance returns the chance that a candidate body has life (level 2 or more).
func (a Abundance) Chance() float64 { return [NumAbundances]float64{0.08, 0.02, 0.25}[a] }

// Life describes a biosphere of level 1 or more.
type Life struct {
	Solvent     string // "water", "ammonia" or "hydrocarbons"
	Compatible  bool   // shares human chemistry: edible, and a disease risk
	Description string // shown once confirmed
	Compounds   bool   // has useful compounds: exploiting it yields more
	Hazard      string // shown once studied; "" for none
}

// Biosphere levels (docs/design/life.md#biosphere-levels).
const (
	Prebiotic = 1
	Microbial = 2
	Complex   = 3
)

var levelNames = []string{"none", "prebiotic chemistry", "microbial life", "complex life",
	"sapient, pre-industrial", "sapient, industrial", "spacefaring", "interstellar"}

// LevelName returns the name of a biosphere level.
func LevelName(level int) string { return levelNames[level] }

// LifeKnowledge is what the player knows about a body's biosphere
// (docs/design/life.md#recognizing-life).
type LifeKnowledge uint8

const (
	LifeUnknown   LifeKnowledge = iota
	LifeAnomaly                 // odd chemistry seen from afar
	LifeProbable                // an orbital survey with xenobiology found signs
	LifeConfirmed               // landed: the true level is known
	LifeStudied                 // studied for a year: hazards and compounds known
)

// LandedSurveyWork is the survey points a landing party needs.
const LandedSurveyWork = 60

// updateLife raises the life knowledge of body b to what its survey level
// shows. Knowledge never goes down.
func (w *World) updateLife(b BodyID) {
	if int(b) >= len(w.Surveys) {
		return
	}
	sv, body := &w.Surveys[b], &w.Bodies[b]
	k := LifeUnknown
	if sv.Level >= Observed && body.Anomaly != "" {
		k = LifeAnomaly
	}
	if sv.Level >= OrbitalSurvey && w.Research.Known[TechXenobiology] && body.Biosphere >= Microbial {
		k = LifeProbable
	}
	if sv.Level >= LandedSurvey {
		k = LifeConfirmed
	}
	sv.Life = max(sv.Life, k)
}

// landable reports whether a landing party can survey b.
func landable(b *Body) bool {
	switch b.Kind {
	case KindStar, KindGasGiant, KindIceGiant, KindSubNeptune, KindAsteroidBelt, KindCometBelt:
		return false
	}
	return true
}

// needsLanding reports whether survey ships should land on b: it shows
// signs of life that only a landing can confirm or rule out.
func (w *World) needsLanding(b BodyID) bool {
	sv := w.SurveyOf(b)
	return sv.Level < LandedSurvey && (sv.Life == LifeAnomaly || sv.Life == LifeProbable) && landable(&w.Bodies[b])
}

// surveyDone reports whether survey ships have nothing left to do at b.
func (w *World) surveyDone(b BodyID) bool { return w.DepositsKnown(b) && !w.needsLanding(b) }

// LifeText returns what the UI shows about body b's biosphere.
func (w *World) LifeText(b BodyID) string {
	body := &w.Bodies[b]
	switch w.SurveyOf(b).Life {
	case LifeAnomaly:
		return "Anomalous atmosphere: " + body.Anomaly
	case LifeProbable:
		return "Possible biosphere"
	case LifeConfirmed, LifeStudied:
		if body.Biosphere == 0 {
			if body.Anomaly != "" {
				return "No life; the anomaly has an abiotic cause"
			}
			return "No life"
		}
		return LevelName(body.Biosphere)
	}
	return "Unknown"
}

// BioPolicy is how the player treats a confirmed biosphere
// (docs/design/life.md#handling-alien-life).
type BioPolicy uint8

const (
	BioNone BioPolicy = iota
	BioStudy
	BioProtect
	BioExploit
	BioSterilize

	NumBioPolicies
)

var bioPolicyNames = [NumBioPolicies]string{"none", "study", "protect", "exploit", "sterilize"}

func (p BioPolicy) String() string { return bioPolicyNames[p] }

// Effects of the policies.
const (
	studyPoints      = 20 // research points per day per biosphere level at a studied body
	studyMonths      = 12 // months of study until the biosphere counts as studied
	exploitYield     = 20 // t of biomass per day per biosphere level
	compoundsFactor  = 2  // yield multiplier for life with useful compounds, once studied
	bioFactionEach   = 4  // faction satisfaction per protected or exploited biosphere
	bioFactionMax    = 12 // cap on that
	sterilizeAnger   = 20 // scientists' satisfaction lost at once
	sterilizeAngerCl = 15 // the clergy's
)

// SetBioPolicy sets the policy for the biosphere on Body.
type SetBioPolicy struct {
	Body   BodyID
	Policy BioPolicy
}

func (c SetBioPolicy) apply(w *World) error {
	if c.Body < 0 || int(c.Body) >= len(w.Surveys) || c.Policy >= NumBioPolicies {
		return fmt.Errorf("bad biosphere order")
	}
	b, sv := &w.Bodies[c.Body], &w.Surveys[c.Body]
	switch {
	case c.Body == w.Home:
		return fmt.Errorf("%s is home", b.Name)
	case sv.Life < LifeConfirmed || b.Biosphere < Microbial:
		return fmt.Errorf("no confirmed life on %s", b.Name)
	case sv.Policy == BioSterilize:
		return fmt.Errorf("life on %s is gone", b.Name)
	}
	col := w.ColonyAt(c.Body)
	colony := col != nil && col.Owner == 0
	switch c.Policy {
	case BioStudy:
		if !w.Research.Known[TechXenobiology] {
			return fmt.Errorf("studying alien life needs xenobiology")
		}
		if !colony {
			return fmt.Errorf("studying %s needs a colony there", b.Name)
		}
	case BioExploit:
		if !colony {
			return fmt.Errorf("exploiting %s needs a colony there", b.Name)
		}
	case BioSterilize:
		if !w.Research.Known[TechAtmosphericProcessors] {
			return fmt.Errorf("sterilizing a world needs atmospheric processors")
		}
		w.killBiosphere(c.Body, "was destroyed")
		return nil
	}
	sv.Policy = c.Policy
	return nil
}

// bioCount returns how many biospheres have policy p.
func (w *World) bioCount(p BioPolicy) int {
	n := 0
	for i := range w.Surveys {
		if w.Surveys[i].Policy == p && w.Bodies[i].Biosphere >= Microbial {
			n++
		}
	}
	return n
}

// bioSatisfaction is how the treatment of alien life moves faction k's
// satisfaction target: scientists and clergy like protection and dislike
// exploitation, until gene drives make it harmless; industrialists like
// exploitation.
func (w *World) bioSatisfaction(k FactionKind) float64 {
	prot := min(float64(bioFactionEach*w.bioCount(BioProtect)), bioFactionMax)
	expl := min(float64(bioFactionEach*w.bioCount(BioExploit)), bioFactionMax)
	switch k {
	case Scientists, Clergy:
		if w.Research.Known[TechGeneDrives] {
			return prot
		}
		return prot - expl
	case Industrialists:
		return expl
	}
	return 0
}

// lifeProduction adds what colony c gets from life on its body: research
// from study, biomass from exploitation. It runs in the daily production.
func (w *World) lifeProduction(c *Colony) {
	if int(c.Body) >= len(w.Surveys) {
		return
	}
	sv, b := &w.Surveys[c.Body], &w.Bodies[c.Body]
	level := float64(b.Biosphere)
	if b.Biosphere < Microbial {
		return
	}
	switch sv.Policy {
	case BioStudy:
		c.ResearchPoints += studyPoints * level
	case BioExploit:
		t := exploitYield * level
		if sv.Life == LifeStudied && b.Life != nil && b.Life.Compounds {
			t *= compoundsFactor
		}
		if w.Research.Known[TechGeneDrives] {
			t *= geneDriveYield
		}
		c.Stock.Add(Biomass, t)
		c.Produced[Biomass] += t
	}
}

// studyStep counts months of study; after a year a biosphere is studied
// and its hazards and compounds are known. It runs monthly.
func (w *World) studyStep() {
	for i := range w.Surveys {
		sv := &w.Surveys[i]
		col := w.ColonyAt(BodyID(i))
		if sv.Policy != BioStudy || sv.Life >= LifeStudied || col == nil || col.Owner != 0 {
			continue
		}
		sv.Study++
		if sv.Study >= studyMonths {
			sv.Life = LifeStudied
			w.event(EventLifeFound, -1, false, "Study of the life on %s complete: %s", w.Bodies[i].Name, w.StudyText(BodyID(i)))
		}
	}
}

// StudyText returns what study found: hazards and useful compounds.
func (w *World) StudyText(b BodyID) string {
	l := w.Bodies[b].Life
	if l == nil {
		return "nothing"
	}
	s := "no useful compounds"
	if l.Compounds {
		s = "useful compounds (double yield when exploited)"
	}
	if l.Hazard != "" {
		s += "; hazard: " + l.Hazard
	}
	return s
}

// killBiosphere destroys the native life on body id, as sterilizing does:
// scientists and the clergy are angered. how ends the event text.
func (w *World) killBiosphere(id BodyID, how string) {
	b := &w.Bodies[id]
	b.Biosphere = 0
	if int(id) < len(w.Surveys) {
		w.Surveys[id].Policy = BioSterilize
	}
	if w.Politics.Active() {
		f := w.Politics.Factions
		f[Scientists].Satisfaction = max(f[Scientists].Satisfaction-sterilizeAnger, 0)
		f[Clergy].Satisfaction = max(f[Clergy].Satisfaction-sterilizeAngerCl, 0)
	}
	w.event(EventLifeFound, -1, false, "The biosphere of %s %s", b.Name, how)
}
