# Economy, population and colonies

How people, jobs, output and facilities work. Follows the human-written
[human_design/economy.md](../human_design/economy.md); where the two
disagree, that document wins and this one gets fixed.

**Status: specification of the redesign (roadmap
[M14](../roadmap.md#m14-redesign)).** Built: the two kinds of colony, the
population limit, richness, workers and allocation, life support,
indulgences, industry, research, growth and decadence, facilities, projects,
construction automation, habitats, several colonies per body, moving at a
body, and what terraforming takes from life support.

All numbers are first-pass values to tune in play-testing. "(human)" marks a
decision by the human; everything else is a proposal that they can overrule.

## Overview

- A colony is a number of people. A share of them works. Workers are split
  over five **jobs**: life support, indulgences, industry, research and
  patronage.
- Life support and indulgences cover needs that grow with the population.
  Industry and research give points that build things and find technologies.
  Patronage keeps the local government of the world loyal.
- What a worker makes depends on the place (**richness**, habitability) and
  on technology.
- **Facilities** are yes or no per colony (human). There are no counts, no
  staff and no power use.
- [Trade goods](#trade-goods) from other worlds raise the output of a world.
- There are no other goods, and no deposits, stockpiles, mines, farms, power
  plants or logistics. Industry points cannot be stored or moved.

## Colonies

A colony is one of:

| Kind | Where | People it holds |
|------|-------|-----------------|
| Surface colony | a world with a solid surface; at most one per world and [species](life.md#worlds-of-another-species) | by the size of the world, on one without habitability by its [infrastructure](#infrastructure) |
| Orbital habitat | in orbit of any body, or in a belt; any number per body | by the habitat type, see [ships.md](ships.md#orbital-habitats) |

A colony founded on a world that nobody can live on in the open is still a
surface colony. The old "settlement" and "habitat" colony types are gone.

An empty colony (nobody in it) makes nothing, needs nothing and stays the
player's. A [deployed terraformer](ships.md#terraformers) is one with a working
atmospheric processor and no room for people.

### Population limit

The size of the world alone sets how many people a surface colony can hold
(human):

`limit = 2e10 × (radius / Earth radius)²`

Earth holds 20 billion, Mars 5.7 billion, the Moon 1.5 billion. Technologies
raise the limit of worlds, not of habitats. Bombardment lowers that of a habitat,
see [ships.md](ships.md#orbital-bombardment).

### Infrastructure

The systems and buildings that keep a world running (human). It is counted in
people, from 0 to the [population limit](#population-limit), at which it is
complete: `level = infrastructure / limit`.

- **Building**: the industry points that the projects of a day leave over go
  into it (human). Each point builds it for 100 people, on every world and at
  every level (tune).
- **Decay**: each year it loses `20% × level⁴` of itself (tune), so it wears
  slowly while there is little of it and very fast near the maximum (human).
  That is 0.03% a year at level 0.2, 0.5% at 0.4, 2.6% at 0.6, 8% at 0.8 and
  20% at 1.
- **Habitable worlds** (habitability 1 or more): the output of life support,
  indulgences, industry and research is multiplied by `1 + 0.25 × level`
  (human). The number of people has nothing to do with it.
- **Worlds without habitability**: a surface colony holds only as many people
  as it has infrastructure for, and gets no bonus (human). Life support keeps
  up what the people there use, so only the rest decays (human).
  - Nobody moves into a colony that is full, and births stop there. Before
    that, births do not slow down: only the size of the world does that.
  - If a world loses its habitability, people beyond the limit stay, but no
    more are born.
- When a world becomes habitable, the limit ends, the bonus starts, and all of
  the infrastructure decays.
- Bombardment from orbit destroys it, too (human), see
  [ships.md](ships.md#orbital-bombardment).
- A colony ship leaves infrastructure for 110% of the colonists it can carry
  plus its crew, loaded or not (human): 11 000 people for one colony module.
- The home world starts with it for its 8 billion people, a level of 0.4 and
  so +10%. It takes nearly nine tenths of its industry to hold that at the start.
- Orbital habitats have none: they are built whole, for a fixed number of
  people. Points left over there repair living space that bombardment destroyed,
  or are lost.

One price has to serve the home world and a colony of thousands, while
industry grows only with the square root of the people. So infrastructure is
a gain for populous worlds, and holds back new colonies on hostile worlds only
in their first decades: a colony of 10 000 on Mars adds room for some 25 000
people a year, two and a half loads of a passenger ship.

Measured: in a game in its year 361, the home world settles at a level of about
0.5 (+13%) with all its industry, and Mars with 300 to 800 million people
reaches 0.3 (+7%) in a hundred years. Over 24 automatic games of 300 years
without colonies, the last technology comes 12 years sooner (median, year 261
instead of 273).

## Richness

Resources are abstract, one number per body (human). Richness multiplies
the output of indulgences, industry and research, and lowers the life
support need of hostile worlds (see [below](#life-support)).

| Body | Richness |
|------|----------|
| Rocky planet, super-Earth, rocky moon, asteroid belt | 1.0 |
| Dwarf planet | 0.75 |
| Icy world, icy moon, comet belt | 0.5 |
| Gas giant, ice giant, sub-Neptune (habitats only) | 0.5 |
| Star, that is, a habitat in open space | 0 |

- Generation multiplies each value by a draw between 0.8 and 1.25
  (log-uniform). The home world is always exactly 1.0.
- The type of a body is seen from afar, so the UI shows the value from the
  table with a "?" until an orbital survey shows the real one. This is what
  surveys are for, apart from finding life.
- A habitat gets **half** the richness of the body it orbits (human).

## Workers

`workers = people × 0.4 × working share modifiers × (1 − 0.25 × decadence)`

The other 60% are children, old, ill or otherwise not working. Policies and
technologies change the share (see [politics.md](politics.md)).

### Allocation

- Each colony has a **target** share for each of the five jobs, which add up
  to 100%, and an **actual** share. All workers have a job.
- **Obedience** (human): the people follow the targets as far as the world is
  [stable](politics.md#stability). The shares that the workers move toward are

  `stability / 100 × target + (1 − stability / 100) × what the people need`

  They need life support, with that of a magnetic field, and indulgences,
  each as far as it covers the need; the rest goes to industry, research and
  patronage in the ratio of the targets, or to industry if all are 0. So at
  stability 100 the targets are reached in full. At 75 a quarter of every
  shortage or surplus of life support and indulgences in the targets does not
  happen, the surplus for terraforming included. At 0 the player only chooses
  between industry, research and patronage. The faction's limits count for the targets,
  not for what the people take: under militarists an unstable world has more
  than half of its indulgences.
- Each month the actual shares move toward that. At most this share of all
  workers changes jobs in a month:

  `(0.1% + 1.4% × stability / 100) × faction in power × technologies`

  | Faction in power | Factor |
  |------------------|--------|
  | Militarists | 1.25 |
  | Populists | 0.75 |
  | All others | 1 |

  The change is spread over the jobs in proportion to how far each has to go.
  Workers leave for a need that is not covered as fast as at stability 100,
  whatever the stability: the people see to that themselves, and else a world
  short of food could never recover. Turning a third of a stable populist world's workers from industry
  to research thus takes about three years.
- A new colony starts at the automatic target, with the stability its
  conditions lead to.
- The **faction in power** on a world limits its targets, in every mode:
  populists keep life support and indulgences at the need or above, militarists
  indulgences at half the need or below, moralists indulgences at the need or
  below and research at or below life support, hedonists put everyone whom life
  support does not need in indulgences, luddites allow no research, technocrats
  no job above research except needed life support (human). See
  [politics.md](politics.md#factions).

### Allocation automation

Each colony has a mode (see [interface.md](../interface.md#automation)):

- **Automatic** (default) sets the targets monthly: life support to its need
  without [trade goods](#trade-goods) plus a 2% margin, indulgences to exactly
  their need, and the rest split
  between industry and research by the policy weights (default 1 to 1). With
  a running atmospheric processor, 20% of the rest goes to life support as
  surplus first. Then [patronage](#patronage) gets what the local government
  expects, or more if it takes more to keep the loyalty target at 40, at most
  half of what is left; uprights get none.
- **Advised** proposes the same targets.
- **Manual** leaves the targets to the player.

If the needs of life support and indulgences do not both fit, life support
comes first. The automation works within the limits of the faction in power, so
under militarists it sets indulgences to half the need.

## Life support

The share of all workers that must do life support before technology:

`need = (1 − h) × (1 − 0.3 × richness) + h × 0.05`

with `h` the habitability from 0 to 1 (see
[terraforming.md](terraforming.md#habitability)); 0 in habitats.

| Place | Life support | Indulgences without decadence | Left |
|-------|--------------|-------------------------------|------|
| Home world (h 0.9) | 11.5% | 4% | 84.5% |
| Half-terraformed world (h 0.5) | 37.5% | 4% | 58.5% |
| Mars, Moon (h 0, richness 1) | 70% | 4% | 26% |
| Icy moon, or habitat at a rocky world | 85% | 8% | 7% |
| Habitat at an icy world or a giant | 92.5% | 16% | none without technology |
| Habitat in open space | 100% | cannot be made | none |

So a habitat without a world to draw on, in open space or in tow, can only
keep itself alive (human). Everybody works in life support at once, whatever
the targets, and that always covers the need.

- Technologies and [infrastructure](#infrastructure) divide the need: with
  +50% life support output, a need of 70%
  becomes 46.7%.
- `met = actual share × output / need`. Unrest (see
  [politics.md](politics.md#stability)) lowers the output,
  [trade goods](#trade-goods) raise it.
- Below 1: people die, 50% a year times the missing share; stability and
  decadence fall.
- Above 1: births rise by half the surplus, by at most 10%.
- The surplus also feeds the terraforming facilities (see
  [terraforming.md](terraforming.md#facilities)).

## Indulgences

Consumer goods and services people want but do not need. The share of all
workers that must make them before technology:

`need = (0.04 + 0.4 × decadence) / richness`

- Technologies and policies divide or multiply it. At richness 0 nothing is
  made and the need counts as 0% met.
- Below 1: stability and decadence fall. Above 1: both rise.

## Industry and research

Output grows with the **square root** of the workers (human): a crowd on
one project gets in its own way. So one fixed price works for a young colony
and for the home world, and many colonies beat one big one.

- `industry points a day = √(industry workers / 1000) × richness × modifiers`
- `research points a day = 2 × √(research workers / 1000) × richness × modifiers`
- Modifiers multiply: technologies, policies, unrest, automated facilities,
  [infrastructure](#infrastructure), [trade goods](#trade-goods).

Industry points a day with half of the workers left over from the needs in
industry, at base technology and without infrastructure:

| Colony | Points a day |
|--------|--------------|
| Home world, 8 billion | 1 120 |
| Mars-like, 100 million | 72 |
| Mars-like, 10 million | 23 |
| Mars-like, 1 million | 7.2 |
| Mars-like, 100 000 | 2.3 |
| Icy, 1 million | 1.9 |

## Patronage

Wealth handed to those who govern a world, who stay loyal to the central
government for it (human). It does nothing else, so it competes with the productive jobs.

- The local government **expects** some of it (human):
  `expected share = 10% × (1 − stability / 100)` (tune) of the workers. So 2% at
  stability 80, 5% at 50 and 10% at 0. At that share patronage neither adds
  loyalty nor costs any.
- `loyalty = 60 × (√share − √expected share) × √(richness × output)`, where only
  unrest and [trade goods](#trade-goods) change the output,
  a part of the world's [loyalty](politics.md#loyalty). At richness 1 and
  stability 80, no patronage costs 8 points, 5% of the workers give 5, 10% give 10
  and 25% give 22.
- The better it is paid, the rarer are [coups](politics.md#coups), and the less often
  they succeed (human).
- It works the same in the capital, for the local government there (human).
- Uprights expect none, and any takes loyalty off (human); the automation pays
  them none. Nobody expects any in an empty colony or in a habitat away from any
  world, where everyone works in life support.
- It counts for the world whose workers do it.
- Neither infrastructure nor any technology adds to it.

## Trade goods

Every economy makes goods on the side: refined resources, consumer goods, utility
machines, components, electronics (human). They are useless on the world where
they were made, but raise the output of others. Code: `internal/sim/trade.go`.

- **Made** (human: in proportion to the size of the economy): 1 t a day for each 100
  workers (tune), times the output under unrest. They take no workers from the jobs.
  So two worlds of one size make just what they can use of each other's goods. A
  habitat in open space or in tow makes none.
- **Stored**: up to 1 t of its own goods per inhabitant, and as much again of foreign
  ones (human). What does not fit is not made.
- **Used**: a ton of foreign goods doubles the output of one worker for 100 days, and
  is used up gradually (human). With

  `boost = foreign goods / workers`, at most 1,

  every job, patronage included, gives `1 + boost` times its output, and the world
  uses `boost × workers / 100` t a day. So a full store lasts 150 days at full effect
  and then fades.
- Foreign means made at another body, or by the other species on the same world.
  A world and the habitats around it have the same goods.
- **Two colonies on one world**, one of humans and one of another species after its
  conquest or uplift, exchange goods every day without freighters (human). Each gives
  the other as many as make up the full effect, one ton per worker; the rest stays
  for export. Both must be under the same government. A blockade does not stop it.
- **Nobody counts on them for life support.** The automatic targets, the limits of
  populists and what people take for themselves use the need without goods. When
  goods run out, it would take years to bring workers back, and people would die.
  So on a world with goods life support has a surplus, which helps births and
  terraforming. Indulgences do count them.
- Ships with cargo holds move them, by hand or by automation, see
  [ships.md](ships.md#cargo). A blockade stops that.
- Worlds that aliens rule neither make nor use any.

## Projects

Everything built costs industry points: facilities, ships, habitats and
[robot armies and marines](ships.md#armed-forces).

- Each colony has one **project queue**. The colony's industry points of the
  day go to the first item; what is left when it finishes goes to the next.
  Points left over build [infrastructure](#infrastructure); in habitats they
  repair damage from bombardment, or are lost.
- A colony builds only with its own industry (human). Construction ships
  have their own small output and their own queue (see
  [ships.md](ships.md#construction)).
- Ships and habitats need a shipyard at the colony. During a blockade they
  wait, and facilities and robots go first.
- The player can reorder and remove items. A removed item loses the points
  spent on it. Progress stays with an item that is moved back.
- Ships take their crew and colonists from the colony when they are finished
  (see [ships.md](ships.md#construction)).

## Facilities

The list is complete (human): technologies that used to unlock other
buildings give a plain effect instead.

| Facility | Points | From | Effect |
|----------|--------|------|--------|
| Entanglement relay | 3 000 | start | instant communication at any distance, see [ships.md](ships.md#contact) |
| Shipyard | 50 000 | start | builds and repairs ships, builds habitats |
| Fuel refinery | 20 000 | start | propellant for ships; at a habitat in orbit of a gas or ice giant also helium-3 |
| Fortifications | 30 000 | start | those who defend the colony on the ground fight with twice the strength; +5 stability from policing; coups succeed less often |
| Atmospheric processor | 200 000 × area | atmospheric processors | changes the air, see [terraforming.md](terraforming.md#facilities) |
| Magnetic field generator | 1 000 000 × area | room-temperature superconductors | shields a world from radiation, see [terraforming.md](terraforming.md#facilities) |
| Propulsion laser | 100 000 | laser sails | cheaper trips for ships with a laser sail, see [ships.md](ships.md#laser-sails) |
| Automated mine | 50 000 | automated mining | industry +25% |
| Automated research lab | 100 000 | robot scientists | research +25%; can start a machine uprising |
| Automated factory | 100 000 | industrial robotics | industry +25%; can start a machine uprising |
| Defense laser | 60 000 | ground-based laser batteries | fights enemy ships, see [ships.md](ships.md#battles) |
| Munitions factory | 30 000 | start | restocks the missiles of ships in orbit, see [ships.md](ships.md#battles) |

- `area` is the world's surface over Earth's. The two terraforming
  facilities work only at surface colonies; the others also in habitats. A
  body has one of each terraforming facility at most.
- Each is built once per colony. Facilities need no staff, and cannot be
  moved. A colony founded by a ship starts with an entanglement relay
  (human); a habitat starts with nothing.
- Build times follow from the points: a shipyard takes the home world about
  six weeks and a colony of a million on Mars about 19 years, with half of
  the free workers in industry and no technology.
- A facility can be torn down at once, for example to end the risk of an
  uprising. Nothing is refunded.

### Construction automation

Each colony has a mode. **Automatic** (default) queues one facility at a
time when nothing else is queued, the first of this list that the colony
lacks and can build:

1. entanglement relay, outside the capital's system, only if no other
   colony of the player's in that system has one or is building it
2. atmospheric processor, if its automatic targets would raise the world's
   habitability and it has no native life
3. shipyard, fuel refinery
4. automated mine
5. fortifications, defense laser
6. magnetic field generator, if radiation costs habitability

It skips a facility that would take longer than 50 years. It never builds
the two dangerous facilities, the propulsion laser, ships or habitats: those
are the player's. **Advised** proposes the same choice.

## Population

Monthly, per colony, with rates per year:

- `births = 3% × fertility × (1 − people / limit) × surplus bonus / health strain`,
  with the limit of the world's size, and none beyond the [infrastructure](#infrastructure)
  on a world without habitability
- `deaths = 0.8% × health strain × medicine + 50% × missing life support`
- `fertility = 1 / (1 + 4 × decadence)`, times the policies on births.
- Health strain comes from gravity, temperature, air, water and radiation,
  see [terraforming.md](terraforming.md#health).
- Fractions of a person carry over to the next month.

Without decadence a colony on Mars grows by about 0.8% a year at first. On
the Moon growth is about 0.35%, and a little decadence turns the world into a
net population sink (human).

### Moving people

- Passenger and colony ships carry people between bodies (see
  [ships.md](ships.md#passengers)).
- Between colonies at the same body no ship is needed. People move from a
  colony marked as a resettlement source to one marked as a destination, up
  to 0.5% of the source's people a month. New colonies have no mark.
- Resettlement automation uses the same marks for passenger ships. A
  destination takes people while it is under its limit, has stability 50 or
  more and meets its life support need with the newcomers counted. Each ship
  goes to the destination with the fewest people, counting those already on
  their way there (human); the nearest wins a tie. It skips those it cannot
  reach, such as other systems without a warp drive.
- [Each species](life.md#subject-species) moves only to colonies of its own, or to
  empty ones.

## Decadence

From 0 to 1 per colony; how little a population gets done together (human).
It raises the indulgences people need, lowers births, workers and the
strength of defenses. Change per year:

| Cause | Change |
|-------|--------|
| Always | +0.01 |
| Low habitability | −0.015 × (1 − h) |
| Indulgences above the need | +0.04 at a surplus of 50% or more, less in proportion |
| Indulgences below the need | −0.04 × missing share |
| Life support below the need | −0.04 × missing share |
| Ground combat at the colony, or bombardment from orbit (human) | −1/60 per day |

Policies and technologies scale the rises (see
[politics.md](politics.md#catastrophes-and-decay)). So decadence slowly
rises on worlds with a habitability above a third and dies out on harsher
ones. Holding indulgences below the need keeps it down, at the price of
stability.

The prosperity count is gone; decadence alone lowers fertility.

### The home world over centuries

Measured over 24 automatic games of 900 years in which nobody founds colonies
(in one of them aliens took the home world):

| Year | Median people | Lowest and highest game |
|------|---------------|-------------------------|
| 1 | 8.0 billion | |
| 150 | 5.9 billion | 4 and 8 billion |
| 300 | 4.4 billion | 3 and 10 billion |
| 600 | 3.4 billion | 1 and 21 billion |
| 900 | 3.9 billion | 0.6 and 21 billion |

Under populists the home world is completely decadent after about 90 years and
then shrinks. This is meant to be the long-term threat (decision, human). The
ways out are colonies, medicine, century planning, policies, and a coup:
militarists hold indulgences at half the need. The people obey that only in
part and settle at about two thirds, which takes 0.004 off decadence a year;
under the others it rises by 0.01.

A colony founded with 10 000 people grows to some ten or hundred thousand in
two centuries by births alone. A few passenger ships on resettlement make it
tens of millions in the same time.

## Start of a game

The home world starts with 8 billion people, decadence 0.1, a shipyard, an
entanglement relay and a fuel refinery (human), and the automatic
allocation in place: about 8% life support, 7% indulgences and 43% each in
industry and research. With its [infrastructure](#infrastructure) that makes
about 1 270 industry points and 2 530 research points a day.

## Daily and monthly steps

Daily, per colony, in colony order:

1. Needs, met shares, industry and research points.
2. Terraforming effort from the life support surplus.
3. Projects, then infrastructure: its decay, and what the projects leave.
4. [Trade goods](#trade-goods): made and used up, then exchanged on worlds with two
   colonies.

Monthly, per colony: allocation automation, movement toward the targets,
births and deaths, migration at the same body, decadence. Politics runs
after that.

## What goes away

Removed from the code with this design: all resources and stockpiles,
deposits, facility counts, staffing weights, facility targets, kits, power,
construction yards, spaceports, logistics automation, loading time, food and biomass, compact facilities, and the shortage events
that belong to them.

## Assumptions to confirm

- "Another world" is another body, so habitats do not trade with the world they
  orbit.
- Trade goods also double the output of patronage, and life support does not
  plan with them.
- Richness varies a little between bodies of one type, so that surveys keep
  a purpose.
- Belts count as worlds that habitats can draw on.
- People move without ships between a world and its habitats.
- The magnetic field generator comes from room-temperature superconductors;
  the human text names no technology for it.
- Patronage goes to the local government of the same world, not from the capital to the
  others.
- Orbital habitats have no infrastructure: the human text speaks of worlds.
- When a world turns uninhabitable with more people than infrastructure, they
  do not die or leave; there are only no births and no newcomers.

## Open questions

- A budget and taxes: the politics rework does not name them, so there are
  none.
- Trade with aliens who rule themselves: [trade goods](#trade-goods) could be
  bartered, but the human text names only conquest and uplift, so there is none,
  not even with natives beside a colony of ours.
