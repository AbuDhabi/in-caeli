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
| Biomass | farms, habitable worlds | food |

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

## Deposits

Generated per body (step 8 in [galaxy.md](galaxy.md#pipeline)):

- Each deposit has a resource, a size (total amount) and an accessibility
  (mining cost multiplier).
- Deposit sizes and kinds follow the body type: metallic asteroids are rich
  in metals and rare elements; icy moons in volatiles; gas giants in
  volatiles and helium-3 (needs orbital skimming).
- A body's deposits are unknown until surveyed (see
  [ships.md](ships.md#survey)).
- Deposits deplete. Large bodies have deposits that last centuries; small
  asteroids run out.

## Colonies and installations

A **colony** is anything the player builds on or around a body. Types:

| Type | Population | Example |
|------|------------|---------|
| Settlement | yes, self-growing | home world, Mars colony |
| Habitat | yes, needs life support | orbital station, domed city on an airless moon |
| Outpost | crew only, no growth | mining base, research station |
| Automated site | none | robotic mine (needs automation technology) |

A colony has buildings (facilities). Each facility has a type, a count and a
condition. Facility types (first pass): mine, refinery, factory, farm,
power plant, habitat module, research lab, school, construction yard,
shipyard, spaceport, defense, administrative center.

Facilities need workers (population or automation), power and inputs, and
produce outputs. The daily production step is:

1. Compute power balance per colony.
2. For each facility, compute output = base × workers factor × power factor
   × modifiers.
3. Take inputs from the stockpile; if an input is short, output scales down.
4. Add outputs to the stockpile.

## Stockpiles and logistics

- Each colony has its own stockpile.
- Moving goods between colonies needs **freighters** (see
  [ships.md](ships.md)). Inside one system, automated logistics (on by
  default) moves goods by policy: keep N days of food, send surplus to the
  capital, and so on.
- Interstellar logistics requires FTL ships and is slower and costlier.
- Before freighters exist, colonies on the same body share one stockpile.

## Construction

- Each colony has a construction queue. Each item costs goods and
  **construction capacity** (from construction yards and their workers).
- Large structures (stations, ships) are built at shipyards or orbital
  yards and take weeks to years.
- Automation can fill the queue under a policy (see
  [interface.md](../interface.md#automation)).

## Population

- Population is counted in people (`int64`), grouped per colony into
  **pops**: groups that share a species and a faction mix. Do not simulate
  individuals.
- Monthly growth: births − deaths + migration. Birth rate depends on
  prosperity (falls as prosperity rises), policies, technology; death rate
  on food, health care, environment and violence.
- Habitability (from [galaxy.md](galaxy.md#planet-properties)) limits how
  many people a body supports without habitats.
- Pops have **needs** in order: food, shelter, safety, consumer goods.
  Unmet needs lower stability (see [politics.md](politics.md#stability-and-unrest)).
- Pops supply workers; some workers become scientists, soldiers, crew,
  according to schools and policies.

## Budget

The government (see [politics.md](politics.md)) has a budget:

- Income: taxes on production (a tax rate policy).
- Spending categories: public goods (infrastructure, health, education),
  private rewards (to coalition factions), military, research, construction.
- The budget split is a policy, set by the player through the government
  and limited by cabal influence.

No money currency in the first pass: the budget splits production capacity
and goods. Add a currency only if trade with aliens needs it.

## Open questions

- Markets and prices: none in the first pass; is a planned economy enough?
  Proposed: yes, until alien trade.
- Should private companies exist as a faction that builds on its own?
  Proposed: later, as an automation flavor.
