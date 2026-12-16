# Ships, travel and conflict

How spacecraft are designed, how they move, and how conflict works.
Sublight travel is for movement inside a system; FTL travel is for movement
between systems (see [technology.md](technology.md#core-technologies)).

Code: `internal/sim`. Movement runs every hourly tick.

## Ship design

- Ships are built from **components**: hull, sublight drive, power plant,
  propellant tanks, supplies storage, crew quarters or automation core,
  sensors, cargo bays, colony modules, weapons, armor, FTL relay, FTL drive,
  warp fuel tanks.
- Components come from technologies. Each component has mass, cost, power
  use, crew need, and its own numbers (thrust, capacity).
- A **ship class** is a saved design. Ships are built from classes.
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
resupplied. Automated ships need spare parts only, so they last longer.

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

After FTL communication, objects with a relay have no delay.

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
- Ships leave the warp limit in a straight line toward the destination and
  drop out at the warp limit on the side facing where they came from. The
  two sublight legs share half the ship's usable delta-v each.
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

Conflict is in the game (the sketch requires military management), but its
detailed design waits for a later milestone. Constraints for now:

- Fights resolve in the hourly tick as a simple calculation per engagement
  (weapons, armor, sensors, numbers), not as a real-time tactical battle.
- Combat happens only when hostile forces share a location (same body
  orbit, same point outside a warp limit).
- Ground conflict (insurgencies, invasions) uses soldiers from population
  and the same abstract calculation.
- The player may also lose wars without fighting: blockades cut logistics,
  which hits stability.

## As implemented

The first pass (milestone M5), in `internal/sim` (`component.go`,
`ship.go`, `travel.go`):

- Components: hull frame, nuclear thermal rocket (start; 9 km/s exhaust
  velocity, 300 kN), fusion drive (fusion drive technology; 200 km/s,
  400 kN), propellant tank (40 t), supply store (3 000 crew-days), crew
  quarters (10 berths), autonomous probe core (no crew), survey sensors,
  survey telescope, cargo bay (200 t), colony module (10 000 colonists),
  entanglement relay. A class has exactly one kind of drive.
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
- Build work: 20 shipyard points per tonne of dry mass; a shipyard does
  200 points per day. Ships take crew and colonists from the colony's
  population, propellant and supplies (as food: one crew-day is one
  person's daily food) from its stock.
- A trip uses at most half the ship's delta-v, so it can come back. The
  acceleration is fixed at departure (the planner ignores the mass burned)
  and all propellant for the trip is burned at departure. A trip longer
  than the crew's supplies is refused, except a trip to one of the
  player's colonies with a spaceport, where the ship can restock.
- Ships at a colony do not use supplies; at a colony with a spaceport they
  refuel and resupply every day. A ship out of supplies loses 5% of its
  crew per day (at least one person).
- Survey: at the start the home world is at landed survey and the rest of
  the home system is observed. A ship with survey instruments in orbit adds
  its survey points per day; 30 points complete an orbital survey, which
  shows the body's deposits. Landed surveys come with life (M8).
- Colonization: a ship with colonists in orbit founds a settlement if the
  body's habitability is 50 or more, else a habitat. A ship without
  colonists leaves its crew as an outpost. The ship's cargo becomes the
  colony's stock; the colony module unpacks a farm and a power plant (and a
  habitat module for a habitat; an outpost gets only a power plant). The
  ship is used up.
- Construction ships: any ship at one of the player's colonies can
  assemble a facility from prefabricated parts paid from its cargo, with
  no construction time. Fleets (F7) offers an "Assemble" button for each
  facility the cargo can pay for (mines only for resources the body can
  supply). New colonies have no construction yard, so this is how they
  get their first one.
- Freighters: see [economy.md](economy.md#stockpiles-and-logistics) for
  automated logistics. Cargo mass lowers delta-v a lot with nuclear thermal
  rockets, so automated freighters halve their load until the trip fits
  their delta-v and supplies.
- Light lag: orders to ships (move, found colony, assemble, load cargo) and
  to colonies other than the capital (construction and shipyard queues)
  wait in `World.Orders` until light from the capital reaches the target,
  rounded up to the next tick, and are checked when they arrive; a failed
  order is reported in the event log. Orders to the capital, and research
  and automation settings, apply at once. Automation acts without delay.
  The map draws ships where they were when the light now arriving left
  them; the details panel shows the age.
- Relays: a ship with a relay component, or a colony with a relay station,
  has no light lag if the capital has a relay station.
- Survey automation (Automatic by default): an idle survey ship at a
  surveyed body flies to the nearest reachable unsurveyed body that no
  other survey ship is heading for. Advised mode proposes the trips. A
  crewed ship takes a survey only if its supplies, with a 20% margin,
  cover the trip there, the survey and the trip on to the nearest colony
  with a spaceport in its system; when it can take none, it returns there
  to restock.

## Open questions

- Ship maintenance and crew experience: needed? Proposed: maintenance yes
  (simple wear and repair at spaceports), crew experience no.
- Detection in space: proposed: everything with an active drive is visible
  inside a system after basic sensor technology (there is no stealth in
  space); ships in warp are detected by their distortion within a range set
  by sensor technology.
- Can ships in warp be intercepted? Proposed: no.
