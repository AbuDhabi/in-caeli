# Alien life

How alien life is generated, discovered and handled. Goal from the
[sketch](../sketch.md): life exists but is not common; most bodies are dead;
the range goes from microbes to spacefaring civilizations; life is often hard
to recognize at first; biology and psychology stay plausible.

Code: generation in `internal/gen`, discovery and contact in `internal/sim`.

**Status:** built, except where a section says otherwise.

## Biosphere levels

Each body has a biosphere level:

| Level | Name | Description |
|-------|------|-------------|
| 0 | None | Sterile. The vast majority of bodies. |
| 1 | Prebiotic | Complex organic chemistry, no life. Interesting to science, no other effect. |
| 2 | Microbial | Single-celled life. May change the atmosphere (free oxygen, methane). |
| 3 | Complex | Multicellular xenoflora and xenofauna. |
| 4 | Sapient, pre-industrial | Tool users without industry. Cannot detect the player. |
| 5 | Sapient, industrial | Radio, industry, possibly nuclear weapons. Detectable by their emissions. |
| 6 | Spacefaring | Space presence in their home system, no FTL yet. |
| 7 | Interstellar | Has FTL. A full alien power; may control several systems at game start. |

Level 7 says nothing about how advanced a civilization is compared to the
player. Its **technology lead** is drawn separately: from slightly behind
the player to far ahead. Civilizations far more advanced than the player
are allowed and expected.

## Where life appears

1. A body is a **candidate** if it has, now or in its past, liquid water on
   the surface or below it, and an energy source (starlight or tidal heat).
   Candidates: habitable-zone rocky planets, super-Earths, ocean moons with
   tidal heating.
2. For each candidate, draw the chance of life by `life.abundance`:

   | Setting | Chance of level ≥ 2 on a candidate |
   |---------|-------------------------------------|
   | `very_rare` | 2% |
   | `rare` | 8% |
   | `common` | 25% |

3. Climb the levels with time: the older the star, the higher the chance of
   the next level. Complex life needs about 2 Gyr of stable conditions and a
   G, K or early M star. Sapience needs complex life plus a surface.
