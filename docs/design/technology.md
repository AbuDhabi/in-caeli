# Technology and research

How research works. Follows the human-written
[human_design/technology.md](../human_design/technology.md) and the
[sketch](../sketch.md); where they disagree with this document, they win and
this one gets fixed. The technologies and their effects are in
[tech-list.md](../tech-list.md).

**Status: built** (roadmap [M14](../roadmap.md#m14-redesign)), except for
[leads](#leads). Code: `internal/sim/research.go` and `tech.go`; a test
compares them with tech-list.md.

Principles, unchanged: real or plausible concepts, with FTL communication and
FTL travel as the only exceptions; one kind of each; the player researches
blind; no two games share an optimal path.

## Fields

Physics, engineering, computing, biology, society and military, with 25
or 26 technologies each in a fixed order, the field's **line**. The player does not
see the line.

## Research points

- Colonies make research points from the workers in research (see
  [economy.md](economy.md#industry-and-research)). There are no labs or
  schools.
- **Focus** is a switch (human): one field, or none.
  - None: each field gets one sixth of the points.
  - A field in focus gets twice that, two sixths, and each other field half
    of it, one twelfth. That adds up to 75%: focus loses a quarter of all
    points (human).
- The focus can be changed at any time and applies from the next day.

### Research automation

Automatic (default) leaves the focus off, but sets it to biology while a
colony with a million people or more cannot meet its life support need.
Advised proposes the same. Manual leaves it to the player. Setting the focus
by hand turns Automatic to Manual.

## Breakthroughs

When a field has collected its threshold, the points are taken off and the
next technology in its line comes up:

1. A **core** technology always unlocks (human).
2. Any other is rolled for. On a failure it is missed for the rest of the
   game.

- The chance is set by `difficulty.tech_luck`: harsh 35%, normal 50%, kind
  65%, all 100%. It rises by 25 points for each miss beyond the non-core
  technologies unlocked so far, so that at least half unlock. Unchanged.
- Threshold: `270 000 × 1.165^k` points, with `k` the breakthroughs made in
  the field so far. Measured over 24 automatic games, this ends all lines
  after 556 years on average, 267 to 888 depending on luck and on who holds
  power, and the warp drive comes after about 10 years.
  In those games nobody founds colonies, and the home world shrinks for
  centuries (see [economy.md](economy.md#the-home-world-over-centuries)). With 25
  colonies the lines end after about 320 years, 170 to 445 in five games.
- A miss is logged as a dead end without a name. Unchanged.

## Known at the start

One technology in each field is known when a game starts (human), the first of its
line. They are not rolled for, and are never [forgotten](#knowledge-decay). They
unlock the modules, facilities and factions that the human text gives the player
from the start:

| Technology | Field | Gives |
|------------|-------|-------|
| Entanglement relay | Physics | relay facility, relay module |
| Space industry | Engineering | survey, colony, passenger, nuclear thermal rocket, propellant tank, solar reactor, nuclear reactor, hull, supply store, crew quarters, cargo hold and refueling modules; shipyard, fuel refinery and fortifications |
| Autonomous probes | Computing | automation module |
| Xenobiology | Biology | surveys can identify life |
| Mass politics | Society | [populists, militarists and moralists](politics.md#factions) |
| Kinetic interceptors | Military | kinetic interceptor, troop bay, munitions factory |

Space industry and mass politics were added for this, so Engineering and Society have
26 technologies. Space warfare doctrine, known from the start before, now has
to be discovered and can be missed; it gives only the standing navy policy. Saves
from before keep what they know and get the two new ones.

## Core technologies

Only what the game cannot do without (human). Everything else can be missed:

| Technology | Place in line | Guarantees |
|------------|---------------|------------|
| Warp drive | Physics 5 | warp drive, warp fuel tank |
| Gas giant harvesting | Physics 6 | fuel scoops |
| Orbital assembly | Engineering 2 | construction module |
| Closed-loop life support | Engineering 3 | standard habitat, waste recycling |
| Asteroid capture | Engineering 8 | tug |
| Atmospheric processors | Biology 6 | atmospheric processor, terraformer |

No longer core: fusion reactor, fusion drive, automated mining, rotating
habitats, industrial robotics, automated power generation, vertical farming,
cryogenic suspension and planetary administration. So a game can lack good
drives, better weapons or habitats without microgravity for good; that is
intended (human: struggle in some areas).

FTL communication is known from the start and the warp drive comes later, so
the sketch's order holds.

## Effects

- Kinds: unlock a module, a facility, a habitat, a policy or a
  [faction](politics.md#factions); modify a named
  number; a rule of its own (such as fewer losses from riots).
- Percentages multiply with each other and with those of policies (human):
  +100% twice is ×4, −50% twice is ×0.25. Steps and points add up.
- Named numbers: life support output, indulgence output, indulgence need,
  industry, research, facility prices, ship and habitat construction speed,
  labor movement, working share, population limit, births, deaths, gravity
  strain, terraforming speed, relay range, survey speed,
  detection range, ship reactor power, module power use, drive thrust and
  exhaust velocity, hulls needed, firepower.
- An unlocked technology works at once everywhere, also at colonies out of
  contact.

## Knowledge decay

Under 200 research points a day for 5 years, the polity forgets its latest
technology, and another every 2 years while that lasts, but none of those known
from the start. What a
forgotten technology unlocked stays where it was built, but cannot be built
again.

## Leads

Not built, unchanged: events that raise the chance in one sub-area.

## Content guidelines

- Name technologies after real concepts or plausible extrapolations.
- Each technology changes something the player can name.
- Dangerous technologies say so in their text.

## Assumptions to confirm

- The guarantee that at least half of all technologies unlock, an earlier
  decision, stays.
- The two new starting technologies, and space warfare doctrine no longer among
  them.
