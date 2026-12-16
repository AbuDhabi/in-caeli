package sim

import (
	"math"
	"slices"
)

// Population rates per year.
const (
	birthRate   = 0.03  // at zero crowding; falls to 0 at capacity
	deathRate   = 0.008 // with all food needs met
	famineDeath = 0.5   // extra deaths at zero food
)

// staff assigns workers to facilities in staffing priority order. Each
// facility that uses power also takes the power plant workers that power
// it, so a short colony runs its first facilities instead of staffing a
// farm with no power to run it. Power plants then take any workers left.
// Farms and consumer goods factories of a colony with enough stock staff
// only for what its people use, and facilities missing an input take
// nobody, so the workers go where they are needed.
func (c *Colony) staff(share float64) {
	workers := float64(c.Population()) * share
	plantWorkers := float64(Facilities[PowerPlant].Workers)
	plantFree := float64(c.Count(PowerPlant, 0)) * plantWorkers
	powerStaff := 0.0 // power plant workers taken by the facilities they power
	for i := range c.Facilities {
		f := &c.Facilities[i]
		if f.Type == PowerPlant {
			continue
		}
		need := float64(Facilities[f.Type].Workers * int64(f.Count))
		pw := min(Facilities[f.Type].Power*float64(f.Count)/PowerOutput*plantWorkers, plantFree-powerStaff)
		f.Staffed = 1
		if need+pw > 0 {
			f.Staffed = min(1, workers/(need+pw), c.usefulStaff(f))
		}
		workers -= f.Staffed * (need + pw)
		powerStaff += f.Staffed * pw
	}
	if i, ok := c.findFacility(PowerPlant, 0); ok {
		f := &c.Facilities[i]
		f.Staffed = min(1, (powerStaff+workers)/plantFree)
	}
}

// Staffing caps for goods people use.
const (
	stockedDays = 90  // days of use in stock above which output is capped
	useMargin   = 1.1 // capped output is this times daily use
)

