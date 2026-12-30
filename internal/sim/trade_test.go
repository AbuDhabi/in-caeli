package sim

import (
	"math"
	"testing"
)

// tradeWorld has the home world, a colony of a million on Mars and an empty
// freighter without crew at home.
func tradeWorld() (w *World, home, mars *Colony, s *Ship) {
	w, home, mars = societyWorld()
	w.Bodies[2].Orbit.MeanAnomaly0 = 0 // Mars near Earth
	cl := fitted(w, Part{CompThermalRocket, 6}, Part{CompTank, 80}, Part{CompCargo, 10}, Part{CompAutomation, 1}, Part{CompReactor, 1})
	w.launch(home, &cl, cl.Stats())
	w.TradeAuto.Mode = Automatic
	return w, home, mars, &w.Ships[0]
}

// Goods from elsewhere double the output of a worker a ton, in every job, and
// last a hundred days (human).
func TestGoodsBoost(t *testing.T) {
	w, _, mars, _ := tradeWorld()
	workers := w.Workers(mars)
	var plain [NumJobs]float64
	for j := range NumJobs {
		plain[j] = w.output(mars, j)
	}
	life, auto := w.JobNeed(mars, JobLifeSupport), w.AutoTarget(mars)
	for _, tt := range []struct{ goods, boost float64 }{{0, 0}, {workers / 4, 0.25}, {workers, 1}, {2 * workers, 1}} {
		mars.Foreign = tt.goods
		for j := range NumJobs {
			if got := w.output(mars, j); !near(got, plain[j]*(1+tt.boost)) {
				t.Errorf("%g t: output of %v ×%g", tt.goods, j, got/plain[j])
			}
		}
		if got := w.JobNeed(mars, JobLifeSupport); !near(got, life/(1+tt.boost)) {
			t.Errorf("%g t: life support need %g, was %g", tt.goods, got, life)
		}
		// Nobody plans with them for life support.
		if got := w.AutoTarget(mars); !near(got[JobLifeSupport], auto[JobLifeSupport]) || !near(w.needs(mars)[JobLifeSupport], life) {
			t.Errorf("%g t: life support target %g, was %g", tt.goods, got[JobLifeSupport], auto[JobLifeSupport])
		}
	}
	// A ton works for 100 worker-days, however many are in store.
	for _, goods := range []float64{workers / 2, 2 * workers} {
		mars.Foreign = goods
		doubled := w.GoodsBoost(mars) * workers
		if w.goodsStep(mars); math.Abs(goods-mars.Foreign-doubled/100) > 1e-6*goods {
			t.Errorf("%g t: %g used for %g workers", goods, goods-mars.Foreign, doubled)
		}
	}
}

// Goods are made in proportion to the workers and stored up to a ton per
// inhabitant (human).
func TestGoodsMade(t *testing.T) {
	w, home, mars, _ := tradeWorld()
	mars.Goods, mars.Foreign = 0, 0
	if a, b := w.GoodsMade(home)/w.Workers(home), w.GoodsMade(mars)/w.Workers(mars); !near(a, 0.01) || !near(b, 0.01) {
		t.Errorf("%g and %g t a worker", a, b)
	}
	if w.goodsStep(mars); !near(mars.Goods, w.GoodsMade(mars)) {
		t.Errorf("%g t after a day", mars.Goods)
	}
	mars.Goods, mars.Foreign = 2e6, 2e6
	if w.goodsStep(mars); mars.Goods != 1e6 || mars.Foreign != 1e6 {
		t.Errorf("stores of %g and %g t for a million people", mars.Goods, mars.Foreign)
	}
	full := w.GoodsMade(mars)
	mars.Unrest = Riots
	if got := w.GoodsMade(mars); !near(got, full*unrestOutput[Riots]) {
		t.Errorf("%g t during riots, %g before", got, full)
	}
	mars.Type, mars.Body = StandardHabitat, 0
	if w.GoodsMade(mars) != 0 {
		t.Error("a habitat in open space makes goods")
	}
	mars.Pops = nil
	if w.goodsStep(mars); mars.Goods != 0 || mars.Foreign != 0 || w.GoodsBoost(mars) != 0 {
		t.Error("goods in an empty colony")
	}
}

