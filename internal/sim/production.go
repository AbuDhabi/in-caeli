package sim

import (
	"cmp"
	"math"
	"slices"
)

// Population rates per year.
const (
	birthRate   = 0.03  // at zero crowding; falls to 0 at capacity
	deathRate   = 0.008 // with all food needs met
	famineDeath = 0.5   // extra deaths at zero food
)

// staff assigns workers to facilities by their weights. Each facility
// that uses power also takes the power plant workers that power it, so a
// short colony runs whole facilities instead of staffing a farm with no
// power to run it. Facilities with a weight share the workers: each is
// staffed to a share proportional to its weight, up to what it can use
// (usefulStaff), and what a capped facility cannot use goes to the others.
// Facilities of weight 0 then take what is left, in table order, and power
// plants take any workers left after that. Facilities without staff of
// their own come first, unless their weight is 0: they only need the
// workers of the plants that power them.
//
// If the plants cannot power everything staffed, each facility takes its
// share rho of the plant workers it needs. rho is found by iteration from
// the share at full staff: a larger share staffs fewer facilities, which
// need less power, until the plants power what is staffed.
func (c *Colony) staff(share, capacity float64) { // capacity: MW the plants make at full staff
	workers := float64(c.Population()) * share
	plantFree := 0.0
	for _, f := range c.Facilities {
		if f.Type.IsPower() {
			plantFree += float64(Facilities[f.Type].Workers * int64(f.Count))
		}
	}
	// Power plant workers each facility takes at full staff. Every plant
	// is staffed to the same share, so a MW takes the colony's plant
	// workers over its capacity, that of automated plants included.
	perMW := float64(Facilities[NuclearPlant].Workers) / PowerOutput // workers per MW without plants
	if capacity > 0 {
		perMW = plantFree / capacity
	}
	pw := make([]float64, len(c.Facilities))
	pwSum := 0.0
	for i, f := range c.Facilities {
		if !f.Type.IsPower() {
			pw[i] = Facilities[f.Type].Power * float64(f.Count) * perMW
			pwSum += pw[i]
		}
	}
	rho := 1.0
	if pwSum > plantFree {
		rho = plantFree / pwSum
	}
	for range 30 {
		c.staffShare(workers, rho, pw, plantFree)
		need := 0.0
		for i, f := range c.Facilities {
			need += f.Staffed * pw[i]
		}
		next := 1.0
		if need > plantFree {
			next = plantFree / need
		}
		if next-rho < 1e-4 {
			break
		}
		rho = next
	}
}

// staffShare staffs c's facilities from workers, each taking share rho of
// the power plant workers pw it needs at full staff.
func (c *Colony) staffShare(workers, rho float64, pw []float64, plantFree float64) {
	type row struct {
		i       int
		d, u, w float64 // workers at full staff, staffing cap, weight
	}
	var weighted, rest []row
	powerStaff := 0.0
	left := workers
	for i := range c.Facilities {
		f := &c.Facilities[i]
		if f.Type.IsPower() {
			continue
		}
		r := row{i, float64(Facilities[f.Type].Workers*int64(f.Count)) + rho*pw[i], c.usefulStaff(f), f.Weight}
		switch {
		case r.d == 0:
			f.Staffed = r.u
		case r.w > 0 && Facilities[f.Type].Workers == 0:
			f.Staffed = max(0, min(r.u, left/r.d))
			left -= f.Staffed * r.d
			powerStaff += f.Staffed * rho * pw[i]
		case r.w > 0:
			weighted = append(weighted, r)
		default:
			rest = append(rest, r)
		}
	}
	// Water filling: raise k until the shares k·weight, each capped, use
	// all the workers. Rows reach their caps in order of cap over weight.
	slices.SortFunc(weighted, func(a, b row) int {
		return cmp.Compare(a.u/a.w, b.u/b.w)
	})
	wsum := 0.0
	for _, r := range weighted {
		wsum += r.w * r.d
	}
	for n, r := range weighted {
		f := &c.Facilities[r.i]
		// If every row from here took k·w with k = r.u/r.w, would the
		// workers last? Then this row is capped; else all share k.
		k := left / wsum
		if r.u/r.w <= k {
			f.Staffed = r.u
		} else {
			for _, q := range weighted[n:] {
				c.Facilities[q.i].Staffed = k * q.w
			}
			left = 0
			for _, q := range weighted[n:] {
				powerStaff += c.Facilities[q.i].Staffed * rho * pw[q.i]
			}
			break
		}
		left -= f.Staffed * r.d
		wsum -= r.w * r.d
		powerStaff += f.Staffed * rho * pw[r.i]
	}
	for _, r := range rest {
		f := &c.Facilities[r.i]
		f.Staffed = max(0, min(r.u, left/r.d))
		left -= f.Staffed * r.d
		powerStaff += f.Staffed * rho * pw[r.i]
	}
	for i := range c.Facilities {
		if f := &c.Facilities[i]; f.Type.IsPower() {
			f.Staffed = 1
			if Facilities[f.Type].Workers > 0 {
				f.Staffed = min(1, (powerStaff+max(0, left))/plantFree)
			}
		}
	}
}

