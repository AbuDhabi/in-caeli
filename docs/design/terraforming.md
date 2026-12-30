# Habitability, health and terraforming

How livable a world is, what it does to people, and how it can be changed.
Follows the human-written
[human_design/terraforming.md](../human_design/terraforming.md); where the
two disagree, that document wins and this one gets fixed.

**Status: specification of the redesign (roadmap
[M14](../roadmap.md#m14-redesign)).** Built (`internal/sim/climate.go`,
`terraform.go`, `asteroid.go`).

All numbers are first-pass values to tune in play-testing. They were checked
with a small model for Earth, Mars, Venus, the Moon and a planet of a red
dwarf (see [Examples](#examples)).

## Climate

One set of formulas serves generation and the running game, so a world
changes only when something about it changes.

- **Pressure** `P` in atm and the **oxygen** share `O`, from 0 (none) to 1
  (as much as Earth's air, 21%).
- **Greenhouse strength** `G`: 1 for natural air. Strong greenhouse gases
  raise it, scrubbing lowers it.
- **Water** `w`: the share of the surface covered by water or ice, 0 to 1.
- **Temperature**:
  `T = 278 K × (L × (1 − albedo))^0.25 / √a + 33 K × P^0.6 × G`, with the
  star's luminosity `L` in L☉ and the distance `a` in AU. A moon takes its
  planet's distance. This gives Earth 287 K and comes within 10% of Venus.
- **Albedo**: `0.3 + 0.3 × ice cover`. Water is ice below 273 K. So ice
  cools a world, and a frozen world needs a push before it thaws and then
  stays warm by itself.
- Water is liquid from 273 to 373 K at 0.01 atm or more.
- **Radiation** `ρ`, from 0 to 1:
  `ρ = clamp((dose × e^(−P) × field − 0.1) / 0.9)`, with
  `dose = 0.5 + 0.5 × starlight × activity`. Starlight is `L / a²`; activity
  is 3 for red dwarfs, 2 for stars younger than 1 Gyr, else 1. `field` is
  0.3 with a magnetic field, natural or generated, else 1.

Natural fields, and which worlds can hold air at all, stay as they are:
giants, and rocky planets and super-Earths of 0.5 Earth masses or more that
are not tidally locked, have a field; a world whose escape velocity is less
than 3 times the thermal speed of nitrogen cannot be given air, and just
above that, added air leaks away by `10 × e^(−ratio²)` of its pressure a
year.

## Habitability

From 0 to 100. It says how much life support people need (see
[economy.md](economy.md#life-support)). How many can live on a world depends on
its size alone, except at habitability 0: there it takes
[infrastructure](economy.md#infrastructure) (human).

**Gates.** If any of these fails, habitability is 0 (human):

1. The world has a solid surface.
2. Surface gravity is within 0.05 to 2.5 g.
3. Pressure is within 0.1 to 5 atm.

**Factors.** Past the gates, four factors multiply:

`habitability = 100 × temperature × air × water × radiation`

| Factor | Value |
|--------|-------|
| Temperature `t` | 1 within 10 K of 288 K, falling evenly to 0 at 60 K away |
| Air | `0.4 + 0.6 × b`, where `b` rises from 0 to 1 as the oxygen pressure `0.21 × O × P` goes from 0.06 to 0.16 atm; `b` is 0 above 0.5 atm (toxic) |
| Water | 0.5 if there is none or it is frozen; from 0.5 to 1 as liquid water covers 0 to 40%; 1 up to 80%; down to 0.8 at 100% |
| Radiation | `1 − 0.6 × ρ` |

- They multiply because each can spoil a world alone: a world at 200 K is
  not livable however good its air is.
- Above 0 some life from Earth survives in the open and people can go
  outside with light gear, and the number of people is no longer limited by
  [infrastructure](economy.md#infrastructure), which raises output instead.
  There are no other thresholds: colonies do not change type, and life support
  needs fall evenly.
- The bands belong to the species. The numbers here are for humans. For
  [another species](life.md#subject-species) the gravity, temperature and pressure of
  its home world take the place of 1 g, 288 K and 1 atm: the limits of gravity
  and pressure and the oxygen it needs scale with them. Body details give the
  habitability for humans, and below it that for each species in our polity.
- Body details list what lowers habitability, worst first, with what fixing
  each one alone would gain. If starlight keeps an atmospheric processor from a mild
  temperature, they say how close it can get, and count only that. A world at 0
  says whether it can be improved: whether a processor could raise it above 0 with
  some targets, automatic or set by hand. The filter of the
  [galaxy list](../interface.md#galaxy-map) uses the same rule.

## Health

Conditions people did not evolve for wear them down (human). The strain
divides births and multiplies the base death rate (see
[economy.md](economy.md#population)):

`strain = 1 + 0.15 × |log2 g| + 0.05 × (1 − t) + 0.05 × (1 − b) + 0.1 × (1 − water) + 0.15 × ρ`

- `g` is the surface gravity in Earth's, `water` the water factor above. On
  a world that fails a gate, `t`, `b` and `water` count as 0.
- Orbital habitats are climate-controlled: only gravity matters there. The
  standard habitat has microgravity and a gravity strain of 0.65; all others
  have none.
- Technologies lower the gravity part. Births fall below deaths at a strain
  of about 1.94 without decadence, sooner with it.

## Facilities

Both work only on worlds with a solid surface, at a surface colony, and both
need life support output above what the colony's people need (human).

### Atmospheric processor

Changes the air toward three targets the player sets:

| Target | Range | Rate per unit of effort and year |
|--------|-------|----------------------------------|
| Pressure | 0 to 5 atm | 0.0002 atm |
| Oxygen | 0 to 100% of Earth's share | 0.02 points |
| Greenhouse strength | 0.5 to 3 | 0.0005 |

- `effort = √(surplus workers / 1000) × terraforming technologies / area`,
  where the surplus workers are the life support workers beyond the need and
  `area` is the world's surface over Earth's.
- Effort is split evenly over the targets that are not reached yet; what one
  of them does not need goes to the others. The surplus is what neither the
  people nor a magnetic field generator need. Once all targets are reached, the processor needs nothing: changes are permanent, apart from air
  that leaks from small worlds.
- Automatic targets (default): 1 atm, 100% oxygen, and the greenhouse
  strength that brings the world closest to 288 K. While its water is frozen
  the greenhouse target is at least what melts the ice. The player can set
  each by hand.
- On a world with people of [another species](life.md#subject-species) the automatic
  pressure and temperature are those of the species of our most populous colony there.
  All processors on the world follow it, so that they do not undo each other's work.
- With automatic allocation, a fifth of the workers that the needs leave over
  become surplus while there is work (see
  [economy.md](economy.md#allocation-automation)). An unstable world gives
  less, as its people obey only in part (see [economy.md](economy.md#allocation)).
- Construction automation builds a processor only where the targets would
  raise habitability, and never on a world with native life.
- Oxygen needs at least 0.1 atm, greenhouse strength any air at all, and a
  world that cannot hold air gets no more of it.

Mars (0.28 of Earth's area) with a tenth of all workers as surplus, to 1 atm
of breathable, warm air:

| People | Years | With terraforming technologies (×3) |
|--------|-------|--------------------------------------|
| 1 million | 570 | 190 |
| 10 million | 180 | 60 |
| 100 million | 57 | 19 |
| 1 billion | 18 | 6 |

So terraforming is a matter of centuries for small colonies and decades for
large, advanced ones: both kinds the sketch asks for.

### Deployed terraformers

A ship with a [terraformer module](ships.md#terraformers) gives a colony an
atmospheric processor at once. On an empty world it becomes one that needs no people. It works as if 50 000 workers were its surplus
(human): `effort = 7.1 × terraforming technologies / area`. Its targets are set like
those of any other, on F4, and automatic towing brings its world water. On Mars it
takes about 520 years to 1 atm of breathable, warm air, and a third of that with
terraforming technologies (×3).

- When a colony ship founds a proper colony there, the processor becomes a regular
  one, with the same targets: from then on it works with the surplus of the
  colony, so it stops if nobody was aboard (human).
- Unlike construction automation, the player can deploy one on a world with native life,
  which [dies](#native-life) of it.

### Magnetic field generator

A field while it runs. It takes life support work of 5% of the workers, before
technology, on top of what the people need. On a day when that is not there,
there is no field; the people come first and nobody dies for it. The player
can switch it off. It does nothing on a world with a natural field.

## Water

Water can be added but not removed (human), by bringing comets and asteroids
from the belts with a ship that has a tug module (see
[ships.md](ships.md#towing)).

- A comet adds 2% cover on an Earth-sized world, an asteroid 0.5%, both
  divided by `area`: a comet covers 7% of Mars.
- Six comets or 23 asteroids bring Mars to the best range. Belts do not run
  out.
- Comet belts are mostly far out. In the Solar System the Drover tug cannot
  reach the Kuiper belt and return; an asteroid for Mars takes it 12 to 20
  years. Five automatic Drovers and a colony of 10 million bring Mars to
  habitability 89 in about 110 years (measured).
- A "comet" stands for a whole campaign of diverted bodies: a single real
  comet holds far too little water.
- Native life is not harmed by the impact itself.

## Native life

A world's own life dies when terraforming has changed it enough: the
temperature by 10 K, liquid water to ice or back, the pressure across a class
boundary (0.001, 0.01, 0.5, 2 and 10 atm) or the oxygen pressure across one
(0.06, 0.16 and 0.5 atm). Water on a dry world does no harm. The factions react as to sterilizing it (see
[life.md](life.md#handling-alien-life)).

## Examples

| World | Temperature | Habitability | Strain |
|-------|-------------|--------------|--------|
| Earth | 287 K | 99 | 1.00 |
| Mars today | 208 K | 0 (pressure) | 1.51 |
| Mars, 1 atm | 239 K | 4 | 1.38 |
| and greenhouse strength 2.4 | 285 K | 18 | 1.34 |
| and 40% water | 285 K | 36 | 1.29 |
| and oxygen | 285 K | 89 | 1.24 |
| and a magnetic field | 285 K | 100 | 1.21 |
| Venus thinned to 1 atm, oxygen, half water | 332 K | 23 | 1.13 |
| the same at greenhouse strength 0.5 | 316 K | 46 | 1.11 |
| Moon | 254 K | 0 (pressure) | 1.73 |
| Earth-like planet of a red dwarf, no field | 288 K | 57 | 1.13 |
| the same with a field | 288 K | 92 | 1.04 |

## Technologies

| Technology | Effect |
|------------|--------|
| Atmospheric processors (guaranteed) | atmospheric processor facility, terraformer module |
| Room-temperature superconductors | magnetic field generator facility |
| Asteroid capture (guaranteed) | tug module, so comets can be towed |
| Pioneer microbes, biosphere design | effort +50%, +100% |
| Radioprotective genes | radiation costs neither habitability nor health |
| Gravity adaptation, pantropy | gravity strain −50%, −25% |
| Pantropy | wider gates: 0.03 to 3 g, 0.05 to 8 atm |

## Assumptions to confirm

- "Extra life support output" is read as the surplus above the need, so
  terraforming speed follows how many workers the player puts there.
- Orbital mirrors and shades are gone, because the human text lists only
  air, water and radiation as levers on a world.
- Gravity and pressure bands are the ones the old rules capped habitability
  at.
