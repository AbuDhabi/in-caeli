package sim

import (
	"math"
	"testing"
)

// crewless sends ship id to body target and takes its crew off once share of
// the trip is over.
func crewless(t *testing.T, w *World, id ShipID, target BodyID, share float64) *Ship {
	t.Helper()
	s := w.Ship(id)
	s.Supplies = 1e9
	if err := applyNow(w, MoveShip{Ship: id, Target: target}); err != nil {
		t.Fatal(err)
	}
	w.Time += Time(share * float64(s.Trip.Arrive-w.Time))
	s.Crew = 0
	return s
}

func TestDrift(t *testing.T) {
	for _, tt := range []struct {
		name      string
		share     float64 // of the trip done when the crew is gone
		automated bool
		drifts    bool
	}{
		{"speeding up", 0.1, false, true},
		{"braking", 0.99, false, false},
		{"automated", 0.1, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := solarWorld()
			id := shipAtMars(w, wayfarer)
			w.Ship(id).Body = 1
			s := crewless(t, w, id, 2, tt.share)
			s.Stats.Automated = tt.automated
			known, arrive := s.Trip, s.Trip.Arrive
			before := w.ShipPlace(s, w.Time)
			w.moveShips()
			if s.Trip.Drift != tt.drifts {
				t.Fatalf("drifts %v", s.Trip.Drift)
			}
			if known.Drift || known.Arrive != arrive {
				t.Error("changed a trip that the last known state may share")
			}
			if p := w.ShipPlace(s, w.Time); distance(p, before) > 1e-6*AU {
				t.Errorf("jumped %g m", distance(p, before))
			}
			w.Time = arrive
			w.moveShips()
			if !tt.drifts {
				if s.Trip != nil || s.Body != 2 {
					t.Error("did not arrive")
				}
				if err := (MoveShip{Ship: id, Target: 1}).apply(w); (err == nil) != tt.automated {
					t.Errorf("new course: %v", err)
				}
				return
			}
			if s.Trip == nil {
				t.Fatal("arrived with nobody to brake")
			}
			// It goes on in a straight line, at a constant speed, until it is out.
			tr := s.Trip
			w.Time = tr.Arrive - Hour
			w.moveShips()
			p, q := w.ShipPlace(s, w.Time), w.ShipPlace(s, w.Time-Hour)
			if v := distance(p, q) / float64(Hour); math.Abs(v-tr.Cruise) > 1e-3*tr.Cruise {
				t.Errorf("%g m/s, want %g", v, tr.Cruise)
			}
			if r, edge := math.Hypot(p.X, p.Y), w.systemEdge(0); r > edge || r < 0.99*edge {
				t.Errorf("%g AU out just before it is lost, the edge is at %g", r/AU, edge/AU)
			}
			w.Time = tr.Arrive
			if w.moveShips(); w.Ship(id) != nil {
				t.Error("still there outside the system")
			}
		})
	}
}

// A crew that starves under way loses the ship.
func TestStarvedCrewDrifts(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, wayfarer)
	s := w.Ship(id)
	if err := applyNow(w, MoveShip{Ship: id, Target: 1}); err != nil {
		t.Fatal(err)
	}
	s.Supplies, s.Crew = 0, 1
	runDays(w, 2)
	if s = w.Ship(id); s.Trip == nil || !s.Trip.Drift {
		t.Errorf("trip %+v", s.Trip)
	}
}

// A drifting tug lets go; the towed ship drifts along until it gets a course.
func TestDriftingTug(t *testing.T) {
	w := solarWorld()
	tug, id := shipAtMars(w, wayfarer), shipAtMars(w, wayfarer)
	w.Ship(tug).Stats.Tow = true
	w.Ship(id).Supplies = 1e9
	if err := applyNow(w, TowShip{Tug: tug, Target: id}); err != nil {
		t.Fatal(err)
	}
	crewless(t, w, tug, 1, 0.1)
	w.moveShips()
	s := w.Ship(id)
	if w.Tug(s) != nil || s.Trip == nil || !s.Trip.Drift {
		t.Fatalf("towed ship: trip %+v", s.Trip)
	}
	if err := applyNow(w, MoveShip{Ship: id, Target: 1}); err != nil || s.Trip.Drift {
		t.Errorf("no new course: %v", err)
	}
	w.Time = s.Trip.Arrive
	if w.moveShips(); s.Body != 1 {
		t.Error("the towed ship did not arrive")
	}
}