// Automatic staffing weights.
const (
	weightFood    = 100 // farms: people eat first
	weightGoods   = 5   // consumer goods factories: people's needs
	weightShort   = 4   // facilities making something the colony ran short of
	weightStocked = 0.5 // making something with stockedDays of output or use in stock
	DefaultWeight = 1.0 // everything else, and new facilities
)

// autoWeights sets the staffing weight of each of c's facilities from
// yesterday's shortages (short), use and output: food, then consumer
// goods, then whatever ran short come first; products with stockedDays of
// the larger of use and output in stock come last. Comparing with output
// too keeps a product used only now and then from flipping each day.
func (c *Colony) autoWeights(short [NumResources]bool, used, made Stockpile) {
	for i := range c.Facilities {
		f := &c.Facilities[i]
		w := DefaultWeight
		if f.Type.IsPower() {
			continue // staffed for the power others use
		}
		hasProduct := len(Facilities[f.Type].Products) > 0 || f.Type.IsMine()
		switch {
		case hasProduct && f.Product == Food:
			w = weightFood
		case hasProduct && f.Product == ConsumerGoods:
			w = weightGoods
		case hasProduct && short[f.Product]:
			w = weightShort
		case hasProduct && c.Stock[f.Product] > 0 && c.Stock[f.Product] >= stockedDays*max(used[f.Product], made[f.Product]):
			w = weightStocked
		}
		f.Weight = w
	}
}

// Staffing caps for goods people use.
const (
	stockedDays = 90  // days of use in stock above which output is capped
	useMargin   = 1.1 // capped output is this times daily use
)

// usefulStaff caps the staffing of facility f: 0 when it is closed because
// of an uprising, a farm lacks a habitable body or an input is out of stock; for food and consumer goods, what colony c's people use, with a
// margin, when c has stockedDays of it; else 1.
func (c *Colony) usefulStaff(f *Facility) float64 {
	if u := c.Uprising; u != nil && u.Shutdown && f.Type.manned() == u.Source {
		return 0
	}
	if c.Barren && f.Type == Farm {
		return 0
	}
	rec, ok := Facilities[f.Type].Recipes[f.Product]
	if !ok || f.Count == 0 {
		return 1
	}
	for _, in := range rec.Inputs {
		if c.Stock[in.Resource] <= 0 {
			return 0
		}
	}
	use := 0.0
	switch f.Product {
	case Food:
		use = FoodPerPerson * float64(c.Population())
	case ConsumerGoods:
		use = c.goodsUse()
	default:
		return 1
	}
	if c.Stock[f.Product] < stockedDays*use {
		return 1
	}
	return min(1, useMargin*use/(rec.Output*float64(f.Count)))
}

// powerFactor is the share of power demand that supply covers, 0 to 1.
func (c *Colony) powerFactor() float64 {
	if c.PowerDemand <= c.PowerSupply {
		return 1
	}
	return c.PowerSupply / c.PowerDemand
}

