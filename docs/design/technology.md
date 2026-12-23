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
[architecture.md](../architecture.md#content-data)). A full list of the
technologies and their effects, noting those without effects yet, is in
[tech-list.md](../tech-list.md).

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

Decided (human): technologies beyond the cores are **missable**. Each
field has a fixed **line** of technologies sorted by advancement, cores
first (a few that can be missed come between them: gravimetric sensors in
Physics; modular construction and carbon nanotubes in Engineering;
planetary data networks and logistics optimization in Computing; gene therapy
and precision fermentation in Biology). In Society only planetary
administration is core. When a field's accumulated points reach its **threshold**, a
breakthrough happens:

1. Subtract the threshold from the field's points.
2. Take the first technology in the field's line that is neither known nor
   missed.
3. If it is a **core technology**, unlock it (core technologies are
   guaranteed, see below).
4. Otherwise roll for it. On a success it unlocks. On a failure it is
   **missed**: its slot stays empty for the rest of the game, and the
   next breakthrough in this field rolls for the next technology in line.
5. The threshold for the next breakthrough in this field rises:
   `threshold = base * 1.3^k`, where `k` is the number of breakthroughs
   already made in this field (misses count).

The unlock chance is the base chance for the tech luck setting, plus 25%
for each miss beyond the non-core technologies unlocked so far, counted
over all fields. Whenever a miss would leave fewer technologies known than
missed, the roll succeeds. So at least half of the technologies reached
are known, and a game that researches everything ends with at least half
of all technologies. The roll uses the world's seeded random source, so
the outcome is deterministic from the seed and the order of breakthroughs.

There are no prerequisites: a technology's tier is its place in the line.
The line puts the technologies a later one builds on earlier, and a
missed one does not stop the later ones from being rolled for.

The player sees the field's progress bar, but not the line. After a
breakthrough, the event log names the new technology and explains its
effect; a miss logs a dead end without naming what was lost. The research
screen lists each field's technologies in line order: known ones filled,
missed ones and ones not reached yet as empty slots in their places.

### Tech luck

`difficulty.tech_luck` sets the base unlock chance: `harsh` 35%, `normal`
50%, `kind` 65%, `all` 100%, so under `all` nothing is missed and every
technology is eventually learned. The guarantee of half holds at every setting. Over
400 seeds that research everything, the share of all 150 technologies
known at the end is about 56% under `harsh`, 59% under `normal` and 69%
under `kind`; never below 83 of 150.

### Hints

To make "mostly blind" not fully blind:

- Each field shows its sub-areas (for Physics: energy, propulsion, sensors,
  FTL) and how many technologies the player knows in each, not how many
  exist.
- Some events and discoveries (surveying an anomaly, alien contact, a
  scientist faction's demands) give a **lead**: a temporary bonus to the unlock chance for
  one sub-area, shown in the UI.

## Technology data

Each technology is a struct like this:

```go
type Tech struct {
	ID      TechID
	Name    string
	Field   Field
	SubArea string   // for hints, e.g. "propulsion"
	Core    bool     // always unlocked; first in its field's line
	Effects []Effect // what it unlocks or modifies
	Text    string   // one or two sentences for the event log
}
```

The lines are a separate table, `Lines`, one ordered list per field.

Effects are a small set of kinds: unlock a building, unlock a ship
component, unlock a policy, modify a named number (for example `+10%
mining output`), unlock an action. Keep effect kinds few and general.

## Core technologies

Core technologies form the guaranteed backbone. Each field has 1 to 5 at the
start of its line. Two core chains matter most:

### FTL communication ("entanglement relay")

- **Core**, Physics field, first in the Physics line, so it is the first
  Physics breakthrough.
- Technobabble: stable macroscopic entangled particle pairs carry
  information instantly between paired relay stations.
- Before it: orders and reports between bodies travel at light speed.
  Inside one system this means delays of minutes to hours (see
  [ships.md](ships.md#light-lag)). That is annoying but playable.
- After it: relay stations give instant communication. Each relay pair must
  be built at both ends, so new colonies and ships need relays (cheap,
  but not free). Every relay also retransmits: an order to a place without
  a relay goes instantly to the player relay nearest it and on at light
  speed from there (see [ships.md](ships.md#light-lag)). Relay stations
  reach any distance; ship relays, and the compact relays they leave at
  colonies they found, reach 25 ly. One relay station serves a billion
  people, a compact relay 10 million (see
  [ships.md](ships.md#as-implemented)).
- Upgrades (non-core, missable; decision, human): multiplexed entanglement
  halves the relays a population needs; compact relays (the technology)
  give compact and ship relays 50% more range; long-coherence entanglement
  removes their range limit and replaces relay stations with compact
  relays.

### FTL travel ("warp drive")

- **Core**, Physics field. It comes after FTL communication and the fusion
  drive in the Physics line, both also core. So FTL travel cannot be missed and always comes after FTL
  comms and fusion drives, as the sketch demands.
- Technobabble: the drive compresses spacetime ahead of the ship and expands
  it behind; the ship does not move locally and feels no acceleration.
- Ships travel freely: to any system or to any point between systems, and
  they can change course in flight. Range is limited by warp fuel and
  supplies, not by fixed routes.
- The drive does not work deep in a star's gravity well (inside the warp
  limit, about 2 AU for a Sun-like star), so ships still use sublight drives
  inside systems.
- Speed in light-years per day, upgraded by missable technologies.
  Starting speed: about 0.1 ly per day.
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

The first pass (milestone M3), expanded with missable technologies, in
`internal/sim/tech.go` and `internal/sim/research.go`:

- 150 technologies, 25 per field, 1 to 5 core per field. Core chain in
  Physics, in line order: entanglement relay, fusion reactor, fusion
  drive, warp drive, gas giant harvesting. Gravimetric sensors, fourth in
  the line, are not core (decision, human).
- Technology IDs keep their numbers across versions; technologies added
  later are appended to the table, and `Lines` holds the order.
- Research points: 10 per research lab and 1 per school (3 with universal
  higher education) per day, scaled by
  staffing and power, times the research modifier.
- Base threshold 270 000 points, ×1.3 per breakthrough, so the last
  technology in a line costs about 500 times the first. With the starting
  colony (about 2 000 points per day) and even focus, FTL comms are known
  from the start and the warp drive arrives after about 18 years; full
  Physics focus is much faster. Tuned so that the home world alone, with
  research on Automatic and without decadence, falling fertility or
  disasters, reaches the end of every line in about 450 years (340 to 540
  over 12 seeds; research passes 40 000 points per day). In a
  real game the home population slowly falls, so it takes longer, and a
  home world that shrinks far enough may never finish.
- Effect kinds: unlock a facility, unlock a ship component, unlock a
  policy, unlock an action, modify a named number (mining, farming,
  industry, power, construction, research, gravity strain, solar power,
  survey speed, detection range, sublight drives, relays needed, small
  relay range, exhaust velocity, ship construction, hull frames needed,
  spaceport loading, nuclear power, consumer goods use, terraforming speed,
  working share, people living outside habitats, required staff, power use,
  relay lag). Percentages multiply
  (decision, human), with each other and with those of policies: +100% twice
  is ×4, -50% twice is ×0.25. Points and steps, such as detection range, add
  up. Loading a save recomputes the modifiers, so changed effects reach old
  saves. Policies and actions, and
  components that are not in the ship component table, are names only
  until the milestones that use them.
- Missable upgrades that work now: tuned warp coils, shaped-field warp
  drive and lattice warp fields unlock warp drives of 0.15, 0.25 and
  0.4 ly per day (see [ships.md](ships.md#ftl-travel)); later Military
  technologies unlock real weapons and armor (see
  [ships.md](ships.md#conflict)); the
  telescope, neutrino, gravitational wave and gravitational lens
  technologies each raise the detection range by a step (see
  [galaxy.md](galaxy.md)). Every technology has an effect (Society: see
  [politics.md](politics.md#society-technologies-and-policies); Military: see
  [ships.md](ships.md#military-technologies)); the full list is in [tech-list.md](../tech-list.md).
- Survey speed: gravimetric sensors, neutrino detectors, gravitational wave
  astronomy and the solar gravitational lens add 50% each to the survey
  points of every ship.
- Biology cores, in line order: xenobiology, vertical farming,
  cryogenic suspension, atmospheric processors (decision, human). Vertical
  farming unlocks self-contained farms, which work at habitability 0,
  and raises farm output by 20%.
- Death rates (decision, human): gene therapy and printed organs cut
  deaths by 15% each, xenopharmacology by 5% per studied biosphere up to
  25%, and the longevity and ageless policies by 30% and 75%. The cuts
  multiply: each takes its share of the deaths the others leave, so deaths
  never reach zero. They do not apply to famine. New cuts go into
  `deathFactor` in `internal/sim/biology.go`.
- Radioprotective genes remove the radiation penalty from every world's
  habitability, and pantropy opens worlds from habitability 20 (see
  [economy.md](economy.md#population)).
- Gravity adaptation (Biology, medicine; after tailored crops in the line) lowers
  the gravity strain modifier by 50%, and pantropy by 25% of the rest (see
  [economy.md](economy.md#population)).
- Engineering cores, in line order: orbital assembly, closed-loop life
  support, automated mining, rotating habitats, asteroid capture (decision,
  human). A save that had missed one of these gets it as its next
  Engineering breakthrough.
- Locked facilities: habitat modules (closed-loop life support), shipyards
  (orbital assembly), automated mines (automated mining), inflatable
  habitats, hollow asteroid habitats, arcologies and O'Neill cylinders (the
  technologies of those names), defenses (kinetic interceptors), relay stations
  (entanglement relay), terraformers (atmospheric processors), administrative
  centers (planetary administration), self-contained farms (vertical
  farming), fermentation plants (precision
  fermentation), minefields, planetary laser batteries and orbital
  fortresses (orbital minefields, ground-based laser batteries, orbital
  fortresses).
- Military cores: kinetic interceptors and space warfare doctrine (decision,
  human). Composite armor can be missed.
- Computing (which effects: decision, human; code in
  `internal/sim/computing.go`): cores, in line order, are autonomous probes,
  industrial robotics and automated power generation. The last took the
  number of scientific machine learning, which is gone, so a save that knew
  that knows automated power generation (decision, human). Automated
  facilities and staff cuts are in [economy.md](economy.md#facility-table),
  the five policies in [politics.md](politics.md#catastrophes-and-decay),
  the von Neumann module, drone swarm and codebreaking in
  [ships.md](ships.md#as-implemented). The quantum internet adds 2%
  research for each colony other than the capital whose relays are in
  contact with it, up to 20%.
- Starting technologies: the first core technology of each field's line
  is known from the start of a new game (`StartingTechs`): entanglement
  relay, orbital assembly, autonomous probes, xenobiology,
  planetary administration and kinetic interceptors. So the player can
  build a shipyard and ships right away. They are not breakthroughs and
  do not raise any field's threshold, and the loss summary does not count
  them.
- Saves from before missable technologies load with nothing missed: known
  technologies stay known, and every unknown one is still ahead in its
  line, rolled for when its turn comes.
- Tech luck is stored in the world (default `normal`); the new game screen
  sets it.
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
after that while research stays low. A forgotten technology is relearned,
without a roll, at the next breakthrough in its field, since it comes
first in the line again. Code: `forget` in `internal/sim/research.go`.

## Open questions

- Decided: technologies can be gained from aliens by exchange, espionage or
  military means, as a way around missed technologies (see life.md, decisions).
