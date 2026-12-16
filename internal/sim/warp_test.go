package sim

import (
	"math"
	"testing"
)

const wayfarer = 3 // index of the Wayfarer scout in StartingClasses

// twoSystems is solarWorld plus a second Sun-like system 5 ly away, whose
// bodies (a star and one planet) generate on demand.
func twoSystems() *World {
	w := solarWorld()
	sun := StarSummary{Mass: SolarMass, Luminosity: SolarLuminosity}
	w.Systems = []System{
		{ID: 0, Name: "Sol", Star: sun, Generated: true, NumBodies: len(w.Bodies), Visited: true, Detected: true},
		{ID: 1, Name: "Far", X: 5, Star: sun},
	}
	GenerateSystem = func(w *World, id SystemID) []Body {
		return []Body{
			{ID: 0, Name: "Far", Kind: KindStar, Parent: NoBody, Mass: SolarMass},
			{ID: 1, Name: "Far b", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: SolarGM}},
		}
	}
	return w
}

// scout launches a Wayfarer at Earth with full warp fuel.
func scout(w *World) *Ship {
	w.Colonies[0].Stock[Propellant] = 1e5
	w.launch(&w.Colonies[0], &w.Classes[wayfarer], w.Classes[wayfarer].Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.WarpFuel = s.Stats.WarpFuel
	return s
}

func TestWarpLimit(t *testing.T) {
	w := twoSystems()
	w.Systems[1].Star.Mass = 4 * SolarMass
	if got := w.WarpLimit(1); !near(got, 4*AU) {
		t.Errorf("warp limit of 4 solar masses: %g AU", got/AU)
	}
}

func TestFTLTrip(t *testing.T) {
	w := twoSystems()
	s := scout(w)
	fuel := s.WarpFuel
	if err := applyNow(w, SendToSystem{Ship: s.ID, System: 1}); err != nil {
		t.Fatal(err)
	}
	tr := s.Trip
	f := tr.FTL
	if f == nil || !w.Systems[1].Generated || tr.Target != w.Systems[1].FirstBody {
		t.Fatalf("trip %+v", tr)
	}
	if r := math.Hypot(f.Out.ToX, f.Out.ToY); !near(r, w.WarpLimit(0)) {
		t.Errorf("engages at %g AU, want the warp limit", r/AU)
	}
	if got := float64(f.Exit()-f.Engage()) / float64(Day); math.Abs(got-50) > 0.05 {
		t.Errorf("warp takes %g days, want 50", got)
	}
	if r := math.Hypot(f.In.FromX, f.In.FromY); !near(r, w.WarpLimit(1)) || f.In.FromX >= 0 {
		t.Errorf("drops out at (%g, %g) AU, want the warp limit facing the start", f.In.FromX/AU, f.In.FromY/AU)
	}
	if want := warpEngageFuel + 5*warpFuelPerLy; !near(fuel-s.WarpFuel, want) {
		t.Errorf("used %g t of warp fuel, want %g", fuel-s.WarpFuel, want)
	}
	mid := w.ShipPlace(s, (f.Engage()+f.Exit())/2)
	if !mid.Warp || math.Abs(mid.GX-2.5) > 0.01 {
		t.Errorf("halfway place %+v", mid)
	}
	for w.Time < f.Exit()+Hour {
		w.Tick()
	}
	if s.Trip == nil || !w.Systems[1].Visited {
		t.Error("not visited on dropping out of warp, before reaching a body")
	}
	for s.Trip != nil {
		w.Tick()
	}
	if w.SystemOf(s.Body) != 1 || !w.Systems[1].Visited {
		t.Error("did not arrive in the other system")
	}
}

func TestFTLRefused(t *testing.T) {
	w := twoSystems()
	w.EnsureSystem(1)
	far := w.Systems[1].FirstBody
	w.Colonies[0].Stock[Propellant] = 1e5
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	if _, _, err := w.PlanTrip(&w.Ships[0], far); err == nil {
		t.Error("trip to another system without a warp drive")
	}
	s := scout(w)
	s.WarpFuel = 1
	if _, _, err := w.PlanTrip(s, far); err == nil {
		t.Error("trip without enough warp fuel")
	}
	s.WarpFuel, s.Supplies = s.Stats.WarpFuel, 10
	if _, _, err := w.PlanTrip(s, far); err == nil {
		t.Error("trip longer than the supplies")
	}
}

func TestCourseChange(t *testing.T) {
	w := twoSystems()
	s := scout(w)
	applyNow(w, SendToSystem{Ship: s.ID, System: 1})
	for !w.InWarp(s) {
		w.Tick()
	}
	for range 10 * 24 {
		w.Tick()
	}
	// No relay at the capital: the order would take years. Give it one.
	w.Colonies[0].Facilities = append(w.Colonies[0].Facilities, Facility{Type: RelayStation, Count: 1, Staffed: 1})
	before := s.WarpFuel + w.unusedWarpFuel(s)
	if err := w.Apply(MoveShip{Ship: s.ID, Target: 1}); err != nil {
		t.Fatalf("course change with relays: %v", err)
	}
	f := s.Trip.FTL
	if f == nil || f.To != 0 || f.Out.Arrive != w.Time {
		t.Fatalf("new course %+v", f)
	}
	d := math.Hypot(f.FromX, f.FromY)
	if !near(before-s.WarpFuel, d*warpFuelPerLy) {
		t.Errorf("course change used %g t, want %g (no engage cost in warp)", before-s.WarpFuel, d*warpFuelPerLy)
	}

	s.Stats.Relay = false
	if err := w.Apply(MoveShip{Ship: s.ID, Target: 2}); err == nil {
		t.Error("order reached a ship in warp without a relay")
	}
}

func TestInterstellarLag(t *testing.T) {
	w := twoSystems()
	s := scout(w)
	w.EnsureSystem(1)
	s.Body = w.Systems[1].FirstBody + 1
	s.Stats.Relay = false
	got := w.orderLag(MoveShip{Ship: s.ID, Target: w.Systems[1].FirstBody})
	if want := lightTime(5 * LightYear); got != want {
		t.Errorf("lag %v, want %v", got, want)
	}
}

func TestObserve(t *testing.T) {
	w := twoSystems()
	w.Systems[1].X = 2000
	w.Systems[1].Star.Luminosity = SolarLuminosity
	w.observe()
	// 1 L☉ at 2000 ly is 2.5e-7 L☉/ly², below the starting 1e-6.
	if w.Systems[1].Detected {
		t.Error("detected too far")
	}
	w.Research.Known[TechSurveyTelescopes] = true
	w.observe()
	if !w.Systems[1].Detected {
		t.Error("sensor technology does not raise the sensitivity")
	}

	w = twoSystems()
	w.Systems[1].Companion = &StarSummary{Mass: SolarMass}
	w.Systems[1].Separation = 20 * AU // 20 AU at 5 ly is 6e-5 rad
	w.observe()
	if !w.Systems[1].Resolved {
		t.Error("wide binary not resolved")
	}
	w.Systems[1].Separation, w.Systems[1].Resolved = 0.1*AU, false // 3e-7 rad
	w.observe()
	if w.Systems[1].Resolved {
		t.Error("close binary resolved")
	}
	s := scout(w)
	s.Body = 0
	w.Systems[0].X = 4.999 // the scout's system, 0.001 ly away
	w.observe()
	if !w.Systems[1].Resolved {
		t.Error("close binary not resolved from nearby")
	}
}

func TestInterstellarLogistics(t *testing.T) {
	w := twoSystems()
	w.Logistics.Mode = Automatic
	w.Colonies[0].Stock[Propellant] = 1e5
	w.EnsureSystem(1)
	const exodus, drover = 5, 4
	w.launch(&w.Colonies[0], &w.Classes[exodus], w.Classes[exodus].Stats())
	ark := &w.Ships[len(w.Ships)-1]
	ark.Body = w.Systems[1].FirstBody + 1
	if err := applyNow(w, FoundColony{Ship: ark.ID}); err != nil {
		t.Fatal(err)
	}
	w.launch(&w.Colonies[0], &w.Classes[drover], w.Classes[drover].Stats())
	f := &w.Ships[len(w.Ships)-1]
	f.WarpFuel = f.Stats.WarpFuel
	runDays(w, 1)
	if f.Task.Kind != TaskDeliver || f.Trip == nil || f.Trip.FTL == nil {
		t.Fatalf("FTL freighter not sent: %+v", f.Task)
	}
	before := w.Colonies[1].Stock.Total()
	arrive := f.Trip.Arrive
	for w.Time < arrive+Day {
		w.Tick()
	}
	if got := w.Colonies[1].Stock.Total(); got <= before {
		t.Errorf("colony stock %g, was %g", got, before)
	}
}