// produce runs the daily production step for colony c: power balance,
// facility output, then consumption by people.
func (w *World) produce(c *Colony) {
	old := c.Short
	c.Barren = w.Bodies[c.Body].Habitability == 0
	if !c.StaffManual {
		c.autoWeights(old, c.Consumed, c.Produced)
	}
	c.Short = [NumResources]bool{}
	c.Produced, c.Consumed, c.Spent = Stockpile{}, Stockpile{}, Stockpile{}
	c.ResearchPoints = 0
	c.GoodsChange = w.Modifier(ModGoodsUse) - 1
	// Workers who do more, or facilities that use less power, are as good
	// as more workers or more capacity.
	capacity, _ := w.powerCapacity(c)
	use := w.Modifier(ModPowerUse)
	c.staff(w.workShare(c)/w.StaffNeed(), capacity/use)

	c.PowerDemand = 0
	for _, f := range c.Facilities {
		if !f.Type.IsPower() {
			c.PowerDemand += Facilities[f.Type].Power * use * float64(f.Count) * f.Staffed
		}
	}
	supply, nuclear := w.powerMade(c, true)
	c.PowerSupply = supply
	w.burnFission(c, nuclear)
	pf := c.powerFactor()

	// Goods for queued construction that is not paid yet are reserved:
	// facilities may not use them, or a factory could starve the queue of
	// the components it needs to build more factories.
	reserve := c.queueReserve()

	body := &w.Bodies[c.Body]
	for _, f := range c.Facilities {
		scale := float64(f.Count) * f.Staffed * c.outputFactor()
		if Facilities[f.Type].Power > 0 {
			scale *= pf
		}
		if c.Owner == 0 {
			// Disloyal factions work less in the facilities they run.
			switch f.Type {
			case Factory, Refinery:
				scale *= w.LoyaltyOutput(Industrialists)
			case ResearchLab:
				scale *= w.LoyaltyOutput(Scientists)
			}
		}
		switch f.Type.manned() {
		case Mine:
			if !w.Minable(c, f.Product) {
				scale = 0
			}
			c.mine(body, f.Product, scale*w.Modifier(ModMining)*w.charterFactor(c))
			continue
		case ResearchLab:
			c.ResearchPoints += LabPoints * scale
			continue
		case School:
			c.ResearchPoints += w.SchoolPoints() * scale
			continue
		case Terraformer:
			if c.Owner == 0 {
				w.terraformWork(c, scale, reserve)
			}
			continue
		}
		rec, ok := Facilities[f.Type].Recipes[f.Product]
		if !ok {
			continue
		}
		if scale == 0 {
			// Unstaffed for want of an input: still a shortage, so
			// automation builds what supplies it.
			for _, in := range rec.Inputs {
				if f.Count > 0 && c.Stock[in.Resource] <= 0 {
					c.Short[in.Resource] = true
				}
			}
			continue
		}
		s := 1.0
		for _, in := range rec.Inputs {
			if have := max(0, c.Stock[in.Resource]-reserve[in.Resource]); have < in.Tonnes*scale {
				s = min(s, have/(in.Tonnes*scale))
				c.Short[in.Resource] = true
			}
		}
		for _, in := range rec.Inputs {
			c.Consumed[in.Resource] += c.Stock.Take(in.Resource, in.Tonnes*scale*s)
		}
		out := rec.Output * scale * s
		if f.Product == Food {
			out *= w.Modifier(ModFarming)
			if w.symbiotic(c) {
				out *= symbiontFood
			}
			if w.Time < c.FoodCutUntil && f.Type != ONeillCylinder && f.Type != FermentationPlant && f.Type != SelfContainedFarm { // these need no open sky
				out *= volcanicFood
			}
		} else {
			out *= w.Modifier(ModIndustry) * w.charterFactor(c)
			if f.Product == ConsumerGoods && w.policyOn(PolicyFiveYearPlans) {
				out *= planGoods
			}
		}
		c.Stock.Add(f.Product, out)
		c.Produced[f.Product] += out
	}

	w.lifeProduction(c)

	for _, n := range []struct {
		r         Resource
		need, got *float64
		use       float64 // t
	}{{Food, &c.FoodNeed, &c.FoodGot, FoodPerPerson * float64(c.Population())}, {ConsumerGoods, &c.GoodsNeed, &c.GoodsGot, c.goodsUse()}} {
		need := n.use
		want := need // t they may take
		if n.r == ConsumerGoods {
			want *= w.goodsRation(c)
		}
		got := c.Stock.Take(n.r, want)
		c.Consumed[n.r] += got
		if n.r == Food && got < need { // processed biomass fills the gap
			b := c.Stock.Take(Biomass, need-got)
			c.Consumed[Biomass] += b
			got += b
		}
		*n.need += need
		*n.got += got
		if got < want {
			c.Short[n.r] = true
		}
	}

	// Ships waiting here for fuel count as demand, so the shortage shows and
	// automation builds the refinery or mine that fixes it.
	var fuel Stockpile
	for i := range w.Ships {
		if sh := &w.Ships[i]; sh.Trip == nil && sh.Body == c.Body {
			fuel[Propellant] += (sh.Stats.Propellant - sh.Propellant) / tonne
			fuel[Helium3] += sh.Stats.WarpFuel - sh.WarpFuel
		}
	}
	for _, r := range []Resource{Propellant, Helium3} {
		if fuel[r] > 1 && c.Stock[r] < fuel[r] {
			c.Short[r] = true
		}
	}

	for r := range NumResources {
		if c.Short[r] && !old[r] {
			kind := EventShortage
			if r == Food {
				kind = EventFamine
			}
			w.event(kind, c.ID, false, "%s: shortage of %v", c.Name, r)
		}
	}
}

