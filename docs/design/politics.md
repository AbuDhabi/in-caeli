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
their consequences are the price. Repeating an action on the same target
gives **diminishing returns**: it works less and its side effects grow,
until the target's fatigue wears off over about a year.

| Action | Effect | Consequence |
|--------|--------|-------------|
| Propaganda (please) | raise a faction's satisfaction | the other factions resent the favoritism and lose loyalty |
| Propaganda (smear) | lower a faction's satisfaction | that faction loses loyalty |
| Suppress | halve a faction's power for a year | it loses satisfaction and loyalty, so unrest rises |
| Push a reform | change the government form gradually | factions with less power under the new form lose loyalty; a coup gets more likely while it runs |
| Replace the leader | appoint one of a few candidates | the coalition loses loyalty over the change |

**Loyalty** drives what the government must fear: the coalition's loyalty
is the government's support (elections, reshuffles); a disloyal military
stages coups; disloyal factions lower stability and so feed unrest and
revolution; and disloyal factions work less in the facilities they run.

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

Decisions (human, M12): accidents have a tiered risk with a safety
regulation policy; prosperity drives both falling birth rates and
decadence, which is hinted, not shown; impacts, stellar flares and
supervolcanoes exist, and defense installations can intercept impacts;
technologies can be forgotten (see
[technology.md](technology.md#knowledge-decay)).

Rules, made concrete in `internal/sim/catastrophe.go`, `demography.go` and
`policy.go` (tune in play-testing). Rolls are monthly per player colony,
with yearly chances divided by 12 and multiplied by the disasters
difficulty (rare 0.5, normal 1, frequent 2).

- **Policies** are empire-wide toggles on the politics screen. Each has a
  consequence instead of a cost:
  - Safety regulation (once a dangerous technology is known): halves the
    accident risk and the bonuses of the dangerous technologies;
    industrialists' satisfaction target -10.
  - Pronatalism: births x1.5; the working share x0.95.
  - Artificial wombs (after the technology): births never fall below half
    the base rate; the clergy's satisfaction target -15.
  - The policies of the Society technologies: see
    [below](#society-technologies-and-policies).
  - Longevity treatments (after the technology): deaths x0.7, births
    x0.85.
  - Alien symbionts (after alien symbiosis): births and farm output x1.25
    in colonies on worlds with alien life; the clergy's target -15.
  - Ageless citizens (after negligible senescence): deaths x0.25, births
    x0.5; labor's target +10, the clergy's -20. It can run together with
    longevity treatments, and both count (decision, human).
  - Standing navy (after space warfare doctrine): firepower of ships x1.25;
    the military's satisfaction target +10; industry output x0.95.
  - Deterrence (after deterrence doctrine): alien polities declare war 75%
    less often while the player's armed ships, wherever they are, have at
    least 1 000 firepower in all, counting technology and the standing navy;
    relations with aliens settle 5 points lower.
  - Total mobilization (after the technology, only during a war): ship
    construction speed x2, industry output x1.25; stability -15 in every
    colony, and people get at most half of the consumer goods they want, so
    that need is at most 50% met. It switches off when the last war ends.
  - Secure communications (quantum cryptography): coup chance halved;
    scientists -5.
  - Private data commons (homomorphic encryption): research +10%;
    industrialists -10.
  - Transparent ledgers (zero-knowledge auditing): a corrupt leader costs no
    stability or satisfaction, but still pleases industrialists (+5;
    decision, human); industrialists -5.
  - Uploaded minds (whole-brain emulation): deaths x0.75, the working share
    x1.1; the clergy -20.
  - AI ministers (algorithmic administration): leader traits, corruption
    included, have no effect; scientists +10, labor -10.
- **Accidents**: antimatter catalysis risks nuclear plants, self-replicating
  machines factories, strong AI research labs: 0.02% a year per such
  facility that runs (idle ones are safe, half-staffed ones count half),
  doubled in a colony below 50 stability. An accident is minor
  95% of the time (one facility lost, 100 000 dead). The severe 5% depend on
  the technology (decision, human): antimatter goes off at once, devastating
  4.5% (half the people and half of each facility lost) or world-ending 0.5%
  (everyone dies, the facilities and stock are gone, habitability drops to
  0 and native life dies); strong AI and self-replicating machines start a
  [machine uprising](#machine-uprisings) instead. An accident cuts the colony's decadence by
  twice the share of its people killed: a minor one barely, at a big
  colony, a devastating one to 0.
- **Prosperity**: years in a row with every need at least 95% met (a
  month with less takes two months off). Fertility is
  `1 / (1 + prosperity / 15)`, so births (3% a year at fertility 1) fall
  below deaths (0.8%) after about 45 prosperous years, sooner in a crowded
  colony (a crowded home world starts shrinking after about 25).
- **Decadence** (0 to 1, per colony): rises over 20 years while
  prosperity is 10 or more and there is no war or blockade (40 under
  heritage programs; at most to 0.5 with century planning); falls over 5
  years in hardship (a need below 80%), war or blockade, and by as much as
  a month of that on each day of ground combat at the colony, against
  machines or landed aliens (decision, human). It lowers the
  working share by up to 25% and defense firepower by up to 50%. F4 hints
  at it ("driven", "comfortable", "complacent", "decadent") and says when
  births are below deaths.
- **Natural disasters**:
  - Impact (any colony, 0.2% a year): each defense installation
    intercepts with 20%, an orbital fortress like 5 of them (at most 95% in
    all); otherwise 5% of the people and 10% of each facility are lost.
  - Stellar flare (colonies in red dwarf systems, 2% a year): 10% of the
    power plants of the kind the colony has most of (at least one) and half the electronics stock are lost,
    unless the world has a thick or crushing atmosphere.
  - Supervolcano (rocky planets and super-Earths, 0.2% a year): farms
    make half as much for 3 years.

### Machine uprisings

A severe accident of strong AI or self-replicating machines is a war on the
colony, not a single blow (decision, human). Either side can win, or both
lose everything. Code: `internal/sim/uprising.go`; the numbers are to be
tuned in play-testing. A colony has one uprising at a time and no other
accidents meanwhile.

- **Opening**: its strength is a random number x, the square of an even
  roll from 0 to 1, so weak ones are common. It kills 30% x of the people
  and wrecks 30% x of each facility. The machines start with x times 2 400
  soldiers' worth per running research lab (strong AI) or 3 500 per running
  factory (self-replicating machines), automated ones included; idle ones
  make no machines. That is multiplied by the player's technology factor
  ([ships.md](ships.md#as-implemented)): the machines know our weapons, so
  military technology does not decide the war (decision, human).
- **Fighting**, daily: the garrison (see
  [ships.md](ships.md#as-implemented)) and the troops of the player's ships
  there, times their technology factors, against the machines. Each side
  loses 0.5% of the other's strength a day. The garrison regains 0.2% of its
  full size from recruits; the machines gain 5% of their strongest opening
  times the share of the colony they hold, which is their part of both
  sides' strength.
- **Damage**: a day kills 0.4% of the people times the share held, and
  wrecks up to 0.5% of each facility, most when both sides hold half. Both
  rise with time: doubled after 90 days, tripled after 180. What the
  machines hold makes nothing for the player. The colony loses 20 stability,
  does not secede, and its construction automation stops.
- **The player's means**: ships with troops there join the fight by
  themselves. Ships there with the bombardment order kill 10 machines and
  100 civilians a day per point of firepower, wreck a facility per 1 000
  points, and cost the loyalty that bombing aliens costs. An order on F4
  closes the labs or factories the machines come from, automated ones too:
  the machines get no reinforcements, the player none of the output.
- **The end**: when the machines are gone, the colony goes on with what is
  left. When the garrison and troops are gone, everyone left dies. The
  machines then hold the world as a polity at war with the player, unless
  less than a quarter of the facilities stand: then nothing is left of
  either side, and the colony is empty but still the player's. Machines
  build no fleets and make no peace; their garrison is 100 soldiers' worth
  per facility. Landed troops can take the world back, and bombarding it has
  no political price.
- **Balance**, measured over 24 automatic games of 900 years, in which
  nobody lands troops or bombards: 29 uprisings, 19 put down, 10 home worlds
  lost. With the source closed from the first day: 36, 27 and 9. They last
  up to about four months. On a developed world (1 082 labs, technology
  factor 5.6), strong AI wins from x of about 0.6, or 0.9 with the labs
  closed.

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
- Too few relays for a colony's people (see
  [economy.md](economy.md#facility-table)) now only cause a lag in orders
  and reports. They should also have political consequences (decision,
  human); which ones is to be decided in the next rework of politics.


## Decisions

- Leaders: named, with 2 or 3 traits, no full character simulation
  (decided for M6).
- M11: actions cost no points; repeats have diminishing returns; the
  actions are propaganda, suppress, reform and replacing the leader from
  candidates; loyalty drives support, coups, stability and facility
  output; automation always follows the player's policies.

## As implemented (M6, reworked in M11)

Code: `internal/sim/politics.go`, `stability.go`, `actions.go`,
`regime.go`, `secession.go`, `politicsauto.go`. The politics step runs
monthly. M6 had influence points, cabal influence and a government that
could ignore orders; M11 removed them (a misreading of the sketch).

- **Factions:** labor, industrialists, military, scientists, clergy and
  colonists. Size is a fixed share of the capital's residents; colonists
  are the residents of other colonies. Power is size times a per-form
  multiplier, normalized. The winning coalition is the most powerful
  factions until they hold more than half the power.
- **Demands:** labor wants needs met at home and work (see unemployment
  below), colonists want needs met in the colonies,
  industrialists no shortages, the military military research and defense
  installations, scientists research in physics, computing and biology,
  the clergy little biology. Satisfaction closes 20% of the gap to its
  target each month. Leader traits (hawk, dove, technophile,
  traditionalist, populist, elitist, reformer, corrupt) shift targets.
- **Unemployment** (decision, human): the idle share is the workers no
  facility needs over all the player's workers. Above 25%, labor's
  satisfaction target falls by 0.4 per 1%, by at most 30. A new home world
  has about 45% idle workers, so it starts about 8 points lower.
- **Loyalty:** each faction's loyalty closes 10% of the gap to its
  satisfaction each month. The government's support is the coalition's
  power-weighted loyalty. Below loyalty 50 a faction's facilities lose
  output, down to half at 0: factories and refineries (industrialists),
  research labs (scientists), defense installations' firepower (military,
  until distributed command is known).
- **Stability:** half of the size-weighted faction satisfaction, half of
  living conditions, up to +10 from defense installations, -0.2 per point
  of size-weighted loyalty below 50, -5 away from the capital, -5 under a
  corrupt leader; policies and administrative centers change it (see
  below). It closes 30% of the gap each
  month. Stages: strikes below 50, riots below 35 (one facility destroyed
  per month), insurgency below 20, secession below 10. Output drops to
  90%, 75%, 50% and 30%; the safety need falls with it.
- **Actions** (free): please (+15 satisfaction; every other faction -2
  loyalty), smear (-15 satisfaction, -5 loyalty), suppress (half power for
  a year, -20 satisfaction and loyalty), reform (+25 progress, four in a
  row change the form; factions with a smaller power multiplier under the
  target form -5 loyalty), replace the leader (one of 3 candidates; each
  coalition faction -10 loyalty). Each action adds 1 fatigue to its
  target faction (reform and leader changes to the government); at
  fatigue F the effect is divided by 1 + F and the loyalty losses are
  multiplied by 1 + F. Fatigue falls by 1/12 a month.
- **Scuttling a ship** with people aboard costs labor and the military
  1 loyalty per 10 people (2 to 20); see
  [ships.md](ships.md#towing-scrapping-and-scuttling).
- **Automation** (one action a month): with a colony below 40 stability,
  it pleases the least satisfied faction of at least 5% power; otherwise
  it courts the least loyal coalition faction below 40 loyalty. It skips
  factions with fatigue 0.5 or more. Construction and research automation
  always follow the player's policies.
- **Regime change:** republics and technocracies vote every 4 years, with
  a two-term limit; monarchs die at random; other forms replace leaders
  below 25 support. Military coups happen when the military's loyalty is
  below 35: monthly chance (35 - loyalty) / 100 x power x 2, raised by up
  to double while a reform runs. Mean stability below 25 for 3 months
  brings a revolution toward the most aggrieved faction's form. After a
  coup or revolution the faction that won has loyalty at least 70.
- **Secession:** a colony other than the capital in the secession stage
  for 3 months becomes a passive computer polity. The game is lost when
  the player has no population; the end screen shows years, peak
  population, technologies and systems.

## Society technologies and policies

Code: `internal/sim/society.go` (numbers and small rules) and `policy.go`
(the `Policies` table: the technologies that make a policy available, its
satisfaction changes, its modifiers and the policies it excludes). The
list is in [tech-list.md](../tech-list.md#society).

Policies, off until the player turns them on. Politics automation never
changes them. Percentages multiply, with each other and with those of
technologies (decision, human): +20% and -15% make x1.02. Points, such as
stability and satisfaction, add up; satisfaction numbers shift the
factions' targets.

| Policy | Effect | Satisfaction |
|--------|--------|--------------|
| Predictive policing | 4 stability per defense installation instead of 2, same limit | labor -5 |
| Five-year plans | construction capacity +25%; consumer goods output x0.8 | |
| Federation | +5 stability in colonies other than the capital | colonists +10, military -10 |
| Heritage programs | decadence grows half as fast | clergy +5, scientists -5 |
| Citizens' assemblies | | labor +10, colonists +10, industrialists -10, military -5 |
| Total surveillance | policing limit 20 instead of 10; coup chance x0.5 | labor -10, scientists -10 |
| Basic income | consumer goods use +20%; working share x0.95 | labor +15 |
| Frontier myth | births x1.5 in colonies under 100 million people | industrialists -5 |
| Social credit | +10 stability in every colony | labor -5, scientists -10, clergy -5 |
| Chartered companies | mining and industry output +25% outside the capital | colonists -15 |
| Liquid democracy | a reform push makes twice the progress | military -10; in a republic every faction +5 |
| Cognitive liberty | rules out total surveillance and social credit | scientists +15, labor +5 |

Technologies that work without a policy:

- Administrative center (planetary administration, known from the start):
  a colony with one has no penalty for its distance from the capital,
  whether or not it is staffed.
- Mass media analytics: propaganda moves satisfaction by 22.5 instead of 15.
- Memetic engineering: pleasing a faction costs the others no loyalty.
- Digital government: fatigue falls by 1/6 a month instead of 1/12.
- Restorative justice: riots destroy nothing, and a colony below its
  stability target closes 60% of the gap each month. Falls keep their pace.
- Interstellar law: declaring war costs 15 relation instead of 30, and
  peace is accepted at -70 instead of -40.
- Narrative warfare: relations settle 15 points higher.
- Xenosociology: a new contact starts 20 points above where the relation
  settles, and the species' traits show as soon as the player finds it.
- Century planning: decadence never passes 0.5.

Decisions (human):

- A colony has at most one administrative center, and it cannot be moved.
  The home world starts with one. Construction automation queues one at
  every other colony with a million free workers.
- Turning on cognitive liberty switches off total surveillance and social
  credit, and turning on either of those switches off cognitive liberty.
- A colony past half decadence when century planning arrives falls to half
  at the normal pace of hardship (0.2 a year).
- Interstellar law and narrative warfare also apply to seceded colonies.
