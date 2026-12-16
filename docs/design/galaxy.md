# Galaxy and star system generation

How the game generates its galaxy, stars, planets and moons, and what the
player can observe of them. Goal from the [sketch](../sketch.md): plausible
from a scientific perspective, with familiar terminology, and a generation
process that mimics how real systems form and age.

Code: `internal/gen`. Numbers here are targets for statistical tests (see
[testing.md](../testing.md#statistical-tests-for-generation)). They are
simplified on purpose; plausibility matters more than precision.

Units: formulas in this document use solar units (M☉, L☉, R☉), AU, Earth
masses (M⊕) and light-years. `gen` converts to SI when it creates `sim`
values (see [architecture.md](../architecture.md#space-and-units)).

## Pipeline

Generation has a galaxy-level part, which runs once at game start, and a
per-system part, which runs lazily when a system is first needed.

Galaxy level, in this order:

1. **Layout**: place N system positions on the galaxy map.
2. **Stars**: run the star step (below) for every system. It is cheap.
3. **Galaxy-level pass**: choose the home system and the host systems of
   alien civilizations (see [Home system](#home-system) and
   [life.md](life.md#where-life-appears)). Store the choices as inputs for
   per-system generation.

Per system, in this order. Each step uses only results of earlier steps,
and has its own RNG stream, numbered by its step constant (see
[architecture.md](../architecture.md#determinism)):

| Step constant | Step |
|---------------|------|
| 0 | Star: primary star stage, mass, age, metallicity, class, luminosity, radius, temperature |
| 1 | Companion: maybe add a companion star |
| 2 | Planets: orbits and types; forced worlds from the galaxy-level pass |
| 3 | Planet details: mass, radius, atmosphere, temperature, hydrosphere |
| 4 | Moons and belts |
| 5 | Life (see [life.md](life.md)) |
| 6 | Resources: deposits per body (see [economy.md](economy.md#deposits)) |

## Galaxy layout

The galaxy is **stylized**: a few hundred to a few thousand systems stand
for the notable stars of a whole galaxy. Real galaxies have hundreds of
billions of stars; the game keeps only a playable selection, and distances
between systems are game-scaled rather than realistic.

- Positions are 2D, in light-years.
- Shapes (`galaxy.shape` setting): `disk` (uniform with a soft edge),
  `spiral` (density follows 2 to 4 logarithmic spiral arms), `cluster`
  (several dense clumps), `ring`.
- Typical distance to the nearest neighbor system (`galaxy.density`):
  `sparse` 10 ly, `normal` 6 ly, `dense` 4 ly. The map size follows from the
  number of systems and this spacing.
- Minimum distance between systems: 1 ly. Reject and redraw positions closer
  than that.

## Stars

The star step draws what is seen **today**: first the stage, then the
details for that stage. This makes the shares easy to control and test,
while evolved stars still show the history of their systems.

### Stage

| Stage | Share at `galaxy.age = normal` | Notes |
|-------|-------------------------------|-------|
| Main sequence | 88.4% | see class table below |
| White dwarf | 6% | `young`: 3%, `old`: 10% (main sequence takes up the difference) |
| Brown dwarf | 5% | |
| Giant | 0.5% | |
| Neutron star | 0.08% | |
| Black hole | 0.02% | |

### Main-sequence class

Draw the class from these shares, then draw the mass log-uniformly inside the
class's mass range.

| Class | Mass (M☉) | Temp (K) | Color | Share of main sequence |
|-------|-----------|----------|-------|------------------------|
| O | 16 to 100 | 30 000 to 50 000 | blue | 0.01% |
| B | 2.1 to 16 | 10 000 to 30 000 | blue-white | 0.1% |
| A | 1.4 to 2.1 | 7 500 to 10 000 | white | 0.6% |
| F | 1.04 to 1.4 | 6 000 to 7 500 | yellow-white | 3% |
| G | 0.8 to 1.04 | 5 200 to 6 000 | yellow | 7.5% |
| K | 0.45 to 0.8 | 3 700 to 5 200 | orange | 12.79% |
| M | 0.08 to 0.45 | 2 400 to 3 700 | red | 76% |

`galaxy.age = young` doubles the O, B and A shares (taken from M); `old`
halves them.

### Main-sequence properties

Class comes from mass (the table). The other values follow from mass so
that they always agree with the class:

- **Temperature**: interpolate log T against log M between these anchor
  points: (0.08, 2400), (0.45, 3700), (0.8, 5200), (1.0, 5772),
  (1.04, 6000), (1.4, 7500), (2.1, 10 000), (16, 30 000), (100, 50 000).
- **Luminosity**: `L = 0.23 * M^2.3` for M < 0.43; `L = M^4` for
  0.43 ≤ M < 2; `L = 1.4 * M^3.5` for M ≥ 2, capped at 1e6.
- **Radius** from luminosity and temperature:
  `R = sqrt(L) / (T / 5772)^2`.
- **Subclass** (0 hottest to 9 coolest) from temperature within the class's
  temperature range: `floor(10 * (Tmax - T) / (Tmax - Tmin))`, clamped to
  0..9. The Sun (5772 K) is G2.
- **Lifetime**: `t = 10 Gyr * M / L`.
- **Age**: uniform from `min(0.1 Gyr, 0.5 * lifetime)` to
  `min(12 Gyr, 0.95 * lifetime)`. (The lower bound matters for O and B
  stars, whose lifetimes can be under 0.1 Gyr.)
- **Metallicity** [Fe/H]: normal distribution, mean 0, standard deviation
  0.2 dex; shifted by -0.3 for `galaxy.metallicity = low` and +0.2 for
  `high`.

Luminosity class for display: V (main sequence), III (giant), D (white
dwarf). Brown dwarfs show as L, T or Y by temperature.

### Evolved stars and brown dwarfs

Evolved stars record their **progenitor**: the main-sequence star they
were. Planets form around the progenitor (use its luminosity for the
formation zones), then the stage changes them.

| Stage | Values | Effect on planets |
|-------|--------|-------------------|
| Giant | progenitor 1 to 8 M☉; L 100 to 1000; R 10 to 100; T from L and R | planets inside 2 × R are destroyed; inner survivors are scorched (no atmosphere, no water) |
| White dwarf | progenitor 1 to 8 M☉; M 0.5 to 0.8; L 1e-4 to 1e-2; R 0.012 | planets inside 1 AU × progenitor mass are destroyed; survivors' orbits widen by progenitor mass / white dwarf mass |
| Neutron star | M 1.4; L ≈ 0 for planets' purposes | no planets, except 1% of cases: 1 to 3 small pulsar planets |
| Black hole | M 5 to 20 | no planets |
| Brown dwarf | M 0.013 to 0.08; T 500 to 2400 K; L 1e-6 to 1e-4 | 0 to 3 small rocky planets inside 0.1 AU, no giants |

Age for evolved stars: at least the progenitor's lifetime, at most 12 Gyr.

### Companion stars

- About 1 in 3 systems has a companion. The chance rises with primary mass:
  M 25%, K 35%, G 45%, F and up 60%. Brown dwarfs, neutron stars and black
  holes have none.
- Companion mass: uniform from `max(0.08, 0.1 × primary mass)` to the
  primary mass. It is a main-sequence star (same age and metallicity).
- Separation s: log-uniform from 0.05 AU to 5000 AU.
- Planets:
  - s < 5 AU: only circumbinary planets, beyond 3 × s from the
    barycenter. Use the combined luminosity for formation zones.
  - s ≥ 5 AU: planets orbit the primary only, and only inside s / 3.
- Triple systems are skipped. Add them only if gameplay wants them.

## Planets

### Formation zones

From the (progenitor) star's luminosity L and mass M:

- Inner limit: `0.03 * sqrt(L)` AU (dust sublimation).
- Frost line: `2.7 * sqrt(L)` AU. Beyond it, ices condense; giant planets
  form here most often.
- Habitable zone: `sqrt(L / 1.1)` to `sqrt(L / 0.53)` AU (conservative
  limits).
- Outer limit: `40 * M` AU, or s / 3 with a wide companion, whichever is
  smaller.

### Placement

1. **Count**: Poisson-distributed, capped at 10. Mean 4 for F, G and K
   stars, 3 for M dwarfs, 2 for A and hotter.
2. **Giant anchor**: with probability `p = base × 4^([Fe/H] / 0.3)`
   (capped at 0.9), the system has a giant planet. `base` is 5% for M
   dwarfs, 10% for K, 20% for G and F, 25% for A and hotter. (Giant planet
   occurrence rises about fourfold per +0.3 dex metallicity.)
   - In 5% of systems with a giant (FGK stars only), it is a hot Jupiter at
     0.03 to 0.1 AU, eccentricity 0.
   - Otherwise place it at the frost line × a factor drawn log-uniformly
     from 1 to 3.
3. **Other planets**: for each remaining planet, draw the semi-major axis
   log-uniformly between the inner and outer limits. Reject the draw if its
   period ratio with any existing planet is below 1.3 (semi-major axis ratio
   below 1.19). After 50 rejected draws, stop adding planets.
4. **Type** by position, for planets placed in step 3:
   - Inside the frost line: mass log-uniform from 0.05 to 15 M⊕.
     0.05 to 2: rocky. 2 to 10: super-Earth or sub-Neptune, 50% each.
     10 to 15: sub-Neptune.
   - Beyond the frost line: with probability p / 2 a gas giant; otherwise
     50% ice giant, 50% icy world.
5. **Eccentricity**: Rayleigh-distributed, σ = 0.05 if the system has more
   than one planet, σ = 0.2 for a single planet, capped at 0.5.
6. **No crossing orbits**: for neighbors with a1 < a2, require
   `a1 × (1 + e1) × 1.1 < a2 × (1 - e2)`. If this fails, halve both
   eccentricities and check again; after 5 tries set both to 0.

### Planet types

Mass ranges do not overlap except where step 4 above decides by a draw.

| Type | Mass (M⊕) | Radius |
|------|-----------|--------|
| Dwarf planet | below 0.05 | `M^0.27` R⊕ |
| Rocky | 0.05 to 2 | `M^0.27` R⊕ |
| Super-Earth | 2 to 10 | `M^0.27` R⊕ |
| Sub-Neptune | 2 to 15 | 1.8 to 3.5 R⊕ (draw) |
| Icy world | 0.01 to 2 | `1.1 * M^0.27` R⊕ |
| Ice giant | 10 to 50 | 3.5 to 4.5 R⊕ (draw) |
| Gas giant | 50 to 4000 | 0.9 to 1.2 Jupiter radii (draw; hot Jupiters up to 1.6) |

### Planet properties

- **Equilibrium temperature**: `T = 278 K * L^0.25 / sqrt(a)`, with `a` in
  AU and L of the current star, then adjusted by albedo and the greenhouse
  effect of the atmosphere.
- **Atmosphere**: none, trace, thin, Earth-like pressure, thick, crushing.
  Mass and temperature decide what a body can hold; small hot bodies lose
  atmospheres.
- **Composition labels** for display: CO₂, N₂-O₂, N₂-CH₄, H₂-He, and so on.
  Free oxygen (N₂-O₂) exists only on worlds with life at biosphere level 2
  or higher (see [life.md](life.md)), so lifeless worlds are never
  breathable.
- **Hydrosphere**: none, ice, liquid oceans (share of surface), subsurface
  ocean (icy moons with tidal heating).
- **Tidal locking**: bodies close to M dwarfs (inside about 0.3 AU) are
  tidally locked.
- **Habitability** for humans: a score from 0 to 100 from surface gravity,
  temperature, pressure, oxygen and water. 70 or more: humans live outdoors.
  30 to 69: outdoors with breathing gear or in sealed towns. Below 30:
  habitats only.

## Moons and belts

- Gas and ice giants get 2 to 20 notable moons (larger than about 100 km);
  rocky planets get 0 to 2.
- Moons orbit inside 1/3 of the planet's Hill radius:
  `r_H = a * (m / (3M))^(1/3)`.
- Large icy moons beyond the frost line may have subsurface oceans when
  tidally heated by their planet.
- Asteroid belt: placed just inside the innermost giant planet, if there is
  room between it and the next planet inward. Comet belt (Kuiper belt
  analog) beyond the outermost planet. Belts are single objects with a width
  and a resource profile; only notable members (the largest few) are
  separate bodies. A belt must not cross a planet's orbit (from periapsis to
  apoapsis).

## Home system

The galaxy-level pass picks the home system:

- Main-sequence G or K star, age 3 to 8 Gyr, no companion closer than
  50 AU.
- Position between 1/3 and 2/3 of the way from the map center to its edge.
- Among systems that qualify, pick one at random. If none qualifies,
  turn the system closest to the middle of that band into a G2 star of
  age 4.5 Gyr with no companion.

Per-system generation then **forces** a home world into the habitable zone
(replacing any planet that would violate the spacing rule) with the
properties of the `start.home` setting (see
[settings.md](../settings.md#player-start)). The home world always has
complex native life (biosphere level 3) plus humanity.

Until the galaxy exists (roadmap M1 to M6), the home system is system
index 0, generated with the same forcing rules.

## Observation

The player sees what their instruments can detect, not everything that
exists.

- Every object has an **apparent brightness** as seen from the observer:
  `B = Leff / d²`, with `Leff` in L☉ and `d` in light-years.
  - Stars: `Leff = L`.
  - Planets and moons (reflected light):
    `Leff = Lstar × albedo × (R / (2a))²`, with R and a in the same unit.
- An object is **detected** if `B ≥ sensitivity` from any of the player's
  observatories (colonies, stations, ships with sensors).
- Starting sensitivity: 1e-6 L☉/ly². With this, the player sees most stars
  on the map (a 0.01 L☉ star at 100 ly), but dim red dwarfs, brown dwarfs
  and white dwarfs only nearby, and planets of other systems not at all.
  Sensor technologies raise the sensitivity tenfold per step.
- **Resolution**: two objects closer together on the sky than the sensor's
  resolution (starting at 1 arcsecond) look like one. A close binary far
  away looks like a single star until better sensors or a closer
  observatory separate it.
- Detection gives position and brightness. Type and details need closer
  study (see [ships.md](ships.md#survey)).
- Detected objects stay known once found.

Tune the starting numbers in play-testing; keep the formula.

## Naming

- Systems: generated catalog-style names (patterns like `HD 48915` or
  `Gliese 581`, but invented) plus a proper name for the brightest stars.
- Stars in a system: `A`, `B`.
- Planets: system name plus lowercase letter in order of distance
  (`Kepler 12 b`). The player can rename any body.
- Moons: planet name plus Roman numeral (`Kepler 12 c II`).

## The Solar System option

`start.system = sol` uses the real Solar System for the home system: the Sun,
eight planets, Pluto, Ceres, and the major moons, with real orbital
elements (J2000), as a hand-written Go table. All other systems are
generated.

## Open questions

- Rogue planets and nebulae: skip until gameplay needs them.
