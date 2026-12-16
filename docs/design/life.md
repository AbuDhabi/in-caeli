# Alien life

How alien life is generated, discovered and handled. Goal from the
[sketch](../sketch.md): life exists but is not common; most bodies are dead;
the range goes from microbes to spacefaring civilizations; life is often hard
to recognize at first; biology and psychology stay plausible.

Code: generation in `internal/gen`, discovery and contact in `internal/sim`.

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

## Open questions

- Do alien species become playable populations inside the player's empire
  (with their own traits and factions)? Proposed: yes, later.
- Disease and contamination events from compatible life: how often, how bad?