func TestDriftFTL(t *testing.T) {
	for _, tt := range []struct {
		name string
		at   func(f *FTL) Time
		lost bool // at once
		sys  SystemID
	}{
		{"flying out", func(f *FTL) Time { return f.Out.Depart + Hour }, false, 0},
		{"in warp", func(f *FTL) Time { return f.Engage() + Hour }, true, 0},
		{"flying in", func(f *FTL) Time { return f.Exit() + Hour }, false, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w, s := ftlWorld(t, Manual)
			id := s.ID
			s.Supplies = 1e9
			if err := applyNow(w, SendToSystem{Ship: id, System: 1}); err != nil {
				t.Fatal(err)
			}
			w.Time = tt.at(s.Trip.FTL)
			s.Crew, s.Stats.Automated = 0, false
			w.moveShips()
			if s = w.Ship(id); (s == nil) != tt.lost {
				t.Fatalf("lost: %v", s == nil)
			}
			if tt.lost {
				return
			}
			if p := w.ShipPlace(s, w.Time); !s.Trip.Drift || p.Warp || p.System != tt.sys {
				t.Errorf("at %+v, trip %+v", p, s.Trip)
			}
			w.Time = s.Trip.Arrive
			if w.moveShips(); w.Ship(id) != nil {
				t.Error("still there outside the system")
			}
		})
	}
}

// automated returns an automated survey ship with its modules at body b.
func automated(w *World, b BodyID) *Ship {
	w.learn(TechAutonomousProbes)
	cl := fitted(w, Part{CompThermalRocket, 4}, Part{CompTank, 40}, Part{CompAutomation, 1}, Part{CompSurvey, 1}, Part{CompReactor, 1})
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = b
	return s
}

// Hits cost crew and automation modules alike, in step with the hull.
func TestHit(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, wayfarer)
	auto := automated(w, 2)
	left, need := auto.Automation()
	if left != need || need < 2 || auto.Staff() != 1 || !auto.Flown() {
		t.Fatalf("%d of %d modules, staff %g", left, need, auto.Staff())
	}
	for _, s := range []*Ship{w.Ship(id), auto} {
		s.Crew, s.Stats.Crew = 100*s.Crew, 100*s.Stats.Crew // many, so that rounding does not matter
		s.Stats.DryMass *= 100
		_, s.Stats.Automation = s.Automation()
		for range 10 {
			w.hit(s, 0.05*s.Stats.HP)
		}
		if want := math.Pow(0.95, 10); math.Abs(s.Staff()-want) > 0.05 || !near(s.HP, 0.5*s.Stats.HP) {
			t.Errorf("%s: staff %g, want about %g; hull %g of %g", s.Name, s.Staff(), want, s.HP, s.Stats.HP)
		}
	}
}

// Work goes at the share of crew or automation left; without any the ship
// neither works nor takes orders. Yards and colonies replace what is missing.
func TestStaff(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, wayfarer)
	auto := automated(w, 2).ID
	for _, id := range []ShipID{id, auto} {
		s := w.Ship(id)
		full, rate := w.ShipOutput(s), w.SurveyRate(s)
		set := func(share float64) {
			if _, need := s.Automation(); need > 0 {
				s.AutomationLost = s.Stats.Automation - int(share*float64(need))
			} else {
				s.Crew = int(share * float64(s.Stats.Crew))
			}
		}
		set(0.5)
		staff := s.Staff()
		if staff <= 0 || staff > 0.5 || !near(w.ShipOutput(s), full*staff) || !near(w.SurveyRate(s), rate*staff) {
			t.Errorf("%s: staff %g, output %g of %g, survey %g of %g", s.Name, staff, w.ShipOutput(s), full, w.SurveyRate(s), rate)
		}
		if _, _, err := w.PlanTrip(s, 1); err != nil {
			t.Errorf("%s does not fly: %v", s.Name, err)
		}
		set(0)
		if s.Flown() || w.SurveyRate(s) != 0 || applyNow(w, MoveShip{Ship: id, Target: 1}) == nil {
			t.Errorf("%s works with nothing to run it", s.Name)
		}
		s.Body = 1
		w.Colonies[0].Facilities[Shipyard] = true
		people := w.Colonies[0].Population()
		for range 10 {
			w.supplyShips()
		}
		if s.Staff() != 1 || s.Crew != s.Stats.Crew {
			t.Errorf("%s: staff %g after ten days in a yard", s.Name, s.Staff())
		}
		if got := people - w.Colonies[0].Population(); got != int64(s.Stats.Crew) {
			t.Errorf("%s: %d people joined the crew, want %d", s.Name, got, s.Stats.Crew)
		}
	}
}

// Ships from saves before the module count was kept count what they need.
func TestAutomationOfOldShips(t *testing.T) {
	s := automated(solarWorld(), 2)
	s.Stats.Automation = 0
	if left, need := s.Automation(); left != need || left == 0 {
		t.Errorf("%d of %d modules", left, need)
	}
}

// An automated ship that loses its last module under way drifts.
func TestAutomationLostDrifts(t *testing.T) {
	w := solarWorld()
	s := automated(w, 2)
	if err := applyNow(w, MoveShip{Ship: s.ID, Target: 1}); err != nil {
		t.Fatal(err)
	}
	w.Time += Hour
	s.AutomationLost = s.Stats.Automation
	if w.moveShips(); s.Trip == nil || !s.Trip.Drift {
		t.Errorf("trip %+v", s.Trip)
	}
}
