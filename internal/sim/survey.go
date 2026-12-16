package sim

// SurveyLevel is how much the player knows about a body. See
// docs/design/ships.md#survey.
type SurveyLevel uint8

const (
	Detected      SurveyLevel = iota // position and brightness
	Observed                         // orbit, size, atmosphere hints
	OrbitalSurvey                    // deposits, biosphere hints
	LandedSurvey                     // deposit details, confirmed life
)

var surveyNames = [...]string{"detected", "observed", "orbital survey", "landed survey"}

func (l SurveyLevel) String() string { return surveyNames[l] }

// OrbitalSurveyWork is the survey points an orbital survey needs. Survey
// sensors make 1 point per day, so one Pathfinder takes a month.
// TODO(M8): landed surveys, which confirm life.
const OrbitalSurveyWork = 30

// Survey is the player's knowledge of one body.
type Survey struct {
	Level    SurveyLevel
	Progress float64 // survey points toward the next level
}

// SurveyOf returns the player's knowledge of body b. Bodies without an
// entry (home system bodies in an old save) count as observed.
func (w *World) SurveyOf(b BodyID) Survey {
	if int(b) < len(w.Surveys) {
		return w.Surveys[b]
	}
	return Survey{Level: Observed}
}

// DepositsKnown reports whether the player knows body b's deposits.
func (w *World) DepositsKnown(b BodyID) bool { return w.SurveyOf(b).Level >= OrbitalSurvey }

// startSurveys sets the starting knowledge: the home world is fully
// surveyed, the rest of the home system observed.
func (w *World) startSurveys() {
	w.Surveys = make([]Survey, len(w.Bodies))
	for i := range w.Surveys {
		w.Surveys[i].Level = Observed
	}
	w.Surveys[w.Home].Level = LandedSurvey
}

// surveyStep runs the daily survey step: ships with survey instruments in
// orbit of a body that is not yet surveyed add their survey points.
func (w *World) surveyStep() {
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil || s.Stats.Survey == 0 || int(s.Body) >= len(w.Surveys) || (s.Crew == 0 && !s.Stats.Automated) {
			continue
		}
		sv := &w.Surveys[s.Body]
		if sv.Level >= OrbitalSurvey {
			continue
		}
		sv.Progress += s.Stats.Survey
		if sv.Progress >= OrbitalSurveyWork {
			sv.Level, sv.Progress = OrbitalSurvey, 0
			w.event(EventSurveyDone, -1, false, "%s finished the orbital survey of %s: %s",
				s.Name, w.Bodies[s.Body].Name, depositList(w.Bodies[s.Body].Deposits))
		}
	}
}

// depositList describes deposits for the event log.
func depositList(ds []Deposit) string {
	if len(ds) == 0 {
		return "no useful deposits"
	}
	s := ""
	for i, d := range ds {
		if i > 0 {
			s += ", "
		}
		s += d.Resource.String()
	}
	return s
}
