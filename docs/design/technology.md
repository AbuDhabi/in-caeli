# Technology and research

How research works. Goals from the [sketch](../sketch.md):

- Technology is based on real-world and plausible theoretical concepts.
- Two necessary exceptions: FTL communication and FTL travel. One kind of
  each, with upgrades. FTL comms come early; FTL travel comes after it.
- The player researches **mostly blind**: they choose fields to focus on,
  not specific technologies. Beyond basic technologies, nothing is
  guaranteed; breakthroughs are random picks. No two games share an optimal
  path.

Code: `internal/sim` (research progress, effects), technology table as a Go
slice in the same package (see
[architecture.md](../architecture.md#content-data)).

## Fields

Research capacity splits across fields. Each field covers one broad area:

| Field | Covers |
|-------|--------|
| Physics | energy, propulsion, sensors, FTL comms, FTL travel |
| Engineering | materials, construction, spacecraft, habitats, mining |
| Computing | automation, AI, communication networks, cryptography |
| Biology | medicine, agriculture, genetics, xenobiology, terraforming |
| Society | administration, propaganda, policing, economics, culture |
| Military | weapons, armor, defenses, doctrine |

Six fields is the planned count. Do not add fields without a design change
here.

## Research points

- Each colony produces research points from research facilities, scientists
  in the population, and modifiers (stability, policies, technologies).
- The player sets a **focus** per field: a weight from 0 to 10. Points split
  in proportion to the weights. Automation can set focus by policy.
- Points accumulate per field every day (daily tick).

## Breakthroughs

When a field's accumulated points reach its **threshold**, a breakthrough
happens:

1. Subtract the threshold from the field's points.
2. Build the **eligible pool**: technologies in this field whose
   prerequisites are all known and that the player does not know yet.
3. If a **core technology** of this field is eligible, take it (core
   technologies are guaranteed, see below). If several are eligible, take
   the one with the lowest `TechID`.
4. Otherwise draw one technology from the pool at random, weighted by its
   `weight` value and the `difficulty.tech_luck` setting.
5. The threshold for the next breakthrough in this field rises:
   `threshold = base * 1.15^k`, where `k` is the number of breakthroughs
   already made in this field.

The player sees the field's progress bar, but not the pool. After a
breakthrough, the event log names the new technology and explains its
effect.

### Tech luck

`difficulty.tech_luck` changes the draw:

- `harsh`: pure weighted random.
- `normal`: technologies that have been eligible for a long time get a
  growing weight bonus, so nothing stays out of reach forever.
- `kind`: as `normal`, plus a bonus for technologies in sub-areas where the
  player has the fewest technologies.

### Hints

To make "mostly blind" not fully blind:

- Each field shows its sub-areas (for Physics: energy, propulsion, sensors,
  FTL) and how many technologies the player knows in each, not how many
  exist.
- Some events and discoveries (surveying an anomaly, alien contact, a
  scientist faction's demands) give a **lead**: a temporary weight bonus for
  one sub-area, shown in the UI.

## Technology data

Each technology is a struct like this:

```go
type Tech struct {
	ID       TechID
	Name     string
	Field    Field
	SubArea  string   // for hints, e.g. "propulsion"
	Core     bool     // guaranteed when eligible
	Weight   float64  // relative chance in the draw; 0 means 1
	Requires []TechID // all must be known
	Effects  []Effect // what it unlocks or modifies
	Text     string   // one or two sentences for the event log
}
```

`Weight` is 0 when a table entry leaves it out, so the draw treats 0 as 1.
Use values above 1 for common technologies and between 0 and 1 for rare
ones.

Effects are a small set of kinds: unlock a building, unlock a ship
component, unlock a policy, modify a named number (for example `+10%
mining output`), unlock an action. Keep effect kinds few and general.

## Core technologies

Core technologies form the guaranteed backbone. Each field has 3 to 6 at the
start of its chain. Two core chains matter most:

### FTL communication ("entanglement relay")

- **Core**, Physics field, eligible from the start, so it is usually one of
  the first few breakthroughs.
- Technobabble: stable macroscopic entangled particle pairs carry
  information instantly between paired relay stations.
- Before it: orders and reports between bodies travel at light speed.
  Inside one system this means delays of minutes to hours (see
  [ships.md](ships.md#light-lag)). That is annoying but playable.
- After it: relay stations give instant communication. Each relay pair must
  be built at both ends, so new colonies and ships need relays (cheap,
  but not free). Every relay also retransmits: an order to a place without
  a relay goes instantly to the player relay nearest it and on at light
  speed from there (see [ships.md](ships.md#light-lag)).
- Upgrades (non-core, random): more bandwidth (more ships/colonies per
  relay), smaller relays (fit on small ships), longer coherence (lower
  upkeep).

### FTL travel ("warp drive")

- **Core**, Physics field. Requires FTL communication, the fusion drive and
  spacetime metric engineering, all three also core Physics technologies.
  Because every prerequisite is core, FTL travel cannot be blocked by bad
  luck in the draw; it always comes after FTL comms and fusion drives, as
  the sketch demands.
- Technobabble: the drive compresses spacetime ahead of the ship and expands
  it behind; the ship does not move locally and feels no acceleration.
- Ships travel freely: to any system or to any point between systems, and
  they can change course in flight. Range is limited by warp fuel and
  supplies, not by fixed routes.
- The drive does not work deep in a star's gravity well (inside the warp
  limit, about 2 AU for a Sun-like star), so ships still use sublight drives
  inside systems.
- Speed in light-years per day, upgraded by random technologies. Starting
  speed: about 0.1 ly per day.
- Details in [ships.md](ships.md#ftl-travel).
- Warp fuel is helium-3. Gas giant harvesting (gas and ice giants; named
  helium-3 skimming before) is also core, right after the warp drive, so
  a home system without helium-3 on a rocky body still gets warp fuel.
  It allows helium-3 mines on giants and unlocks the helium-3 skimmer and
  propellant refinery ship modules (see
  [ships.md](ships.md#gas-giant-harvesting)).

No other FTL method exists. Do not add wormholes, jump gates or hyperspace
lanes.

## Content guidelines

- Name technologies after real concepts where possible (fusion reactors,
  carbon nanotube tethers, closed-loop life support) and plausible
  extrapolations (metallic hydrogen, room-temperature superconductors).
- Avoid generic "+5% weapons" technologies; each technology should change
  something a player can name.
- Aim for 25 to 40 technologies per field in the first full content pass.
- Dangerous technologies (self-replicating machines, strong AI, antimatter)
  may raise the chance of world-destroying accidents (see
  [politics.md](politics.md#catastrophes-and-decay)). That risk is part of their
  effect text.

## As implemented

The first pass (milestone M3), in `internal/sim/tech.go` and
`internal/sim/research.go`:

- 60 technologies, 9 to 11 per field, 3 to 6 core per field. Core chain in
  Physics: entanglement relay (no prerequisites), fusion reactor, fusion
  drive (requires the reactor), spacetime metric engineering (requires the
  relay), warp drive (requires the relay, the fusion drive and metric
  engineering), gas giant harvesting (requires the reactor).
- Research points: 10 per research lab and 1 per school per day, scaled by
  staffing and power, times the research modifier.
- Base threshold 200 000 points. With the starting colony (about 2 000
  points per day) and even focus, FTL comms arrive after about 2 years and
  the warp drive after about 8 years; full Physics focus is much faster.
- Effect kinds: unlock a facility, unlock a ship component, unlock a
  policy, unlock an action, modify a named number (mining, farming,
  industry, power, construction, research; values add up, so two +10%
  technologies give +20%). Components, policies and actions are names only
  until the milestones that use them (M5, M6).
- Gravity adaptation (Biology, medicine; requires gene therapy) lowers
  the gravity strain modifier by 50% (see
  [economy.md](economy.md#population)).
- Locked facilities: habitat modules (closed-loop life support), shipyards
  (orbital assembly), defenses (kinetic interceptors), relay stations
  (entanglement relay).
- Starting technology: orbital assembly is known from the start of a new
  game (`StartingTechs`), so the player can build a shipyard and ships
  right away. It is not a breakthrough and does not raise the Engineering
  threshold, and the loss summary does not count it.
- Tech luck: `normal` multiplies a technology's weight by 1 + years it has
  been eligible; `kind` also doubles the weight of technologies in the
  sub-areas where the player knows the fewest technologies (among those in
  the pool); `harsh` uses the weights only. The setting is stored in the
  world (default `normal`); the new game screen sets it from M4.
- Research automation (monthly): Automatic sets the focus to the policy
  weights, plus 2 for Biology while any colony is short of food and plus 2
  for Physics while any colony is short of power (capped at 10). Advised
  shows the same as a proposal to accept. Manual leaves the focus alone.
  On the research screen the sliders set the focus in Manual mode and the
  policy otherwise.
- Leads are not built yet; they need anomalies and contact (M5, M9).

## Knowledge decay

Decided (M12): technologies can be lost. When the polity makes less than
200 research points a day for 5 years in a row, it forgets its most
recently learned technology, with its effects, and one more every 2 years
after that while research stays low. Forgotten technologies can be found
again by research. Code: `forget` in `internal/sim/research.go`.

## Open questions

- Decided: technologies can be gained from aliens by exchange, espionage or
  military means, as a way around the random draw (see life.md, decisions).