// Two colonies of ours on one world, of humans and of another species, give each
// other what they need of goods (human), and keep the rest for export.
func TestExchangeGoods(t *testing.T) {
	w, _, mars, _ := tradeWorld()
	w.Polities = append(w.Polities, Polity{ID: 1, Name: "Martians", Level: 5, Species: Species{Name: "Martian"}})
	mars.Goods, mars.Foreign = 1e5, 0
	w.Colonies = append(w.Colonies, Colony{ID: 2, Body: mars.Body, Type: Surface, Species: 1, Owner: 1, Goods: 1e6, Pops: []Pop{{Species: "Martian", Size: 5e6}}},
		Colony{ID: 3, Body: mars.Body, Type: StandardHabitat, Goods: 1e6, Pops: []Pop{{Species: "human", Size: 1e6}}})
	mars, alien, habitat := &w.Colonies[1], &w.Colonies[2], &w.Colonies[3]
	if w.exchangeGoods(); w.GoodsPartner(mars) != nil || w.GoodsPartner(alien) != nil || mars.Goods != 1e5 || alien.Goods != 1e6 {
		t.Error("exchange with a world that is not ours")
	}
	alien.Owner = 0
	if w.GoodsPartner(mars) != alien || w.GoodsPartner(alien) != mars || w.GoodsPartner(habitat) != nil {
		t.Error("wrong partners")
	}
	w.exchangeGoods()
	if n := w.Workers(mars); !near(mars.Foreign, n) || !near(alien.Goods, 1e6-n) || w.GoodsBoost(mars) != 1 {
		t.Errorf("Mars has %g t of foreign goods, wants %g; %g left", mars.Foreign, n, alien.Goods)
	}
	if alien.Foreign != 1e5 || mars.Goods != 0 { // all there is
		t.Errorf("the aliens have %g t of foreign goods, %g left on Mars", alien.Foreign, mars.Goods)
	}
	if habitat.Goods != 1e6 || habitat.Foreign != 0 {
		t.Error("the habitat took part")
	}
	// More than enough from elsewhere: nothing moves.
	mars.Foreign = 9e5
	before := alien.Goods
	if w.exchangeGoods(); alien.Goods != before || mars.Foreign != 9e5 {
		t.Error("goods moved to a world that has enough")
	}
	// It goes on by itself, day by day.
	mars.Foreign, alien.Foreign = 0, 0
	runDays(w, 1)
	if mars, alien := &w.Colonies[1], &w.Colonies[2]; mars.Foreign == 0 || alien.Foreign == 0 {
		t.Errorf("after a day %g and %g t", mars.Foreign, alien.Foreign)
	}
}

func TestCargo(t *testing.T) {
	w, home, mars, s := tradeWorld()
	load, unload := LoadGoods{Ship: s.ID}, UnloadGoods{Ship: s.ID, Colony: mars.ID}
	if applyNow(w, load) == nil || applyNow(w, UnloadGoods{Ship: s.ID}) == nil {
		t.Error("moved goods that are not there")
	}
	_, fast := w.drive(s)
	home.Goods = 14000
	if err := applyNow(w, load); err != nil || s.Cargo != 10000 || s.CargoFrom != w.Home || home.Goods != 4000 {
		t.Fatalf("%g t loaded, %g left: %v", s.Cargo, home.Goods, err)
	}
	if _, slow := w.drive(s); slow >= fast || w.carried(s) != 1e7 {
		t.Errorf("delta-v %g with cargo, %g without", slow, fast)
	}
	if applyNow(w, load) == nil || applyNow(w, unload) == nil {
		t.Error("loaded a full ship, or unloaded at another body")
	}
	s.Body = mars.Body
	mars.Goods, mars.Foreign = 5000, 994000
	if err := applyNow(w, unload); err != nil || s.Cargo != 4000 || mars.Foreign != 1e6 || mars.Goods != 5000 {
		t.Errorf("%g t still aboard, %g on Mars: %v", s.Cargo, mars.Foreign, err)
	}
	if applyNow(w, unload) == nil || applyNow(w, LoadGoods{Ship: s.ID, Colony: mars.ID}) == nil {
		t.Error("unloaded into a full store, or mixed goods of two worlds")
	}
	// Back where they were made they are its own again.
	s.Body = w.Home
	if err := applyNow(w, UnloadGoods{Ship: s.ID}); err != nil || home.Goods != 8000 || home.Foreign != 0 || s.Cargo != 0 {
		t.Errorf("home has %g and %g t: %v", home.Goods, home.Foreign, err)
	}
	s.Stats.Cargo = 0
	if applyNow(w, load) == nil {
		t.Error("loaded a ship without holds")
	}
}

