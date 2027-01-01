# Ships, habitats, travel and conflict

How spacecraft and orbital habitats are designed and built, how they move,
and how conflict works. Follows the human-written
[human_design/ships.md](../human_design/ships.md); where the two disagree,
that document wins and this one gets fixed. Armed forces and battles follow
[human_design/combat.md](../human_design/combat.md) in the same way.

**Status: specification of the redesign (roadmap
[M14](../roadmap.md#m14-redesign)).** Built: the modules, ship design, power,
starting classes and designer; ships in the project queue of a colony with a
shipyard; fuel, supplies and repairs; survey; interception and jamming; the
defense laser, garrisons, orbital minefields and fortresses; the propulsion
laser; the relay of a colony, which reaches any distance; construction ships
and habitats; towing with its automation; von Neumann copies; contact.

All numbers are first-pass values to tune in play-testing. "(human)" marks a
decision by the human; everything else is a proposal that they can overrule.

## Ship design

- Ships are built from **modules**. A **ship class** is a saved design; the
  player designs classes on Fleets (F7), and automation suggests upgrades.
- A class is valid when it has:
  - exactly one kind of sublight drive, and a propellant tank
  - hulls: one per 125 t of its other modules, all of them counted
  - berths for its crew and a supply store, or waste recycling for all of the
    crew instead of the store; or enough automation: one
    automation module per 1 000 t of dry mass, hulls included
  - enough power: nuclear reactors plus solar reactors, counted at 1 AU from
    a Sun-like star, cover the power use of all modules
  - only modules whose technology is known
- A ship pays its modules' industry points; there are no other costs.

### Modules

The list is complete (human). "Start" marks modules known at the start and
"core" those that cannot be missed, both human. Mass is dry mass. Points are
industry points (see [economy.md](economy.md#projects)).

**Structure and crew**

| Module | From | Mass (t) | Crew | Power (kW) | Points | Does |
|--------|------|----------|------|------------|--------|------|
| Hull | start | 20 | | | 500 | carries 125 t of modules, 50 hit points |
| Crew quarters | start | 15 | | 40 | 500 | 20 berths |
| Supply store | start | 4 | | | 250 | 3 000 person-days of supplies |
| Waste recycling | closed-loop life support (core) | 4 | | 20 | 500 | 20 people fed, see [Supplies](#supplies) |
| Automation | start | 1 | | 1 | 1 000 | replaces the crew of 1 000 t of ship |
| Solar reactor | start | 1 | | | 100 | 100 kW at 1 AU |
| Nuclear reactor | start | 20 | 1 | | 2 500 | 1 MW anywhere |
| Self-healing hull | self-healing alloys | 10 | | | 4 000 | 50 hit points; repairs 5% of the ship's a day anywhere; more than one do not add up |

**Propulsion**

| Module | From | Mass (t) | Crew | Power (kW) | Points | Does |
|--------|------|----------|------|------------|--------|------|
| Nuclear thermal rocket | start | 10 | 2 | | 2 500 | 300 kN, 9 km/s exhaust |
| Fusion drive | fusion drive | 40 | 4 | | 12 000 | 400 kN, 200 km/s |
| Pulsed fusion drive | pulsed fusion propulsion | 60 | 4 | | 25 000 | 1 MN, 400 km/s |
| Antimatter drive | antimatter drive | 80 | 6 | | 50 000 | 2 MN, 1 000 km/s |
| Propellant tank | start | 20 | | | 250 | 500 t of propellant |
| Laser sail | laser sails | 5 | | | 1 500 | see [Laser sails](#laser-sails) |
| Warp drive | warp drive (core) | 60 | 4 | | 25 000 | 0.1 ly a day |
| Tuned warp drive | tuned warp coils | 60 | 4 | | 32 000 | 0.15 ly a day |
| Shaped-field warp drive | shaped-field warp drive | 60 | 4 | | 42 000 | 0.25 ly a day |
| Lattice warp drive | lattice warp fields | 70 | 4 | | 60 000 | 0.4 ly a day |
| Warp fuel tank | warp drive (core) | 2 | | | 500 | 20 t of helium-3 |
| Fuel scoops | gas giant harvesting (core) | 30 | 4 | 800 | 7 500 | see [Fuel](#fuel) |

**People**

| Module | From | Mass (t) | Crew | Power (kW) | Points | Does |
|--------|------|----------|------|------------|--------|------|
| Colony | start | 10 000 | 20 | 1 000 | 100 000 | founds a colony with a relay, 10 000 colonists |
| Cryo colony | cryogenic suspension | 6 350 | 20 | 1 000 | 125 000 | the same, asleep |
| Passenger | start | 6 000 | 20 | 500 | 40 000 | 10 000 passengers |
| Cryo passenger | cryogenic suspension | 2 350 | 10 | 500 | 50 000 | the same, asleep |
| Troop bay | start | 200 | 1 | 50 | 2 000 | 1 000 soldiers: a marine battalion, or a part of an [army](#armed-forces) |
| Cryo troop bay | cryogenic suspension | 30 | 1 | 50 | 3 000 | the same, asleep |

Colony and passenger modules contain 3 650 t of supplies, two years for
their people, and troop bays 180 t, one year (human). Cryo versions carry none and
need none (human).

**Work**

| Module | From | Mass (t) | Crew | Power (kW) | Points | Does |
|--------|------|----------|------|------------|--------|------|
| Survey | start | 3 | 2 | 10 | 2 500 | 1 survey point a day |
| Construction | orbital assembly (core) | 2 000 | 200 | 1 000 | 100 000 | builds ships and habitats, see [Construction](#construction) |
| Entanglement relay | start | 2 | | 20 | 2 500 | links the system it is in, within 25 ly, see [Contact](#contact) |
| Cargo hold | start | 100 | | | 1 000 | 1 000 t of [trade goods](economy.md#trade-goods) |
| Refueling | start | 20 | 2 | 50 | 2 000 | fills the tanks of other ships, see [Tankers](#tankers) |
| Tug | asteroid capture (core) | 5 | 1 | | 1 500 | tows ships, habitats, asteroids and comets, see [Towing](#towing) |
| Terraformer | atmospheric processors (core) | 20 000 | | 1 000 | 200 000 | deploys as an atmospheric processor, see [Terraformers](#terraformers) |
| Von Neumann | self-replicating machines | 50 | | 200 | 25 000 | copies the ship, see [Construction](#construction) |

**Weapons and defenses**

Each better than the one before it (human).

| Weapon | From | Mass (t) | Crew | Power (kW) | Points | Firepower | Kind | Range (km) |
|--------|------|----------|------|------------|--------|-----------|------|------------|
| Kinetic interceptor | start | 10 | 2 | 20 | 2 500 | 10 | missile | 100 000 |
| Coilgun | coilguns | 20 | 3 | 500 | 4 000 | 25 | projectile | 50 000 |
| Laser battery | high-energy lasers | 15 | 2 | 1 000 | 5 000 | 30 | beam | 100 000 |
| Nuclear shaped charge | nuclear shaped charges | 10 | 2 | 10 | 6 000 | 40 | missile | 200 000 |
| Railgun | railguns | 25 | 3 | 2 000 | 7 000 | 45 | projectile | 80 000 |
| Particle beam | particle beams | 30 | 3 | 5 000 | 9 000 | 60 | beam | 150 000 |
| X-ray laser missile | bomb-pumped X-ray lasers | 12 | 2 | 10 | 11 000 | 70 | missile | 400 000 |
| Relativistic kill vehicle | relativistic kinetic weapons | 30 | 2 | 20 | 18 000 | 120 | missile | 1 000 000 |

A missile module holds missiles for 20 hours of fire; the others never run out
(human). The four missile weapons are the ones that need almost no power
(human). See [Battles](#battles).

| Defense | From | Mass (t) | Crew | Power (kW) | Points | Does |
|---------|------|----------|------|------------|--------|------|
| Composite armor | composite armor | 20 | | | 1 500 | 100 hit points |
| Reactive armor | reactive armor | 25 | | | 2 500 | 150 hit points |
| Heat-sink armor | droplet radiators | 20 | | 50 | 3 000 | 175 hit points |
| Boron nitride armor | boron nitride armor | 20 | | | 4 000 | 200 hit points |
| Whipple shield | Whipple shielding | 5 | | | 750 | stops 5 damage of missiles an hour |
| Point defense laser | close-in laser defense | 8 | 1 | 500 | 2 500 | stops 8 damage of missiles an hour |
| Magnetic shield | plasma magnetospheres | 10 | 1 | 2 000 | 5 000 | stops 15 damage of missiles an hour |
| ECM suite | electronic warfare | 5 | 1 | 500 | 3 000 | makes 10% of the enemy's shots and missiles miss |

### Power

Modules that work need power. Where a ship is, its power share is
`(nuclear + solar × starlight) / use`, at most 1, with starlight 1 at 1 AU
from the Sun and 0 between the stars. Survey, fuel scoops, construction, von
Neumann modules, weapons, interception and jamming work at that share.
Drives power themselves.

### Starting classes

| Class | Main modules | Dry mass | Points | Delta-v |
|-------|--------------|----------|--------|---------|
| Pathfinder survey ship | survey, 1 rocket, 1 tank | 112 t | 10 300 | 15.3 km/s |
| Ark colony ship | colony, 8 rockets, 130 tanks | 14 900 t | 214 000 | 15 km/s |
| Caravel passenger liner | passenger, 6 rockets, 80 tanks | 9 000 t | 114 000 | 15 km/s |
| Carrack freighter | 10 cargo holds, 6 rockets, 80 tanks | 3 180 t | 59 100 | 23.5 km/s, loaded 12.6 |
| Mason construction ship | construction, 7 rockets, 56 tanks, stores for 20 years | 6 400 t | 299 000 | 15 km/s |
| Wayfarer warp scout | survey, fusion drive, warp drive, relay, scoops | 266 t | 56 800 | 212 km/s |
| Exodus warp colony ship | colony, 8 fusion drives, warp drive, relay, scoops | 12 700 t | 296 500 | 78 km/s |

Also a Sentinel frigate, a Lancer warp gunship, a Legion warp troop ship for
2 000 marines, a Drover tug, and the Goliath army transport: 1 000 troop bays,
288 000 t, 4.1 million points, nine years of all of the home world's starting
industry. A class shows once all of its technologies are known. The home
world needs about 10 days of all its starting industry for a Pathfinder and
six months for an Ark.

### Class designer

As before: start from an empty design, a copy or a suggestion, set counts,
name it, see the derived numbers and why it cannot be saved. Changes:

- Hulls and automation modules are filled in by the designer to the number
  the design needs, unless the player sets them by hand.
- - and + change a count by 10 with Shift held and by 100 with Ctrl, for tanks
  and troop bays.
- Setting hulls or automation to 0 hands them back to the designer.
- A **0** button removes all modules of a kind (human). Hulls have none, as a ship
  always needs some.
- An **Optimal** button sets the number that the rest of the design needs (human),
  for the modules that have one. Only hulls and automation go on following the
  design; the others are set once.

  | Module | Optimal number |
  |--------|----------------|
  | Hull | carries the mass |
  | Automation | flies the ship without a crew |
  | Crew quarters | berths for the crew |
  | Supply store | two years for the crew that recycling does not feed |
  | Waste recycling | feeds the crew |
  | Nuclear reactor | the power that the solar reactors do not make |
  | Solar reactor | the power that the nuclear reactors do not make, at 1 AU from the Sun |

  Modules for colonists, passengers and soldiers bring their own supplies, so
  only the crew counts; an automated ship needs no quarters, stores or
  recycling. Tanks, drives, weapons and the rest depend on what the ship is
  for and have no optimum.
- A class can be **retired**: it is no longer offered for building, but its
  ships and the orders for it stay, and it can be restored. A retired class
  without ships is deleted (human): at once, or on the day after its last ship
  or order is gone. Orders count because they become ships. A deleted design is
  not suggested again.
- It warns of a warp drive without a relay (human), since such a ship is often
  out of [contact](#contact), and of a [terraformer](#terraformers) with a crew
  (human). The class can still be saved.
- Costs show as industry points and as the build time at the chosen colony.
- Suggestions swap each module for the best known one of its line. Lines:
  sublight drives; warp drives; colony, passenger and troop modules to their
  cryo versions; weapons; armor; interception.

## Construction

Ships and habitats are built in two places (human):

1. **A colony with a shipyard**, from its project queue with its industry
   (see [economy.md](economy.md#projects)).
2. **A ship with construction modules**, in orbit of any body or in a belt.
   It has its own queue and makes 2 points a day per construction module, with
   a crew (200 people per module) or [automated](#losing-crew-or-automation)
   alike, times the industry technologies that count at colonies, without
   richness. Missing crew, automation or power lowers that in proportion. One
   module makes about what a colony of 100 000 on Mars does, and far less than
   larger ones. A ship under way does not build, nor does one with an enemy fleet at
  the same body. Supplies of the crew keep running
   down away from colonies.

   One module needs 110 years for an inflatable habitat, 205 for a standard one
   and 340 for an asteroid habitat, before technology; with all of it an
   asteroid habitat takes 5. Whoever wants it faster puts more construction
   modules on the ship (decision, human): ten of them build a standard
   habitat in 20 years. The Mason carries stores for 20 years; for longer work
   it needs a colony at the same body, or enough automation modules to need no crew.

- A finished ship takes its crew, and a colony ship its colonists, from the
  colony. Troop bays start empty: soldiers are [mobilized](#armed-forces)
  first. A ship built by a construction ship takes them from
  the most populous player colony at the same body; without one, only
  automated ships can be built, and they come without colonists.
- New ships start with full supplies and missiles, and with the fuels their
  place of construction supplies (see [Fuel](#fuel)).
- A shipyard or a construction ship also repairs damaged ships at the same
  body, 10% of their hit points a day, for free, and replaces lost
  [automation modules](#losing-crew-or-automation).
- **Von Neumann module** (human: at comet or asteroid fields): an automated
  ship with one copies itself in a belt, one copy per order. The module makes
  5 points a day toward the ship's price, times the industry technologies.
  The copy has full propellant and no helium-3. Leaving loses the unfinished
  copy.
- **Scrapping** a ship at a shipyard gives half of its points to the item at
  the front of that colony's queue, and its people join the colony, soldiers as
  soldiers.
- Technologies that speed up ship construction raise the points spent on
  ships and habitats, not those spent on facilities.

## Orbital habitats

A habitat is built like a ship but is a colony (see
[economy.md](economy.md#colonies)). Only a tug moves it (see
[Towing](#towing)).

| Habitat | From | People | Points | Mass (t) | Notes |
|---------|------|--------|--------|----------|-------|
| Standard | closed-loop life support (core) | 100 000 | 150 000 | 200 000 | microgravity strains health |
| Rotating | rotating habitats | 100 000 | 250 000 | 300 000 | no strain, as all below |
| Inflatable | inflatable habitats | 100 000 | 80 000 | 100 000 | |
| Asteroid | asteroid hollowing | 1 million | 250 000 | 10 000 000 | belts only |
| O'Neill cylinder | O'Neill cylinders | 10 million | 5 000 000 | 100 000 000 | |
| McKendree cylinder | diamondoid structures | 10 billion | 200 000 000 | 100 000 000 000 | |

- **Where**: in orbit of the builder's body, a star included (open space), or
  in the belt the builder is in. A shipyard builds at its own body.
- **In a belt**, asteroid habitats, O'Neill and McKendree cylinders are made
  from local rock: they are free, but take as long as if they cost their
  points (human). So the builder makes one at a time next to its other
  projects, at the speed all its points would give, and the other projects
  lose none.
- A new habitat is empty, and named after its body and a number ("Mars
  habitat 1"). Its body counts as surveyed from orbit. People come by ship, or without one from a colony
  at the same body (see [economy.md](economy.md#moving-people)).
- Life support needs are those of a world with habitability 0; richness is
  half that of the body (human). Every facility but the two terraforming
  ones can be built in a habitat.
- Habitats are the only colonies at bodies without a surface. One at a gas or
  ice giant with a fuel refinery supplies helium-3 (human).

## Fuel

- Sublight drives burn **propellant**. Every player colony with a fuel
  refinery fills the tanks of ships in its orbit, for free (human: available
  from any colony with a refinery).
- Warp drives burn **helium-3**. It comes only from giants (human): from a
  habitat with a refinery there, or by **fuel scoops**. No planet supplies
  it, the home world included, so a warp ship calls at a giant first. Both
  warp classes above have scoops, and every home system has a giant.
- Fetching helium-3 takes an Exodus about three years there and back, more than
  the food for its 10 000 colonists lasts. So it goes with its crew alone, and
  the colonists board after it is back home. A habitat with a refinery at the
  giant does not shorten this; the ship has to call there too.
- Each fuel scoop module collects 50 t of propellant and 50 t of helium-3 a
  day at a gas or ice giant into the ship's own tanks. Passing that on to other
  ships takes a [refueling module](#tankers).
- Refueling at a colony takes no time. Nothing runs out: giants, colonies and
  belts have no stocks to track.

### Tankers

A ship with a refueling module fills the tanks of other ships of ours at the same
body from its own, down to 10% of its propellant and 10% of its helium-3 (human).
Code: `internal/sim/refuel.go`.

- It does so on order, at once, for all ships there or for those selected. It can
  also get the order [for its arrival](#orders-for-the-arrival). More modules on one
  ship change nothing: how much it can give depends on its tanks.
- If it has too little for all of them, each gets the same share of what it lacks,
  of each fuel by itself.
- "All ships" leaves out those with a refueling module, so that tankers do not
  drain each other; they are filled when selected.
- The tanker refuels like any other ship, at a colony or with fuel scoops.
- It works anywhere, also next to an enemy fleet. It needs someone aboard, or
  automation, to do the work.

## Supplies

- People awake aboard use one person-day of supplies a day, 0.5 kg, while
  the ship is not at a player colony. Every player colony refills supplies
  for free, on arrival and then daily.
- **Waste recycling** reduces that use, to nothing with enough modules (human).
  Each feeds 20 people awake, of any kind, who then use no supplies. It has the
  mass of one supply store and saves more than that after 150 days. It works
  wherever the ship is, also where solar reactors make little power. A ship that
  uses no supplies is planned for like one without people awake: supplies never
  limit its trips, and survey automation keeps to the longest trip of ships
  without crew.
- Out of supplies, a ship loses 5% of its crew, passengers and soldiers who
  are awake per day, at least one person of each; less if recycling feeds a part
  of them, and nobody once it feeds all who are left. See
  [Losing crew or automation](#losing-crew-or-automation).
- Automated ships need supplies only for the people they carry. Their stores
  are filled like any other ship's, also while nobody is aboard.
- A trip longer than the supplies last is refused, except that a ship may
  always head for a player colony when only its crew goes hungry on the way.
- A ship whose supplies are gone (less than a day left) may go anywhere: its
  people starve where they are, too (human). Only at a player colony, where
  they are fed, does it wait until it has supplies for the trip.

## Losing crew or automation

Automation modules are to an automated ship what the crew is to any other
(human):

- **Combat** takes both. A hit that takes 20% of the hull points also kills 20%
  of the crew that is left, or destroys 20% of the automation modules that still
  work, rounded up or down at random (human). Colonists, passengers and soldiers
  come to no harm until the ship is destroyed or [boarded](#boarding). A crew
  can also [starve](#supplies); modules do not wear out.
- **Part of them gone**: surveying, construction and repairs, self-copying, fuel
  scoops, weapons and defenses work at the share of crew or automation that is
  left of what the ship needs, on top of the share of power (human). It flies as
  before. Automation modules beyond the number it needs are spares.
- **Replacements**: a shipyard or a construction ship at the same body replaces
  automation modules while it repairs, 10% a day and at least one (human). A
  player colony that is not blockaded replaces the crew, on arrival and then
  daily, if it has at least twice as many people as are missing.
- **All of them gone**: the ship can do nothing, and refuses new courses.

A ship that loses the last of them under way finishes the burn it is in, and
what happens then depends on where it is (human):

- **Speeding up or coasting**: it cannot start to brake, so it does not arrive.
  It keeps its course and speed past its target until it is beyond the
  outermost orbit of the system, or the warp limit if that is farther out.
  There it is lost in interstellar space with everyone still aboard. An event
  says so at once, and names the day.
- **Braking already**: it arrives and stays in orbit. It works again when a
  colony or shipyard there replaces what it lost; elsewhere a tug can fetch it.
- **Flying out to the warp limit**: it does not engage the warp drive and is
  lost there.
- **In warp**: it never drops out of warp and is lost at once, with a ship it
  tows.

A tug that drifts lets go of what it tows. A towed ship drifts along the same
course until it gets a new one, if somebody can fly it. A habitat stays in open
space (see [Towing](#towing)). An asteroid or comet goes with the ship.
Colonists, passengers and soldiers do not fly a ship, except marines aboard one
they [captured](#boarding).

## Sublight travel

Unchanged: straight lines at constant acceleration with a coast when delta-v
runs short, to where the target will be; a trip uses at most half the
ship's delta-v; trips between bodies of the same planet are planned in that
planet's frame.

- A trip from A to B: accelerate to the midpoint, flip, decelerate. With
  distance `d` and acceleration `a`: `t = 2 √(d / a)`, delta-v `2 √(d a)`;
  with less delta-v the ship coasts at the speed the budget allows.
- The arrival time `T` is where a trip to the target's position at `T` takes
  exactly `T`; it is bracketed and bisected.
- Magnetic nozzles give sublight drives 50% more thrust and exhaust velocity,
  metastable metallic hydrogen 25% more exhaust velocity, also on ships
  already built.

### Laser sails

Unchanged but for the name: a ship with a laser sail pays half the delta-v
of speeding up when it leaves a body with a propulsion laser of the
player's, and half of slowing down when it reaches one. A laser at a
blockaded colony does not work.

## FTL travel

Unchanged, except for where warp fuel comes from:

- **Warp limit**: the drive does not work within `2 AU × √M` of a star of
  mass M (M☉). Ships fly out and in on sublight drives; the two legs share
  half of the usable delta-v each.
- **Free movement**: a straight line in the galaxy frame to any system, at
  the speed of the fastest warp drive aboard. Range is limited by warp fuel
  and supplies, not by routes.
- **Warp fuel**: 1 t to engage and 0.5 t per light-year. A trip without
  enough is refused. A trip to a system without a known giant warns that
  the ship may not get back.
- **Course changes** in warp need contact, and give back the fuel not burned.
- Ships in warp cannot be fired on or intercepted.
- Trips go to a body; "send to system" aims at the primary star.

## Fleets

Ships can be grouped into numbered fleets (human). A ship is in one fleet or
in none, wherever it is. Fleets are a convenience for giving orders, with two
rules:

- **All or none**: an order to a whole fleet is refused if any of its ships
  cannot carry it out. A ship that has done it already (it is at the target,
  or its berths are full or empty as ordered) does not stand in the way.
- **Together**: if all ships of a fleet are at the same place, in orbit or
  under way, they accelerate, coast and warp like the slowest of them and
  arrive together. Each pays for that trip with its own propellant, and its
  supplies must last for it. Ships of a fleet that is spread out fly each at
  their own pace.

A ship in tow goes along with a tug of its fleet. Orders to some of a fleet's
ships are orders to single ships, and automation, too, sends each automatic
ship on its own. A fleet without ships is gone, and its number is free again.

## Orders for a ship

A ship is told what to do where it is, or where to go and what to do there
(human).

### Orders for the arrival

A ship ordered to a body just goes there until told otherwise. While it is under
way, in contact, it can be given one thing to do in the hour it arrives:

- found a colony, see [Colonization](#colonization), or deploy a
  [terraformer](#terraformers);
- settle its people at a colony, or load people from it;
- unload or load [trade goods](#cargo);
- land its soldiers, or load marines or an army, of people or robots;
- take a habitat [in tow](#towing), or capture an asteroid or comet;
- [drop its troops](#ground-combat) on the enemy, if they do not do so by themselves;
- refuel the ships there with its [refueling module](#tankers);
- copy itself, or be scrapped at a shipyard.

Only what the ship could do there now is offered. It carries the order out also
without contact, on what it finds then: it loads what the colony can spare at that
time. If it cannot, it waits in orbit and a message says why. A new course calls
the order off. A ship that brings an asteroid or comet has no other choice.
Surveying, skimming and refuelling need no order.

### Cancelling an order

- **Within the hour of the order** the ship has not left yet: it stays where it is,
  with all of its propellant and helium-3. A different destination chosen in that
  hour also counts from there. So orders given while the game is paused cost
  nothing until it runs.
- **Later** the ship turns back to the body it came from, which takes propellant
  like any new course. It is refused if the ship has too little.

A [fleet](#fleets) that travels together also turns back together.

### Refuelling on order

"Refuel at the nearest refinery" sends a ship to the colony of the player's with a
fuel refinery that it reaches soonest, and "refuel at the nearest giant" a ship with
fuel scoops to the known gas or ice giant that it reaches soonest, in any system
it can get to.

## Contact

There is no light lag (human). A ship or colony is either **in contact**, seen
and commanded at once, or **out of contact**. Relays link whole systems
(human).

**A system is linked** when it holds at least one relay of the player's that is
connected to the capital's system, directly or through other relays:

- The capital's system is always linked, and needs no relay for anything
  inside it.
- A colony's entanglement relay connects to every other colony's relay and to
  the capital at any distance.
- A ship's relay module connects to a colony's relay, the capital, or another
  ship's relay within 25 ly. Compact relays and delay-tolerant networking
  raise that by 50% each, long-coherence entanglement removes the limit.
- One relay is enough for everything in its system: colonies, habitats, and
  ships without a relay (human). Signals inside a system need no relay.
- Ships in warp are linked only by their own relay.
- Relays of other polities do not count.

So the relays form a network that can fall apart into pieces. The piece with the
capital is the player's; the others are out of contact.

**Out of contact:**

- An event reports the loss of contact with a colony with people.
- The UI shows the last known state and its age, and refuses orders.
- Colonies with people secede at the next monthly step, all those of one piece
  together; see [politics.md](politics.md#relays-and-lost-contact).
- Ships go on: a ship finishes its job, and automation runs as it was set.
- A colony without people switches its construction to Automatic, so that it
  builds a relay, and stays on it. It skips a relay that would take it more
  than 50 years, like any facility.
- What happens to a ship or colony out of contact reaches the event log only
  when contact is back, with its date. New ships, discoveries and the loss of
  a ship are known at once (simplification). The secession is not.
- In Advised mode a ship out of contact makes no proposals.
- An automatic ship out of contact with nothing to do returns to the nearest
  place where it has contact, if it can. This goes for the ships that survey,
  defense, towing, resettlement and trade automation runs, while that automation is
  Automatic; a ship that [bombards](#orbital-bombardment) something there stays.

**Losing a relay:** riots, bombardment, accidents, disasters and uprisings can
destroy a colony's relay; it can be torn down; a ship with the only relay can
leave or be lost. Tearing down the last relay of a system with people, or
sending away, scrapping or scuttling the ships that carry it, asks for
confirmation and names the colonies it cuts off. Ships on automation do not
leave such a system, nor one whose relay carries the link of another system
with people.

If the capital falls and the government moves, contact is counted from the
new capital: the player's most populous colony.

## Survey

| Level | How | Gives |
|-------|-----|-------|
| Detected | remote observation (see [galaxy.md](galaxy.md#observation)) | position, brightness |
| Observed | telescope study | orbit, size class, atmosphere hints, richness by type |
| Orbital survey | 30 survey points in orbit | real richness, biosphere hints |
| Landed survey | 60 more points by a crewed ship, or a colony | confirmed life |

Survey automation is unchanged in its choice of targets and its safety
margins. The way back is planned on the fuel that the way out leaves. A
survey ship low on fuel goes to the nearest colony with a refinery
or, with fuel scoops, to a giant. For helium-3 it uses giants and habitats
with a refinery there. If its supplies do not last for the trip, it restocks
at the nearest colony first, or at the one it reaches soonest.

A warp scout does not strand itself without helium-3. On every survey it keeps
enough to fly from the colony it returns to on to the nearest giant or habitat
that has some. If it finds no work in other systems, it looks again only up to ten
days later while it waits at a colony or uses no supplies, because planning all
those trips is slow; in Advised mode it does so daily. When nothing is left in reach, it goes there, also to another
system, if the player knows of the giant (at least observed) and full tanks
would bring a new target into reach. When it restocks or returns into contact,
it passes over a colony that it would starve on the way to or be stuck at.

## Colonization

- A ship with a colony module founds a surface colony on any world with a
  solid surface that has none of the same species, whatever its habitability. Not at giants,
  stars or belts: those take habitats. Which worlds of aliens are open is in
  [life.md](life.md#worlds-of-another-species).
- The colony is of the [species](life.md#subject-species) of its colonists (human).
- The ship is used up (human). Its colonists and crew become the people. The
  colony gets an entanglement relay, whose price is part of the colony
  module's, whether or not the ship had a relay module (human). It has
  [infrastructure](economy.md#infrastructure) for 110% of the people the ship can
  carry, loaded or not (human). Nothing else is left.
- An automated colony ship takes colonists aboard like any other. The player
  can unload them first; the ship then founds an empty colony (human).
- A ship in orbit founds the colony when told to. It can also be **sent to
  colonize** a world: it founds the colony in the hour it arrives, so its
  people do not live on its supplies in orbit until someone notices (human).
  It leaves only with supplies for the whole trip, or with none left at all
  (see [Supplies](#supplies)). The order can be given and called off at any
  time on the way, at no cost; see
  [Orders for the arrival](#orders-for-the-arrival).
- If another ship of ours was faster, the people join that colony if it has
  room for all of them. If not, or if the world turns out to be the home of a
  civilization, the ship waits in orbit and a message says why.

### Automatic colonization

Each ship with a colony module has a switch for founding a colony by itself (human).
Code: `internal/sim/autocolonize.go`.

- **Never** is the default. **This system** covers the worlds of the system the ship
  is in, **anywhere** those of every explored system that it can get to with the
  helium-3 and supplies it has.
- Once a day an idle ship picks the most [habitable](terraforming.md) world for the
  species aboard where it can found a colony (human), the nearest of equals.
  Worlds of habitability 0 come last: first those that an atmospheric processor
  could [improve](../interface.md#galaxy-map) for that species, then the rest
  (human). It flies there with the order to found the colony on arrival, or founds
  it at once where it is.
- It goes with or without colonists aboard (human): it fetches none, and
  without anyone aboard it founds an empty colony.
- It passes over worlds that another ship is on its way to colonize, that an enemy
  fleet or defense laser guards, and where a civilization is known to live. Settling
  among those is left to the player.
- It leaves only with supplies for the whole trip. It stays while it is manual,
  builds, tows, has soldiers aboard, or carries the relay that keeps its system in
  contact (then it still takes worlds in that system).
- Set to anywhere, it first fetches [helium-3](#automation-of-ships) in its
  system if it can. After a search in vain it looks again ten days later,
  because planning all those trips is slow; changing the switch makes it look at
  once.

### Terraformers

A ship with a terraformer module can deploy on a world and become an
[atmospheric processor](terraforming.md#deployed-terraformers) that runs by itself
(human).

- It takes a world with a solid surface, under the same rules for worlds of aliens as
  founding a colony. It can deploy where it orbits, or be sent to deploy in the hour
  it arrives. A world has at most one processor.
- The ship is used up. If it has a relay module, an entanglement relay stands there
  too (human). It does not deploy with colonists, passengers or soldiers aboard.
- **At a colony of ours**, humans or not, the processor and the relay join its
  facilities at once, and the crew its people (human). The processor needs workers
  like any other. If it was in the queue, it leaves it.
- **On an empty world** the place becomes a colony without infrastructure (human). It
  has no room for people: liners and resettlement pass it by, and no children are born.
  Only a ship with a colony module makes it a proper colony, by founding one there as
  anywhere else. That colony keeps the processor, which then needs workers (human).
- The module is meant for automated ships. On an empty world a crew becomes the
  population (human). At habitability 0 they have no life support at all and
  mostly die within a few years, half of them a year. They take no part in
  politics, so they neither riot nor leave with the processor. The [designer](#class-designer) warns of
  a terraformer with a crew, but the class can still be saved (human).
- If a ship with both modules founds a colony, the colony gets the processor as well.

## Passengers

- A passenger or colony ship at a player colony loads up to its capacity, at
  most half of the colony's people, and settles them at another player
  colony of [their species](life.md#subject-species), or an empty one, below its
  population limit, or its infrastructure on a world without habitability.
- **Resettlement automation**: idle passenger ships carry people from
  colonies marked as sources to destinations that can take them, the one
  with the fewest people first (see [economy.md](economy.md#moving-people)).
  They leave a colony, loaded or empty, only with supplies for the whole trip.
  A liner whose crew would starve on the way back to a source refuels first if
  it can reach a refinery in the system, which makes the trip shorter, and
  else waits at the colony. Away from any colony of ours, a liner that is
  short of supplies restocks at one. Between systems it needs
  [helium-3 to get away again](#helium-3-for-liners-and-freighters).

## Cargo

Cargo holds move [trade goods](economy.md#trade-goods) between worlds (human).
Code: `internal/sim/trade.go`.

- A ship at one of the player's colonies loads goods made there, and unloads
  those of other worlds as far as the colony has room. It carries the goods of
  one world at a time. Unloaded where they were made, they go back into the
  world's own store.
- Cargo has mass: a loaded ship accelerates more slowly and has less delta-v.
  Hulls are counted for the empty ship.
- Cargo is lost with its ship, also when the ship is scrapped or founds a colony.
- **Trade automation** runs idle automatic ships with cargo holds that have no
  survey, colony, passenger, construction, weapon or (once asteroid capture is
  known) tug module:
  1. It unloads where it is, and refuels if its tanks are low, like a survey ship.
  2. If the world there can fill half of its holds or more, it loads and flies to
     the world where the cargo does the most for each day of the trip:
     `tons it has room for × free share of its store / √workers / days`. So small
     worlds and those with few foreign goods come first.
  3. Empty, it flies to where it can load the most tons for each day of the trip,
     at least half of its holds, and has a world within reach to bring them to.
  - It does not call at worlds with room for less than a tenth of its holds, at
     those where its load would serve fewer than one worker in a thousand, or at
     blockaded ones. It counts what other freighters are bringing or coming for.
  - It leaves only with supplies for everyone aboard for the whole trip and,
     between systems, with
     [helium-3 to get away again](#helium-3-for-liners-and-freighters).
  - A freighter that finds nothing to do looks again after ten days, because
    planning all the possible trips takes computing time.
  - Its trips are not in the event log: there are too many between moons.

## Towing

- A ship with a tug module can tow another ship in orbit of the same body,
  also through warp. The tug's acceleration and delta-v count the towed
  ship's mass.
- In a belt it can take an asteroid (asteroid belt) or a comet (comet belt)
  and bring it to a world of its choice with a solid surface, to add water
  (see [terraforming.md](terraforming.md#water)). The rock throws out its
  own mass, so it costs the ship no extra delta-v, but the trip takes four
  times as long. Not through warp.
- It can also move one of the player's habitats at its body to any other body
  in the system, by mass (human): the drive moves the whole mass in the table
  under [Orbital habitats](#orbital-habitats). Not through warp. The tug lets
  go on arrival, and the habitat is renamed after its new body, with the
  first free number (human).
- **Under way**, as in open space, a habitat is away from any world:
  everybody works in life support, which covers the need. It makes no
  indulgences, industry or research (human), with the usual price of missing
  indulgences: stability and decadence fall. No ship can reach it, and it
  cannot be blockaded. On arrival its people return to the jobs they had. If
  the tug is lost, it stays in open space, where another tug can take it.
- **Comet automation**: an automatic tug with nothing to do brings comets or
  asteroids to a player world in its system with an atmospheric processor and
  less than 40% water, the oldest colony first. It picks the belt that gives
  the most water for the time and that its supplies allow, and refuels like a
  survey ship. Automatic by default, empire-wide.
- **Scuttling** a ship with people aboard costs stability on every world, see
  [politics.md](politics.md#other-deeds-with-a-political-price).

## Conflict

Wars are declared and end as [politics.md](politics.md) says. Where the ships or
defense lasers of the player and fleets at war with them are at the same body,
there is a [battle](#battles). Troops land where nothing stops them, see
[Ground combat](#ground-combat). Every military technology adds 10% to the
firepower and the strength of soldiers of the player; alien polities have a
factor for their technology in its place.

### Armed forces

There are militia, armies, marines and robot armies (human). All but the robots
are people of a colony, and [other species](life.md#subject-species) fight better or
worse than humans (human).

| | Size | Strength each | Works | Moves |
|---|------|---------------|-------|-------|
| Militia | 0.1% of the people | 1 | yes, as everyone | no |
| Army | 1 million | 5 | no | on one ship with 1 000 troop bays |
| Marine battalion | 1 000 | 5, or 10 aboard ships and in small habitats | no | in one troop bay |
| Robot army, robot marine battalion | 1 million, 1 000 robots | as above | no | as above |

- **Militia** (human) are there without an order, and fight when enemies land, or
  machines or rebels rise up. They get back 10% of their full strength a day without a
  fight.
- **Armies and marines** are mobilized out of a colony's people (human), one unit
  at a time. They cost no industry, but **training** takes time (human): a year for
  an army, two for marines. People in training have left their jobs, but do not
  fight yet. All train in parallel (human): 50 armies ordered on one day are
  ready together a year later. Each order keeps the day it was given and the day
  it is due (human); those of one day count as one, with reservists apart.
- **Demobilizing** is instant (human). Those in training go home first, then
  soldiers, who become **reservists**: citizens who work as usual. The next unit
  calls them up first, and they are ready six times as fast, armies in two months
  and marines in four (human: much shorter than raw recruits). Each colony counts
  its own, and loses a tenth of them a year (human: slowly).
- Soldiers do no job, need no life support or indulgences while stationed at a
  colony (human), and do not count against its population limit.
- At most a tenth of a colony's people can be soldiers, so an army needs 10
  million people and a battalion 10 000. Those in training count.
- A unit with losses stays as it is. The next one that is mobilized fills it up
  first, and the next one sent home is that one.
- Armies fit into worlds, O'Neill and McKendree cylinders. The other habitats
  are too small to hold or storm with an army: they take marines, like ships do
  (human: "most habitats").
- Ships load soldiers at a colony of ours and land them at one, by order. An
  army goes aboard only as a whole: the ship needs 1 000 free troop bays. In
  normal troop bays they live on the bay's [supplies](#supplies).
- **Robot armies and robot marines** (human) come with
  [swarm robotics](../tech-list.md#computing) (decision, human). They are projects
  of a colony, need no shipyard, and cost 250 000 industry points for an army, a
  sixteenth of the ship that carries one, and 1 000 for a marine battalion (tune).
  Armies need a colony where an army fits; marines are built anywhere. They take no
  people (human), so the limit of a tenth does not count for them, and no training.
  Aboard ships they use no supplies (human) and do not starve. In all else they are
  armies and marines (human): strength, decadence and fortifications, losses, troop
  bays, boarding, and which side they take in a civil war, where being built at a
  colony counts as being trained there. A new unit never fills up one with losses.
  There is no order to disband them, since they cost nothing to keep. Alien
  fleets bring none.
- Soldiers count as trained at the colony that mobilized them, wherever they go
  (human). In a [civil war](politics.md#civil-wars) only those stationed where they
  were trained can join the rebels, so a garrison from elsewhere is a safe one. Ships
  load those trained at the colony first, and losses fall on all alike.
- Armies, marines and robots at a colony that secedes go with it, with those in
  training. At one that is conquered, those in training become citizens,
  nobody is a reservist any more, and robots that are left are scrapped.

### Battles

A battle opens at the longest range of any weapon there that can fire. Its
distance then shrinks by 100 000 km every hour, down to 0 (human: both sides
close in). Ships that come later join at the distance it has. Every hour each
weapon in range fires once, and hits or misses:

- **Projectiles and beams** (human): a chance of 90% at distance 0, falling
  evenly to 45% at the edge of the range, times (1 − jamming). Interception does
  not help against them.
- **Missiles** (human): `1 / (1 + flight time / 1 hour)`, times (1 − jamming),
  times the share that is not intercepted. A missile flies with the owner's best
  sublight drive, bonuses included, at 10 times the acceleration of the bare
  drive and up to twice its exhaust velocity. So from 100 000 km 39% hit with
  thermal rockets and 72% with fusion drives.
- **Jamming**: each ECM suite takes its share of what the others let through, at
  most half in all.
- **Interception**: the points of all ships of a side together stop that much
  missile damage an hour, at most 80% of it.
- A hit does the module's firepower in damage, times the ship's
  [power](#power) and [crew](#losing-crew-or-automation) shares and the
  technologies and policies for firepower.
- **Missiles run out** after 20 hours of fire. A colony with a **munitions
  factory** that is not blockaded restocks ships in its orbit for free (human).
  A ship with nothing left to fire stops no landing.
- **Defense laser** (facility): a beam with 500 firepower, 200 000 km range and
  5 000 hit points. It is hit before the ships. At 0 hit points it is silent, not
  lost, and regains 10% a day without an armed enemy in orbit. Those of enemy
  colonies fire at every ship of ours there, armed or not (human), and shield
  their fleets. Decadence lowers its strength by up to half.
- **Several colonies at a body** share its orbit: all their defense lasers fire
  and shield everyone there, and a blockade holds for all.

**Alien fleets** are three warships of one design. Aliens design ships by our
rules, from modules like ours (human):

| Design | Built by | Firepower | Hit points | Weapons |
|--------|----------|-----------|------------|---------|
| Frigate | level 6 | 70 | 200 | 2 kinetic interceptors, 2 coilguns |
| Cruiser | level 7 | 130 | 500 | 3 laser batteries, a nuclear shaped charge |
| Battleship | level 7, 100 years ahead or more | 190 | 850 | 2 particle beams, an X-ray laser missile |

- Their technology lead multiplies their firepower as military technologies do
  ours. Point defense, shields and ECM of a design work like ours, for each ship
  that is left, and a fleet that has lost ships fires less.
- Missiles last 20 hours; they restock at home.
- Spacefarers keep two fleets at their home world, also in peace. In a war they
  build more, 10 firepower points a month per billion people, up to 10 fleets in
  all. Interstellar polities send all but those two against us.

### Boarding

Marines board enemy ships (human) once the distance is 0, without an order, but
only if they are stronger than those who defend the ship.

- A ship is crippled, and can be boarded, at a quarter of its hit points or less.
- Our marines board from ships with troop bays (human). They take the last warship
  of a crippled fleet from its crew of 100 and up to a battalion of its marines.
  Our guns only cripple it while they can. Ship after ship sends its marines until
  they are twice as strong as the defenders; the rest stay back. The square law
  gives the losses: strength A against B leaves `√(A² − B²)`.
- The captured warship comes under the player's control (human), without missiles
  and with half its supplies and propellant. It has the hit points it had left, and
  the fight aboard costs it `50% × (B / A)` of them (human: damaged by boarding,
  too). It keeps its design, whatever we can build ourselves, and teaches us about
  [its builders](life.md#information).
- **Prize crew** (human): the marines who took it stay aboard and are its crew
  until they are sent elsewhere. While they are, they count as crew for all that a
  ship does, fall with its hit points like one, and do not land in ground combat.
  They all eat, so many of them empty the stores of a small ship within days
  (human); robots do not. The event says how many days are left. They may head for
  a colony of ours like any crew that goes hungry.
- An order sends those it does not need as crew, or all, to ships of ours with
  free troop bays at the same body, people before robots. Without anybody aboard the
  ship cannot fly. Automatic defense sends the spare ones back by itself, unless
  the ship is manual. A colony of ours gives the ship a crew as usual, and the
  marines can land there.
- Alien marines board our crippled ships in the same way. Crew counts 1, marines
  10 and an army's soldiers 5. A ship they take is lost with everyone aboard.

### Ground combat

- **Landing**: enemy troops land at a colony of ours once no defense laser there
  fires and no armed ship of ours is in orbit; ours land at an enemy colony when no
  enemy fleet is there and no defense laser there fires. All troops of a side at a body land together, every day,
  at the most populous enemy colony.
- **By themselves or on order** (human): each ship with troop bays is set to land its
  soldiers at an enemy colony whenever they can, as new ships are (decision), or
  only on order. The order is given in orbit or for the arrival. It holds until
  the colony has fallen, the ship leaves or the troops are called back: they fight
  from the ship, so nothing keeps them on the ground. Soldiers who wait for it take no
  part in a war between two colonies there. Against machines and rebels at our
  own colonies they fight in any case, since those are not enemy colonies (decision).
- **Defenders**: militia, armies, robots and marines there, twice as strong with
  **fortifications** (human). Decadence lowers their strength by up to half.
- **A day**: each side loses a tenth of the other's strength. The attackers lose
  that many soldiers; the defenders lose the same share of each kind, militia
  out of the people. Without defenders left, the colony is taken. It keeps its
  facilities for the new owner. Aliens who cannot be ruled fight on, see
  [life.md](life.md#conquest).
- So a world of 8 billion with 8 million militia falls to four armies, or to
  eight if it is fortified, at equal technology.
- **Alien landings**: a fleet of an interstellar polity carries 20 marine
  battalions, enough for small colonies. A quarter of the fleets of polities with
  2 billion people or more are invasion fleets, which also bring an army per
  2 billion, five at most (human: large polities do).
- **Two enemies on one world** (human): colonies of ours and of a polity at war with
  us on the surface of the same world fight from the first day of the war, without an
  order, until one side has no defenders left. All who defend them take part, militia
  included (human). Both sides lose strength by the rules above, but recover 0.2% of
  their militia a day. The winner takes the colony of the loser; people who cannot be
  ruled fight on. Neither fleets nor defense lasers prevent it, and decadence falls.
  Troops that land there fight on the side of their colony, and the hits of the enemy
  fall on both by strength. Ours all fight the most populous enemy first. Habitats
  in orbit stay out of it (decision).
- **Machine uprisings**: all defenders and the soldiers on ships in orbit fight
  the machines, see [politics.md](politics.md#machine-uprisings).
- **Civil wars** split the militia and the soldiers trained there, see
  [politics.md](politics.md#civil-wars).

### Orbital bombardment

Ships hit a colony from orbit while its owner has no navy there to stop them
(human). Its defense laser fires at them, but does not prevent it (human). It takes any
weapon (human) and uses no missiles. Alien fleets at war with us do it to everything
we have wherever no armed ship of ours is in orbit. Ours do what each is set to (human):

| Set to | Bombards | Stops when |
|--------|----------|------------|
| Nothing | | |
| Military targets, as new ships are (human) | armies, marines and robots, fortifications, defense lasers and munitions factories, and the machines that hold a world | none are left |
| Everything | all of it, militia and people included | nobody is left |

They go for the most populous enemy colony at the body that has such targets. Fire
at **military targets** does to them what is said below, and does not touch the militia
(human), but people, infrastructure, other facilities and the living space of habitats
take a tenth of the harm (human: some is unavoidable; tune). Its political
price is a tenth, too (decision). Most alien worlds have only militia and a few such
facilities, so it ends there soon, and troops have to do the rest. A shipyard is
no military target, since it builds all ships (decision).

- A world is much bigger than a ship. A day lays waste to the share
  `firepower / (200 000 × (radius / Earth radius)²)` of it. For a habitat it is
  `firepower / (20 000 × √(people it holds / 100 000))` (tune).
- **Soldiers**: the defenders lose that share of their strength.
- **Civilians**: a tenth of that share of the people dies.
- On a world each point of firepower kills at least 10 points of the defenders'
  strength and 100 civilians, however few there are. So a world can be emptied.
- **Facilities**: that share is the chance of each to be destroyed, three times
  that for fortifications and a defense laser (human: especially defenses). The
  world loses the same share of its
  [infrastructure](economy.md#infrastructure) (human).
- **Habitats** also lose that share of their living space (human). Those
  who no longer fit die. The habitat is destroyed when all of it is gone. Until
  then industry points that its projects leave over repair it, at the price of a
  new one.
- Decadence there falls as in a day of ground combat (human).
- An enemy colony with **nobody left**, neither people nor soldiers nor machines, is gone with
  all it had, and its world is free to settle. A polity that loses its last one this way is
  gone, too, and the war with it is over.
- The technology kinetic bombardment doubles all of it for our ships (decision,
  human).
- Its political price is in
  [politics.md](politics.md#other-deeds-with-a-political-price). In a machine
  uprising at our own colony other numbers hold, see
  [politics.md](politics.md#machine-uprisings).

An example: ten Lancers set to everything have 1 000 firepower. On a world like Earth with 16
billion people they kill 0.5% of the soldiers and 8 million others a day, and
destroy a small habitat in 20 days.

### Other effects of warships and facilities

- **Garrison of ships:** armed ships in a system raise the loyalty of its worlds
  (human), see [politics.md](politics.md#loyalty).
- Orbital minefields and orbital fortresses are technologies without a
  building, see [tech-list.md](../tech-list.md#military).

## Automation of ships

Survey, resettlement, [trade](#cargo), defense, comet towing, ship class design, and
per ship [colonization](#automatic-colonization).
Logistics and helium-3 skimming rounds are gone. Each ship is automatic or
manual, as before. Defense automation sends idle armed ships to blockaded
colonies in their system, and to a munitions factory there once half of their
missiles are gone. It also sends marines whom captured ships do not need
[back](#boarding). It mobilizes nobody and moves no other soldiers.

An automatic ship with warp fuel tanks that are not full and with nothing better
to do goes to a colony of ours in its system that has helium-3: a habitat with a
refinery at a gas or ice giant (human). It stays there until it gets a job.

- It goes only if its propellant takes it there and its supplies, with a margin
  of 20%, last everyone aboard who is awake. The colony must not be blockaded.
- Ships that survey, defense, towing, resettlement or trade automation runs follow the
  mode of that automation. The others, such as colony and construction ships,
  only have their own switch (automatic or manual).
- A ship stays where it is while it builds, tows or bombards, has soldiers
  aboard, is at someone else's colony, or fills its tanks with its own scoops.
  One with colonists aboard leaves only from a colony of ours.
- It does not go to a giant without such a colony to use its scoops. Only survey
  ships do that, and liners and freighters that need helium-3 for work.

### Helium-3 for liners and freighters

Resettlement and trade automation do not strand ships between the stars:

- A ship flies to another system only if there is helium-3 it can use, or if it
  has enough left on arrival to go on to the nearest system with some. It can use
  a colony's at a giant with a refinery and, with fuel scoops, any known giant.
  If none is known anywhere, it must have enough left to fly on to the capital's
  system.
- A ship that finds nothing to do, but would with full warp fuel tanks, goes for
  helium-3: in its system if it can, else to another. A ship with passengers
  awake does not.

## What goes away

Freighters for deposits and stockpiles, facility kits, spaceports, tankers, helium-3 trade,
light lag, relay lag, pending orders, compact relays, bulk tanks, survey
telescope, fusion reactor, propellant refinery and drone swarm modules.

## Assumptions to confirm

- "O'Neill, as asteroid" and "McKendree, as O'Neill" are read as: free in
  belts, but they can also be built elsewhere for the full price.
- The full price of an asteroid habitat, which sets its build time, is that
  of a rotating habitat.
- McKendree cylinders come from diamondoid structures, the last Engineering
  technology; no technology on the list names them.
- The masses of habitats: 1 to 3 t per person for built ones, 10 t for those
  made from rock.
- Ranges, hit chances and the 20 hours of missiles; all missile weapons hold the
  same.
- Militia, armies and marines fight at 1 to 5 to 5 (10 in space) per person, and
  a tenth of the people is the most that can be soldiers.
- The price of robot armies and marines.
- Only crippled ships can be boarded, and what boarding does to their hit points.
- Mobilizing costs no industry. The times of training, that reservists take a
  sixth of them, and the tenth of them lost a year.
- Warp fuel does not depend on the size of the ship (as now).

## Open questions

- Should a construction ship be able to help a colony build facilities? Now
  it cannot; the human text only names ships and habitats.
- Should a colony that has seceded, or an alien colony, mobilize armies or build
  robots? Now only the player does.
- Should alien fleets spare civilians, too, maybe by the nature of the species? Now
  they bombard everything.
- Can people board or refuel at friendly alien colonies? Not for now.