// Minable reports whether colony c's mines can extract resource r: the
// body has a deposit of it left, and skimming a giant planet for helium-3
// needs its technology.
func (w *World) Minable(c *Colony, r Resource) bool {
	b := &w.Bodies[c.Body]
	if r == Helium3 && (b.Kind == KindGasGiant || b.Kind == KindIceGiant) && !w.Research.Known[TechGasGiantHarvesting] {
		return false
	}
	for _, d := range b.Deposits {
		if d.Resource == r && d.Amount > 0 {
			return true
		}
	}
	return false
}

// mine takes up to MineOutput(r) × scale / access of resource r from the body's
// first deposit that has any left.
func (c *Colony) mine(b *Body, r Resource, scale float64) {
	for i := range b.Deposits {
		d := &b.Deposits[i]
		if d.Resource != r || d.Amount <= 0 {
			continue
		}
		got := min(MineOutput(r)*scale/d.Access, d.Amount)
		d.Amount -= got
		c.Stock.Add(r, got)
		c.Produced[r] += got
		return
	}
	if scale > 0 {
		c.Short[r] = true // nothing to mine
	}
}

// queueReserve returns the goods the colony's unpaid construction items
// still need.
func (c *Colony) queueReserve() Stockpile {
	var reserve Stockpile
	for _, it := range c.Queue {
		if !it.Paid {
			for _, a := range Facilities[it.Type].Cost {
				reserve[a.Resource] += a.Tonnes
			}
		}
	}
	return reserve
}

// construct runs the colony's construction yards on its queue for a day.
// Each yard takes one project, in queue order; items whose goods are not
// available yet wait and let later items go first. When there are fewer
// projects than yards, the spare yards join them, with diminishing returns
// (yardSpeed).
func (w *World) construct(c *Colony) {
	yards := w.constructionYards(c)
	var active []int
	for i := 0; i < len(c.Queue) && len(active) < projects(yards); i++ {
		it := &c.Queue[i]
		info := &Facilities[it.Type]
		if !it.Paid {
			if !c.canPay(info.Cost) {
				continue
			}
			if info.Excavate > 0 {
				if _, ok := w.Bodies[c.Body].excavate(info.Excavate); !ok {
					continue
				}
			}
			for _, a := range info.Cost {
				t := c.Stock.Take(a.Resource, a.Tonnes)
				c.Consumed[a.Resource] += t
				c.Spent[a.Resource] += t
			}
			it.Paid = true
		}
		active = append(active, i)
	}
	if len(active) == 0 {
		return
	}
	rate := yardSpeed(yards/float64(len(active))) * w.Modifier(ModConstruction)
	done := map[int]bool{}
	for _, i := range active {
		it := &c.Queue[i]
		if it.Progress += rate; it.Progress >= Facilities[it.Type].Work {
			done[i] = true
			c.addFacilities(it.Type, it.Product, 1)
			if c.TargetManual {
				c.Facilities[c.row(it.Type, it.Product)].Target++ // what the player builds, it keeps
			}
			w.event(EventConstructionDone, c.ID, false, "%s: built %s", c.Name, ItemName(it.Type, it.Product))
		}
	}
	c.Queue = deleteIndices(c.Queue, done)
}

// constructionYards returns the construction yards colony c works with,
// counting staffing and power. Without yards, its own crews work as
// BaseCrew yards. Ships in orbit with construction modules add theirs.
func (w *World) constructionYards(c *Colony) float64 {
	yards := 0.0
	for _, t := range []FacilityType{ConstructionYard, AutomatedYard} {
		if i, ok := c.findFacility(t, 0); ok {
			f := c.Facilities[i]
			yards += float64(f.Count) * f.Staffed * c.powerFactor()
		}
	}
	yards = max(yards, BaseCrew)
	if c.Owner != 0 {
		return yards
	}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Yards > 0 && s.Trip == nil && s.Body == c.Body && (s.Crew > 0 || s.Stats.Automated) {
			yards += s.Stats.Yards * w.ShipPower(s)
		}
	}
	return yards
}