4. Sapient civilizations (levels 4 to 7) are not left to chance per
   system. The galaxy-level pass (see
   [galaxy.md](galaxy.md#pipeline)) picks `life.civilizations` host systems
   from the star data alone: main-sequence G, K or M (mass at least
   0.3 M☉) stars older than 3 Gyr, at least 15 ly from the home system.
   Each gets a level from 4 up to the cap set by `life.max_alien_level`
   (`primitive` = 4, `industrial` = 5, `spacefaring` = 6,
   `interstellar` = 7). Level 7 civilizations also claim 1 to 5 systems
   near their home. Per-system generation then forces a suitable world
   with that civilization, as it does for the player's home world.
5. Random life from steps 1 to 3 stops at level 3; only the galaxy-level
   pass places sapient species.
6. Ocean moons (subsurface oceans) cap at level 3: they can hold complex
   life but not tool-using civilizations.

With `rare`, a galaxy of 300 systems has roughly 30 to 60 candidates, a few
microbial worlds, one or two with complex life, plus the placed
civilizations.

## Recognizing life

Life is hard to recognize at first. Knowledge about a body's biosphere is a
separate value from the real biosphere, and the UI shows only the knowledge:

| Knowledge state | How it is reached | UI shows |
|-----------------|-------------------|----------|
| Unknown | default | "Unknown" |
| Anomaly | remote observation finds odd chemistry (oxygen with methane, unexplained seasonal changes) | "Anomalous atmosphere" |
| Probable life | orbital survey with the right instruments | "Possible biosphere" |
| Confirmed | landed survey or sample return | true level and a description |
| Studied | ongoing research outpost | details that affect gameplay (hazards, useful compounds) |

False positives exist: some anomalies have abiotic causes (volcanism,
photochemistry). The player learns which only by looking closer.

Industrial civilizations (level 5+) can be confirmed from afar by their
emissions once the player has the right sensor technology. Spacefaring and
interstellar ones may be met in space.

## Biochemistry and appearance

Generated per biosphere for flavor and for a few rules:

- **Solvent**: water in almost all cases; ammonia or hydrocarbon solvents
  only as rare exotic options on cold worlds.
- **Chirality and chemistry compatibility** with humans: incompatible in
  most cases. Incompatible life cannot infect humans and cannot be eaten.
  Rare compatible life is both a resource and a disease risk.
- **Body plan** (for complex life and sapients): symmetry, number of limbs,
  locomotion (walkers, swimmers, flyers, sessile), senses (sight, sound,
  chemical, electric). Generated with weights that depend on gravity,
  atmosphere density and light level.
- **Description**: assembled from these values as a short text.

## Sapient species psychology

Each sapient species has a few traits on a scale from -2 to +2. Traits shape
AI behavior and how political mechanics apply to them:

| Trait | Low end | High end |
|-------|---------|----------|
| Sociality | solitary | hive-like collectivism |
| Hierarchy | egalitarian | rigid rank |
| Risk | cautious | bold |
| Xenophobia | curious about others | fearful of others |
| Time horizon | short-term | very long-term |
| Expansion | content at home | driven to expand |

Traits are drawn with correlations that fit the species' ecology (for
example, pack predators tend toward hierarchy and boldness). Species are not
moral caricatures; no trait is "evil".

## Handling alien life

What the player can do depends on the level:

| Level | Player options |
|-------|----------------|
| 2 to 3 | Study (research bonus), protect (stability bonus), exploit (useful compounds), sterilize or terraform over (unrest) |
| 4 and 5 | Watch, talk to them, settle on their world beside them, [uplift](#uplift), conquer, ignore |
| 6 and 7 | Watch, talk to them, make war and peace, conquer. Interstellar ones do this to the player too, possibly with far better technology |

Trade with them and treaties are not built.

### Detection

- From afar only radio gives aliens away, and it takes its time (human): a
  colony hears a species of level 5 and up within 25 ly per step of detection
  range, but no farther than it has used radio, in years: 200 + its technology
  lead + the years played. Relays cannot be heard (human).
- A ship in contact in a system notices a species of level 5 and up there. Level
  4 takes a landed survey of its world. A ship out of contact tells nobody.
- Level 6 and up notice our ships in their systems, and level 7 a colony of ours
  within 10 ly of their territory: first contact.

### Information

First sight tells little (human). What we know about a species goes from 0 to
100%. It never falls. A month gives (tune):

| Source | Information |
|--------|-------------|
| A ship or colony of ours, in contact, in one of their systems | 2% |
| The same at one of their worlds | 5% instead |
| Trying to talk to them, an order on F8, with a ship or colony in their system | 5% more |
| Spacefarers who know of us, wherever we are | 1% more |

A captured warship gives 20% at once, the first defeat of the defenders of one of
their worlds 50%.

- Trying to talk also shows them that we exist. A species without radio (level
  4) hears only a colony of ours on its world.
- At first F8 shows the name, level, home and attitude; from 25% their number and
  what they look like; from 50% how they think, who rules them, and what keeps
  them from space.
- At 100% we can **talk** to them (human). Peace, uplift and ruling them take
  that. War does not.
- Two kinds make no agreements even then (human): the utterly xenophobic
  (xenophobia +2) and those who keep to themselves (sociality −2). That does not
  mean war. A war with those we cannot talk to ends without a word once their
  relation reaches −10, but the utterly xenophobic never stop.
- **Peace** takes both sides (decision, human). Spacefarers and interstellar
  polities that we can talk to offer it at the start of a month when their relation
  is −10 or better, or when they lose clearly:
  `(lost − inflicted) / (lost + inflicted) > 0.5`, in points of forces destroyed.
  The war goes on until the player accepts, on F6 or F8. An offer lapses after a
  year, or when its reason is gone; the next one comes at the earliest two years
  after it was made. The player can also offer peace at any time, which they may refuse.

### What it takes to reach space

A species needs a world that chemical rockets can leave, resources and the means
to process them, and the right minds (human). F8 names what is missing at levels
4 and 5. Levels never change (decision, human), so this only explains why.

- At most 1.5 times the gravity of Earth.
- Half of the species of level 4 lack something for good: they live under water,
  have no fine limbs, no metals, or keep no records.
- Sociality, time horizon and expansion above −2. Species of level 6 and up never
  have less than −1.

## Alien worlds

The people of alien polities live in colonies like ours.

- Each system that a polity holds has **one colony** (decision, human): the home
  world, or in a claimed system the solid world that nobody has and that suits
  [their needs](#subject-species) best.
  It appears when the bodies of the system do. A claim starts with 100 million
  people.
- They follow the same [population limit](economy.md#population-limit) as ours
  (decision, human), without technologies that raise it, and grow by
  `0.1% × (1 − people / limit)` a month from level 5 on. Saves from before
  this rule lose the surplus on loading.
- Under their own government they have no economy: they only grow, build fleets,
  and defend themselves. Level 5 and up have fortifications; level 6 and up also
  a defense laser, shipyard, refinery and munitions factory; level 7 a relay.
- **War** is with the polity and all of its worlds. When it loses its last one it
  is gone, and the war is over.

### Conquest

Alien worlds are bombarded and invaded like human ones, see
[ships.md](ships.md#conflict). Once their defenders have fallen:

- A species that **can be ruled** (human) has a xenophobia of at most +1, a
  hierarchy of at least +1 and a sociality of at least 0, and we can talk to it.
  Its world becomes a colony of ours.
- Others rise again at once. Troops can beat them any number of times; only the
  death of all of them, usually by [bombarding everything](ships.md#orbital-bombardment), pacifies the world (human). It is
  then free to settle, with complex life left on it. Killing the last of a species
  costs 10 stability on every world, like a sterilized biosphere.

### Worlds of another species

- **Mixed worlds** (human): a world can have a colony of humans and one of its
  natives, each with its own people, limit, facilities and government. Nobody
  moves between them. There can be more, one for each species. A colony ship founds the human one, also on the world of a
  species of level 4 or 5 that is still independent, unless we are at war.
- Their colony is run like any other. What its people do elsewhere is in
  [Subject species](#subject-species).
- If we are at war with those we share a world with, the colonies there fight at
  once (human), see [ships.md](ships.md#ground-combat).
- With a colony of humans on the same world it
  [exchanges trade goods](economy.md#trade-goods), without ships (human).
- Its loyalty loses 15 for being ruled by another species, and 15 more until a
  colony of humans lives on the same world (human). The second does not count where
  they came as our colonists: nobody conquered them there.
- Each point of a trait changes something there (tune):

| Trait | Per point |
|-------|-----------|
| Sociality | industry +10% |
| Hierarchy | stability +5; strength of militia and soldiers +10% |
| Risk | strength of militia and soldiers +25% |
| Xenophobia | loyalty −5 |
| Time horizon | research +10% |
| Expansion | births +20% |

### Subject species

People of a species that is part of our polity serve and settle like humans
(human). Code: `internal/sim/species.go`.

- **Ships** take their people from the colony with the shipyard: crew, colonists
  and passengers are of its species (human). Ship details name them if they are
  not human. Missing crew is replaced by the same species if a colony of it is at
  the body, else by whoever lives there; the crew counts as the species of
  most of it.
- **Colonists and passengers** aboard one ship are of one species. A liner built
  by humans can load others, once it is empty.
- **Species live apart**, one colony for each on a world (human). People
  join only colonies of their own species. An empty colony or habitat is for the
  first who come, and open to all again once the last of them has gone. The
  few in a crew who join a colony of others blend in.
- A colony ship founds a colony of its colonists' species, or of its crew's without
  colonists, also on a world where others of ours live. It is named after both:
  "Mars (Farfolk)". An empty colony counts as one of humans.
- **Resettlement**, with and without ships, works for their colonies, too. Each
  species goes only where it is accepted.
- **Soldiers** are of the species of the colony that trained them, wherever they
  serve (human). Boldness and discipline make them stronger or weaker (human:
  bonuses and penalties), from ×0.4 to ×1.8: `(1 + 0.25 × risk) × (1 + 0.1 ×
  hierarchy)` (tune). The same goes for their militia, their crews in a boarding,
  and the troops of alien polities. Robots are the same whoever builds them.
  Demobilized away from their own people, they go back to the colony that
  trained them.
- **Needs**: a species is made for the gravity, temperature and air pressure of its
  home world, which take the place of 1 g, 288 K and 1 atm in the
  [habitability](terraforming.md#habitability) and
  [health](terraforming.md#health) of its colonies. Water and radiation
  count as for humans. As long as nobody has seen the home world, the needs of
  humans stand in for them.
- [Terraforming](terraforming.md#atmospheric-processor) aims at the needs of the
  species with the most people on the world.
- Their home world is no exception any more: it is about 95 to 100 for them, and
  terraforming it for others harms them.

### Uplift

For species of level 4 and 5 (human). It takes a colony of ours on their world
and enough information to talk to them.

- While the order on F8 is on, all research points of that colony go to the
  uplift instead of our technologies.
- It costs 1.5 million points at level 5 and 3 million at level 4, and a quarter
  more for each point that a trait is short of what can be ruled (tune). A colony
  of 15 million makes about 100 000 points a year.
- When it is done, their traits have changed as far as needed, and their world
  joins us of its own will, without a grudge.

## As implemented (M8)

Code: `internal/gen/life.go` (life step), `internal/sim/life.go`
(knowledge, policies).

- Candidates: rocky planets and super-Earths with surface oceans; frozen
  rocky worlds of at least 0.3 Earth masses within 1.3 times the outer
  habitable-zone edge (life from a wetter past, capped at level 2); ocean
  moons of at least 0.02 Earth masses (smaller ones freeze through). With
  these rules a 300-system galaxy has about 80 candidates, most of them
  ocean moons; `rare` gives about 7 living worlds.
- Level 3 needs a main-sequence G, K or M star of at least 0.3 solar
  masses; its chance rises from 0 at 2 Gyr to 50% at 4 Gyr. Candidates
  without life are prebiotic (level 1) one time in five.
- Anomalies: 70% of living worlds with surface oceans and air show one;
  0.5% of lifeless worlds with air show a false one. Ocean moons never show
  one: only an orbital survey (with xenobiology) or a landing finds their
  life.
- Knowledge: observed bodies show their anomaly; an orbital survey with
  xenobiology known gives "possible biosphere" for real life; a landed
  survey (60 survey points by a crewed survey ship, or founding a colony)
  confirms the true level; a year of study makes it studied. Survey
  automation stays to land on bodies with an anomaly or a possible
  biosphere.
- Biochemistry: water solvent unless the world is very cold (ammonia or
  hydrocarbons sometimes); 3% compatible with humans; 40% with useful
  compounds; 20% with a hazard (compatible life is always a disease risk).
  Complex life gets a body plan weighted by gravity, air, water and light.
- Policies for confirmed life (level 2 and 3), set on F8. Their prices in
  stability are those of [politics.md](politics.md#other-deeds-with-a-political-price):
  - Study: needs xenobiology and a colony there; 20 research points per
    day per level, whatever the colony's size; studied after 12 months.
  - Protect: +1 stability on every world per protected biosphere (at most +3).
  - Exploit: needs a colony there; +5% life support output of that world's
    colonies per level, doubled for studied life with useful compounds; −1
    stability on every world per exploited biosphere (at most −3). Gene
    drives double the bonus and remove the loss of stability.
  - Sterilize: needs atmospheric processors; destroys the biosphere at
    once; every world loses 10 stability. Terraforming a world
    with native life kills it the same way once the world has changed
    enough ([terraforming.md](terraforming.md#native-life)).
- Alien symbionts (policy, after alien symbiosis): colonies on worlds with
  microbial life or more have 25% more births and 25% more life support
  output. Its price is in [politics.md](politics.md#policies). Prebiotic
  chemistry and the home world's own life do not count, and the bonus ends if the life dies
  (decision, human).
- Xenopharmacology counts every biosphere ever studied, also one that has
  died since.
- Disease events from compatible life are not built (open question).

## Decisions (M9)

- Alien polities are **abstract**: territory (systems), population, a
  technology lead, psychology traits, a faction in power and stability, and
  simple growth and expansion rules. They run no economy. Since M18 their
  people live in [colonies](#alien-worlds), and their fleets are made of ships.
- Diplomacy is **minimal**: first contact, an attitude label, war and peace.
  Treaties and trade come later. Trade could be barter in
  [trade goods](economy.md#trade-goods) (open, see
  [economy.md](economy.md#open-questions)).
- The player **can gain technology from aliens**: by exchange, espionage or
  military means. Not all of these are built at once; none are in M9.

## As implemented (M9)

Code: `internal/gen/galaxy.go` (placement, species), `internal/sim/civ.go`
(polities, contact, alien AI).

- Hosts: main-sequence G, K or M stars of at least 0.3 solar masses, older
  than 3 Gyr, without a companion, at least 15 ly from home; picked at
  random on their own galaxy-level RNG stream. Levels are uniform from 4 to
  the cap. Interstellar civilizations claim the 1 to 5 free systems nearest
  their home. The home world is forced like the player's.
- Species: a syllable name, an ancestral ecology (pack hunters, herd
  grazers, solitary ambush predators, colonial filter feeders, foraging
  omnivores, burrowing scavengers) that shifts the six traits, plus noise;
  limbs and main sense for the description. The faction in power follows
  the traits (bold or hierarchical: militarists; very xenophobic or
  long-term: moralists; else populists).
- Technology lead in years: level 4 -500, 5 -100, 6 -20; level 7 from -9
  to +290 (log-uniform), so most interstellar powers are well ahead.
- Contact: see [Detection](#detection). Level 5 and up notice a landed survey of
  their world.
- Attitude: a relation of -15 x xenophobia + 5 x sociality, minus 10 x
  expansion when their territory is within 20 ly of the player's, plus 15
  with narrative warfare; 20 and
  up friendly, -10 neutral, -30 wary, below hostile. The relation drifts
  toward that value each month. With xenosociology a new contact starts 20
  points above it.
- Alien AI (monthly): industrial and later civilizations grow up to the
  limit of their worlds; interstellar ones claim the nearest free system within 20 ly
  every 30 years, halved per expansion point; stability walks randomly and
  a polity below 20 changes its faction in power.
- Worlds of level 6 and 7 cannot be colonized. Colonies that leave the
  player become polities that run their worlds by automation, see
  [politics.md](politics.md#independent-polities).

## Open questions

- Should ruled aliens have factions of their own? Now they have ours.
- Home worlds of aliens are drawn like an Earth-like one of the player (273 to 302 K,
  0.8 to 1.2 g, 0.7 to 1.5 atm), so their needs are close to ours. Should there be
  stranger ones?
- Disease and contamination events from compatible life: how often, how bad?
