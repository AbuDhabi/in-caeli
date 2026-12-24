package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// minFreeWorkers is how many free workers a colony needs before automation
// builds, or asks for, facilities beyond fixes for food and power.
const minFreeWorkers = 1e6 // people

// freeWorkers returns the workers of colony c that its facilities did not
// take at the last production step.
func (w *World) freeWorkers(c *Colony) float64 {
	free, need := float64(c.Population())*w.workShare(c), w.StaffNeed()
	for _, f := range c.Facilities {
		free -= float64(Facilities[f.Type].Workers*int64(f.Count)) * f.Staffed * need
	}
	return free
}

// staffBound reports whether facilities of type t are useless without
// staff, so automatic targets give up the ones a colony cannot staff.
// Housing, defenses, shipyards, spaceports and the like keep their count.
func staffBound(t FacilityType) bool {
	switch t {
	case Farm, SelfContainedFarm, NuclearPlant, SolarPlant, RenewablePlant, Mine, Refinery, Factory, ConstructionYard, ResearchLab, School, Terraformer, FermentationPlant:
		return true
	}
	return false
}

// movable reports whether freighters may move facilities of type t. The
// administrative center is the seat of government and stays, and a hollowed
// asteroid is part of its belt.
func movable(t FacilityType) bool { return t != AdminCenter && !Facilities[t].InBelt }

// autoTargets sets colony c's facility targets, unless the player set
// them: a colony without free workers keeps the facilities of each
// staff-bound row that its staff uses, rounded up; one idle for lack of
// inputs or a full stock stays. A colony with free workers keeps all and
// wants a first construction yard. Either way, habitat modules beyond
// what its people need with headroom are spare, except at a resettlement
// destination, which keeps them for newcomers. See
// docs/design/economy.md#stockpiles-and-logistics.
func (w *World) autoTargets(c *Colony) {
	if c.TargetManual {
		return
	}
	free := w.freeWorkers(c) >= minFreeWorkers
	for i := range c.Facilities {
		f := &c.Facilities[i]
		f.Target = f.Count
		if !free && staffBound(f.Type) && c.usefulStaff(f) == 1 {
			f.Target = int(math.Ceil(float64(f.Count)*f.Staffed - 1e-6)) // any staff keeps a facility
		}
		if f.Type == HabitatModule && c.Migration != MigrationDestination {
			f.Target = min(f.Count, w.habitatsNeeded(c))
		}
	}
	if free && c.Count(ConstructionYard, 0)+c.Count(AutomatedYard, 0) == 0 {
		c.Facilities[c.row(ConstructionYard, 0)].Target = 1
	}
}

// housingHeadroom is how much more housing than people a colony keeps
// habitat modules for; the rest are free to move.
const housingHeadroom = 1.25

// habitatsNeeded returns the habitat modules colony c needs to house its
// people with headroom, beyond its other housing.
func (w *World) habitatsNeeded(c *Colony) int {
	if c.Type == Surface {
		return 0
	}
	modules := float64(c.Count(HabitatModule, 0)) * HabitatCapacity
	natural := c.capacity(w) - modules
	need := float64(c.Population())*housingHeadroom - natural
	return max(0, int(math.Ceil(need/HabitatCapacity)))
}

// row returns the index of c's facility row for t and p, adding an empty
// row if there is none.
func (c *Colony) row(t FacilityType, p Resource) int {
	c.addParts(t, p, 0)
	i, _ := c.findFacility(t, p)
	return i
}

// FacilityRows returns the rows of colony c the player can set targets for:
// its own, and an empty one for each facility it lacks that is unlocked,
// suits its body and can be moved there. They are sorted by type and
// product, so a row stays in place when the colony gets it.
func (w *World) FacilityRows(c *Colony) []Facility {
	rows := slices.Clone(c.Facilities)
	for t := range NumFacilityTypes {
		if !movable(t) || !w.FacilityAvailable(t) {
			continue
		}
		products := Facilities[t].Products
		if len(products) == 0 {
			products = []Resource{0}
		}
		for _, p := range products {
			if _, ok := c.findFacility(t, p); !ok && w.SuitsSite(c, t, p) == nil {
				rows = append(rows, Facility{Type: t, Product: p})
			}
		}
	}
	slices.SortFunc(rows, func(a, b Facility) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.Product, b.Product))
	})
	return rows
}

// surplus returns the whole facilities of row f above its target, in
// hundredths. A partial facility above the target counts too: freighters
// that load less than a whole facility leave one behind, and it does not
// work where it is.
func (f Facility) surplus() int { return max(0, 100*(f.Count-f.Target)+f.Parts) }

// shortfall returns how much colony c lacks of its target for row f, in
// hundredths, counting kits freighters are bringing.
func (w *World) shortfall(c *Colony, f Facility) int {
	return 100*f.Target - (100*f.Count + f.Parts) - w.kitsBound(c.ID, f.Type, f.Product)
}

// kitsBound returns the hundredths of facilities of type t with product p
// that automated freighters are carrying to colony c.
func (w *World) kitsBound(c ColonyID, t FacilityType, p Resource) int {
	n := 0
	for _, s := range w.Ships {
		if s.Task.Kind != TaskDeliver || s.Task.Colony != c {
			continue
		}
		for _, k := range s.Kits {
			if k.Type == t && k.Product == p {
				n += k.Parts
			}
		}
	}
	return n
}

