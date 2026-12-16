# Politics and the loss condition

How politics works. Goals from the [sketch](../sketch.md):

- Known, abstract principles of politics apply. The main reference is *The
  Dictator's Handbook* (selectorate theory).
- The player's job is to keep control and focus: prevent unrest, rebellion,
  coups, alien conquest, demographic collapse, world-destroying accidents,
  decadence.
- The player is an abstract shadowy cabal steering things from behind the
  scenes. The player stays in the game through coups, revolutions and
  changes of government.
- No victory condition. The player loses when they have no people left.

Code: `internal/sim` (probably `internal/sim/politics` once it grows).

## The player and the government

There are two layers:

- **The government** is visible: a regime with a form (republic,
  oligarchy, junta, and so on), a leader, and a coalition of supporters. It
  runs the state: budgets, laws, wars. Governments rise and fall.
- **The cabal** is the player. It has no official position. It acts through
  **influence** over factions and the government. It survives any regime
  change.

Most orders the player gives (build this, research that, send ships there)
are carried out by the government as long as the cabal's influence over it
is high enough. With low influence, orders are delayed, watered down or
ignored, and automation follows the government's own preferences instead of
the player's policies.

## Selectorate model

Each polity (the player's state, and each alien state) has three nested
groups, as in selectorate theory:

| Group | Meaning | Example |
|-------|---------|---------|
| Residents | everyone | all population |
| Selectorate | those who could have a say in choosing the leader | citizens, party members, officers |
| Winning coalition | those whose support the leader needs | voters of the majority, top generals |

The government form sets the sizes:

| Form | Selectorate | Coalition | Notes |
|------|-------------|-----------|-------|
| Republic | large | large | spends on public goods; stable but slow |
| Oligarchy | medium | small | spends on private rewards for elites |
| Junta | small | small | military-backed; strong policing, coup-prone |
| Monarchy | small | small | stable succession, weak at reforms |
| Technocracy | medium | medium | research bonus; unpopular with the masses |
| Theocracy | large | small | strong cohesion; resists some technologies |

The core rule: a leader must keep the winning coalition better off than a
challenger would. Small coalitions are cheap to buy with private rewards;
large coalitions need public goods (infrastructure, safety, prosperity).

## Factions

The population is grouped into **factions**: interest groups such as
industrialists, military, scientists, labor, clergy, colonists,
xenophiles, xenophobes. Each faction has:

- **Size**: share of residents.
- **Power**: share of the selectorate and coalition it controls.
- **Demands**: a few things it wants (budget share, policies, wars, rights
  for colonies).
- **Satisfaction**: how well its demands are met.
- **Loyalty to the government**.
- **Cabal influence**: how much the player controls it.

Factions are generated from the starting society and change over time
(colonies grow colonist factions, alien contact creates xeno factions).

## Influence

Influence is the player's main political resource.

- Gained monthly from factions the cabal already influences, from
  successful policies, and from specific actions.
- Spent on actions:

  | Action | Effect |
  |--------|--------|
  | Sway faction | raise cabal influence over one faction |
  | Propaganda | raise or lower a faction's satisfaction |
  | Back a leader | raise support for a chosen leader inside the coalition |
  | Suppress | lower a faction's power (raises its unrest) |
  | Engineer a coup | replace the government (risky; see below) |
  | Push a reform | change the government form gradually |

## Stability and unrest

- Each colony has **stability** (0 to 100) from: faction satisfaction,
  living conditions (food, housing, safety), policing, propaganda, recent
  events.
- Low stability raises **unrest**. Unrest produces, in rising order:
  strikes (lower output), riots (damage), insurgency (armed resistance),
  secession (the colony leaves and becomes an independent polity under
  computer control; see [Loss condition](#loss-condition)).
- Every number in stability has a breakdown tooltip (see
  [interface.md](../interface.md#principles)).

## Regime change

Governments fall in three ways:

| Event | Cause | Result |
|-------|-------|--------|
| Election or succession | regular, by form | new leader, same form |
| Coup | coalition loyalty low, military faction strong | new leader, often new form (junta) |
| Revolution | residents' unrest high across many colonies | new form, new coalition; violent |

After a regime change, the cabal keeps its influence over factions, but its
influence over the new government starts lower. Policies the old regime ran
may be reversed.

## Catastrophes and decay

Long-term threats the sketch names, each a slow-building mechanic, not a
random strike from nowhere:

- **Demographic collapse**: birth rates fall with prosperity and
  urbanization; a population that shrinks for decades loses output and
  stability. Countered by policy, immigration, artificial wombs (tech).
- **Decadence**: long peace and prosperity raise private consumption and
  lower willingness to work and fight. A hidden-but-hinted value per
  society.
- **World-destroying accidents**: dangerous technologies and industries
  (antimatter, self-replicators, strong AI, bioweapons, large fusion
  plants) carry a small yearly accident risk per facility, raised by low
  stability and weak regulation policies. Results range from a destroyed
  facility to a sterilized world.
- **Alien conquest**: see [life.md](life.md#handling-alien-life).
- **Natural disasters**: impacts, stellar flares (M dwarfs), supervolcanoes.

The difficulty settings scale these (see [settings.md](../settings.md#difficulty)).

## Loss condition

The player steers exactly **one polity**. Anything that leaves it (a
seceded colony, a rebel faction that takes a colony, a colony conquered by
aliens) becomes or joins a separate polity under computer control, using the
same AI as alien polities. The player can deal with it only from outside:
diplomacy, trade, war, or winning it back.

The game ends when **the player's polity has no population left**: every
colony has died out, been destroyed, seceded or been conquered.

Low influence does not end the game. A government that ignores the cabal's
orders is a consequence of poor control and part of play; the player stays
in the game and works to win influence back.

On loss, show a summary: years survived, peak population, systems reached,
technologies found, the cause of the end.

## Open questions

- Can the player choose to "relocate" the cabal into an alien polity?
  Proposed: no, at least not at first.
- How detailed are individual leaders (names, traits)? Proposed: named
  leaders with 2 or 3 traits, no full character simulation.
