package sim

import (
	"testing"
)

// subjectWorld is solarWorld with a colony of humans on Mars, and one of ours of
// the Farfolk beside the humans on Earth. They like it as cold as Mars is.
func subjectWorld(t *testing.T) (w *World, theirs *Colony) {
	t.Helper()
	w = marsColony(t)
	w.Polities = []Polity{{ID: 1, Name: "Far Realm", Level: 6, Home: NoBody, Info: 1, Contact: Contacted, Species: Species{Name: "Farfolk",
		Psych: [NumPsych]int{Hierarchy: 1, Risk: 1}, Needs: Needs{Gravity: 0.5, Temperature: 260, Pressure: 0.5}}}}
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Earth (Farfolk)", Body: 1, Species: 1, Stability: 80, Loyalty: 80, Natives: 1,
		Infrastructure: 1e9, Pops: []Pop{{Species: "Farfolk", Size: 1e9}}})
	theirs = &w.Colonies[2]
	theirs.Facilities[Shipyard] = true
	w.startJobs(theirs)
	return w, theirs
}

// built launches a ship of class cl at colony c and puts it at body b.
func built(w *World, c *Colony, cl *ShipClass, b BodyID) ShipID {
	w.launch(c, cl, cl.Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = b
	return s.ID
}

func arkClass(w *World) *ShipClass {
	for i := range w.Classes {
		if st := w.Classes[i].Stats(); st.Colonists > 0 && !st.Automated {
			return &w.Classes[i]
		}
	}
	panic("no colony ship")
}

// Ships built by another species carry its people, who found and join colonies
// of their own.
func TestSubjectShips(t *testing.T) {
	w, theirs := subjectWorld(t)
	id := built(w, theirs, arkClass(w), 2)
	s := w.Ship(id)
	if s.Species != 1 || s.Settlers != 1 || s.Crew == 0 || s.Colonists == 0 {
		t.Fatalf("crew %d of %d, colonists %d of %d", s.Crew, s.Species, s.Colonists, s.Settlers)
	}
	if applyNow(w, Settle{Ship: id, Colony: 1}) == nil {
		t.Error("they joined a colony of humans")
	}
	if applyNow(w, LoadColonists{Ship: id, Colony: 1}) == nil {
		t.Error("humans went aboard with them")
	}
	people := s.Colonists + int64(s.Crew)
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c := &w.Colonies[3]
	if c.Name != "Mars (Farfolk)" || c.Species != 1 || c.Population() != people || c.Pops[0].Species != "Farfolk" || w.Colonies[1].Species != 0 {
		t.Fatalf("founded %+v", c)
	}
	if partLoyal(w, c, "ruled by another species") >= 0 || partLoyal(w, c, "no humans on their world") != 0 {
		t.Error("wrong loyalty of a colony that was not conquered")
	}
	w.Colonies[1].Pops = nil
	if partLoyal(w, c, "no humans on their world") != 0 {
		t.Error("colonists of ours count as conquered")
	}
	id = built(w, &w.Colonies[2], arkClass(w), 2)
	if applyNow(w, FoundColony{Ship: id}) == nil {
		t.Error("a second colony of theirs on one world")
	}
	if err := applyNow(w, Settle{Ship: id, Colony: 1}); err == nil {
		t.Error("a second colony of theirs on one world, in an empty one of humans")
	}
}

// An empty habitat is for the first who come, and open again once they are gone.
func TestEmptyHabitat(t *testing.T) {
	w, theirs := subjectWorld(t)
	w.addHabitat(RotatingHabitat, 1, "Earth")
	h := &w.Colonies[3]
	name := h.Name
	theirs = &w.Colonies[2]
	theirs.Migration, h.Migration = MigrationSource, MigrationDestination
	if !w.canTake(h, 1000, 0) || !w.canTake(h, 1000, 1) {
		t.Fatal("it takes only one species")
	}
	w.migrate()
	if h.Species != 1 || h.Population() == 0 || h.Name != name || theirs.Population() == 1e9 {
		t.Fatalf("%d of species %d in %s", h.Population(), h.Species, h.Name)
	}
	if w.canTake(h, 1, 0) {
		t.Error("it takes humans, too")
	}
	h.kill(h.Population())
	outrage := h.Outrage
	w.groundStep()
	if h.Gone() || h.Species != 0 || h.Settled || h.Outrage != outrage || !w.canTake(h, 1, 0) {
		t.Errorf("not open to others: %+v", h)
	}
}

// Liners take each species only where it is welcome.
func TestSubjectLiners(t *testing.T) {
	w, mars, _ := resettleWorld()
	w2, _ := subjectWorld(t)
	w.Polities = w2.Polities
	theirs := w2.Colonies[2]
	w.Colonies = append(w.Colonies, theirs)
	mars = &w.Colonies[1]
	w.Colonies[0].Migration = NoMigration
	w.Colonies[2].Migration = MigrationSource
	w.Resettlement.Mode = Automatic
	w.resettlement(false)
	s := &w.Ships[len(w.Ships)-1]
	if s.Trip != nil || s.Colonists != 0 {
		t.Fatal("a liner set out with them for a colony of humans")
	}
	mars.Pops = nil
	w.resettlement(false)
	if s.Trip == nil || s.Settlers != 1 || s.Colonists == 0 {
		t.Fatalf("nobody goes to an empty colony: %d of species %d", s.Colonists, s.Settlers)
	}
	mars.addPeople(1000) // humans came first
	s.Body, s.Trip = mars.Body, nil
	w.resettlement(false)
	if s.Task.Kind == TaskResettle && s.Trip == nil || mars.Population() != 1000 {
		t.Error("they wait forever or joined the humans")
	}
}

// Their home world suits a species best, and terraforming is for the species
// with the most people on a world.
func TestNeeds(t *testing.T) {
	w, theirs := subjectWorld(t)
	w.Colonies[1].Facilities[Processor] = true
	mars := &w.Bodies[2]
	mars.Pressure, mars.Oxygen, mars.Temperature = 0.5*StandardAtmosphere, 1, 260
	if h, a := w.HabitabilityFor(0, mars), w.HabitabilityFor(1, mars); h >= a || a < 25 {
		t.Errorf("habitability %d for humans, %d for them", h, a)
	}
	c := &w.Colonies[1]
	if w.AirGoal(c, AirPressure) != 1 {
		t.Error("terraforming is not for humans")
	}
	w.Colonies = append(w.Colonies, Colony{ID: 3, Body: 2, Species: 1, Pops: []Pop{{Species: "Farfolk", Size: 1e6}}})
	c = &w.Colonies[1]
	if w.AirGoal(c, AirPressure) != 0.5 || w.AirGoal(&w.Colonies[3], AirPressure) != 0.5 {
		t.Error("terraforming is not for most of the people there")
	}
	if cold := w.atTargets(c, w.worldNeeds(c)).Temperature; cold >= idealTemp-10 {
		t.Errorf("the world would have %g K", cold)
	}
	p := &w.Polities[0]
	p.Home, p.Species.Needs = theirs.Body, Needs{}
	if w.speciesNeeds(1) != Humans {
		t.Error("unknown needs are not those of humans")
	}
	w.settleAll()
	earth := &w.Bodies[1]
	if p.Species.Needs != (Needs{earth.Gravity(), earth.Temperature, earth.atm()}) {
		t.Errorf("needs %+v", p.Species.Needs)
	}
	earth.Temperature += 40
	if w.HabitabilityFor(1, earth) > 50 {
		t.Error("a change of their home world does them no harm")
	}
}

// Soldiers fight as their species does, wherever they are, and go back to
// their own people.
func TestSubjectSoldiers(t *testing.T) {
	w, theirs := subjectWorld(t)
	if err := applyNow(w, Mobilize{Colony: 2, Army: true}); err != nil {
		t.Fatal(err)
	}
	if !near(w.Prowess(1), 1.25*1.1) || w.Prowess(0) != 1 {
		t.Fatalf("prowess %g", w.Prowess(1))
	}
	mars := &w.Colonies[1]
	theirs.Army, theirs.Training = ArmySize, nil
	before := w.garrison(mars)
	mars.force(UnitArmy).add(theirs.force(UnitArmy).take(ArmySize))
	if got, want := w.garrison(mars)-before, 1.375*armyStrength*ArmySize*w.fort(mars); !near(got, want) {
		t.Errorf("an army of theirs adds %g, want %g", got, want)
	}
	mars.force(UnitArmy).add([]Origin{{0, ArmySize}})
	if !near(w.Skill(mars, UnitArmy), (1+1.375)/2) {
		t.Errorf("a mixed force fights ×%g", w.Skill(mars, UnitArmy))
	}
	mars.force(UnitArmy).take(ArmySize)
	mars.force(UnitArmy).set([]Origin{{1, 0}, {2, ArmySize}})
	humans, others := mars.Population(), theirs.Population()
	if err := applyNow(w, Demobilize{Colony: 1, Army: true}); err != nil {
		t.Fatal(err)
	}
	if mars.Population() != humans || theirs.Population() != others+ArmySize || theirs.ArmyReserve != ArmySize {
		t.Errorf("%d humans more, %d of them", mars.Population()-humans, theirs.Population()-others)
	}
}