// usefulStaff caps the staffing of facility f: 0 when an input is out of
// stock; for food and consumer goods, what colony c's people use, with a
// margin, when c has stockedDays of it; else 1.
func (c *Colony) usefulStaff(f *Facility) float64 {
	rec, ok := Facilities[f.Type].Recipes[f.Product]
	if !ok || f.Count == 0 {
		return 1
	}
	for _, in := range rec.Inputs {
		if c.Stock[in.Resource] <= 0 {
			return 0
		}
	}
	per := map[Resource]float64{Food: FoodPerPerson, ConsumerGoods: GoodsPerPerson}[f.Product]
	if per == 0 {
		return 1
	}
	use := per * float64(c.Population())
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
	c.Short = [NumResources]bool{}
	c.Produced, c.Consumed = Stockpile{}, Stockpile{}
	c.ResearchPoints = 0
	c.staff(w.workShare(c))

	c.PowerSupply, c.PowerDemand = 0, 0
	for _, f := range c.Facilities {
		if f.Type == PowerPlant {
			c.PowerSupply += PowerOutput * float64(f.Count) * f.Staffed * w.Modifier(ModPower)
		} else {
			c.PowerDemand += Facilities[f.Type].Power * float64(f.Count) * f.Staffed
		}
	}
	pf := c.powerFactor()

	// Goods for queued construction that is not paid yet are reserved:
	// facilities may not use them, or a factory could starve the queue of
	// the components it needs to build more factories.
	reserve := c.queueReserve()

	body := &w.Bodies[c.Body]
	for _, f := range c.Facilities {
		scale := float64(f.Count) * f.Staffed * pf * c.outputFactor()
		if c.Owner == 0 {
			// Disloyal factions work less in the facilities they run.
			switch f.Type {
			case Factory, Refinery:
				scale *= w.LoyaltyOutput(Industrialists)
			case ResearchLab:
				scale *= w.LoyaltyOutput(Scientists)
			}
		}
		switch f.Type {
		case Mine:
			if !w.Minable(c, f.Product) {
				scale = 0
			}
			c.mine(body, f.Product, scale*w.Modifier(ModMining))
			continue
		case ResearchLab:
			c.ResearchPoints += LabPoints * scale
			continue
		case School:
			c.ResearchPoints += SchoolPoints * scale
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
		if f.Type == Farm {
			out *= w.Modifier(ModFarming)
			if w.Time < c.FoodCutUntil {
				out *= volcanicFood
			}
		} else {
			out *= w.Modifier(ModIndustry)
		}
		c.Stock.Add(f.Product, out)
		c.Produced[f.Product] += out
	}

	w.lifeProduction(c)

	pop := float64(c.Population())
	for _, n := range []struct {
		r         Resource
		need, got *float64
		perPerson float64
	}{{Food, &c.FoodNeed, &c.FoodGot, FoodPerPerson}, {ConsumerGoods, &c.GoodsNeed, &c.GoodsGot, GoodsPerPerson}} {
		need := pop * n.perPerson
		got := c.Stock.Take(n.r, need)
		c.Consumed[n.r] += got
		*n.need += need
		*n.got += got
		if got < need {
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
	if r == Helium3 && (b.Kind == KindGasGiant || b.Kind == KindIceGiant) && !w.Research.Known[TechHelium3Skimming] {
		return false
	}
	for _, d := range b.Deposits {
		if d.Resource == r && d.Amount > 0 {
			return true
		}
	}
	return false
}

// mine takes up to MineOutput × scale / access of resource r from the body's deposit.
func (c *Colony) mine(b *Body, r Resource, scale float64) {
	for i := range b.Deposits {
		d := &b.Deposits[i]
		if d.Resource != r {
			continue
		}
		got := min(MineOutput*scale/d.Access, d.Amount)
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

// construct spends the colony's construction capacity on its queue, in order.
// Items whose goods are not available yet wait and let later items go first.
func (w *World) construct(c *Colony) {
	capacity := BaseConstruction * w.Modifier(ModConstruction)
	if i, ok := c.findFacility(ConstructionYard, 0); ok {
		f := c.Facilities[i]
		capacity += YardCapacity * float64(f.Count) * f.Staffed * c.powerFactor() * w.Modifier(ModConstruction)
	}
	for i := 0; i < len(c.Queue) && capacity > 0; {
		it := &c.Queue[i]
		info := &Facilities[it.Type]
		if !it.Paid {
			if !c.canPay(info.Cost) {
				i++
				continue
			}
			for _, a := range info.Cost {
				c.Consumed[a.Resource] += c.Stock.Take(a.Resource, a.Tonnes)
			}
			it.Paid = true
		}
		use := min(capacity, info.Work-it.Progress)
		it.Progress += use
		capacity -= use
		if it.Progress < info.Work {
			i++
			continue
		}
		c.addFacilities(it.Type, it.Product, 1)
		w.event(EventConstructionDone, c.ID, false, "%s: built %s", c.Name, ItemName(it.Type, it.Product))
		c.Queue = slices.Delete(c.Queue, i, i+1)
	}
}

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
	food, goods := ratio(c.FoodGot, c.FoodNeed), ratio(c.GoodsGot, c.GoodsNeed)
	c.FoodNeed, c.FoodGot, c.GoodsNeed, c.GoodsGot = 0, 0, 0, 0

	total := float64(c.Population())
	capacity := c.capacity(w)
	crowding, shelter := 1.0, 1.0
	if capacity > 0 {
		crowding = total / capacity
		shelter = min(1, capacity/max(total, 1))
	}
	for i := range c.Pops {
		p := &c.Pops[i]
		size := float64(p.Size)
		births := size * birthRate * w.Fertility(c) / 12 * max(0, 1-crowding)
		deaths := size * (deathRate + famineDeath*(1-food)) / 12
		p.Size = max(0, p.Size+int64(math.Round(births-deaths)))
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
