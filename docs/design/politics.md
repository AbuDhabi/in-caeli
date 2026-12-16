# Politics and the loss condition

How politics works. Goals from the [sketch](../sketch.md):

- Known, abstract principles of politics apply. The main reference is *The
  Dictator's Handbook* (selectorate theory).
- The player's job is to keep control and focus: prevent unrest, rebellion,
  coups, alien conquest, demographic collapse, world-destroying accidents,
  decadence.
- The player steers the government from behind the scenes and stays in the
  game through coups, revolutions and changes of government. The "shadowy
  cabal" of the sketch is only an explanation of how the player steers; it
  is not a group inside the game. Nobody in the game is loyal to the
  player: loyalty and control point at the government.
- No victory condition. The player loses when they have no people left.

Code: `internal/sim` (probably `internal/sim/politics` once it grows).

## The player and the government

- **The government** is a regime with a form (republic, oligarchy, junta,
  and so on), a leader, and a coalition of supporters. It runs the state:
  budgets, laws, wars. Governments rise and fall.
- **The player** is the puppeteer of whichever government holds power. The
  player controls it directly, within what the interface offers. The
  player needs no influence over the government, and the government never
  ignores the player's orders.

Political actions cost no points. Each has **consequences** instead: a
faction angered, unrest raised, a coup made more likely. What limits the
player is what those consequences do to the state, not a resource to
spend.

Any influence mechanic is between **the government and third parties**:
factions, colonies, alien polities. For example, a faction's loyalty to the
government, or a colony's.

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
- **Loyalty to the government**: how far it backs the government, the
  measure that replaces the old "cabal influence".

Factions are generated from the starting society and change over time
(colonies grow colonist factions, alien contact creates xeno factions).

## Government actions

The government acts on factions and on its own form. Actions are free;
their consequences are the price. Proposed set (open question below):

| Action | Effect | Consequence |
|--------|--------|-------------|
| Propaganda | raise or lower a faction's satisfaction | proposed: other factions resent favoritism |
| Back a leader | raise support for a chosen leader inside the coalition | proposed: rivals in the coalition lose loyalty |
| Suppress | lower a faction's power | raises its unrest and lowers its loyalty |
| Push a reform | change the government form gradually | factions that lose power under the new form lose loyalty; risk of a coup |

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

After a regime change the player steers the new government at once. Its
form changes who holds power and whom it must keep content.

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

Losing a government does not end the game: the player steers the next one.

On loss, show a summary: years survived, peak population, systems reached,
technologies found, the cause of the end.

## Open questions

- Can the player move their steering into another polity (an alien one,
  or a seceded colony)? Proposed: no, at least not at first.
- Which government actions exist, and what exactly does each cost in
  consequences? The table above is a proposal.
- Does the player's choice of leader exist at all, or does the coalition
  pick leaders and the player only steer policy?

## Decisions

- Leaders: named, with 2 or 3 traits, no full character simulation
  (decided for M6).

## As implemented (M6)

**Superseded.** The influence points, the cabal's influence over factions
and the government, compliance (a government that ignores orders), and sway
and coup as player actions came from a misreading of the sketch. Milestone
M11 replaces them with the design above. Until then the game works as
described here.

Code: `internal/sim/politics.go`, `stability.go`, `influence.go`,
`compliance.go`, `regime.go`, `secession.go`, `politicsauto.go`. The
politics step runs monthly.

- **Factions:** labor, industrialists, military, scientists, clergy and
  colonists. Size is a fixed share of the capital's residents; colonists
  are the residents of other colonies. Power is size times a per-form
  multiplier, normalized. The winning coalition is the most powerful
  factions until they hold more than half the power.
- **Demands:** labor wants needs met at home, colonists in the colonies,
  industrialists no shortages, the military military research and defense
  installations, scientists research in physics, computing and biology,
  the clergy little biology. Satisfaction closes 20% of the gap to its
  target each month. Leader traits (hawk, dove, technophile,
  traditionalist, populist, elitist, reformer, corrupt) shift targets.
- **Stability:** half of the size-weighted faction satisfaction, half of
  living conditions, up to +10 from defense installations, -5 away from
  the capital, -5 under a corrupt leader. It closes 30% of the gap each
  month. Stages: strikes below 50, riots below 35 (one facility destroyed
  per month), insurgency below 20, secession below 10. Output drops to
  90%, 75%, 50% and 30%; the safety need falls with it.
- **Influence:** income is 10 points times the power-weighted cabal
  influence over the factions plus 5 times the influence over the
  government, capped at 200 points. Influence over each faction decays by
  1 a month. Actions: sway (+10 influence), propaganda (±15
  satisfaction), back the leader (+10 support), suppress (half power for a
  year, -20 satisfaction), coup (60 points, chance from military influence
  against support) and reform (four in a row change the form).
- **Compliance:** the government's influence follows the coalition's.
  Below 50, orders are carried out with chance influence/50, and
  construction and research automation follow the coalition's
  preferences. The cabal's own actions and automation settings always
  apply.
- **Regime change:** republics and technocracies vote every 4 years, with
  a two-term limit; monarchs die at random; other forms replace leaders
  below 25 support. Military coups can happen below 35 support. Mean
  stability below 25 for 3 months brings a revolution toward the most
  aggrieved faction's form. New governments start with less cabal
  influence (half after a revolution, the military's after a coup).
- **Secession:** a colony other than the capital in the secession stage
  for 3 months becomes a passive computer polity. The game is lost when
  the player has no population; the end screen shows years, peak
  population, technologies and systems.