// surplusElsewhere reports whether another of the player's colonies has a
// surplus of facilities of type t with product p, and a freighter could
// move it.
func (w *World) surplusElsewhere(c *Colony, t FacilityType, p Resource) bool {
	if w.Logistics.Mode != Automatic || !movable(t) || !w.hasFreighter() {
		return false
	}
	for i := range w.Colonies {
		o := &w.Colonies[i]
		if o.ID == c.ID || o.Owner != 0 || o.Blockaded {
			continue
		}
		if j, ok := o.findFacility(t, p); ok && o.Facilities[j].surplus() > 0 {
			return true
		}
	}
	return false
}

// hasFreighter reports whether the player has an automatic freighter.
func (w *World) hasFreighter() bool {
	for _, s := range w.Ships {
		if !s.Manual && s.Stats.Cargo > 0 && s.Stats.Colonists == 0 {
			return true
		}
	}
	return false
}

// shipInstead reports whether colony c should get item it by freighter
// instead of building it: one is on its way, or another colony has a
// surplus. An automatic colony then wants one more than it has.
func (w *World) shipInstead(c *Colony, it BuildItem) bool {
	if !movable(it.Type) {
		return false
	}
	bound := w.kitsBound(c.ID, it.Type, it.Product) > 0
	if !bound && !w.surplusElsewhere(c, it.Type, it.Product) {
		return false
	}
	f := &c.Facilities[c.row(it.Type, it.Product)]
	if !c.TargetManual {
		f.Target = max(f.Target, f.Count+1)
	}
	return bound || f.Target > f.Count
}

// shipFacilities moves surplus facilities to colonies short of their
// targets: an idle freighter at a colony with a surplus dismantles it and
// carries it over; without one there, an idle freighter at the capital
// flies to fetch it.
func (w *World) shipFacilities() {
	for di := range w.Colonies {
		d := &w.Colonies[di]
		if d.Owner != 0 || d.Blockaded {
			continue
		}
		for fi := range d.Facilities {
			f := d.Facilities[fi]
			if !movable(f.Type) {
				continue
			}
			need := w.shortfall(d, f)
			for si := range w.Colonies {
				if need <= 0 {
					break
				}
				s := &w.Colonies[si]
				if si != di && s.Owner == 0 && !s.Blockaded {
					need -= w.moveFacilities(s, d, f.Type, f.Product, need)
				}
			}
		}
	}
}

// moveFacilities sends up to want hundredths of colony from's surplus of
// facilities of type t with product p to colony to, and returns how many
// hundredths are on their way or claimed by a freighter fetching them.
func (w *World) moveFacilities(from, to *Colony, t FacilityType, p Resource, want int) int {
	i, ok := from.findFacility(t, p)
	if !ok {
		return 0
	}
	want = min(want, from.Facilities[i].surplus())
	if want <= 0 {
		return 0
	}
	sent := 0
	for k := range w.Ships {
		s := &w.Ships[k]
		if sent >= want {
			break
		}
		if !s.idleFreighter(from.Body) {
			continue
		}
		ready := s.ReadyAt
		for n := min(want-sent, int(100*s.Stats.Cargo/tonne/t.Mass())); n >= 1; n /= 2 {
			if (LoadFacility{Ship: s.ID, Type: t, Product: p, Parts: n}).apply(w) != nil {
				continue
			}
			if (MoveShip{Ship: s.ID, Target: to.Body}).apply(w) == nil {
				s.Task = Task{Kind: TaskDeliver, Colony: to.ID}
				sent += n
				w.event(EventLogistics, to.ID, true, "%s: %s carries %.2f %s from %s", to.Name, s.Name, float64(n)/100, ItemName(t, p), from.Name)
				break
			}
			(LoadFacility{Ship: s.ID, Type: t, Product: p, Parts: -n}).apply(w)
			s.ReadyAt = ready
		}
	}
	if sent > 0 {
		return sent
	}
	if w.fetcherBound(from.ID) {
		return want
	}
	// No freighter there: one idle elsewhere, at the capital first, flies
	// over empty to fetch them.
	capital := w.capital()
	for _, atCapital := range []bool{true, false} {
		for k := range w.Ships {
			s := &w.Ships[k]
			if s.Body == from.Body || (s.Body == capital.Body) != atCapital || !s.idleFreighter(s.Body) {
				continue
			}
			if (MoveShip{Ship: s.ID, Target: from.Body}).apply(w) != nil {
				continue
			}
			s.Task = Task{Kind: TaskFetch, Colony: from.ID}
			w.event(EventLogistics, to.ID, true, "%s: %s goes to fetch %s from %s", to.Name, s.Name, ItemName(t, p), from.Name)
			return want
		}
	}
	return 0
}

// fetcherBound reports whether a freighter is flying to colony c to fetch
// facilities.
func (w *World) fetcherBound(c ColonyID) bool {
	for _, s := range w.Ships {
		if s.Task.Kind == TaskFetch && s.Task.Colony == c {
			return true
		}
	}
	return false
}

// SetTargetMode switches colony Colony's facility targets between
// automatic and manual. Manual starts from the targets automation last set.
type SetTargetMode struct {
	Colony ColonyID
	Manual bool
}

func (c SetTargetMode) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	w.autoTargets(col) // a stale target would make facilities surplus
	col.TargetManual = c.Manual
	return nil
}

// SetFacilityTarget sets how many facilities of Type and Product colony
// Colony wants, and switches its targets to manual.
type SetFacilityTarget struct {
	Colony  ColonyID
	Type    FacilityType
	Product Resource
	Target  int
}

func (c SetFacilityTarget) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Type >= NumFacilityTypes || !c.Type.validProduct(c.Product) || c.Target < 0 {
		return fmt.Errorf("cannot target %d of %d/%d", c.Target, c.Type, c.Product)
	}
	w.autoTargets(col) // the other rows start from automatic targets
	col.Facilities[col.row(c.Type, c.Product)].Target = c.Target
	col.TargetManual = true
	return nil
}
