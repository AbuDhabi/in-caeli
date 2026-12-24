package gen

import "github.com/AbuDhabi/in-caeli/internal/sim"

// The real Solar System for start.system = sol: the planets, the dwarf
// planets Ceres and Pluto, the major moons and the two belts. Values are
// rounded real data: a in AU, mass in M⊕, radius in R⊕, pressure in atm,
// water as the share of the surface under water or ice. Temperatures follow
// from the climate formulas, as everywhere else.

type solBody struct {
	name   string
	parent string // "" for bodies orbiting the Sun
	p      planet
}

func solPlanet(k sim.BodyKind, a, e, mass, radius float64) planet {
	return planet{kind: k, a: a, e: e, mass: mass, radius: radius, parent: -1}
}

func solMoon(k sim.BodyKind, a, mass, radius float64) planet {
	return planet{kind: k, a: a, mass: mass, radius: radius, locked: true}
}

func withAir(p planet, pressure float64, comp string) planet {
	p.pressure, p.comp, p.atm = pressure, comp, sim.PressureClass(pressure)
	if p.kind.IsGiant() {
		p.atm = sim.AtmCrushing
	}
	return p
}

func withWater(p planet, cover float64) planet {
	p.water = cover
	return p
}

var solBodies = []solBody{
	{"Mercury", "", solPlanet(sim.KindRocky, 0.387, 0.206, 0.055, 0.383)},
	{"Venus", "", withAir(solPlanet(sim.KindRocky, 0.723, 0.007, 0.815, 0.949), 92, "CO₂")},
	{"Earth", "", withWater(withAir(solPlanet(sim.KindRocky, 1, 0.017, 1, 1), 1, "N₂-O₂"), 0.71)},
	{"Mars", "", withWater(withAir(solPlanet(sim.KindRocky, 1.524, 0.093, 0.107, 0.532), 0.006, "CO₂"), 0.01)},
	{"Ceres", "", withWater(solPlanet(sim.KindDwarfPlanet, 2.77, 0.076, 0.00016, 0.074), 0.1)},
	{"Jupiter", "", withAir(solPlanet(sim.KindGasGiant, 5.2, 0.049, 317.8, 11.21), 1000, "H₂-He")},
	{"Saturn", "", withAir(solPlanet(sim.KindGasGiant, 9.58, 0.057, 95.2, 9.45), 1000, "H₂-He")},
	{"Uranus", "", withAir(solPlanet(sim.KindIceGiant, 19.2, 0.046, 14.5, 4.01), 1000, "H₂-He")},
	{"Neptune", "", withAir(solPlanet(sim.KindIceGiant, 30.1, 0.01, 17.1, 3.88), 1000, "H₂-He")},
	{"Pluto", "", withWater(withAir(solPlanet(sim.KindDwarfPlanet, 39.5, 0.249, 0.0022, 0.186), 1e-5, "N₂-CH₄"), 1)},

	{"Moon", "Earth", solMoon(sim.KindRocky, 0.00257, 0.0123, 0.273)},
	{"Phobos", "Mars", solMoon(sim.KindDwarfPlanet, 6.27e-5, 1.8e-9, 0.0018)},
	{"Deimos", "Mars", solMoon(sim.KindDwarfPlanet, 1.57e-4, 2.4e-10, 0.00097)},
	{"Io", "Jupiter", solMoon(sim.KindRocky, 0.00282, 0.015, 0.286)},
	{"Europa", "Jupiter", withWater(solMoon(sim.KindIcyWorld, 0.00449, 0.008, 0.245), 1)},
	{"Ganymede", "Jupiter", withWater(solMoon(sim.KindIcyWorld, 0.00716, 0.025, 0.413), 1)},
	{"Callisto", "Jupiter", withWater(solMoon(sim.KindIcyWorld, 0.01259, 0.018, 0.378), 1)},
	{"Enceladus", "Saturn", withWater(solMoon(sim.KindIcyWorld, 0.00159, 1.8e-5, 0.0396), 1)},
	{"Titan", "Saturn", withWater(withAir(solMoon(sim.KindIcyWorld, 0.00817, 0.0225, 0.404), 1.45, "N₂-CH₄"), 1)},
	{"Triton", "Neptune", withWater(withAir(solMoon(sim.KindIcyWorld, 0.00237, 0.00359, 0.212), 1.4e-5, "N₂"), 1)},
}

// solSystem returns the Solar System. Earth is the home world, with its
// biosphere.
func solSystem() system {
	sys := system{star: mainSequence(1)}
	sys.star.Age = 4.6
	index := map[string]int{}
	for _, b := range solBodies {
		p := b.p
		if b.name == "Earth" {
			p.forced, p.biosphere, p.oxygen = true, 3, 1
			p.life = &sim.Life{Solvent: "water", Compatible: true, Description: "Earth's own biosphere."}
		}
		if b.parent == "" {
			p.climate(&sys.star, p.a)
			index[b.name] = len(sys.planets)
			sys.planets = append(sys.planets, p)
		} else {
			p.parent = index[b.parent]
			p.climate(&sys.star, sys.planets[p.parent].a)
			switch b.name {
			case "Europa", "Ganymede", "Enceladus":
				p.hydro = sim.HydroSubsurface
			}
			sys.moons = append(sys.moons, p)
		}
	}
	belt := func(k sim.BodyKind, inner, outer float64) {
		sys.belts = append(sys.belts, planet{kind: k, a: (inner + outer) / 2, beltWidth: outer - inner, parent: -1})
	}
	belt(sim.KindAsteroidBelt, 2.2, 3.3)
	belt(sim.KindCometBelt, 30, 50)
	return sys
}

// nameSol gives the bodies of the Sol home system their real names. Bodies
// come in system.bodies order: the Sun, planets, moons, belts.
func nameSol(w *sim.World, home int) {
	names := []string{"Sol"}
	for _, b := range solBodies {
		if b.parent == "" {
			names = append(names, b.name)
		}
	}
	for _, b := range solBodies {
		if b.parent != "" {
			names = append(names, b.name)
		}
	}
	names = append(names, "Asteroid belt", "Kuiper belt")
	for i := range w.Bodies {
		w.Bodies[i].Name = names[i]
	}
	w.Systems[home].Name = "Sol"
}
