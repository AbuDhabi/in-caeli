# Ships, travel and conflict

How spacecraft are designed, how they move, and how conflict works.
Sublight travel is for movement inside a system; FTL travel is for movement
between systems (see [technology.md](technology.md#core-technologies)).

Code: `internal/sim`. Movement runs every hourly tick.

## Ship design

- Ships are built from **components**: hull, sublight drive, power (solar
  arrays, reactors), propellant tanks, supplies storage, crew quarters or
  automation core, sensors, cargo bays, colony modules, weapons, armor, FTL
  relay, FTL drive, warp fuel tanks, helium-3 skimmers, propellant
  refineries.
- Components come from technologies. Each component has mass, cost, power
  use, crew need, and its own numbers (thrust, capacity).
- A **ship class** is a saved design. Ships are built from classes.
- **The player designs classes** from the components their technologies
  unlock (sketch), on the class designer in Fleets (F7).
- Automation offers class designs generated from current technology so the
  player never has to design by hand.

## Ship roles

| Role | Purpose |
|------|---------|
| Survey | find deposits, life and anomalies |
| Freighter | carry goods between colonies |
| Colony ship | found settlements and habitats |
| Construction | build stations and outposts in place |
| Tanker | carry propellant and warp fuel |
| Warship | fight, escort, blockade |
| Scout | fast, small; FTL exploration |

## Supplies

Crewed ships carry **supplies** (food, water, air, spare parts), counted in
crew-days. Supplies run down every day away from a friendly colony or
supply ship. A ship out of supplies loses crew and condition until it is
resupplied. Automated ships have no crew to supply, but the colonists or
passengers they carry eat like any others (decision, human).

Colonists and passengers use as much as the crew, 0.5 kg of food a day,
while their ship is away from a colony (decision, human). Colony modules
and passenger cabins hold two years of supplies for the people they carry
(decision, human); that is 2 920 t of a colony module's mass and 730 t of a
cabin's 750 t. In cryo berths and cryo colony modules people sleep and use
none.

## Ship power

Code: `internal/sim/power.go`, `component.go`.

- Components that work use power (decision, human: ships need power like
  colonies): crew quarters 30 kW (about 3 kW per person, as on the ISS),
  autonomous probe core 1 kW, survey sensors 10 kW, survey telescope 20 kW,
  entanglement relay 20 kW, colony module 100 kW, passenger cabin 20 kW
  (their cryo versions the same), troop bay 50 kW,
  kinetic interceptor 20 kW, nuclear shaped charge 10 kW, coilgun and ECM
  suite 500 kW, laser battery 1 MW, helium-3 skimmer 200 kW, propellant
  refinery 1 MW (electrolysis). Drives, tanks, cargo bays, armor and the warp drive use
  none of it (a fusion drive powers itself; the warp drive burns helium-3).
- Power sources:

  | Component | Mass | Power | Cost (t) | Technology |
  |-----------|------|-------|----------|------------|
  | solar array | 1 t | 100 kW in Earth's starlight | 0.5 components, 0.5 electronics | start |
  | fission reactor | 4 t | 200 kW anywhere | 2 alloys, 1 component, 1 fissiles | start |
  | fusion reactor | 20 t | 5 MW anywhere | 10 alloys, 5 components, 3 electronics | fusion reactor |

  Real basis: roll-out solar arrays reach about 100 W/kg; space fission
  reactors with their radiators about 25 to 50 W/kg (SP-100: 100 kWe for
  4.6 t). A fission reactor's core load lasts the ship's life, so ships
  carry no reactor fuel.
- A class needs reactors and solar arrays (counted at 1 AU from a Sun-like
  star) that cover its power use. Where a ship is, its power share is
  (reactors + solar arrays × starlight) / use, capped at 1; starlight is as
  for solar plants ([economy.md](economy.md#power-plants)), none between
  the stars. Survey instruments, skimmers, refineries and weapons work at
  that share, so a solar ship surveys a quarter as fast at 2 AU and hardly
  at all at Jupiter.
- Starting classes: the Mule freighter and the Caravel passenger liner
  carry a solar array (inner system work); the Pathfinder, Ark, Wayfarer,
  Drover, Exodus, Sentinel and Legion a fission reactor; the Lancer, Scoop
  and Prospector, which need megawatts, a fusion reactor.
- Class design automation adds the best known reactor (fusion once known)
  until an upgraded design's power covers its use.
- Old saves: starting classes take their new parts, other classes get
  fission reactors until they validate, and ships take their class's power
  numbers without the reactor's mass.

## Sublight travel

The game uses simple constant-acceleration trajectories, not orbital
mechanics, because planning gravity assists is not the fun part:

- A ship has acceleration `a` (m/s²) from thrust and mass, and a propellant
  budget expressed as total delta-v (m/s).
- A trip from A to B: accelerate to the midpoint, flip, decelerate
  (brachistochrone). With distance `d`:
  - without a speed cap: time `t = 2 * sqrt(d / a)`, delta-v `= 2 * sqrt(d * a)`
  - with a delta-v budget, the ship coasts at the speed the budget allows;
    compute the profile once at departure.
- The destination is where the target body will be at the arrival time
  (bodies are on rails, see
  [architecture.md](../architecture.md#space-and-units)). Solve for the
  arrival time `T` at which the trip to the target's position at `T` takes
  exactly `T`. Plain fixed-point iteration diverges when the target moves
  faster than the ship (early ships are slower than planets), so bracket
  the root and bisect.
- The ship's position during the trip is a function of time along the
  straight line, so drawing it needs no simulation.
- Early chemical drives have low delta-v, so trips use long coasts (months
  to Mars). Fusion and later drives shorten trips to days or weeks.

## Light lag

Before FTL communication:

- Orders to a ship or colony are commands with a delivery time: now plus
  the light travel time from the capital, rounded up to the next tick (see
  [architecture.md](../architecture.md#commands)). Light takes 499 s per
  AU: 8.3 minutes to 1 AU, about 4 hours to 30 AU. Delays shorter than one
  tick still wait for the next tick.
- Reports come back with the same delay. The UI shows remote objects as
  "last known" with the age of the information.
- Automation on the ship or colony itself acts without delay, which makes
  automation valuable early.

After FTL communication, objects with a relay in contact have no delay
(ship and compact colony relays reach 25 ly before technology, relay
stations any distance, and a colony with too few relays for its people
adds a lag of an hour or more;
see [As implemented](#as-implemented)). Every other relay retransmits: once the capital has a relay station, an order reaches
all of the player's ships with a relay and colonies with a relay station
at once, and light carries it from the one nearest the target. The
arrival time is checked again every tick, so a relay ship that comes
closer while the order is on its way makes it arrive sooner, never later.
Reports come back the same way. Relays of other polities never count.

## FTL travel

- Requires an FTL drive component (after the core technology) and **warp
  fuel**.
- **Warp limit**: the drive does not work within `r = 2 AU * sqrt(M)` of a
  star of mass M (in M☉). Ships fly sublight to beyond the warp limit
  before they engage the drive, and drop out of warp at or beyond the warp
  limit of their destination. Inside a system, ships always use sublight
  drives. (Tuning constant: 2 AU; adjust in play-testing.)
- **Free movement**: a ship in warp flies a straight line in the galaxy
  frame (light-years) at its FTL speed. Its destination is any system or
  any point between systems. It has a position at every tick, shown on the
  galaxy map. There are no fixed routes, lanes or one-way jumps.
- **Speed**: starting about 0.1 ly per day, raised by technology.
- **Range**: each light-year of warp travel uses warp fuel; engaging the
  drive costs a fixed amount extra. Supplies also limit how long a crewed
  ship can stay out (see [Supplies](#supplies)). A ship that runs out of
  warp fuel between systems drops out of warp and drifts until a tanker
  reaches it.
- **Course changes**: a ship in warp can stop, turn or pick a new
  destination at any tick, if it receives the order.
  - With an FTL relay on board, it receives orders at once.
  - Without one, it follows its standing orders until it reaches a place
    with a relay or returns home. Its automation still acts (for example,
    turn back when fuel reaches the reserve level).
- Ships in warp cannot be fired on or intercepted. (Interception in warp is
  an open question.)

### As implemented (M7)

- Warp fuel is helium-3, refilled at spaceports from the colony's stock.
  The drive uses 1 t to engage and 0.5 t per light-year. The warp drive
  component flies 0.1 ly per day; the warp fuel tank holds 20 t.
- Faster warp drives come from missable Physics technologies: the tuned
  warp drive (tuned warp coils) flies 0.15 ly per day, the shaped-field
  warp drive 0.25 and the lattice warp drive (70 t) 0.4. A class flies at
  its fastest drive's speed, so existing classes must be redesigned to
  use them.
- Ships leave the warp limit in a straight line toward the destination and
  drop out at the warp limit on the side facing where they came from. The
  two sublight legs share half the ship's usable delta-v each. The system
  counts as visited (its system map opens) when the ship drops out of
  warp, not when it reaches the body.
- Trips go to a body; "send to system" targets the system's primary star.
  Destinations between systems and drifting without fuel are not built
  yet: a trip without enough warp fuel is refused.
- A course change gets back the warp fuel not yet burned; a new course from
  warp pays no engage cost.
- Orders to a ship in warp without a relay are refused ("out of contact").
  Light lag between systems is the light time over the galaxy distance.
- FTL classes in the starting designs: Wayfarer scout, Drover freighter and
  Exodus colony ship. They can be built once the warp drive is known.
  Automatic logistics uses FTL freighters for colonies in other systems.

## Towing, scrapping and scuttling

Decided (human): towing needs a tow rig component and works in warp too;
ships are scrapped at a shipyard for half their build cost; scuttling a
ship with people aboard costs labor and military loyalty.

- **Tow rig**: no technology; 5 t, 1 crew, 5 t alloys and 2 t
  components. A ship with one can take another ship in orbit of the same
  body in tow ("Tow", F7). They stay linked until "Release"; the towed
  ship cannot fly on its own meanwhile.
- A tow flies the tug's trips: the towed ship gets the same trip,
  sublight or warp. The tug's acceleration, delta-v and propellant count
  the towed ship's dry mass, propellant and cargo as carried mass. Warp
  fuel does not depend on mass. The towed ship's crew still eats its own
  supplies.
- **Scrapping** ("Scrap at the nearest shipyard", F7): a ship at an own
  colony with a shipyard is taken apart at once; otherwise it flies to the
  reachable one it arrives at first and is taken apart on arrival. The
  colony gets half the build cost, the cargo, propellant and warp fuel, and
  the crew and colonists join it. A ship in tow is scrapped only where the
  tug brings it.
- **Scuttling** ("Scuttle", F7, after a confirmation): the ship is
  destroyed where it is, with its cargo, fuel and everyone aboard. Nothing
  is salvaged. If anyone was aboard (crew and colonists), labor and the
  military each lose 1 loyalty per 10 people, at least 2 and at most 20
  (decided, human). A ship towing or in tow lets go of its partner. The
  order travels with light lag like other ship orders.
- Code: `internal/sim/tow.go`.

## Asteroid capture

Decided (human): after the asteroid capture technology, a ship with a tow
rig can push rocks out of an asteroid or comet belt.

- "Capture an asteroid" (F7), at a belt: takes a 100 million t rock, made of
  the belt's deposits in proportion to what is left of each. "Release the
  asteroid" puts it back.
- The rock moves by throwing out its own mass, so a trip costs the ship
  what it would cost without the rock, but takes 4 times as long. The
  crew's supplies must last. It cannot go through warp.
- On arrival at any body, three quarters of the rock join the body's
  deposits at access 1 (see [economy.md](economy.md#deposits)).
- Automation does not capture asteroids and gives a ship that pushes one no
  other job.
- Code: `internal/sim/asteroid.go`.

## Gas giant harvesting

Decided (human): the gas giant harvesting technology (named helium-3
skimming before; saves keep it, as technologies are stored by number)
unlocks two ship modules that work at gas and ice giants.

- Every day a ship in orbit of a giant (automatic or not) runs its
  refineries and skimmers. What they make goes into the ship's own tanks
  first (propellant for refineries, warp fuel for skimmers), then into
  its hold as propellant or helium-3 (decided, human). The hold fills
  only while the ship has no job or is skimming, so a freighter on a
  delivery keeps its cargo as it is. A ship with both modules and both
  kinds of tank refuels both at a giant.

### Helium-3 skimming

A skimmer module lets a ship with a cargo bay fill its hold with helium-3
at a giant and bring it to a spaceport, over and over.

- **Helium-3 skimmer**: 15 t,
  2 crew, 10 t alloys, 5 t components and 2 t electronics. Each scoops
  50 t of helium-3 a day at access 1, divided by the giant's helium-3
  access (3 to 6), from the giant's deposit. A 200 t hold with two
  skimmers at access 4 fills in 8 days, once the warp fuel tanks, if
  any, are full.
- No separate order: every automatic ship with a skimmer and a cargo bay
  skims. "Automatic: off" on F7 stops it after the current round
  (decided, human). Logistics never uses skimmers as freighters.
- A round: from the nearest player spaceport in its system, the ship flies
  to the surveyed gas or ice giant in that system with helium-3 left that
  brings the most helium-3 per day of round trip (there, fill, back).
  If the trip back or the crew's supplies (with the survey margin, 20%)
  cannot carry a full hold, the planned load halves until it fits. At the
  giant it scoops daily until the hold is full, the deposit is empty, or
  one more day's load or supplies would keep it from getting home; then
  it flies to the nearest spaceport, unloads everything into the colony's
  stock, refuels and resupplies there, and leaves again.
- An idle skimmer at a giant it can scoop at (and still get home from)
  skims there; anywhere else it first returns to the nearest spaceport.
  Without a spaceport in its system it waits.
- Starting class: the Scoop helium-3 skimmer (fusion drive, 12 tanks, two
  skimmers, one propellant refinery, one cargo bay, crew 10, 600 days of
  supplies), shown once the fusion drive and gas giant harvesting are
  known. A nuclear thermal rocket takes years each way to a giant at
  5 AU. Saves that already have a Scoop class keep its old parts.

### Propellant refining

A refinery module makes propellant from a giant's volatiles, into the
ship's own tanks and then its hold (decided, human).

- **Propellant refinery**: 15 t, 2 crew, 10 t alloys, 5 t components and
  2 t electronics. Each makes 20 t of propellant a day at access 1,
  divided by the giant's volatiles access (2 to 4), from the giant's
  deposit.
- Survey automation: a survey ship low on propellant (see Survey
  automation below) flies to the surveyed giant in its system where it
  can refill its tanks soonest, instead of to the nearest spaceport, if
  it would be full before it could reach the spaceport, and its supplies
  (with the 20% margin) cover the trip there, the refining days and the
  trip on to the spaceport on full tanks. The spaceport is the nearest
  one in any system, so a ship abroad can refine before the FTL leg back;
  a skimmer at a helium-3 giant counts as leaving with full warp tanks
  too. A survey ship at a giant with a refinery or skimmer, after a
  survey there too, stays until its tanks are full (until a day's
  harvest would put less than 1 t into them), as long as its supplies
  cover one more day and the trip home. An uncrewed survey ship in a
  system without a player spaceport also refuels at giants there: it
  flies to the giant where it would be full soonest, preferring that
  over another survey while low on propellant, and stays until its tanks
  are full.
- Skimmers with a refinery refill while they scoop; once the propellant
  tanks are full, the refinery's propellant goes into the hold with the
  helium-3 and is unloaded at the spaceport. Other automation
  (logistics, resettlement, defense) still refuels at spaceports only
  (decided, human).
- Starting class: the Prospector survey ship (fusion drive, 4 tanks,
  survey sensors, one refinery, crew 8, 1 125 days of supplies), shown
  once the fusion drive and gas giant harvesting are known.
- Code: `internal/sim/skim.go`.

## Survey

What the player knows about a body grows in steps:

| Level | How | Gives |
|-------|-----|-------|
| Detected | remote observation (see [galaxy.md](galaxy.md#observation)) | position, brightness |
| Observed | telescope study of a detected object | orbit, size class, atmosphere hints |
| Orbital survey | survey ship in orbit | deposits, biosphere hints |
| Landed survey | lander or crewed landing | deposit details, confirmed life |

See also [life.md](life.md#recognizing-life).

## Conflict

Conflict is in the game (the sketch requires military management).
Constraints:

- Fights resolve in the hourly tick as a simple calculation per engagement
  (weapons, armor, sensors, numbers), not as a real-time tactical battle.
- Combat happens only when hostile forces share a location (same body
  orbit, same point outside a warp limit).
- Ground conflict (insurgencies, invasions) uses soldiers from population
  and the same abstract calculation.
- The player may also lose wars without fighting: blockades cut logistics,
  which hits stability.

### Decisions (M10)

- Alien polities fight with **abstract fleets**: firepower, hit points and
  troops, built from population and a technology factor. Aliens have no
  ship classes.
- Space combat is **Lanchester**: every hour each side deals damage equal
  to its firepower, applied to the enemy's units one after another.
- Wars are **declared**: the player declares war and offers peace on F8;
  hostile polities may declare war; polities make peace when their
  relation recovers or they are losing.
- Ground combat is **invasion against garrisons**: troop ships and fleets
  carry soldiers; colonies defend with defense installations and militia.
  Insurgencies wait for M12.

### As implemented (M10)

Code: `internal/sim/war.go`, `combat.go`, `shipauto.go` (defense
automation).

- Components: kinetic interceptor (10 firepower), coilgun (25), laser
  battery (30), nuclear shaped charge (40), composite armor (100 hit
  points), Whipple shield (40), troop bay (1 000 soldiers, from space
  warfare doctrine). Every hull frame has 50 hit points.
- Later, missable Military technologies add railgun (45 firepower),
  particle beam (60), X-ray laser warhead (70), relativistic kill vehicle
  (120), point defense laser (60 hit points: it stops hits rather than
  dealing them), heat-sink armor (70, from droplet radiators), reactive
  armor (150), magnetic shield (120), boron nitride armor (200) and the ECM
  suite. Their mass, power and cost are in `component.go`. Starting classes
  add the Sentinel frigate (in-system, 30 firepower, 200 hit points,
  without armor, so it can be built from the start), the
  Lancer warp gunship and the Legion warp troop ship; they are built once
  their technologies are known. Soldiers come from the colony's people.
- Technology factor: the player's firepower and troops grow 10% per known
  military technology, multiplied together (x10.8 with all 25; decision,
  human); an alien polity's are 1 + lead/50 (at least 0.2).
- Fleets: a spacefaring or interstellar polity at war adds 10 firepower
  points a month per billion people to a reserve, and makes a fleet of 100
  firepower and 500 hit points from each 100 points, up to 10 fleets.
  Interstellar fleets carry 20 000 soldiers and fly at 0.2 ly/day to the
  most populous player colony within 40 ly of their territory;
  spacefaring fleets stay home and fight player ships there.
- Combat: where a fleet at war shares an orbit with player ships or a
  player colony's defense installations, both sides fire every hour. Each
  defense installation has 50 firepower and 500 hit points and shields the
  ships; unarmed ships are targets too. Destroyed ships are gone; damaged
  ships are repaired 10% a day at a spaceport.
- Codebreaking (post-quantum cryptanalysis): 20% more firepower against
  alien fleets, and when one sets out, the event log names its target and
  arrival date; the target's body details show them until it arrives.
- Blockade: a colony with an enemy fleet in orbit is blockaded: logistics
  skips it, its spaceport serves no ships, and its stability drops 20 (10
  with distributed command).
  Every war costs every colony 5 stability (at most 10).
- Invasion: troops land when the defender has no armed ship and no
  defense installation at the colony. The garrison is 2 000 soldiers per
  defense installation plus 0.1% of the people as militia. Each day each
  side loses 10% of the other side's soldiers times its technology factor;
  fallen defenders are taken from the population, and the garrison
  recovers 10% a day without fighting. A colony whose garrison falls
  changes owner. A player ship with troops in orbit of a colony of a
  polity at war (a seceded colony, or one the aliens took) invades it.
- War and peace: declaring war costs 30 relation (15 with interstellar
  law). A hostile spacefaring
  polity declares war with a 5% chance a month (more if bold). Peace is
  accepted when relation + 50 x war score is at least -40 (-70 with
  interstellar law), where the war
  score is (their losses - ours) / (sum + 1); a polity makes peace on its
  own at relation -10 or a score above 0.5. Peace removes its fleets.
- Defense automation (Automatic by default): idle armed ships fly to the
  nearest blockaded player colony in their system. Advised proposes the
  trips.
- Old saves get the new starting classes and hit points for their ships.

### Military technologies

Decisions (human) on the technologies that do more than add a weapon or
armor. Code: `internal/sim/military.go`; policies are in
[politics.md](politics.md#catastrophes-and-decay), costs in
[economy.md](economy.md#facility-table).

- **Defenses of a colony** fight in this order of taking hits, all before
  the ships: orbital fortresses (500 firepower, 10 000 hit points each),
  planetary laser batteries (200 and 500), defense installations (50 and
  500). Any of them keeps enemy troops from landing. Only defense
  installations give a garrison and policing, and only their firepower falls
  with decadence and a disloyal military; distributed command ends the
  latter. An orbital fortress intercepts impactors like 5 defense
  installations. Construction automation builds only defense installations.
- **Minefields** go off when a fleet at war with the player arrives, 250
  damage each, one after another until the fleet is destroyed or none is
  left. The ones not needed wait for the next fleet. They keep no troops
  from landing.
- **ECM suites** (5 t, 500 kW, 1 crew) each cut the damage enemy fleets deal
  at the body they orbit, to ships and defenses alike, by 10%. The cuts
  multiply (two suites let 81% through) and stop at half.
- **Boarding doctrine** multiplies the strength of the player's landing
  troops by 1.5, on top of the technology factor. Garrisons are unchanged.
- **Orbital bombardment** is an order per ship, off at first. An armed ship
  with the order that orbits a colony of a polity at war with the player,
  with no enemy fleet there, kills 10 soldiers of the garrison and 100
  civilians a day per point of firepower (technology, navy policy and power
  share included). The garrison does not recover on such days, but only
  troops can take the colony. Each day and bombarded colony costs 1 relation
  with its polity, 0.2 with every other polity met, and 0.1 loyalty of labor
  and of the clergy. The order also works against machines, see
  [politics.md](politics.md#machine-uprisings).
- **Suggested classes** upgrade weapons in the order kinetic interceptor,
  coilgun, laser battery, nuclear shaped charge, railgun, particle beam,
  X-ray laser warhead, relativistic kill vehicle, and armor in the order
  Whipple shield, composite, reactive, boron nitride. Point defense,
  heat-sink armor, magnetic shields and ECM suites are left to the player.

## As implemented

The first pass (milestone M5), in `internal/sim` (`component.go`,
`ship.go`, `travel.go`):

- Components: hull frame, nuclear thermal rocket (start; 9 km/s exhaust
  velocity, 300 kN), fusion drive (fusion drive technology; 200 km/s,
  400 kN), pulsed fusion drive (400 km/s, 1 MN, 60 t), antimatter drive
  (1 000 km/s, 2 MN, 80 t), laser sail (5 t), propellant tank (40 t), supply store (3 000 crew-days), crew
  quarters (10 berths), autonomous probe core (no crew), survey sensors,
  survey telescope, cargo bay (200 t), colony module (8 000 colonists
  and their compact kit), bulk propellant tank (2 000 t),
  entanglement relay, solar array, fission reactor, fusion reactor (see
  [ship power](#ship-power)). A class has exactly one kind of drive.
- Hull frames (decision, human): a new design needs one hull frame per
  125 t of its other components, not counting colony modules and bulk
  tanks, which carry themselves. Kilometer-scale trusses cut the need by
  25%. Suggested classes get the frames they need; classes and ships from
  before the rule stay valid.
- Ship construction module (orbital assembly; 50 t, 5 crew, 200 kW): in
  orbit of one of the player's colonies it works as 0.1 of a construction
  yard (decision, human), as much as a colony without a yard manages alone.
- Von Neumann module (self-replicating machines; 50 t, no crew, 200 kW): a
  ship with it and an autonomous probe core, at an asteroid or comet belt,
  copies itself on the order "Copy itself" (F7), one order per copy
  (decision, human). The copy is made of the belt's unmined deposits, in
  proportion to what is left of each: the raw resources its parts and a full
  load of propellant take to make, about 2 t per tonne. It takes as long as
  a ship construction module would need to build the ship: a tenth of a
  shipyard, so about 10 years per 100 t before construction and ship
  construction technologies. The copy has no cargo or helium-3. A ship that
  leaves loses the unfinished copy. Nothing but the belt limits how many
  ships do this at once (decision, human). Automation does not order copies
  and gives a ship at work on one no other job.
- Drone swarm (swarm intelligence; 20 t, firepower 50, no crew, 200 kW).
- Self-healing hull (10 t, 50 hit points): the ship repairs 5% of its hit
  points a day anywhere. More than one do not add up.
- In-orbit additive manufacturing speeds up ship construction by 50%, on top
  of construction technologies. Metastable metallic hydrogen gives sublight
  drives 25% more exhaust velocity, on ships already built too.
- Magnetic nozzles give every sublight drive, on ships already built too,
  50% more thrust and exhaust velocity (`World.DriveStats`), so ships that
  coast fly 50% faster on the same propellant.
- Laser sails (decision, human): a ship with a laser sail pays half the
  delta-v of speeding up when it leaves a body with a working laser sail
  station of the player's (staffed, powered, not blockaded), and half of
  slowing down when it reaches one. With stations at both ends a trip in a
  system costs half the delta-v. The trip itself is no faster.
- The starting drive is a nuclear thermal rocket, not a chemical one:
  ships fly straight lines, which is slower than real transfer orbits, and
  a chemical drive would take years to reach Mars. With the starting
  survey ship (about 19 km/s), Earth to Mars takes 7 to 22 months
  depending on the planets' positions.
- A trip between bodies that orbit the same planet (a planet and its
  moons) is planned in that planet's frame: the ship keeps the planet's
  orbital velocity and moves with it, so Earth to the Moon takes days, not
  an orbit of the Sun. Other trips use the system frame.
- Starting classes: Pathfinder survey ship, Mule freighter, Ark colony
  ship. The Pathfinder carries four supply stores (3 000 days for its crew
  of 4), enough for a round trip to Mars with a survey.
- Build time (decided, human: present-day pace; the colony module and bulk
  tank have their own, below): 3.65 shipyard-days per
  tonne of dry mass, so one shipyard builds a 100 t ship in a year, about
  what crewed spacecraft and warships take today. Shipyards work like
  construction yards (see [economy.md](economy.md#construction)): one
  ship per whole shipyard, in queue order, a ship whose goods are missing
  waits, and n shipyards on one ship build it √n times as fast. Ships take crew and colonists from the colony's
  population, propellant and supplies (as food: one crew-day is one
  person's daily food) from its stock.
- A trip uses at most half the ship's delta-v, so it can come back. The
  acceleration is fixed at departure (the planner ignores the mass burned)
  and all propellant for the trip is burned at departure. A trip longer
  than the supplies of the people aboard is refused, except a trip to one of the
  player's colonies with a spaceport, where the ship can restock, if no
  colonists or passengers awake would go hungry on the way.
- Ships at a colony do not use supplies; at a colony with a spaceport they
  refuel and resupply every day. A ship out of supplies loses 5% of its
  crew per day (at least one person), and 5% of the colonists and
  passengers who are awake.
- Survey: at the start the home world is at landed survey and the rest of
  the home system is observed. A ship with survey instruments in orbit adds
  its survey points per day; 30 points complete an orbital survey, which
  shows the body's deposits. Landed surveys come with life (M8).
- Colonization (decision, human): only a ship with a colony module founds
  a colony, a settlement if the body's habitability is 30 or more (20 with
  pantropy, see [economy.md](economy.md#population)), else a habitat. Its colonists and its crew become the people, since the ship
  is used up; a module carries 8 000 colonists so that, with the crew and
  some growth, they fit its compact habitat. Without colonists, the crew
  alone founds it and breeds, slowly. An automated ship has no crew, but
  takes colonists aboard when built, like any colony ship; the player can
  unload them first (Settle, F7), and it then founds an empty colony, which
  colonists settled there later staff (decision, human). The
  ship's cargo becomes the colony's stock and its facility kits are
  assembled. Each colony module unpacks a compact habitat, compact farm
  and compact nuclear plant (see
  [economy.md](economy.md#facility-table)) with 360 days of fissiles for
  the plant, and a ship with an entanglement relay leaves a compact relay.
  Nothing else comes free. Fleets (F7) offers "Found colony here" only for
  ships with a colony module.
- Colony module mass (decision, human): the module weighs and costs what
  its compact kit costs, plus its own 100 t and, in mass only, 2 920 t of
  supplies: about 136 kt, mostly silicates. Its build time is its own 100 t at the per-tonne rate plus
  the compact facilities' construction work (about 26 shipyard-days), not
  the per-tonne rate for the whole kit. The bulk propellant tank (no
  technology; 100 t, holds 2 000 t, one shipyard-day to build) lets colony
  ships lift it: the Ark carries 430 (about 16 km/s, about 1.2 mm/s² at
  departure, a year or so to Mars) and the Exodus 30. Old saves get the
  new Ark and Exodus designs; ships already built keep their stats, and
  colonies keep their facilities.
- Settling: a ship with colonists in orbit of a player colony can settle
  them there instead; the colonists join the colony and the ship is kept.
  A ship with a colony module at a player colony can load colonists, at
  most half of that colony's people. So colony ships shuttle people
  between colonies, or go back for more and found another colony. Fleets
  (F7) offers "Found colony here" only where there is no colony, and
  "Settle colonists" and "Load colonists" at player colonies.
- Passenger liners: the passenger cabin (no technology; 2 000 people)
  carries people between colonies but cannot found one. The Caravel
  passenger liner (3 cabins, 6 000 people) is a starting class. A cabin
  weighs 750 t, 730 t of it supplies, and like the colony module it needs
  no hull frames, and no shipyard time for the supplies.
- Cryogenic suspension unlocks cryo berths (20 t, 10 000 passengers) and
  the cryo colony module (as the colony module, but without the supplies,
  about 133 kt). Suggested classes swap cabins and colony modules for
  them. Ships built before passengers used supplies keep theirs asleep,
  and old saves get the new Caravel design.
- Resettlement automation (Automatic in new games; old saves start in
  Manual): each colony is marked none, source or destination on F4. An
  idle liner at a source loads a full cabin load and flies to the nearest
  destination that can take it: at least 50 stability, not blockaded,
  housing for the load (plus people already on their way), and daily food
  production covering its people and the newcomers without a food
  shortage. A source keeps at least twice the load. With no destination
  that fits, the liner waits. On arrival it settles its passengers. An
  idle, empty liner away from a source flies to the nearest source that can
  spare a load, when some destination can take one. Advised mode proposes
  the trips.
- Class designer (M11): "Design a ship class" on F7 opens it. The player
  starts from an empty design, a copy of any class, or a suggestion; sets
  component counts with - and +; names it; and sees the derived numbers
  (mass, delta-v full and loaded, acceleration, crew and berths, supply
  days, capacities, firepower, hull, warp, cost, build work) and why it
  cannot be saved, if it cannot. Names are unique (any case), at most 40
  characters. Saving under an existing class's name overwrites that class
  if no ships of it are built, queued or ordered (the designer notes it);
  otherwise it is refused. Classes are never deleted, because shipyard
  queues refer to them; a retired class is hidden from the shipyard list and can be
  restored. A class with a component whose technology is not known
  (starting classes such as the Wayfarer scout or the Sentinel frigate)
  is hidden from the shipyard list, the designer and suggestions until
  the technology is known.
- Class design automation (Advised in new games, Manual in older saves):
  for each active class it suggests a "Mk N" version with every component
  swapped for the best known one in its line (thermal rocket to fusion,
  pulsed fusion and antimatter drive; survey sensors to telescope; interceptor, coilgun, laser, shaped
  charge; Whipple shield to composite armor), with crew quarters added if
  the crew outgrows the berths. Suggestions that match an existing class
  or cannot fly are left out. Advised shows them on the designer;
  Automatic adds them as classes monthly.
- Assembling facilities from a ship's cargo was removed (decided, human):
  moving facilities by freighter does that job. New colonies get their
  first construction yard that way.
- Freighters: see [economy.md](economy.md#stockpiles-and-logistics) for
  automated logistics. Cargo mass lowers delta-v a lot with nuclear thermal
  rockets, so automated freighters halve their load until the trip fits
  their delta-v and supplies, and stay home when their loaded trip takes
  longer than the fastest freighter class's trip + KeepDays. Freighters
  also move facilities between colonies (see
  [economy.md](economy.md#stockpiles-and-logistics)). Automated logistics
  moves facilities above a colony's target to colonies below theirs;
  otherwise automation leaves ships with facilities aboard alone.
- Light lag: orders to ships (move, found colony, load cargo) and
  to colonies other than the capital (construction and shipyard queues)
  wait in `World.Orders` until light from the capital reaches the target,
  rounded up to the next tick, and are checked when they arrive; a failed
  order is reported in the event log. Orders in transit to a colony show
  under its construction or shipyard queue with their arrival time
  (`World.OrdersTo`). Orders to the capital, and research
  and automation settings, apply at once. Automation acts without delay.
  The map draws ships where they were when the light now arriving left
  them; the details panel shows the age.
- Relays: a ship with a relay component, or a colony with a relay station
  or compact relay, has no light lag if the capital has a relay station
  and the relay is in contact with it. Range (decision, human): relay
  stations reach any distance; ship relays and compact relays reach 25 ly
  (`RelayRange`), 37.5 ly after the compact relays technology and any
  distance after long-coherence entanglement. Two relays are in contact within the shorter reach of
  the two, or through a chain of relays in contact (`World.relayNet`), so
  two stations always are, and limited relays far out need a station or
  limited relays between. Every relay in contact also retransmits: lag and
  report age are the light time from the nearest of them or the capital
  (`World.ReportAge`), and `deliverOrders` moves a pending order's
  `DeliverAt` earlier every tick if a relay is now nearer its target.
- Relay lag (decision, human): a colony with too few relays for its people
  (see [economy.md](economy.md#facility-table)) delays signals by its
  people over the people its relays serve, in hours, to the nearest hour;
  half that with delay-tolerant networking.
  The capital's relay lag applies to every order and report that goes by
  relay, a colony's to its own; the longer of the two counts. Where light
  from the capital is faster, light lag applies instead
  (`World.RelayLag`).
- Survey automation (Automatic by default): an idle survey ship at a
  surveyed body flies to the nearest reachable unsurveyed body that no
  other survey ship is heading for. Advised mode proposes the trips. A
  crewed ship takes a survey only if its supplies, with a 20% margin,
  cover the trip there, the survey and the trip on to the nearest colony
  with a spaceport in its system; when it can take none, it returns there
  to restock. A trip may use half of the remaining delta-v, so a ship that
  flies from survey to survey slows down with every trip: a ship whose
  delta-v is below 40% of a full tank's returns to restock first, and a
  ship without crew takes no survey trip longer than a year. When its
  own system is done, a survey ship with an FTL drive scouts detected
  systems, nearest first, instead: it takes a body there only if it can
  survey it and fly back to the nearest spaceport in any system, with
  supplies (with the 20% margin) covering the round trip and warp fuel
  for both legs; a ship without crew must get back too, and takes no
  outbound trip longer than a year. An ungenerated system is generated
  only once cheap warp-fuel and supplies checks pass. Abroad, a ship
  short of supplies, propellant or warp fuel returns to that spaceport,
  refining at a local giant first when that fills its tanks sooner.
- Each ship is automatic (the default, also for older saves) or manual.
  Survey, logistics, defense and resettlement automation give a manual
  ship no new job and drop it from proposals; a ship switched to manual
  finishes the job it has (a freighter delivers and returns, a liner
  settles its passengers). Player orders do not change the setting. The
  switch is an order to the ship, so it has light lag.

## Open questions

- Ship maintenance and crew experience: needed? Proposed: maintenance yes
  (simple wear and repair at spaceports), crew experience no.
- Detection in space: proposed: everything with an active drive is visible
  inside a system after basic sensor technology (there is no stealth in
  space); ships in warp are detected by their distortion within a range set
  by sensor technology.
- Can ships in warp be intercepted? Proposed: no.
