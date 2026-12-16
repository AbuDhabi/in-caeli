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
  [architecture.md](../architecture.md#space-and-units)). Solve with a few
  fixed-point iterations: guess `t`, compute the target position at `t`,
  recompute `t`.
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

## Open questions

- Ship maintenance and crew experience: needed? Proposed: maintenance yes
  (simple wear and repair at spaceports), crew experience no.
- Detection in space: proposed: everything with an active drive is visible
  inside a system after basic sensor technology (there is no stealth in
  space); ships in warp are detected by their distortion within a range set
  by sensor technology.
- Can ships in warp be intercepted? Proposed: no.