// projects returns how many projects yards (construction yards or
// shipyards, counting staffing and power) run at once: one per whole yard,
// and at least one.
func projects(yards float64) int { return max(1, int(yards)) }

// yardSpeed is how fast yards build one project, in yard-days per day: in
// proportion up to one yard, then the square root, since more crews on one
// site get in each other's way.
func yardSpeed(yards float64) float64 {
	if yards <= 1 {
		return yards
	}
	return math.Sqrt(yards)
}

// BuildDays returns how many days a project of work yard-days takes with yards working on it alone.
func (w *World) BuildDays(work, yards float64) float64 {
	return work / (yardSpeed(yards) * w.Modifier(ModConstruction))
}

// ShipBuildDays returns how many days a ship of work shipyard-days takes
// with yards shipyards working on it alone.
func (w *World) ShipBuildDays(work, yards float64) float64 {
	return w.BuildDays(work, yards) / w.Modifier(ModShipbuilding)
}

// deleteIndices returns s without the elements whose index is in del.
func deleteIndices[T any](s []T, del map[int]bool) []T {
	out := s[:0]
	for i, v := range s {
		if !del[i] {
			out = append(out, v)
		}
	}
	return out
}

// canPay reports whether the colony's stock covers cost.
func (c *Colony) canPay(cost []Amount) bool {
	for _, a := range cost {
		if c.Stock[a.Resource] < a.Tonnes {
			return false
		}
	}
	return true
}

// ItemName names a facility with its product, such as "mine (metals)".
func ItemName(t FacilityType, p Resource) string {
	if len(Facilities[t].Products) > 1 {
		return t.String() + " (" + p.String() + ")"
	}
	return t.String()
}

// grow runs the monthly population step for colony c.
func (w *World) grow(c *Colony) {
	ratio := func(got, need float64) float64 {
		if need == 0 {
			return 1
		}
		return got / need
	}
	w.settle(c)
	food, goods := ratio(c.FoodGot, c.FoodNeed), ratio(c.GoodsGot, c.GoodsNeed)
	c.FoodNeed, c.FoodGot, c.GoodsNeed, c.GoodsGot = 0, 0, 0, 0

	total := float64(c.Population())
	capacity := c.capacity(w)
	crowding, shelter := 1.0, 1.0
	if capacity > 0 {
		crowding = total / capacity
		shelter = min(1, capacity/max(total, 1))
	}
	strain := w.GravityStrain(c)
	for i := range c.Pops {
		p := &c.Pops[i]
		size := float64(p.Size)
		births := size * birthRate * w.Fertility(c) / strain / 12 * max(0, 1-crowding)
		deaths := size * (deathRate*w.deathFactor()*strain + famineDeath*(1-food)) / 12
		// Fractions carry over, so a small crew still grows, slowly.
		change := births - deaths + p.Growth
		n := math.Round(change)
		p.Size, p.Growth = max(0, p.Size+int64(n)), change-n
		p.Needs = [NumNeeds]float64{food, shelter, c.safety(), goods}
	}
	if c.Owner == 0 {
		w.updateSociety(c, [NumNeeds]float64{food, shelter, c.safety(), goods})
	}

	if n := c.Population(); n >= nextMilestone(c.Milestone) {
		c.Milestone = milestoneBelow(n)
		w.event(EventPopulationMilestone, c.ID, false, "%s: population reached %s", c.Name, formatPeople(c.Milestone))
	}
}

// milestoneBelow returns the largest number of the form 1, 2 or 5 × 10^k
// that is at most n (0 for n < 1).
func milestoneBelow(n int64) int64 {
	var best int64
	for p := int64(1); p > 0 && p <= n; p *= 10 {
		for _, m := range []int64{1, 2, 5} {
			if m*p <= n {
				best = m * p
			}
		}
		if p > math.MaxInt64/10 {
			break
		}
	}
	return best
}

// nextMilestone returns the next milestone above m.
func nextMilestone(m int64) int64 {
	if m <= 0 {
		return 1
	}
	return milestoneBelow(m * 5 / 2) // 1 to 2, 2 to 5, 5 to 10
}
