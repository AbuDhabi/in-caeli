package sim

// SurveyLevel is how much the player knows about a body. See
// docs/design/ships.md#survey.
type SurveyLevel uint8

const (
	Detected      SurveyLevel = iota // position and brightness
	Observed                         // orbit, size, atmosphere hints
	OrbitalSurvey                    // richness, biosphere hints
	LandedSurvey                     // confirmed life
)

var surveyNames = [...]string{"detected", "observed", "orbital survey", "landed survey"}

func (l SurveyLevel) String() string { return surveyNames[l] }

// OrbitalSurveyWork is the survey points an orbital survey needs. Survey
// sensors make 1 point per day, so one Pathfinder takes a month.
const OrbitalSurveyWork = 30

// Survey is the player's knowledge of one body.
type Survey struct {
	Level    SurveyLevel
	Progress float64 // survey points toward the next level
	Life     LifeKnowledge
	Policy   BioPolicy // how the player treats life here
	Study    int       // months studied
}

// SurveyOf returns the player's knowledge of body b. Bodies without an
// entry (in test worlds) count as observed.
func (w *World) SurveyOf(b BodyID) Survey {
	if int(b) < len(w.Surveys) {
		return w.Surveys[b]
	}
	return Survey{Level: Observed}
}

// Surveyed reports whether the player knows body b's richness.
func (w *World) Surveyed(b BodyID) bool { return w.SurveyOf(b).Level >= OrbitalSurvey }

// startSurveys sets the starting knowledge: the home world is fully
// surveyed, the rest of the home system observed.
func (w *World) startSurveys() {
	w.Surveys = make([]Survey, len(w.Bodies))
	for i := range w.Surveys {
		w.Surveys[i].Level = Observed
	}
	w.Surveys[w.Home].Level = LandedSurvey
	for i := range w.Surveys {
		w.updateLife(BodyID(i))
	}
	w.Surveys[w.Home].Life = LifeStudied
}

// SurveyRate returns the survey points ship s makes per day at full power,
// with technology and the crew or automation it has left.
func (w *World) SurveyRate(s *Ship) float64 {
	return s.Stats.Survey * w.Modifier(ModSurvey) * s.Staff()
}

// surveyStep runs the daily survey step: ships with survey instruments in
// orbit of a body that is not yet surveyed add their survey points.
func (w *World) surveyStep() {
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil || s.Stats.Survey == 0 || int(s.Body) >= len(w.Surveys) || !s.Flown() {
			continue
		}
		sv := &w.Surveys[s.Body]
		if sv.Level >= OrbitalSurvey {
			if w.needsLanding(s.Body) && s.Crew > 0 {
				sv.Progress += w.SurveyRate(s) * w.ShipPower(s)
				if sv.Progress >= LandedSurveyWork {
					sv.Level, sv.Progress = LandedSurvey, 0
					w.updateLife(s.Body)
					w.event(EventLifeFound, -1, false, "%s landed on %s: %s", s.Name, w.Bodies[s.Body].Name, w.LifeText(s.Body))
				}
			}
			continue
		}
		sv.Progress += w.SurveyRate(s) * w.ShipPower(s)
		if sv.Progress >= OrbitalSurveyWork {
			sv.Level, sv.Progress = OrbitalSurvey, 0
			w.updateLife(s.Body)
			w.event(EventSurveyDone, -1, false, "%s finished the orbital survey of %s: richness %.2f",
				s.Name, w.Bodies[s.Body].Name, w.Bodies[s.Body].Richness)
		}
	}
}
