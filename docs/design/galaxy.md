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
| 7 | Finish: names and orbit angles (argument of periapsis, mean anomaly at epoch) |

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
| Giant | progenitor 1 to 8 M☉ (log-uniform); L 100 to 1000; T 3 500 to 5 200 K; R from L and T (stays within 10 to 100) | planets inside 2 × R are destroyed; survivors inside the giant's habitable zone outer edge are scorched (no atmosphere, no water) |
| White dwarf | progenitor 1 to 8 M☉; M 0.5 to 0.8; L 1e-4 to 1e-2; R 0.012 | planets inside 1 AU × progenitor mass are destroyed; survivors' orbits widen by progenitor mass / white dwarf mass |
| Neutron star | M 1.4; L ≈ 0 for planets' purposes | no planets, except 1% of cases: 1 to 3 small pulsar planets (0.01 to 0.5 M⊕, 0.1 to 1 AU) |
| Black hole | M 5 to 20 | no planets |
| Brown dwarf | M 0.013 to 0.08; T 500 to 2400 K; L 1e-6 to 1e-4 | 0 to 3 small rocky planets (0.01 to 0.5 M⊕) from 0.005 to 0.1 AU, no giants |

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
- **Habitability** for humans: a score from 0 to 100 from temperature,
  pressure, oxygen, water and radiation. 70 or more: humans live outdoors.
  30 to 69: outdoors with breathing gear. Below 30: habitats only.
  Gravity does not lower the score: no one knows how much gravity people
  need for life-long health, so between 0.05 and 2.5 g it strains health
  instead (see [economy.md](economy.md#population)), and outside that band
  a world is for habitats only. Research behind the choice: ISS crews lose
  1 to 2% of hip and spine bone a month despite exercise; mice on the ISS
  kept their muscles at 0.67 g but not below; a review cited by NASA finds
  under about 0.4 g likely too little to keep muscle, bone and heart.

### Terraforming

The sketch asks for **limited** terraforming: only what advanced technology
and enormous amounts of resources could plausibly do. Planet properties
above can change, but only within physical limits (gravity and the star do
not change). There are two kinds of option:

- **Quick**: years to decades, local or partial changes, for example
  greenhouse gases to warm a cold world, or mirrors and shades.
- **Long**: centuries, large changes, for example building up or removing
  an atmosphere, or importing water from comets.

Each option raises or lowers temperature, pressure, oxygen or water, and
habitability is recomputed from the new values. Terraforming belongs to the
Biology field's terraforming sub-area
([technology.md](technology.md#fields)) and touches the biosphere policies
([life.md](life.md#handling-alien-life)).

Decisions (human, M11):

- Seven options. Quick: greenhouse gas factories (warm), orbital mirrors
  (warm), orbital shades (cool). Long: thicken the atmosphere (volatiles
  and comets), thin it (for thick and crushing worlds), oxygenate the air,
  import water from comets.
- A colony builds **terraformer** facilities and picks one option for
  them. Terraformers use workers, power and goods every day like other
  facilities; more terraformers change the world faster.
- Quick changes need upkeep: they fade back when their terraformers stop.
  Long changes are permanent. Nothing fails at random.
- Native life is terraformed over: once the world has changed enough, its
  biosphere dies, with the same faction anger as sterilizing it.

Decisions (human, after M13):

- A colony runs several options at once. Its terraformers are shared
  among the options that can work now, by weights the player sets (as
  construction priorities); an option that cannot work (done, or not
  possible here) gets no share.
- Thicken and thin are one **atmosphere** option that moves the pressure
  toward a target the player sets (0 to 5 atm, default 1) and holds it
  there.
- Atmosphere loss is **strictly realistic**. Thermal escape decides which
  worlds can hold air at all (the "cosmic shoreline"); on any world that
  can, losses take millions of years, so they do not matter in play.
- Magnetic fields shield against **radiation**: a world with no field and
  air under 0.5 atm loses habitability. A natural field, thicker air, or a
  projected field (a terraforming option with upkeep) removes the penalty.
- Natural fields: giants always; rocky planets and super-Earths of 0.5
  Earth masses or more that are neither moons nor tidally locked.

Rules, made concrete in `internal/sim/terraform.go` (tune in play-testing):

- Terraformers need the atmospheric processors technology. They work only
  on rocky planets, super-Earths, dwarf planets and rocky moons (not icy
  worlds, giants, belts or stars), and only for the player's colonies.
  One terraformer: 100 000 workers, 200 MW, 2 000 t alloys and 1 000 t
  components, 1 460 yard-days (4 years with one yard). Construction automation never
  builds them.
- Each day the colony's terraformer output (count times staffing and
  power) is split among its active options in proportion to their
  weights. Rates are per terraformer per year at full staff and power, for
  an Earth-sized world; they scale with Earth's surface area over the
  world's, so a small moon changes faster. Pioneer microbes make every
  option but the magnetic shield 50% faster, and biosphere design twice as
  fast, on the same goods per day.

| Option | Kind | Change per terraformer-year | Limit | Needs | Daily goods per terraformer |
|---|---|---|---|---|---|
| Greenhouse gases | quick | +1 K | warming +60 K | at least a thin atmosphere | 50 000 t volatiles |
| Orbital mirrors | quick | +1 K | warming +60 K | | 5 000 t alloys, 2 000 t components |
| Orbital shades | quick | -1 K | warming -60 K | | 5 000 t alloys, 2 000 t components |
| Atmosphere | long | ±0.01 atm toward the target | the target (0 to 5 atm) | adding air: a world that holds air | 500 000 t volatiles when adding, none when venting |
| Oxygenate | long | +0.05% of the way to N₂-O₂ | done at 100% | thin or denser air, oceans | 10 000 t food (seed organisms) |
| Import water | long | +0.1% ocean cover | 90% | | 20 000 t propellant |
| Magnetic shield | upkeep | field while it runs | | no natural field; one terraformer per Earth area (Mars: 0.28) | 5 000 t components, 2 000 t electronics |

- Quick warming from all options adds up, to at most ±60 K, and fades by
  10% a year, so each running terraformer holds about 10 K at Earth size;
  stop them and the warming decays away.
- Retention: the ratio of escape velocity to the thermal speed of N₂ at
  the surface temperature. Below 3 a world cannot be given air (Ceres:
  1.6). Above 3, terraformed air leaks 10·exp(-ratio²) of its pressure a
  year: noticeable only just above 3, nothing by 4 (the Moon is above 6,
  Mars 14). Non-thermal losses, the ones a magnetic field slows, are left
  out as too slow to matter.
- The projected shield holds on a day when it got the work it needs; it
  fails the day its terraformers stop.
- Once radioprotective genes are known, radiation costs no habitability
  anywhere and the shield option stops working, so it uses no goods
  (decision, human).
- Temperature is the world's equilibrium temperature, plus the greenhouse
  warming of its pressure class, plus quick warming. Changing the
  pressure class changes the temperature. Water is liquid (oceans)
  between 273 and 373 K under a thin or denser atmosphere, otherwise ice;
  ice that melts covers at least 30% of the surface. Adding air to an
  airless world gives it `N₂-CO₂`. Habitability is recomputed every day
  with the generation formula below.
- Native life dies when the world has changed enough since terraforming
  began: temperature by 10 K or more, or a different pressure class,
  composition or water state. Scientists lose 20 satisfaction and the
  clergy 15, as for sterilizing.
- The body details show the magnetic field (natural, projected or none),
  whether the world is too small or hot to hold air, and what lowers
  habitability, worst first, with the points each costs
  (`HabitabilityProblems`). On F4, each option has a weight row whose
  tooltip describes it (`TerraformOption.Describe`) and says why it is
  idle, if it is; a last row sets the target pressure.

### Planet details as implemented

The rules above, made concrete in `internal/gen/details.go`. Tune them in
play-testing.

- Albedo: 0.3 for rocky bodies, sub-Neptunes and ice giants, 0.35 for gas
  giants, 0.6 for icy worlds. Equilibrium temperature
  `278 K × (L × (1 − albedo))^0.25 / sqrt(a)`.
- Pressure: sub-Neptunes and giants are `H₂-He`, crushing, with no surface
  greenhouse. Rocky bodies of 0.1 M⊕ or more draw `10^U(-2, 2) × M` atm
  (divided by 100 when hotter than 600 K and under 1 M⊕); `CO₂` above
  320 K, otherwise `N₂-CO₂`. Icy worlds of 0.01 M⊕ or more draw
  `10^U(-4, 0.3)` atm of `N₂-CH₄`.
- Pressure classes (atm): none below 0.001, trace below 0.01, thin below
  0.5, Earth-like below 2, thick below 10, crushing above. Greenhouse
  warming: thin +5 K, Earth-like +33 K, thick +100 K, crushing +400 K.
- Water: icy worlds are ice. Other solid bodies with at least a thin
  atmosphere and a surface between 273 and 373 K have oceans on 5 to 100%
  of the surface; colder ones have ice half of the time.
- Habitability starts at 100 and loses `1.5` per kelvin beyond 288 ± 15 K, `10 × |log2 P|` (P in
  atm; 60 with no air), 25 without oceans, and up to 20 for ocean cover
  outside 50 to 80%, and 15 for radiation with no magnetic field under
  0.5 atm. Without `N₂-O₂` the score is at most 69; below 0.1 or above 5
  atm, or surface gravity below 0.05 or above 2.5 g, at most 29.
- Magnetic field: giants, and rocky planets and super-Earths of 0.5 M⊕ or
  more that are not tidally locked (moons never have one).
- Moons: giants' moons 1e-6 to 0.03 M⊕, other moons 1e-6 to 0.02 M⊕,
  log-uniform, from 3 planet radii out to 1/3 of the Hill radius, spaced
  like planets; icy beyond the frost line, rocky inside it; always tidally
  locked. Icy moons of giants of 0.005 M⊕ or more inside 30 planet radii
  have subsurface oceans.
- Asteroid belt: from `max(inner limit, outer / 1.6, previous planet's
  apoapsis × 1.3)` to `outer = giant's periapsis / 1.3`, if that leaves
  room. Comet belt: from `max(3 × frost line, outermost apoapsis × 1.5)` to
  twice that. Stars without formation zones (brown dwarfs, neutron stars,
  black holes) have no belts.
- The home world takes a surface temperature of 280 to 292 K and sits at the
  distance that gives it, which is inside the habitable zone.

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

If the home system has no gas or ice giant, generation also **forces** a
gas giant (50 to 4000 M⊕) at 1 to 3 times the frost line, so the player
has helium-3 for warp fuel once gas giant harvesting is known. Planets too
close to it make way; the home world stays.

With too few qualifying systems (small galaxies), the fallback above applies.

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
  Each step of detection range from technology divides it by √10, so the
  player sees 1.8 times as far.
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

## As implemented (M7)

Code: `internal/gen/galaxy.go` (layout, companion step, home pass),
`internal/sim/galaxy.go` (systems, lazy generation, observation).

- Layout radius: a uniform disk with mean nearest-neighbor distance d has
  area 4·n·d². Spiral and cluster galaxies get 1.4 and 1.6 times that
  radius because they pack systems densely in places; a ring covers 0.7 to
  1 of its radius. The median nearest-neighbor distance stays within a
  factor of two of the setting for every shape.
- Spiral: 2 to 4 logarithmic arms, a pitch of 11 to 20 degrees, 20% of
  systems in a central bulge. Cluster: 3 to 6 clumps.
- The galaxy level has its own RNG stream (stream 1<<63), apart from every
  system's streams.
- Companions orbit the primary star as a star body; planets orbit the
  primary only. Planets that break the companion rules are dropped after
  the planets step; close binaries do not yet use the combined luminosity
  for formation zones.
- Bodies of all generated systems live in one `World.Bodies` slice; each
  body has a `System`. A system's bodies are generated when a ship is first
  sent there (`sim.GenerateSystem`, set by `gen`), so they are saved from
  then on.
- Observation runs monthly from systems with player colonies and from ships
  with survey instruments. Each step of detection range (one per detection
  technology) divides
  the sensitivity and the resolution by √10 (about 3.16); the four of
  them together give 100. At the starting sensitivity
  about half the systems of a 300-system galaxy are detected; the rest are
  far red, brown and white dwarfs.
- Bodies in a newly generated system start Observed (the arriving ship's
  instruments).

## Open questions

- Rogue planets and nebulae: skip until gameplay needs them.
