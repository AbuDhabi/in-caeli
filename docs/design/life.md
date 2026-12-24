# Alien life

How alien life is generated, discovered and handled. Goal from the
[sketch](../sketch.md): life exists but is not common; most bodies are dead;
the range goes from microbes to spacefaring civilizations; life is often hard
to recognize at first; biology and psychology stay plausible.

Code: generation in `internal/gen`, discovery and contact in `internal/sim`.

**Status:** built, except that the notes on life support and contact
follow the redesign ([roadmap M14](../roadmap.md#m14-redesign)).
Built: study gives research points,
and exploitation raises life support.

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
| 2 to 3 | Study (research bonus), protect (stability bonus with some factions), exploit (useful compounds), sterilize or terraform over (unrest with some factions) |
| 4 | Observe secretly, uplift (share technology), exploit, conquer, ignore |
| 5 | As level 4, plus first contact, trade, cultural exchange |
| 6 | Diplomacy, trade, war inside their system |
| 7 | Diplomacy, trade, war; they can do all of this to the player too, possibly with far better technology |

Diplomacy and alien AI are a later roadmap milestone; this table is the
target.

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
- Policies for confirmed life (level 2 and 3), set on F8:
  - Study: needs xenobiology and a colony there; 20 research points per
    day per level, whatever the colony's size; studied after 12 months.
  - Protect: +4 satisfaction for scientists and the clergy per protected
    biosphere (at most +12).
  - Exploit: needs a colony there; +5% life support output of that world's
    colonies per level, doubled for studied life with useful compounds; +4
    for industrialists and -4 for scientists and the clergy per exploited
    biosphere (at most 12). Gene drives double the bonus and remove the
    anger of scientists and the clergy.
  - Sterilize: needs atmospheric processors; destroys the biosphere at
    once; scientists lose 20 satisfaction, the clergy 15. Terraforming a world
    with native life kills it the same way once the world has changed
    enough ([terraforming.md](terraforming.md#native-life)).
- Alien symbionts (policy, after alien symbiosis): colonies on worlds with
  microbial life or more have 25% more births and 25% more life support
  output;
  the clergy's satisfaction target -15. Prebiotic chemistry and the home
  world's own life do not count, and the bonus ends if the life dies
  (decision, human).
- Xenopharmacology counts every biosphere ever studied, also one that has
  died since.
- Disease events from compatible life are not built (open question).

## Decisions (M9)

- Alien polities are **abstract**: territory (systems), population, a
  technology lead, psychology traits, a government form and stability, and
  simple growth and expansion rules. They do not run colonies, facilities
  or ships. Conflict (M10) gives them abstract fleets (see ships.md).
- Diplomacy is **minimal** in M9: first contact and an attitude label.
  Treaties and trade come later. Trade was to be barter in goods; without
  goods it needs a new idea (open, see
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
  limbs and main sense for the description. The government form follows
  the traits (bold and hierarchical: junta; hive-like: oligarchy;
  hierarchical: monarchy; long-term: technocracy; very xenophobic:
  theocracy; else republic).
- Technology lead in years: level 4 -500, 5 -100, 6 -20; level 7 from -9
  to +290 (log-uniform), so most interstellar powers are well ahead.
- Contact: a landed survey of a level 4 world finds them (they do not
  notice; level 5 and up notice the landing); level 5 and up are heard by
  radio within 25 ly per step of detection range of a player colony; level 6 and
  up are met when a player ship is in one of their systems; level 7 also
  when their territory is within 10 ly of a player colony.
- Attitude: a relation of -15 x xenophobia + 5 x sociality, minus 10 x
  expansion when their territory is within 20 ly of the player's, plus 15
  with narrative warfare; 20 and
  up friendly, -10 neutral, -30 wary, below hostile. The relation drifts
  toward that value each month. With xenosociology a new contact starts 20
  points above it.
- Alien AI (monthly): industrial and later civilizations grow 0.1% a
  month; interstellar ones claim the nearest free system within 20 ly
  every 30 years, halved per expansion point; stability walks randomly and
  a polity below 20 changes its form.
- Alien home worlds cannot be colonized. Seceded colonies become polities
  that run their colony on automatic construction with their own policy.

## Open questions

- Do alien species become playable populations inside the player's empire
  (with their own traits and factions)? Proposed: yes, later.
- Disease and contamination events from compatible life: how often, how bad?
