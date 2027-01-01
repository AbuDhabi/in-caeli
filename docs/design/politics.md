# Politics and the loss condition

How politics works. Written from the human's
[human_design/politics.md](../human_design/politics.md), which wins where the
two differ, and the [sketch](../sketch.md):

- The player's job is to keep control and focus: prevent unrest, rebellion,
  coups, alien conquest, demographic collapse, world-destroying accidents,
  decadence.
- The player steers the government from behind the scenes and stays in the
  game through coups and changes of government. The "shadowy cabal" of the
  sketch is only an explanation of how the player steers; it is not a group
  inside the game. Loyalty and control point at the government.
- No victory condition. The player loses when they have no people left.

**Status:** built, [roadmap M15](../roadmap.md#m15-politics-rework).
The old politics, described in this file in git at `0783de8`, is gone.

Numbers marked "tune" are first guesses. "World" means one colony: a surface
colony or a habitat.

## Overview

| Measure | Of | Moves with | When it is low |
|---------|----|-----------|----------------|
| [Stability](#stability) | the people of a world | living conditions, war, policing | strikes, riots, insurgency, coups, civil wars |
| [Loyalty](#loyalty) | the local government of a world, toward the [central government](#central-government) | strength, decadence, distance, navy, natives, faction, patronage | demands for independence, rebellion |
| [Faction in power](#factions) | the government of a world, and the central one | coups | limits what the player may allocate, and which policies they may turn on |

The player has no direct political actions (human). They work through the
allocation of people, ships, soldiers, fortifications, policies, the answer to a
demand for independence, and the side they take in a civil war.

## Central government

Every world has a local government. Above them all is the central government
(human). It sits in the **capital**: the home world or, if that is lost or its
people die out, the player's most populous colony. Code: `Government` in
`internal/sim/faction.go`.

- The central government has a faction in power of its own. A local government of
  another faction is less [loyal](#loyalty), also the one of the capital (human).
- The capital has a local government like any other world, with a faction, limits,
  coups, civil wars and loyalty. It can want independence too.
- The faction of the central government decides which [policies](#policies) are
  allowed, and is the one that new colonies, habitats and conquered worlds
  start with. It puts no limits on any world's allocation.
- It changes through [coups of its own](#coups) (decision, human), never through a
  local coup or civil war in the capital.
- If the capital is lost, the central government moves to the next one and keeps
  its faction (decision, human). If the home world is won back, it returns there.
- Both start with the faction from `start.faction`. In saves from before the
  central government had a faction, it gets the capital's.

## What the player sees

Stability, loyalty and decadence are numbers from 0 to 100 (decadence 0 to 1)
inside the game only. The player sees a word (human) and, in the tooltip, the
causes in order of weight with marks instead of numbers: `++` and `+` for what
helps, `−` and `−−` for what hurts (double from 10 points up). Living conditions
help in full, and what is missing hurts as "unmet needs". Events use the words
too.

| Stability | Word | Output | Life support output |
|-----------|------|--------|---------------------|
| 75 and up | placid | 100% | 100% |
| 50 to 75 | orderly | 100% | 100% |
| 35 to 50 | strikes | 90% | 97% |
| 20 to 35 | riots | 75% | 95% |
| 10 to 20 | insurgency | 50% | 90% |
| below 10 | anarchy | 30% | 85% |

| Loyalty | Word | Meaning |
|---------|------|---------|
| 75 and up | devoted | |
| 50 to 75 | loyal | |
| 30 to 50 | wavering | |
| 15 to 30 | resentful | may demand independence, joins a rebellion |
| below 15 | rebellious | may declare independence |

Decadence keeps its words: driven, comfortable, complacent, decadent.

## Stability

How orderly and placid the masses of a world are, as distinct from the
elites. The target is the sum of (tune):

| Part | Points |
|------|--------|
| Living conditions: the mean of the shares met of life support and indulgences, each at most 100% | up to 80 |
| Surplus of indulgences, full at 50% | up to 10 |
| Fortifications (policing) | 5 |
| Each war, at most two | −5 |
| Blockade | −20 |
| Machine uprising | −20 |
| Civil war | −20 |
| Coup, fading to 0 over two years | −20 |
| Coup in the central government, only in the capital, fading the same way | −20 |
| Another species: its sense of rank, see [life.md](life.md#worlds-of-another-species) | +5 per point of hierarchy |
| Policies and technologies | see [below](#policies) |

- `difficulty.unrest` multiplies the negative parts.
- Stability closes 30% of the gap to its target each month.
- **Obedience** (human): stability sets how far the workers follow the targets
  of the allocation, and how fast. The rest see to their own needs of life
  support and indulgences. See [economy.md](economy.md#allocation).
- During riots or worse a random facility is destroyed with a chance of 5% a
  month. If it is the relay that links the system, the world is
  [cut off](#relays-and-lost-contact).
- Decadence is not a part: it is independent of stability (human). Neither is
  the faction in power, but the militarists' limit on indulgences costs up to 20
  points of living conditions, less where the people do not obey it.

## Loyalty

How loyal the local government of a world is to the central government. The
target is 70 plus (tune), so that most worlds need patronage or warships to stay
in line (human):

| Part | Points |
|------|--------|
| Strength | −40 × √(people / people of the capital), at most −40 |
| Decadence | −20 × (decadence of the capital − of the world), only if the capital's is higher |
| Distance, same body as the capital | 0 |
| Distance, same system | −2 |
| Distance, other system | −5 − 0.3 per light-year, at most −20 |
| Navy: the player's armed ships in the system | +20 × firepower / 200, at most +20 |
| [Patronage](economy.md#patronage) | +60 × (√share of the workers − √share they expect) × √richness, so below 0 if they get less than they expect; under uprights −60 × √(share × richness) |
| Natives | −10 × share of people born there |
| Another faction in power than in the central government | −20 |
| What its faction in power wants and rejects | see [Factions](#factions) |
| Denied demand, or retaken by force; fades to 0 over ten years | −20 |
| [Bombarding people](#other-deeds-with-a-political-price) anywhere; fades by 5 a year | down to −20, or −10 under xenophobes and militarists |
| Another species: see [life.md](life.md#worlds-of-another-species) | −15, −15 without humans on their world, −5 per point of xenophobia |
| Policies and technologies | see [below](#policies) |

- In the capital strength, decadence, distance and natives do not count
  (decision, human): they compare a world with the capital. So its local
  government settles at 70, loyal, and at 50 when another faction holds the central
  government, if it gets the patronage it expects.
- `difficulty.unrest` multiplies the negative parts.
- Loyalty closes 5% of the gap to its target each month. A new colony starts
  at its target, and so does one retaken by force.
- **Natives:** each colony keeps the share of its people who were born there.
  Births are natives; everyone who arrives, by ship or from another colony at
  the same body, is not; deaths take both alike. With usual births half of
  a colony is native after 30 to 50 years.
- Firepower counts the modules before technology. Ships at any place in the
  system count for every world there; ships passing through in warp do not.

Example: a colony on Mars with 100 million people, fully native, under a
completely decadent capital of 8 billion while it has no decadence itself:
70 − 4 − 20 − 2 − 10 = 34, wavering, if it gets the patronage it expects. At
stability 50 and richness 1 that is 5% of its workers; with none it is at 20,
resentful, and with 10% at 39. With another faction in power 14, rebellious. The
same colony 40 light-years away: 19, and with a garrison of 200 firepower 39.

### Independence

Checked monthly for every world of the player's with people, in contact, and
without a machine uprising or civil war, also the capital (decision, human).
Chances are per month (tune).

- **Demand:** a resentful world demands independence with a chance of 2%, at
  most once in 5 years. The player grants or denies it on F6. No answer within a year
  is a denial.
  - Granted: the world becomes an independent polity at peace, with a
    relation of +20.
  - Denied: loyalty takes the "denied demand" part of the table.
- **Declaration:** a rebellious world declares independence with a chance of
  5%. Every other resentful or rebellious world joins with a chance of 50%.
  Together they form one new polity, at war with the player.
- **The last world** with people in contact never leaves in either way, so a lone
  home world cannot be lost to disloyalty (decision, human).
- **The capital:** if it leaves, the central government
  [moves](#central-government), and the parts of loyalty and
  [contact](#relays-and-lost-contact) are counted from the new capital.

### Independent polities

- A polity that left holds one or more worlds. Its main world is the most
  populous; the polity is named after it ("Mars Free State") and its worlds are
  the polity's systems.
- Each world goes on under computer control: automatic allocation, within the
  limits of its own faction in power, and automatic construction, with their
  own policy.
- Like now, such polities build no fleets. Their garrisons and defenses
  resist, with the armies, robots and marines that were stationed there.
- Relations drift as before (see [life.md](life.md#as-implemented-m9)); peace
  can be offered.
- A world retaken by troops gets the faction of the central government and the
  "retaken by force" part.
- The player's ships in the systems of a polity that left stay the player's.

## Factions

Every world has a faction in power (human). There are ten. Three exist from the
start; the others rise during the game and may seek power from then on:

| Faction | Rises with | From the human text |
|---------|------------|---------------------|
| Populists, militarists, moralists | mass politics, known from the start | available at start of game |
| Transhumanists | memetic engineering | a Society technology |
| Technocrats | computational planning | a Society technology |
| Uprights | digital government | a Society technology |
| Algocrats | algorithmic administration | a Computing technology |
| Xenophobes | the discovery of any alien people, from the pre-industrial on, with or without contact | finding intelligent aliens |
| Hedonists | full decadence on any of the player's worlds | reaching maximum decadence |
| Luddites | the first machine uprising or antimatter accident | an accident of a dangerous technology |

- A faction that rose stays for good, also if its technology is forgotten. If the
  technology is missed, the faction never comes.
- Alien peoples have only the first three. New games start with one of those.
- Code: `internal/sim/faction.go`; `World.Risen` keeps who rose. Older saves get the
  factions whose reason they have already seen.

### Limits

The faction limits the **targets** of its world's allocation, in every allocation
mode:

| Faction | Wants | Limits |
|---------|-------|--------|
| Populists | to please the masses | life support and indulgences not below the need |
| Militarists | strength, despising weakness | indulgences not above half the need |
| Moralists | moral behavior, wary of novelty | indulgences not above the need; research not above life support |
| Transhumanists | to become more than human | none |
| Xenophobes | a galaxy without aliens | none |
| Hedonists | pleasure | life support exactly at the need; everyone else in indulgences |
| Luddites | less technology | no research |
| Uprights | no corruption | none |
| Technocrats | research in all directions | no job above research, except life support up to the need |
| Algocrats | to be ruled by machines | none |

- "Need" is the share of workers that covers 100%, see
  [economy.md](economy.md#allocation). It moves with decadence and technology,
  so the limits are applied every month: a target outside them is moved to the
  limit. Workers a job has too many of go to industry. Under technocrats they go
  to research, until it is level with the highest other job.
  Those it lacks come from industry and research in proportion, then from
  what the other need has beyond its own. Locked targets move too.
- For hedonists and technocrats the need of life support includes that of a
  magnetic field and the 2% margin of the automation. What terraforming takes on top
  is excess: hedonists allow none, technocrats as much as research gets.
- If populists cannot meet both needs, life support comes first.
- The limits count for the targets, not for the actual shares, which follow at
  the usual pace. A habitat in open space or in tow has no targets and no limits.
- A target the player sets stops at the limit.
- Automatic allocation works within the limits. Under militarists it sets
  indulgences to half the need. On the home world the people settle at about
  two thirds, decadence falls by 0.004 a year, and they are orderly instead of
  placid.
- Workers change jobs at a speed that depends on the faction: militarists
  1.25, populists 0.75, all others 1.
- The faction in the [central government](#central-government) decides which
  [policies](#policies) are allowed anywhere.
- A new colony or habitat starts with the faction of the central government. That
  and the home world start with the one from `start.faction` (populists by
  default).

### What makes them loyal

Each faction has views on [policies](#policies), also where it does not set them
(human). They change the [loyalty](#loyalty) of the worlds it rules (tune):

| Part | For | Points |
|------|-----|--------|
| Each policy it wants that is on | all | +5 |
| Each policy it rejects that is on: those it forbids when it holds the central government | all | −5 |
| Each policy it wants that is off though its technology is known | transhumanists, algocrats | −5 |
| Each alien people we know and are not at war with | xenophobes | −5, and up to −10 more with the relation, at 100 |
| Each world of another species that we rule | xenophobes | −5 |
| Each biosphere we protect | xenophobes | −5 |
| All aliens together | xenophobes | at most −40 |
| Automated factory, automated research lab, on their world | luddites | −10 each |
| Honest government | uprights | +10 |
| Patronage | uprights | what it would add, taken off |
| Automated factory, research lab and mine, on their world | algocrats | +5 each |

- Worlds of another species under xenophobes do not mind aliens.
- Automation pays uprights no patronage.
- A policy that its central government forbids still counts as missing for
  transhumanists and algocrats.

### Under hedonists and luddites

Neither does any research. While the home world is the only large one, that
is a slow collapse, and it is meant to be (decision, human): with under 200 research points a day
[knowledge decays](technology.md#knowledge-decay). Measured in two games where they
took the home world after 100 years and were kept in power: of 59 technologies 47
were left after 30 years, 32 after 60 and 12 after 100, and one of the two under
hedonists was lost. Because the people are content, the next coup that succeeds is
some 300 years away. Technocrats in the same games did as well as populists.

## Coups

Checked monthly for every world with people and without a machine uprising or
civil war, also the capital, and once more for the central government (tune).

- **Chance:** 1% a year, plus 0.6% for each point of stability below 50, so
  up to 31%. Policies lower it. None within ten years of the last attempt
  on that world.
- **Patronage** (human): the chance is multiplied by 1 − L / 50, but at least by
  0.2, where L is the loyalty that [patronage](economy.md#patronage) gives. So
  +10 makes attempts a fifth rarer, and −13, a world at stability 50 that gets
  none, a quarter more frequent. Under uprights any patronage makes them more
  frequent.
- **Who:** one of the factions that exist and are not in power, drawn by weight. This is how
  the player influences what comes next:

  | Faction | Weight |
  |---------|--------|
  | Populists | 1 + 4 × missing share of living conditions |
  | Militarists | 2 + 1 per war, at most 2, + 1 during a blockade |
  | Moralists | 1 + 4 × decadence |
  | Transhumanists | 1 + 1 per policy they want that is off though known |
  | Xenophobes | 1 + a tenth of the loyalty they lose to aliens, so at most 5; 0 on a world of another species |
  | Hedonists | 1 + 2 × decadence |
  | Luddites | 1 + 2 per automated factory or research lab on the world |
  | Uprights | 1 + 10 × share of the workers in patronage, at most 5 |
  | Technocrats | 1 + 4 × share of the workers in research |
  | Algocrats | 1 + 1 per automated facility on the world |

- **Success:** 50% plus half a percent per point of stability below 50, or
  minus half a percent per point above; 10 points less with fortifications. So
  25% to 75%, or 15% to 65% with them. Each point of loyalty from patronage
  takes off another half a percent, and each point lost to it adds as much
  (human).
- **If it succeeds**, the faction takes power, and its limits apply at once.
  The world stays in the polity. Its loyalty changes through the part for
  another faction in power: down if it left the central government's faction, up if
  it joined it.
- **If it fails**, the old faction stays and the attempt is over for ten years.
- Either way stability takes the coup part of its table.
- **In the central government** coups follow the same rules with the numbers of the
  capital: its stability, patronage, living conditions, decadence, blockade and
  fortifications. They have their own pause of ten years, and are against the
  faction in the central government. A success changes the loyalty target of every
  world at once and switches off the policies the new faction forbids. The local
  government of the capital stays, and so do its limits.

There are no elections and revolutions any more; a very unstable world has
coups and civil wars instead.

## Civil wars

A faction that is not in power rises against the government of a world (human).
Code: `internal/sim/civilwar.go`. All numbers: tune.

- **Chance** (human: decadence moderately, stability strongly), checked monthly for
  every world of the player's in contact with 10 000 people or more, also the
  capital. A year:

  `(0.3% × decadence + 10% × low²) × (1 + civil wars on other worlds, at most 2) × difficulty.unrest`

  with `low = 1 − stability / 50`, at least 0. That is 0.3% on a completely
  decadent placid world, 2.5% at stability 25 and 10% at 0. None within ten
  years of the last one there, and none during a machine uprising.
- **Who:** drawn like the faction of a [coup](#coups).
- **Rebels at the start** (human: decadence strongly, stability moderately) hold
  `10% + 35% × decadence + 20% × low` of the world, times a random 0.75 to 1.25,
  at most 80%.
- **Soldiers** (human): of the armies and marines that were trained on the
  world and are stationed there, the same share joins them, in whole units,
  rounded down; a unit with losses stays with the government. Robot armies and marines
  built there do the same, and those of a government that loses are scrapped. Those trained
  elsewhere, those in training, and those aboard ships stay with the player. Each
  side has the militia of the people it holds. See
  [ships.md](ships.md#armed-forces).
- **Fighting**, daily: each side loses 0.2% of the other's strength, and the
  militias regain 0.2% of their full size. The stronger side takes
  `0.2% × (difference / sum of the strengths)` of the world. Both have the same
  technology and hold fortifications. Soldiers on the player's ships in orbit
  fight for the government.
- **Damage**: up to 0.02% of the people a day die, and each facility is
  destroyed with a chance of up to 0.05%, most when both sides hold half. What the
  rebels hold makes no industry and research; each side feeds its own people.
  The world loses 20 stability, and decadence falls as in every ground combat.
  There are no coups and no demands, construction automation stops, and a world
  out of contact does not secede before it is over.
- **If the rebels lose**, everything is as before (human), and the soldiers who
  joined them return to their units.
- **If they win**, the world is a new polity at war with the player (human), with
  the rebels' faction in power and their soldiers. The soldiers of the government
  who are left go home there. If that was the capital, the most populous other
  world becomes the capital; if there is none, the game is lost.
- **Changing sides** (human): until it is over the player can side with the
  rebels, on F4, as often as they like. The rebels become the government and
  the government the rebels. Each keeps what it holds and the soldiers trained
  there; those from elsewhere stay with the player. It costs every world 25
  loyalty and 5 stability at once. The central government keeps its faction, also
  if the war is in the capital. Automation never does it.

Measured: 16 passive games of 600 years with the home world alone had 16 civil
wars, and the rebels won 3. On a world of a billion people without soldiers a
war takes 130 to 420 days and kills 2 to 7% of the people. The rebels win about
none of those at stability 30 and decadence 0.5, half at 10 and 0.7, and nearly
all in a completely decadent anarchy, where one army from elsewhere stops them
in two months.

## Relays and lost contact

What is in contact and how relays link systems is specified in
[ships.md](ships.md#contact): a system is linked as a whole, by a colony's
relay or a ship's.

- When a system outside the capital's loses its link, its ships and colonies are
  out of contact at once. The player sees their last known state.
- If it has no link at the next monthly step, its colonies with people
  **secede** (human). All that can still reach each other, in one system or
  through relays, form one polity together. It is independent, not at war.
  So a gap in a chain of ships that closes before the month ends does not break
  up the state.
- A colony with a machine uprising or a civil war does not secede before that
  is over.
- The player hears of the lost contact, but learns nothing of the secession:
  the colonies stay on the lists as out of contact, with their last known
  state, until one of the player's relays in contact reaches the system again.
  Then the event log says since when they have governed themselves.
- Colonies without people cannot secede. They stay the player's, out of
  contact, and their construction automation builds a relay.

### Coming back

A polity that left by losing contact may rejoin (human):

- `willingness = 100 − 1.5 × years apart − 100 × its people / the player's people`,
  in percent, from 0 to 100.
- That is the chance that it asks to rejoin when contact is back, and again
  every 5 years while there is contact and peace. The player accepts or
  refuses on F6 within a year; no answer is a refusal.
- Its worlds come back with their factions, and loyalty at its target. Those
  still out of contact stay on their own.

Polities that demanded or declared independence do not ask.

## Measured

Except for the last point, from before the central government was apart from the
capital:

24 automatic games of 900 years without colonies, and 6 games of 600 years with
a scripted player who founds up to 25 colonies in several systems, at most a few
dozen light-years away. The scripted player got helium-3 for free, turned on
no policies, and denied every demand:

- **Capital:** 1.6 successful coups in 900 years. Populists, who start, hold
  power 57% of the time, militarists 10% and moralists 32%.
- **Colonies:** a coup is attempted on each world about once a century, and 1
  in 4 succeeds.
- **Stability** stays at 70 or more in the capital, and at 50 or more in the
  colonies in nearly every month. Strikes and worse need a war, a blockade, an
  uprising, a coup or policies with a price.
- **Loyalty** in these games settled 30 points higher than now, and there was no
  patronage. That was too loyal (human), so the start of the sum went from 90 to
  60. Two runs of 60 years from a real game with seven colonies, all on automatic
  allocation, had no demand for independence: worlds with the capital's faction
  paid 0 to 2% of their workers in patronage and settled at 40 to 47; those with
  another faction paid up to 26%, and the largest, Venus, still settled at 34.
- **Expected patronage** came later, with 10 more points at the start of the sum,
  because a world at stability 80 without patronage loses 8 to it. Four runs of 50
  years from a real game with 24 worlds, all on automatic allocation: the middle
  world paid 2% of its workers and settled at 42, the most expensive one paid 20%.
  There were 0 to 4 demands for independence and 4 or 5 coup attempts. Before the change
  such runs, 60 years long, had 4 to 8 demands. Without the 10 points the middle
  world paid 11%, and there were 10 to 22 demands.
- No relay was lost for good, so no world left by losing contact.
- **Central government:** in 6 passive games of 200 years with two worlds, all on
  automatic, it had 2 coups that left it with another faction than at the start. The
  capital's local government ended at loyalty 60 in two games and at 40, kept up by
  patronage where needed, in the four where the factions differed. It never wanted
  to leave.

## Automation of politics

One mode for the whole polity (see [interface.md](../interface.md#automation)):
Automatic denies demands for independence, accepts polities that want to
come back, and accepts [offers of peace](life.md#information); Advised, the default, proposes the same; Manual leaves it to the
player. It never changes policies or allocation, nor sides in a civil war.

## Policies

Toggles for the whole polity, off until the player turns them on. Each has a
price in stability of all worlds, in loyalty, or in output, and the faction in
power in the **central government** forbids some (human). Every faction also has
[views](#what-makes-them-loyal) on them in the worlds it rules: it rejects those it
would forbid and wants others. Percentages multiply, with
each other and with those of technologies (decision, human): +20% and −15%
make ×1.02. Points add up. All numbers: tune.

| Policy | From | Effect | Stability | Loyalty | Forbidden by | Wanted by |
|--------|------|--------|-----------|---------|--------------|-----------|
| Safety regulation | any dangerous technology | chance of accidents and machine uprisings, and the bonuses of the dangerous technologies, automated factories and labs ×0.5 | | | | luddites |
| Pronatalism | start | births ×1.5; working share ×0.95 | | | | militarists and moralists |
| Artificial wombs | artificial wombs | births never below half the base rate | −5 | | moralists and luddites | transhumanists |
| Predictive policing | predictive policing | policing ×2 | | −5 | populists | algocrats |
| Five-year plans | computational planning | industry ×1.25; indulgence output ×0.8 | | | populists and hedonists | technocrats and algocrats |
| Federation | federal charter | | −5 in the capital | +10 | militarists | |
| Heritage programs | cultural preservation | decadence rises half as fast | −5 | | transhumanists and hedonists | moralists and luddites |
| Citizens' assemblies | citizens' assemblies | workers change jobs at ×0.75 | +5 | +5 | militarists, technocrats and algocrats | populists and uprights |
| Total surveillance | total surveillance | policing ×2; coup chance ×0.5 | −5 | −5 | populists | militarists |
| Basic income | universal basic income | indulgences needed ×1.2; working share ×0.95 | +10 | | militarists | populists and hedonists |
| Frontier myth | frontier mythology | births ×1.5 in colonies under 100 million people | | −5 | | |
| Social credit | social credit | | +10 | −10 | populists and hedonists | moralists and algocrats |
| Chartered companies | chartered companies | industry ×1.25 outside the capital | | −10 | uprights | |
| Liquid democracy | liquid democracy | loyalty lost to another faction in power ×0.5 | −5 | | militarists and algocrats | populists |
| Cognitive liberty | neural privacy law | rules out total surveillance and social credit | +5 | +5 | militarists | transhumanists |
| Longevity treatments | longevity treatments | deaths ×0.7; births ×0.85 | | | | transhumanists and hedonists |
| Alien symbionts | alien symbiosis | births and life support output ×1.25 on worlds with alien life | −5 | | moralists, xenophobes and luddites | transhumanists |
| Ageless citizens | negligible senescence | deaths ×0.25; births ×0.5 | | | moralists and luddites | transhumanists and hedonists |
| Standing navy | space warfare doctrine | firepower of ships ×1.25; industry ×0.95 | | | | militarists and xenophobes |
| Deterrence | deterrence doctrine | aliens declare war 75% less often while the player's ships have 1 000 firepower; relations settle 5 lower | | | | militarists and xenophobes |
| Total mobilization | total mobilization, only in a war | ships and habitats built twice as fast; industry ×1.25; indulgence output ×0.5; ends with the last war | −15 | | hedonists | militarists and xenophobes |
| Secure communications | quantum cryptography | coup chance ×0.5 | | −5 | uprights | militarists |
| Private data commons | homomorphic encryption | research ×1.1 | −5 | | luddites | technocrats |
| Transparent ledgers | zero-knowledge auditing | | −5 | +10 | | uprights |
| Uploaded minds | whole-brain emulation | deaths ×0.75; working share ×1.1 | −5 | | moralists and luddites | transhumanists |
| AI ministers | algorithmic administration | industry and research ×1.1 | −10 | | moralists and luddites | technocrats and algocrats |

- A forbidden policy cannot be turned on. When a coup in the central government brings
  a faction that forbids it, it switches off, with an event.
- Turning on cognitive liberty switches off total surveillance and social
  credit, and turning on either of those switches off cognitive liberty
  (decision, human).
- Longevity treatments and ageless citizens can run together, and both count
  (decision, human).
- A policy whose technology is forgotten stops working, and so does its price.

### Technologies that change politics

| Technology | Effect |
|------------|--------|
| Planetary administration | the distance part of loyalty ×0.5 |
| Mass media analytics | +5 stability on every world |
| Digital government | coups, denied demands and conquests are forgotten twice as fast; workers change jobs 25% faster |
| Memetic engineering | the natives part of loyalty ×0.5 |
| Distributed command | a blockade costs 10 stability instead of 20 |
| Multiplexed entanglement | riots, accidents, disasters and uprisings never destroy a colony's relay |
| Restorative justice | riots destroy nothing, and stability rises twice as fast |
| Interstellar law | declaring war costs 15 relation instead of 30, and peace is accepted at −70 instead of −40 |
| Narrative warfare | relations settle 15 points higher |
| Xenosociology | a new contact starts 20 points above where the relation settles, and the species' traits show at once |
| Century planning | decadence never passes 0.5; a colony above it falls to it by 0.2 a year (decision, human) |

Interstellar law and narrative warfare also apply to polities that left
(decision, human).

### Other deeds with a political price

| Deed | Price |
|------|-------|
| Bombarding a world with people | outrage: 0.1 [loyalty](#loyalty) a day on every world, at most 20 (human: a cap); half of both on worlds that xenophobes or militarists rule (human: less, and slower); it fades by 5 a year (tune); a tenth a day if only [military targets](ships.md#orbital-bombardment) are bombarded; none on a world that machines hold |
| Scuttling a ship with people aboard, troops included | 1 stability per 10 people on every world, from 2 to 20, once |
| Protecting a biosphere | +1 stability on every world for each, at most +3 |
| Exploiting a biosphere | −1 stability on every world for each, at most −3; none with gene drives |
| Sterilizing a biosphere, terraforming over it, or killing the last people of an alien world | 10 stability on every world, once |

## Catastrophes and decay

Long-term threats the sketch names, each a slow-building mechanic, not a
random strike from nowhere:

- **Demographic collapse**: birth rates fall with decadence; a population that
  shrinks for decades loses output and stability. Countered by policy, immigration, artificial wombs (tech).
- **Decadence**: good living raises private consumption and lowers
  willingness to work and fight; see
  [economy.md](economy.md#decadence).
- **World-destroying accidents**: dangerous technologies and industries
  (antimatter, self-replicators, strong AI, bioweapons, large fusion
  plants) carry a small yearly accident risk per facility, raised by low
  stability and weak regulation policies. Results range from a destroyed
  facility to a sterilized world.
- **Alien conquest**: see [life.md](life.md#handling-alien-life).
- **Natural disasters**: impacts, stellar flares (M dwarfs), supervolcanoes.

The difficulty settings scale these (see [settings.md](../settings.md#difficulty)).

Decisions (human, M12): accidents have a tiered risk with a safety
regulation policy; decadence is hinted, not shown; impacts, stellar flares
and supervolcanoes exist, and planetary defenses can intercept impacts;
technologies can be forgotten (see
[technology.md](technology.md#knowledge-decay)).

Rules, built in `internal/sim/catastrophe.go` and `demography.go` (tune in
play-testing). Rolls are monthly per player colony,
with yearly chances divided by 12 and multiplied by the disasters
difficulty (rare 0.5, normal 1, frequent 2).

- **Machine uprisings**: every automated research lab and every automated
  factory (human) has a chance of 0.2% a year to start a
  [machine uprising](#machine-uprisings) at its colony. Strong AI doubles
  it for labs and self-replicating machines for factories; it also doubles
  in a colony below 50 stability.
- **Antimatter accidents** (after antimatter catalysis): 0.2% a year in
  colonies of 10 million people or more, doubled below 50 stability. 95%
  are minor (100 000 dead, 10% of the project at the front of the queue
  lost), 4.5% devastating (half the people and each facility with an even
  chance), 0.5% world-ending (everyone dead, all facilities gone, the
  oxygen gone and native life dead). An accident cuts decadence by twice
  the share of the people killed.
- **Fertility and decadence**: see [economy.md](economy.md#population) and
  [economy.md](economy.md#decadence). Heritage programs halve every rise of
  decadence; with century planning it never rises above 0.5. F4 shows it as
  a word ("driven", "comfortable", "complacent", "decadent") and says when
  births are below deaths.
- **Natural disasters**:
  - Impact (any colony, 0.2% a year): a defense laser intercepts it with
    50%, with orbital fortresses 95%; otherwise 5% of the people are lost
    and each facility with a chance of 10%.
  - Stellar flare (colonies in red dwarf systems, 2% a year): industry and
    research x0.5 for 3 months, unless the world has a magnetic field or
    more than 2 atm of air. Habitats share the field of the body they orbit.
  - Supervolcano (surface colonies on rocky planets and super-Earths, 0.2%
    a year): the life support need rises by 10 points of the workers for 3
    years where habitability is above 0. Precision fermentation prevents
    it.

### Machine uprisings

An uprising of an automated research lab or factory is a war on the
colony, not a single blow (decision, human). Either side can win, or both
lose everything. Code: `internal/sim/uprising.go`; the numbers are to be
tuned in play-testing. A colony has one uprising at a time and no other
accidents meanwhile.

- **Opening**: its strength is a random number x, the square of an even
  roll from 0 to 1, so weak ones are common. It kills 30% x of the people
  and destroys each facility with a chance of 30% x. The machines start with
  x times 2 400 militia's worth per million research workers (labs) or 3 500
  per million industry workers (factories), at least x times a tenth of the
  militia. That is multiplied by the player's technology factor
  ([ships.md](ships.md#conflict)): the machines know our weapons, so
  military technology does not decide the war (decision, human).
- **Fighting**, daily: the militia, armies, robots and marines there (see
  [ships.md](ships.md#armed-forces)) and the soldiers on the player's ships
  in orbit, times their technology factors, against the machines. Each side
  loses 0.5% of the other's strength a day. The militia regains 0.2% of its
  full size from recruits; the machines gain 5% of their strongest opening
  times the share of the colony they hold, which is their part of both
  sides' strength.
- **Damage**: a day kills 0.4% of the people times the share held, and
  destroys each facility with a chance of up to 0.5%, most when both sides
  hold half. Both rise with time: doubled after 90 days, tripled after 180. What the
  machines hold makes nothing for the player. The colony loses 20 stability,
  does not secede, and its construction automation stops.
- **The player's means**: ships with soldiers there join the fight by
  themselves. Ships there that [bombard](ships.md#orbital-bombardment) everything kill
  10 machines and 100 civilians a day per point of firepower (twice that with kinetic
  bombardment), destroy a facility with a
  chance of 1% per 1 000 points, and cost the loyalty that every bombardment
  of people costs. Those set to military targets, as new ships are, kill as many
  machines at a tenth of all the rest. An order on F4 closes the job the machines come from,
  research or industry: the machines get no reinforcements, the player none of the
  output.
- **The end**: when the machines are gone, the colony goes on with what is
  left, without the lab or factory that rose up. When the garrison and
  troops are gone, everyone left dies. The machines then hold the world as
  a polity at war with the player, unless no facility stands: then the
  colony is empty but still the player's. Machines build no fleets and make
  no peace; their garrison is what they had left at the end. Landed troops
  can take the world back, and bombarding it has no political price.
- **Balance**: automation never builds the lab and the factory, so a game
  has uprisings only if the player builds them. Measured over 24 games of
  900 years in which the home world builds both as soon as it can, again
  after every uprising, and nobody lands troops or bombards: 54 uprisings,
  48 put down and 6 home worlds lost. Before the redesign it was 29, 19 and
  10.

## Loss condition

The player steers exactly **one polity**. Anything that leaves it (a world that
demanded or declared independence, one where rebels won a civil war, one that
lost contact, a colony conquered by aliens) becomes or joins a separate polity under computer control. The player can
deal with it only from outside: diplomacy, war, or winning it back.

The game ends when **the player's polity has no population left**: every
colony has died out, been destroyed, left or been conquered.

A coup does not end the game: the player steers the next government.

On loss, show a summary: years survived, peak population, systems reached,
technologies found, the cause of the end.

## What goes away

Decided (human): the six interest groups with size, power, satisfaction and
loyalty; the selectorate and the winning coalition; government forms; leaders,
traits and candidates; elections, successions, reshuffles and revolutions;
propaganda, suppression, reforms and fatigue; the loss of output from
disloyal groups; secession from low stability.

Alien polities have a faction in power instead of a government form (see
[life.md](life.md#as-implemented-m9)).

## Decisions

Human, for this rework:

- Nothing of the old politics that human_design/politics.md does not name stays.
- The limits on a world are those of its own faction in power, not the
  central government's.
- Policies stay. They cost stability or loyalty, and the faction in the central
  government forbids some.
- The central government has coups of its own; the capital may leave, but not the
  last world; what compares a world with the capital does not count in the
  capital.

## Assumptions to confirm

- The loyalty points of policies and of deeds count in the capital too, also those
  of a federation.
- When the capital leaves, the player loses nothing but that world; what the
  move costs is the new distances and contact.
- The capital's system always counts as linked, even if the home world loses
  its relay. Otherwise one riot there would break up the whole polity.
- A lost system secedes at the next monthly step, not in the same hour.
- Denying a demand costs loyalty only on that world.
- Low stability makes a world leave only through a civil war. Otherwise low
  loyalty and lost contact do.
- Changing sides in a civil war can be done more than once, at the full price each
  time.
- Both sides of a civil war have the use of fortifications.
- Independent and alien worlds have no civil wars.
- Which policies each faction forbids and wants, and the four new policy effects.
- Which technologies bring up the transhumanists, uprights and technocrats; the
  human text says only "Society technology".
- Transhumanists and algocrats demand only policies whose technology is known.
- Xenophobes, luddites and algocrats who hold the central government add nothing of
  their own there, except which policies they forbid.
- The speed at which workers change jobs under each faction.
- Polities that left in anger can only be won back by force.

## Open questions

- Can the player move their steering into another polity (an alien one,
  or one that left)? Proposed: no, at least not at first.
- Do rebels build fleets? The combat design does not say; for now they do not.
