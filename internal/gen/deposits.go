package gen

import (
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// depositBase is a deposit's typical size per Earth mass of body, t. Belts
// have no mass and use beltDeposit instead.
var depositBase = [sim.NumResources]float64{
	sim.Metals: 1e15, sim.Silicates: 1e16, sim.Volatiles: 1e15,
	sim.RareElements: 1e12, sim.Fissiles: 1e11, sim.Helium3: 1e9,
}

const beltDeposit = 1e-3 // belt deposits are sized like a body of this many M⊕

// activeMass is the mass (M⊕) from which a dry solid body counts as
// geologically active: large enough for lasting volcanism and tectonics,
// which concentrate ores.
const activeMass = 0.5

// deposits runs the resources step for one body of mass m (M⊕; 0 for belts).
// Each deposit is present with the given chance; its size is scaled by
// size and its access drawn from a range (1 is easiest).
//
// Solid worlds hold every raw resource; geology decides how concentrated
// and reachable it is. Water or an active interior makes rich, easy ores;
// dead, dry worlds have thin ores, polar ice and bound water.
func deposits(r *rand.Rand, b *sim.Body, mass float64) []sim.Deposit {
	type rule struct {
		res                sim.Resource
		chance, size       float64
		accessLo, accessHi float64
	}
	var rules []rule
	switch b.Kind {
	case sim.KindRocky, sim.KindSuperEarth, sim.KindDwarfPlanet:
		wet := b.Hydrosphere != sim.HydroNone
		if wet || mass >= activeMass {
			rules = []rule{{sim.Metals, 1, 1, 1, 3}, {sim.Silicates, 1, 1, 1, 2},
				{sim.RareElements, 1, 1, 1, 4}, {sim.Fissiles, 1, 1, 1, 4}}
		} else {
			rules = []rule{{sim.Metals, 1, 0.3, 2, 4}, {sim.Silicates, 1, 1, 1, 3},
				{sim.RareElements, 1, 0.3, 3, 6}, {sim.Fissiles, 1, 0.3, 3, 6}}
		}
		if wet {
			rules = append(rules, rule{sim.Volatiles, 1, 1, 1, 2})
		} else {
			rules = append(rules, rule{sim.Volatiles, 1, 0.05, 4, 8}) // polar ice, bound water
		}
		if b.Atmosphere == sim.AtmNone {
			rules = append(rules, rule{sim.Helium3, 1, 1, 4, 8}) // solar wind in regolith
		}
	case sim.KindIcyWorld:
		// A rock and metal core under the ice shell.
		rules = []rule{{sim.Volatiles, 1, 1, 1, 2}, {sim.Silicates, 1, 0.5, 4, 7}, {sim.Metals, 1, 0.3, 5, 8}}
	case sim.KindGasGiant, sim.KindIceGiant:
		rules = []rule{{sim.Volatiles, 1, 1, 2, 4}, {sim.Helium3, 1, 1, 3, 6}} // orbital skimming
	case sim.KindSubNeptune:
		rules = []rule{{sim.Volatiles, 1, 1, 3, 6}}
	case sim.KindAsteroidBelt:
		mass = beltDeposit
		rules = []rule{{sim.Metals, 1, 1, 1, 2}, {sim.RareElements, 1, 1, 1, 2}, {sim.Silicates, 0.7, 1, 1, 2}}
	case sim.KindCometBelt:
		mass = beltDeposit
		rules = []rule{{sim.Volatiles, 1, 1, 1, 2}}
	}
	var ds []sim.Deposit
	for _, ru := range rules {
		if r.Float64() >= ru.chance {
			continue
		}
		ds = append(ds, sim.Deposit{
			Resource: ru.res,
			Amount:   mass * ru.size * depositBase[ru.res] * logUniform(r, 0.3, 3),
			Access:   uniform(r, ru.accessLo, ru.accessHi),
		})
	}
	return ds
}

// homeDeposits gives the home world easy deposits of every resource its
// starting industry needs.
func homeDeposits(r *rand.Rand, mass float64) []sim.Deposit {
	var ds []sim.Deposit
	for _, res := range []sim.Resource{sim.Metals, sim.Silicates, sim.Volatiles, sim.RareElements, sim.Fissiles} {
		ds = append(ds, sim.Deposit{Resource: res, Amount: mass * depositBase[res] * logUniform(r, 0.5, 2), Access: 1})
	}
	return ds
}