func TestTradeAutomation(t *testing.T) {
	w, home, mars, s := tradeWorld()
	w.tradeAutomation(false)
	if s.Trip != nil {
		t.Error("left without anything to trade")
	}
	home.Goods = 1e6
	if w.tradeAutomation(false); s.Trip != nil {
		t.Error("looked again at once")
	}
	w.TradeAuto.Mode = Advised
	w.tradeAutomation(false)
	if p := w.TradeAuto.Proposals; len(p) != 1 || p[0].Target != mars.Body || s.Trip != nil || s.Cargo != 0 {
		t.Fatalf("advised: %v, %g t aboard", p, s.Cargo)
	}
	if applyNow(w, AcceptTrade{}); s.Trip == nil || s.Cargo != 10000 || s.Task != (Task{Kind: TaskTrade, Colony: mars.ID}) || w.TradeAuto.Mode != Advised {
		t.Fatalf("accepted: %g t aboard, task %v", s.Cargo, s.Task)
	}
	w.TradeAuto.Mode = Automatic
	if coming, _ := w.underWay(mars.ID); coming != 10000 {
		t.Errorf("%g t on their way", coming)
	}
	// It unloads there and takes what Mars makes, but not to the home world,
	// where so little makes no difference.
	mars.Goods = 1e5
	s.Trip, s.Body, s.Propellant = nil, mars.Body, s.Stats.Propellant
	w.tradeAutomation(false)
	if mars.Foreign != 10000 || s.Cargo != 0 {
		t.Errorf("%g t unloaded, %g aboard", mars.Foreign, s.Cargo)
	}
	// Mars wants more: back home for them.
	if s.Trip == nil || s.Trip.Target != w.Home || s.Task != (Task{Kind: TaskTrade, Colony: home.ID}) {
		t.Errorf("trip %+v, task %v", s.Trip, s.Task)
	}
	if _, claimed := w.underWay(home.ID); claimed != 10000 {
		t.Errorf("%g t claimed", claimed)
	}

	for _, tt := range []struct {
		name string
		edit func()
	}{
		{"Mars is full", func() { mars.Foreign = 999500 }},
		{"enough is coming", func() {
			other := *s
			other.ID, other.Cargo, other.Task = 2, 1e6, Task{Kind: TaskTrade, Colony: mars.ID}
			w.Ships = append(w.Ships, other)
			s = &w.Ships[0]
		}},
		{"blockade", func() { mars.Blockaded = true }},
		{"manual ship", func() { s.Manual = true }},
		{"manual mode", func() { w.TradeAuto.Mode = Manual }},
		{"too few goods", func() { home.Goods = 4000 }},
		{"a hungry crew", func() { s.Crew, s.Supplies, s.Stats.Supplies = 10, 100, 100 }},
	} {
		w, home, mars, s = tradeWorld()
		home.Goods = 1e6
		tt.edit()
		if w.tradeAutomation(false); s.Trip != nil || s.Cargo != 0 {
			t.Errorf("%s: left with %g t", tt.name, s.Cargo)
		}
	}
}

// Of two worlds the smaller gets the goods first, unless it has plenty.
func TestTradeMarket(t *testing.T) {
	for _, tt := range []struct {
		name    string
		foreign float64 // of the smaller, share of its store
		want    BodyID
	}{{"both empty", 0, 3}, {"the smaller nearly full", 0.95, 2}} {
		w, _, mars, s := tradeWorld()
		w.Bodies = append(w.Bodies, w.Bodies[2])
		w.Bodies[3].ID, w.Bodies[3].Name = 3, "Twin"
		twin := *mars
		twin.ID, twin.Body, twin.Pops = 2, 3, []Pop{{Species: "human", Size: 2e5}}
		twin.Foreign = tt.foreign * 2e5
		w.Colonies = append(w.Colonies, twin)
		w.Colonies[0].Goods = 1e6
		if w.tradeAutomation(false); s.TripTarget() != tt.want {
			t.Errorf("%s: goes to body %d, want %d", tt.name, s.TripTarget(), tt.want)
		}
	}
}

// An empty freighter does not fly to goods that it cannot bring to anyone.
func TestTradeNoMarket(t *testing.T) {
	for _, reach := range []bool{true, false} {
		w, _, mars, s := tradeWorld()
		w.Bodies = append(w.Bodies, w.Bodies[2])
		w.Bodies[3].ID, w.Bodies[3].Name = 3, "Twin"
		twin := *mars
		twin.ID, twin.Body, twin.Goods = 2, 3, 0
		w.Colonies = append(w.Colonies, twin)
		w.Colonies[1].Goods = 1e5
		w.Colonies[1].Blockaded = false
		w.Colonies[2].Blockaded = !reach
		if w.tradeAutomation(false); (s.Trip != nil) != reach {
			t.Errorf("market open %v: trip %+v", reach, s.Trip)
		}
	}
}
