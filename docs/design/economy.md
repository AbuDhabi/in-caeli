# Economy, population and colonies

How resources, industry, construction and population work. Goal from the
[sketch](../sketch.md): raw resources become usable ones, machines big and
small are built, celestial objects are colonized and developed, and
populations are kept under control.

Code: `internal/sim`. Production and construction run on the daily tick;
population and budgets on the monthly tick (see
[architecture.md](../architecture.md#time)).

## Resources

Keep the list short. Each resource must have a clear role.

### Raw resources (mined from deposits)

| Resource | Found in | Used for |
|----------|----------|----------|
| Metals | rocky bodies, metallic asteroids | structures, machines, ships |
| Silicates | rocky bodies | construction, glass, electronics base |
| Volatiles | icy bodies, comets, gas giant atmospheres | water, air, propellant, chemicals |
| Rare elements | scattered, richer in some asteroids | electronics, advanced parts |
| Fissiles | rocky bodies, rare | fission power, weapons |
| Helium-3 | gas giants, regolith of airless bodies | fusion fuel (after fusion technology) |
| Biomass | exploited alien life | eaten when a colony runs out of food, tonne for tonne |

### Processed goods (made in industry)

| Good | Made from | Used for |
|------|-----------|----------|
| Food | biomass, volatiles | population |
| Alloys | metals | ships, large structures |
| Components | metals, silicates, rare elements | machines, ships, buildings |
| Electronics | silicates, rare elements | research, automation, ships |
| Propellant | volatiles | sublight ship travel |
| Consumer goods | components, biomass | stability, prosperity |

### Energy

Energy is not stored as a stockpile. Each colony has power supply and
demand; a shortfall lowers output of all facilities in proportion.

### Power plants

Three kinds (decision, human), each 1e6 workers and rated 1 000 MW. Code:
`internal/sim/power.go`.

| Plant | Output | Fuel | Build cost (t) | Yard-days |
|-------|--------|------|----------------|-----------|
| nuclear plant | 1 000 MW anywhere | 0.44 t fissiles a day at full output; none once fusion reactors are known | 2.5 M silicates, 500 000 alloys, 400 000 components, 100 000 electronics | 1 460 |
| solar plant | 1 000 MW in Earth's surface sunlight, scaled by starlight and air | none | 5 M silicates, 500 000 alloys, 500 000 components, 500 000 electronics | 730 |
| renewable plant (wind, hydro) | 1 000 MW on Earth; needs at least a thin atmosphere | none | 7.5 M silicates, 2 M alloys, 1 M components | 1 460 |

- Solar output is rating × starlight × e^(−0.5 (p − 1)), with starlight the
  star's luminosity over the distance squared (L☉, AU; a moon takes its
  planet's distance) and p the surface pressure in atm. Earth gives 1 000
  MW; an airless world at 1 AU 1 650 MW; Mars about 710; Jupiter's moons
  about 65; under Venus's air nothing. Real basis: sunlight is 1 361 W/m²
  above the air at 1 AU and falls with the square of the distance; Earth's
  air, clouds and weather let through about 60% on average.
- Renewable output is rating × (0.5 min(p, 1) + 0.5 × ocean cover / 0.71):
  half wind, growing with air density up to Earth's, and half hydro,
  growing with the water that drives rain and rivers. Below 0.01 atm
  (trace air, such as Mars) it makes nothing: real Martian air is about 1%
  as dense as Earth's, and wind power scales with density.
- Fission fuel: a light-water reactor burns about 160 t of natural uranium
  per GW-year (World Nuclear Association, Red Book), 0.44 t a day; a
  fissiles mine (1 000 t a day) fuels thousands of plants. Nuclear plants
  follow the load: they burn only for the demand solar and renewable
  plants leave. Without fissiles in stock they make nothing, and a colony
  holding less than a day's full burn is short of fissiles, so
  construction automation builds a fissiles mine where the body has a
  deposit and logistics delivers them. Colonies keep their fissiles:
  freighters do not take them home as surplus. The fusion reactor
  technology turns nuclear plants to fusion, whose deuterium and lithium
  are too little to track.
- Costs follow real material needs per average GW of output: nuclear
  plants need the least bulk (about 40 t of steel and 90 m³ of concrete per
  average MW) but the most precision parts; solar needs glass, silicon and
  electronics; wind and hydro the most concrete and steel (wind about 460 t
  of steel and 870 m³ of concrete per average MW). Silicates stand for
  concrete and glass.
- Technology: superconductors and Casimir storage raise all three kinds.
  Fusion reactor, aneutronic fusion and antimatter catalysis raise only
  nuclear plants (compact ones too), perovskite solar cells only solar
  plants.
- The build list on F4 leaves out plants that would make no power at the
  colony, and the build command refuses them.

## Deposits

Generated per body (step 6 in [galaxy.md](galaxy.md#pipeline)):

- Each deposit has a resource, a size (total amount) and an accessibility
  (mining cost multiplier).
- Deposit sizes and kinds follow the body type: metallic asteroids are rich
  in metals and rare elements; icy moons in volatiles; gas giants in
  volatiles and helium-3 (needs the gas giant harvesting technology). Mines
  offer only resources the colony's body has a deposit of. Skimmer ships
  also take helium-3 from giants' deposits (see
  [ships.md](ships.md#gas-giant-harvesting)).
- Solid worlds (rocky, super-Earth, dwarf planet) always have metals,
  silicates, rare elements, fissiles and volatiles, as real rocky bodies
  hold all of them; geology sets how concentrated and reachable they are.
  Sizes are per Earth mass (`depositBase` in `internal/gen/deposits.go`)
  times a draw from 0.3 to 3, times the factor below; access is drawn
  from the range.

  | World | Metals | Silicates | Rare elements, fissiles | Volatiles |
  |-------|--------|-----------|-------------------------|-----------|
  | Active: surface water, or 0.5 M⊕ or more | ×1, access 1 to 3 | ×1, 1 to 2 | ×1, 1 to 4 | water: ×1, 1 to 2; dry: ×0.05, 4 to 8 |
  | Dead: dry and under 0.5 M⊕ | ×0.3, 2 to 4 | ×1, 1 to 3 | ×0.3, 3 to 6 | ×0.05, 4 to 8 (polar ice, bound water) |

  Airless solid worlds also have helium-3 from the solar wind (access 4
  to 8). Icy worlds have volatiles (access 1 to 2) and, under the ice,
  silicates (×0.5, access 4 to 7) and metals (×0.3, access 5 to 8). The
  home world has easy deposits of all five (access 1). Saves keep the
  deposits they were generated with.
- A body's deposits are unknown until surveyed (see
  [ships.md](ships.md#survey)).
- Deposits deplete. Large bodies have deposits that last centuries; small
  asteroids run out.
- Captured asteroids (see [ships.md](ships.md#asteroid-capture)) add
  deposits of access 1 to the body they are brought to, also of resources it
  did not have. A body can thus hold two deposits of one resource; mines use
  up the first in the list, which is the captured one.

## Colonies and installations

A **colony** is anything the player builds on or around a body. Types:

| Type | Population | Example |
|------|------------|---------|
| Settlement | yes, self-growing | home world, Mars colony |
| Habitat | yes, needs life support | orbital station, domed city on an airless moon |

Outposts (crew only, no growth) and automated sites (worked by robots)
are retired (decision, human): a crew-founded colony is a settlement or a
habitat whose crew breeds, and a fully automated ship founds an empty one.
Old saves convert them to settlements or habitats by habitability; former
automated sites lose their robots and keep their facilities.

A colony has buildings (facilities). Each facility has a type, a count and a
condition. Facility types (first pass): mine, refinery, factory, farm,
power plant (nuclear, solar, renewable), habitat module, research lab, school, construction yard,
shipyard, spaceport, defense, administrative center.

Facilities need workers (population or automation), power and inputs, and
produce outputs. The daily production step is:

1. Compute power balance per colony.
2. For each facility, compute output = base × workers factor × power factor
   × modifiers.
3. Take inputs from the stockpile; if an input is short, output scales down.
4. Add outputs to the stockpile.

### Facility table

First-pass numbers, in `internal/sim/facility.go`. Amounts are tonnes per
facility per day at full staff and power. One facility stands for a large
installation: it employs a million people.

| Facility | Workers | Power (MW) | Makes | From |
|----------|---------|------------|-------|------|
| farm | 1e6 | 10 | 4 000 food | (nothing; a farm includes its processing; needs habitability 1 or more) |
| self-contained farm | 1e6 | 50 | 4 000 food | (nothing; enclosed, works at habitability 0 and in volcanic winters) |
| nuclear, solar, renewable plant | 1e6 | +1 000 rated | power; see [power plants](#power-plants) | nuclear: fissiles |
| mine | 1e6 | 20 | 1 000 000 / access of one raw resource (fissiles, helium-3: 1 000) | the body's deposit |
| refinery | 1e6 | 100 | 500 000 alloys / 500 000 propellant | 1 000 000 metals / 1 000 000 volatiles |
| factory | 1e6 | 80 | 400 000 components / 100 000 electronics / 40 000 consumer goods | 400 000 metals + 400 000 silicates + 10 000 rare / 200 000 silicates + 20 000 rare / 10 000 components |
| construction yard | 1e6 | 50 | one construction project at a time | |
| research lab, school | 1e6 | 50, 10 | 10, 1 research points per day (schools 3 with universal higher education) | |
| habitat module | 1e5 | 20 | housing for 1e6 people | |
| automated mine | none | 100 | as a mine | the body's deposit |
| automated factory, research lab, construction yard | none | 400, 250, 250 | as the full one | as the full one |
| automated nuclear, solar, renewable plant | none | +500 rated | power | nuclear: fissiles |
| inflatable habitat | 1e5 | 20 | housing for 1e6 people | |
| hollow asteroid habitat | 1e5 | 20 | housing for 1e6 people | |
| arcology | 5e5 | 150 | housing for 1e7 people | |
| fermentation plant | 1e5 | 1 600 | 4 000 food | 8 000 volatiles |
| O'Neill cylinder | 6e6 | its own | housing for 5e7 people, 25 000 food | |
| shipyard, spaceport, defense | 1e6 | 50 to 100 | (later milestones) | |
| administrative center | 1e6 | 20 | no stability penalty for distance from the capital; one per colony | |
| planetary laser battery | 1e6 | 500 | fights fleets, see [ships.md](ships.md#military-technologies) | |
| orbital fortress | 5e6 | 500 | the same | |
| minefield | none | none | the same; used up | |
| compact habitat, farm, nuclear plant | 1/100 of the full one | 1/100 | 1/100: housing for 10 000, 40 food, 10 MW | as the full one |

Mines and factories choose a product when built; `mine (metals)` and
`mine (silicates)` are different entries. Build costs (goods taken when
construction starts) are in the code table; build times are below.

Scale (decision, human): costs and flows are near real industry. A
facility for a million workers costs about 1 to 9 million tonnes, 5 to 9 t
per worker (a farm 1 t), and a mine, refinery or factory moves its own
build cost in days to weeks. Of each cost, silicates (structure, regolith
shielding) are 2.5 times the other goods together: a factory costs 5
million t silicates, 1 million t alloys, 1 million t components and 50 000
t electronics. Mines of the bulk resources (metals, silicates, volatiles)
and of rare elements, which electronics need, take a million tonnes a day;
mines of fissiles and helium-3 a thousandth of that. Ships keep their real
masses and costs, so they are cheap next to facilities; shipyard time
limits them.

Facilities from Military technologies (decision, human), costs in t:

- Planetary laser battery: 7.5 M silicates, 2 M alloys, 2 M components, 1 M
  electronics.
- Orbital fortress: 30 M alloys, 10 M components, 2 M electronics.
- Minefield: 500 000 alloys, 500 000 components, 200 000 electronics.

Facilities from Engineering technologies (which ones: decision, human; the
numbers are first-pass):

- Automated mine: a mine without staff that uses 5 times the power and more
  components and electronics to build. Construction automation builds it for
  a short raw resource when a colony of a million people or more has no
  free workers for a mine.
- Inflatable habitat: houses as many as a habitat module for 1.5 instead of
  8.75 million t of goods, in half the time.
- Hollow asteroid habitat: only for colonies in an asteroid or comet belt.
  It takes no goods, but 20 million t of the belt's unmined deposits, in
  proportion to what is left of each. It cannot be moved.
- Arcology: ten habitat modules' housing in one building, for 56.5 million t
  and half the staff.
- O'Neill cylinder: houses and feeds 50 million people and powers itself,
  for 332 million t and 20 yard-years. It needs at least 0.1 of Earth's
  starlight (about 3 AU from the Sun). Volcanic winters do not touch its
  farms.
- Fermentation plant (after precision fermentation, a Biology technology;
  decision, human): food from volatiles with a tenth of a farm's staff.
  Its 1 600 MW are about 10 kWh per kg of food, as real gas fermentation
  uses, so with its power plants it takes more workers than a farm until
  power technology improves. Farm output technologies raise it, and
  volcanic winters do not touch it. It costs 1.12 million t. Automation
  never builds it.
- Self-contained farm (after vertical farming, a core Biology technology):
  a farm that is enclosed, so it works on bodies with habitability 0 and
  in volcanic winters, like an O'Neill cylinder's farms. It has the same
  staff, output, cost and build work as a farm, but uses 5 times its
  power for lights and climate control. Basic farms use the local
  environment, so at habitability 0 they stand idle, without staff, and
  cannot be built. Compact farms work there: they are part of an enclosed
  colony module, whose colonists would starve otherwise (decision, human).
  Farms on such bodies in saves from before this rule become
  self-contained ones. Construction automation builds self-contained
  farms instead of farms where habitability is 0.
- Housing automation builds hollow asteroid habitats in belts, else
  inflatable habitats once known, else habitat modules.

Facilities from Computing technologies (which ones: decision, human; the
build costs are first-pass):

- Automated factory (industrial robotics), research lab (robot scientists)
  and construction yard (swarm robotics) do the same as the ones with
  staff, for 5 times the power. Automated nuclear, solar and renewable
  plants (automated power generation) make half the power, nuclear ones for
  half the fissiles. All cost twice the components and 100 000 t more
  electronics, and carry the accident risks of the ones with staff. No
  faction runs them, so disloyalty does not lower their output.
- Construction automation builds them only when a colony of a million
  people or more has less than a million free workers (decision, human):
  automated plants while power is short, also when the plants there lack
  staff; an automated mine or factory for a shortage; automated consumer
  goods factories and research labs for the policy, while the ones there are
  in full use. It never builds construction yards of either kind.
- Required staff: six technologies cut the staff of every facility by 10 or
  20% each. The cuts multiply (decision, human), so all six leave about
  42%. Reversible computing cuts the power facilities use by 25%.

Compact facilities (decision, human): a compact habitat, compact farm and
compact nuclear plant are separate facility types at 1/100 of the full one
in workers, power, output, build cost and build work, sized for 10 000
people: a colony module's 8 000 colonists, the founding ship's crew and
some growth. A compact relay, 1/100 of a relay station, comes from a
founding ship's entanglement relay and reaches only as far as a ship's
relay (see [ships.md](ships.md#light-lag)). They come only with colony ships (see
[ships.md](ships.md#as-implemented)) and cannot be built, except compact
relays after long-coherence entanglement; a colony grows by
building full facilities. Freighters can move them like any facility.

Production details:

- Workers are 40% of the population, 44% with neural regeneration. Each facility row (type and product)
  has a staffing weight, 0 or more. Rows with a weight share the workers:
  each is staffed to a share of its full staff proportional to its weight,
  up to what it can use, and what a capped row cannot use goes to the
  others. Rows of weight 0 then take what is left, in table order. Each
  facility that uses power also takes the power plant workers that power
  it (the colony's plant workers over its plants' capacity in MW, since
  every plant is staffed to the same share), so a small colony (10 000 people are 0.4% of a farm's workers)
  still runs its farm with power (counting power technologies). If the
  plants cannot power every facility that gets staffed, each takes the
  same share of the plant workers it needs; that share is set so the
  plants power what is staffed, and the workers short for it leave whole
  facilities idle instead of running all of them on too little power
  (decision, human: power comes first). Power plants take any workers
  left over.
- Staffing is automatic or manual per colony (decision, human, after M13).
  Automatic sets the weights daily from the day before: farms 100,
  consumer goods factories 5, rows making something the colony ran short
  of 4, rows whose product has 90 days of the larger of its use and output
  in stock 0.5, everything else 1. Manual keeps the player's weights,
  starting from the automatic ones; changing a weight switches to manual.
  A labor shortage thus idles mostly the low-weight rows, but every
  weighted row keeps some staff. Facilities without staff of their own come
  before all others, unless their weight is 0: they only need the plant
  workers for their power.
- Facilities take only workers they can use. A colony with 90 days of food
  or consumer goods in stock staffs its farms or goods factories for 1.1
  times what its people use, not more. A factory or refinery with an input
  out of stock takes nobody (and still reports the shortage). The workers
  this frees go to the next facilities.
- Power supply covers demand or all facilities slow down in proportion.
- Facilities run in table order, so mines run before the factories that
  use their output. Goods reserved for unpaid construction are off limits
  to factories, so a factory cannot starve the queue that would build more
  factories.
- People eat 0.5 kg of food and use 1 kg of consumer goods per day
  (behavioral economics -15%, basic income +20%). When food runs out they
  eat biomass instead. Freighters leave a colony its biomass, as they do
  its food.
- Ships parked at a colony that need more propellant or helium-3 than its
  stock holds make that a shortage, so construction automation builds a
  propellant refinery (or a helium-3 mine where the body allows one).

### Starting colony

The home world starts with 8 billion people, 60 days of food and consumer
goods, 50 million t each of silicates, alloys and components, 5 million t
electronics and 20 million t propellant, the starting ship classes,
and: 1 100 farms, 50 power plants (20 nuclear, 20 renewable, 10 solar;
the renewable or solar ones become nuclear where they would make less
than half their rating), fissiles for 60 days of the nuclear plants, mines
(40 metals, 30 silicates, 5 volatiles, 1 rare elements, 1 fissiles), 10
refineries (alloys), factories (60 components, 10 electronics, 200 consumer
goods), 50 construction yards, 100 research labs, 100 schools, a shipyard,
a spaceport and an administrative center. The home world always has easy (access 1)
deposits of metals, silicates, volatiles, rare elements and fissiles.

## Stockpiles and logistics

- Each colony has its own stockpile.
- Moving goods between colonies needs **freighters** (see
  [ships.md](ships.md)). Inside one system, automated logistics (on by
  default) moves goods by policy: keep N days of food, send surplus to the
  capital, and so on.
- Interstellar logistics requires FTL ships and is slower and costlier.
- Before freighters exist, colonies on the same body share one stockpile.
- As implemented (M5): automated logistics is on (Automatic) by default.
  Every day it finds what each colony will lack when a freighter leaving
  today arrives, if its use goes on as yesterday, and sends idle
  freighters (ships with cargo bays and no colonists, at the capital) with
  goods from the capital. A freighter unloads at the colony and flies back.
- Predicted need (decided, human): for every good, a colony's net use is
  what it used yesterday beyond what it made, not counting construction
  and ship building; for food and consumer goods, at least what its people
  need, even when they went short. The trip is the one the fastest
  freighter class would take from the capital with a full hold, in whole
  days, since freighters unload at the daily step. Logistics fills each
  colony up to trip + KeepDays (90) + 30 days of net use, plus what its
  construction queue still needs, counting goods already on the way. It
  sends once the shortfall is 30 days of use or a full hold of that
  freighter class, whichever is smaller (in full holds when a hold is
  smaller), or at once when the construction queue lacks goods. So a
  colony still has KeepDays of use when the goods arrive, and freighters
  do not fly a day's goods each day; nearby colonies top up whenever a
  freighter is free. The capital keeps KeepDays of its own net use of
  each good; colonies take what is left in list order, food and consumer
  goods first. A freighter whose loaded trip takes longer than the
  estimate + KeepDays stays home, so slow ships do not hold goods in
  transit that the colony counts on.
  Advised mode lists the deliveries for the player to accept; Manual moves
  nothing. On the way back a freighter carries the colony's surplus (all
  goods except food, consumer goods, propellant and goods its construction
  queue needs) to the capital, loading first what the capital is short of,
  and unloads it there. When the capital is short of a good (ships waiting
  for fuel count) that another colony can spare, and no freighter is
  bound for that colony, logistics fetches it: an idle freighter at that
  colony brings its surplus, or an idle, empty one flies there from the
  capital.
- Loading time (decision, human): goods and kits change place at once, but
  the ship cannot leave until its loading time is over: 1 000 t a day per
  staffed and powered spaceport, 100 t a day without one. Unloading counts
  the same, and one after the other. Rotating skyhooks double the ports'
  speed. Propellant, supplies and people take no time. Logistics counts the
  loading in its trip estimate. A ship ordered away while loading shows its
  departure in its details.
- Moving facilities (decided, human): a freighter at one of the player's
  colonies can dismantle facilities into its hold and reassemble them at
  any colony, for free and only the loading time, in steps down to 1% of a facility. A
  dismantled facility takes its build cost in tonnes of hold space (a
  factory 7 050 000 t, beyond any freighter of the starting classes). Any facility may go anywhere, even where it cannot
  work (a mine on a body without the deposit). A colony counts facilities
  in hundredths, but only whole facilities work, take staff and use power:
  2.6 factories work as 2, and 0.4 as none. Kits aboard go to the colony
  when the ship founds one or is scrapped, and are lost with the ship.
  Old saves need no migration. Code: `LoadFacility` in
  `internal/sim/logistics.go`.
- Facility targets (decided, human): each facility row of a colony has a
  target, the whole facilities the colony wants. In Automatic logistics,
  every day, idle automatic freighters move facilities above a colony's
  target to colonies below theirs, counting kits already on the way. The
  player can set a target for any unlocked, movable facility that suits the
  body, also when the colony has none; a target does not build it. A
  freighter at a colony with a surplus dismantles what fits its hold
  (halving the load until the trip works) and carries it over; if none is
  there, one idle freighter flies there empty to fetch it: one at the
  capital if there is one, else one idle at another colony (so surplus at
  the capital is not left waiting while goods deliveries keep its own
  freighters busy). On arrival it loads the facilities before goods
  deliveries can claim it, and goes home with the colony's surplus goods
  if the facilities are gone. Surplus counts whole facilities above the
  target and a partial one left over (it does not work where it is), and
  administrative centers never move. Goods deliveries go first.
  Targets are automatic or manual per colony, like staffing weights.
  Automatic, set daily: a colony whose workers run out keeps, of each
  farm, power plant, mine, refinery, factory, construction yard, research
  lab, school and terraformer row, the facilities its staff uses (count ×
  staffed share, rounded up), but keeps all of a row idle for lack of
  inputs or a full stock; other types keep their count, except habitat
  modules (see below). A colony with at
  least a million free workers keeps everything, wants a first
  construction yard, and wants one more of what construction automation
  would queue next when another colony can spare it. Either way, a colony
  keeps only the habitat modules it needs to house its people with 25%
  headroom beyond what its world supports (none on a world habitable
  enough), so freighters can move the rest; a resettlement destination
  keeps all of them for newcomers. Manual: the player's
  targets on F4; a facility the colony builds raises its target by one.
  Switching to manual, or setting a target, starts from the automatic
  targets. Old saves need no migration: automatic targets are set before
  logistics runs. Code: `internal/sim/targets.go`.
- Relay station (after the entanglement relay technology): 1 000 workers,
  5 MW, 50 components and 50 electronics. A colony with one gets orders and
  reports without light lag if the capital has one too.
- Relays by population (decision, human): one relay station serves a
  billion people and a compact relay 10 million; multiplexed entanglement
  doubles both. A colony with more people than its relays serve has relay
  lag: its people over the people its relays serve, in hours, to the
  nearest hour (half the relays it needs: 2 hours). See
  [ships.md](ships.md#as-implemented). Construction automation adds relays to a colony
  that has at least one, with 5% headroom; the first is the player's call.
  Colonies with a relay station in older saves got the stations they need.
- Long-coherence entanglement (decision, human): relay stations, built or
  queued, become compact relays one for one, with half the difference in
  goods refunded. Compact relays can then be built, serve as many people
  as a station did and reach any distance; stations can no longer be built.
- Laser sail station (after laser sails): 100 000 workers, 500 MW,
  5 M silicates, 1 M alloys, 1 M components and 200 000 electronics. Ships
  with a laser sail save propellant at its body (see
  [ships.md](ships.md#as-implemented)). Automation does not build it.
- Terraformer (after atmospheric processors): 100 000 workers, 200 MW,
  2 000 alloys and 1 000 components. Its daily goods depend on the option
  the colony picks; see [galaxy.md](galaxy.md#terraforming).

## Construction

- Each colony has a construction queue. Each item costs goods and
  **construction capacity** (from construction yards and their workers).
- Build times (decided, human: present-day pace). Each facility takes a
  number of yard-days, the days one construction yard needs at full staff
  and power. Real references: gas power plants take about 2.5 to 4 years
  to build and nuclear ones about 7.5 (world median); a chip fab about 2
  years from groundbreaking; large factories 1 to 3 years.

  | Facility | Yard-days | About |
  |----------|-----------|-------|
  | relay station, minefield | 180 | 6 months |
  | farm | 365 | 1 year |
  | school | 545 | 1.5 years |
  | inflatable habitat | 365 | 1 year |
  | factory, fermentation plant, construction yard, research lab, habitat module, hollow asteroid habitat, defense, administrative center | 730 | 2 years |
  | mine, automated mine, refinery, spaceport, laser sail station, planetary laser battery | 1 095 | 3 years |
  | solar plant | 730 | 2 years |
  | nuclear and renewable plant, shipyard, terraformer | 1 460 | 4 years |
  | arcology | 2 920 | 8 years |
  | orbital fortress | 3 650 | 10 years |
  | O'Neill cylinder | 7 300 | 20 years |

- Parallel yards (decided, human): yards mainly add parallel projects. The
  colony's yards (count times staffing and power) run one queue item per
  whole yard, in queue order; an item whose goods are not in stock waits
  and lets later ones go first, and pays its goods when it starts. When
  there are fewer items than yards, the yards are shared evenly among
  the items, and n yards on one item build it √n times as fast (more crews
  on one site get in each other's way). Construction technologies
  multiply the speed.
- A colony without a yard builds one item at a time as if it had 0.1 of a
  yard (a farm in 10 years), plus 0.1 for each ship construction module in
  orbit, so new colonies should get a yard by freighter
  (see [ships.md](ships.md)).
- Construction automation keeps up to one item per yard queued (at least
  two), and counts the workers queued facilities will need against the
  free workers.
- Saves from before these build times keep each queued item's share done.
- Automation can fill the queue under a policy (see
  [interface.md](../interface.md#automation)).
- The queue runs in order; an item waits until its goods are available,
  and later items go first meanwhile. Removing a paid item loses its goods.
- Construction automation (Automatic by default), once a day, adds one item
  while the queue is shorter than 2: first a farm if food production is
  under 105% of consumption, then a power plant if supply is under 105% of
  demand (each only while every existing farm or plant is at least 99%
  staffed: idle ones mean too few workers or a full stock). Free fuel first
  (decision, human): a renewable plant where it makes at least half of
  what a nuclear plant would, both with technology, else a solar plant
  where it does, else a nuclear plant; no
  nuclear plant while the colony is short of fissiles (the shortage builds
  a fissiles mine instead), then (if at least a million workers are free) a mine, refinery
  or factory for a short resource, then an administrative center at a
  colony other than the capital that has none, then the policy: the category with the
  highest weight divided by (1 + items the policy built in it). Industry
  builds consumer goods factories, housing habitat modules, research labs,
  defense defenses. Default weights: industry 3, housing 0, research 1,
  defense 1. Advised mode shows the same choice as a proposal.
- Ship first (decided, human): in Automatic mode, construction automation
  does not queue a facility that a freighter is bringing, or that another
  colony has a surplus of while automated logistics is Automatic and an
  automatic freighter exists; it raises the colony's target instead (see
  facility targets above).
- Some facility types need a technology first (see
  [technology.md](technology.md#as-implemented)): habitat modules, shipyards
  and defenses. The policy skips a category whose facility is still
  locked.
- Technology modifiers multiply output: mining (mines), farming (farms),
  industry (refineries and factories), power (all power plants) and
  construction (yard capacity).

## Population

- Population is counted in people (`int64`), grouped per colony into
  **pops**: groups that share a species and a faction mix. Do not simulate
  individuals.
- Monthly growth: births − deaths + migration. Birth rate depends on
  prosperity (falls as prosperity rises), policies, technology; death rate
  on food, health care, environment and violence.
- Habitability (from [galaxy.md](galaxy.md#planet-properties)) limits how
  many people a body supports without habitats: 2e8 people per point, 25%
  more with engineered soil ecosystems.
  A colony is a settlement while its world's habitability is 30 or more
  and a habitat below that; it changes type at the monthly step when
  habitability crosses 30. Pantropy lowers the limit to 20, also for worlds
  held at 29 by thin or thick air, but not for gravity outside 0.05 to
  2.5 g. Habitat colonies that a technology lifts over the limit become
  settlements at the next monthly step: they gain room but live in the
  world's own gravity (decision, human).
- First-pass rates per year: births 3% × (1 − population / capacity),
  deaths 0.8% plus 50% × the share of food missing over the month.
  Medicine and policies cut the 0.8% (see
  [technology.md](technology.md#as-implemented)).
  Fractions of a person carry over to the next month, so a founding crew
  of a few dozen grows, slowly. A colony with nobody in it has no
  stability to lose and cannot secede.
- Gravity strain in habitats (decision, human): a habitat colony has a
  strain of ×1.65 on any world, lowered by the gravity strain modifier like
  a settlement's, until rotating habitats remove it. Without help its
  births fall below its deaths after a few prosperous years.
- Gravity strain: in a settlement, surface gravity away from 1 g divides
  births and multiplies the 0.8% deaths by `1 + 0.15 × |log2 g|`: ×1.21
  on Mars (0.38 g), ×1.39 on the Moon (0.17 g), ×1.15 at 2 g. The gravity
  adaptation technology halves the strain's excess. F4 shows the strain on the society
  line.
- Pops have **needs** in order: food, shelter, safety, consumer goods.
  Unmet needs lower stability (see [politics.md](politics.md#stability-and-unrest)).
- Pops supply workers; some workers become scientists, soldiers, crew,
  according to schools and policies.

## Budget

The government (see [politics.md](politics.md)) has a budget:

- Income: taxes on production (a tax rate policy).
- Spending categories: public goods (infrastructure, health, education),
  private rewards (to coalition factions), military, research, construction.
- The budget split is a policy the player sets through the government. Its
  limit is the factions' reaction, not a cost (see
  [politics.md](politics.md#the-player-and-the-government)).

No money currency in the first pass: the budget splits production capacity
and goods. Add a currency only if trade with aliens needs it.

## Open questions

- Markets and prices: none in the first pass. Decided: alien trade is
  barter, so no currency is needed for it.
- Should private companies exist as a faction that builds on its own?
  Proposed: later, as an automation flavor.
