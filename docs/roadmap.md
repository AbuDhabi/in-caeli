# Roadmap

Detailed implementation plan. Work goes milestone by milestone, task by
task, in order, unless a task says it can run in parallel.

## How to use this document

- Each task is sized for one working session: one focused change, one
  commit. If a task turns out bigger, split it here first.
- Each task in a detailed milestone has **Done when** criteria. A task is
  done only when all of them hold and the checks in
  [AGENTS.md](../AGENTS.md#before-you-finish) pass.
- Mark a finished task by changing `[ ]` to `[x]` in the same commit that
  finishes it.
- Milestones M0 to M3 are detailed. Later milestones are outlines; detail
  them into tasks when the milestone before them is nearly done, using
  what was learned. Do not build ahead of the current milestone.
- When a task leaves out part of a design on purpose (to be built in a
  later milestone), mark the place in the code with a comment naming that
  milestone, for example `// TODO(M7): companion stars.`
- Design references: [architecture.md](architecture.md),
  [interface.md](interface.md), [settings.md](settings.md), and
  [design/](design/).

## Overview

| Milestone | Goal | Player can... |
|-----------|------|---------------|
| M0 Foundations | Skeleton: sim clock, screens, camera, text | watch a clock run |
| M1 Home system | Generated star system on rails with a map | explore a map of the home system |
| M2 Home world economy | Resources, industry, population, construction | grow the home world |
| M3 Research | Fields, focus, random breakthroughs | research technologies |
| M4 Save and setup | Save/load, new game screen, settings | keep a game, configure a new one |
| M5 In-system expansion | Ships, sublight travel, survey, colonies, logistics, light lag, FTL comms | colonize the home system |
| M6 Politics | Factions, government, influence, stability, loss | lose the game |
| M7 Galaxy and FTL travel | Galaxy generation, observation, galaxy map, warp travel | leave the home system |
| M8 Alien life | Biospheres, recognition, xenobiology | discover life |
| M9 Alien civilizations | Alien polities, contact, diplomacy, AI | meet aliens |
| M10 Conflict | Warships, abstract alien fleets, combat, invasion, blockades | fight |
| M11 Sketch revisions | Politics without influence over the government, ship class designer, terraforming | steer the government directly, design ships, reshape worlds |
| M12 Catastrophes and depth | Accidents, decadence, demography, disasters | fall apart in interesting ways |
| M13 Polish | Art, audio, balance, tutorial hints | enjoy it |
| M14 Redesign | Jobs instead of goods, yes-or-no facilities, orbital habitats, new modules, climate | run colonies by allocating people |
| M15 Politics rework | Loyalty, three factions, coups, contact by system, independence | hold an empire together |
| M16 Combat rework | Militia, armies and marines, range, missiles and munitions, boarding | raise armies and fight at a distance |
| M17 Patronage and civil wars | A fifth job for loyalty, rebels on a world, changing sides | keep the worlds in one hand |
| M18 Bombardment and aliens | Orbital bombardment, alien worlds, information, uplift | rule another species |
| M19 More factions | Seven factions that rise during the game, views on policies, a starting technology in each field | live with luddites |
| M20 Trade goods | Goods of one world raise the output of others, freighters | run trade routes |

**Cross-cutting rule: every management feature ships with its automation.**
When a task adds something the player must manage, the same milestone adds
its Manual, Advised and Automatic modes (see
[interface.md](interface.md#automation)).

## M0 Foundations

Goal: the program structure from [architecture.md](architecture.md), with a
running clock and an empty map screen.

- [x] **M0.1 Window.** `main.go` opens a window with Ebitengine.
  Done when: `go run .` shows a window titled "In Caeli".

- [x] **M0.2 Package skeleton.** Create `internal/sim` with a `World` struct
  holding the game time (`sim.Time`, int64 seconds) and a `Tick()` method
  that advances time by one hour. Add the physical constants table from
  [architecture.md](architecture.md#space-and-units) to `sim`. Create
  `internal/game` with the `ebiten.Game` implementation; move the code from
  `main.go` there so `main.go` only configures the window and calls
  `ebiten.RunGame`.
  Done when: `internal/sim` has no Ebitengine import; a test checks that 24
  ticks advance time by 86 400 s.

- [x] **M0.3 Calendar.** Add date conversion to `sim`: `Time` to
  year/month/day/hour with 30-day months and 360-day years, year 1 first;
  `Time.String()` returns `Y1 M01 D01 00:00`. Add daily and monthly
  boundary helpers (`IsDayStart`, `IsMonthStart`).
  Done when: table-driven tests cover the epoch, end of a month, end of a
  year, and a large time (year 500).

- [x] **M0.4 Speed control.** In `internal/game`, implement speeds 0 to 4 as
  in [architecture.md](architecture.md#speed-control). Keys: Space pauses
  and resumes, `1` to `4` set speed. Show the date and speed with
  `ebitenutil.DebugPrint` for now.
  Done when: the date runs at the documented rates; the function that
  decides how many ticks to run in a given `Update` (speed and update
  counter in, tick count out) is a plain function with a table-driven test
  covering all five speeds.

- [x] **M0.5 Text rendering.** Create `internal/ui` with a text helper:
  load Go Regular and Go Mono from `golang.org/x/image/font/gofont/goregular`
  and `.../gomono` with `text/v2` (this dependency is pre-approved in
  AGENTS.md), and draw a string at a position with a size and color.
  Replace `DebugPrint` for the date and speed.
  Done when: date and speed are drawn with the Go font; font sources load
  once at startup; `internal/ui` does not import `internal/game`.

- [x] **M0.6 Screen stack.** Add a `Screen` interface (`Update`, `Draw`) and
  a stack in `Game`. This interface is requested on purpose although it
  starts with one implementation: menus and maps follow in M2 and M4.
  Start with one screen: the system map (empty). Escape on the top screen
  does nothing yet.
  Done when: `Game.Update` and `Game.Draw` delegate to the top screen.

- [x] **M0.7 Camera.** Add a camera type with world center (`float64`
  meters) and zoom (meters per pixel). Functions: world to screen, screen to
  world, zoom at a screen point (keeps the world point under the cursor
  fixed). Mouse wheel zooms with logarithmic steps; right or middle drag and
  WASD/arrow keys pan.
  Done when: camera math is tested (round trip world→screen→world, zoom
  keeps the anchor point fixed); the system map draws a circle at the
  origin that zooms and pans.

- [x] **M0.8 Debug overlay.** F12 toggles an overlay with actual TPS, actual
  FPS, date, speed, camera center and zoom.
  Done when: the overlay toggles and shows all values.

## M1 Home system

Goal: a generated, plausible star system with planets and moons moving on
Keplerian orbits, shown on the system map. See
[design/galaxy.md](design/galaxy.md).

- [x] **M1.1 Orbits.** In `sim`, add `Orbit` (semi-major axis m,
  eccentricity, argument of periapsis rad, mean anomaly at epoch rad,
  parent gravitational parameter GM in m³/s²) with `Period()` and
  `Position(t)`. Solve Kepler's equation with Newton's method starting
  from E = M (at most 10 iterations, tolerance 1e-12).
  Done when: tests check Earth's period with `SolarGM` and `AU` (365.256
  days, relative tolerance 1e-4), positions at periapsis and apoapsis, a
  circular orbit returning to its start after one period, and convergence
  at eccentricity 0.95.

- [x] **M1.2 Bodies.** Add `Body` (ID, name, kind, mass kg, radius m,
  parent ID, orbit) and a slice of bodies in `World`. `World.BodyPosition(id,
  t)` adds the parent's position for moons (recursively).
  Done when: a test with a hand-made Sun–Earth–Moon system places the Moon
  384 400 km from Earth, within 1%.

- [x] **M1.3 Star generation.** In `internal/gen`, implement the star step
  ([design/galaxy.md](design/galaxy.md#stars)): stage, main-sequence class
  and mass, temperature, luminosity, radius, subclass, lifetime, age,
  metallicity, and the evolved-star and brown-dwarf values.
  Done when: a statistical test on 10 000 stars matches the stage shares
  and main-sequence class shares within tolerances (for example M share
  0.70 to 0.82 of main-sequence stars); a determinism test passes; a star of
  exactly 1.0 M☉ gives class G2, L = 1, T = 5772 K, R = 1 (relative
  tolerance 1e-6); for every generated main-sequence star, the class from
  its mass agrees with the class from its temperature.

- [x] **M1.4 Planet generation.** Implement the planets step: formation
  zones, count, giant anchor, placement with spacing, types, eccentricity
  and the no-crossing rule, per [design/galaxy.md](design/galaxy.md#planets).
  Then the planet details step (temperature, atmosphere, hydrosphere,
  habitability). Planets of evolved stars use the progenitor and the stage
  effects. Companion stars wait for M7 (mark with a `TODO(M7)` comment).
  Done when: over 1 000 systems, invariant tests hold: no two neighbor
  planets violate `a1(1+e1)·1.1 < a2(1-e2)`; all planets lie between the
  inner and outer limits; every gas giant except hot Jupiters lies at or
  beyond the frost line. A statistical test checks that 12 to 28% of G-star
  systems have a planet in the habitable zone (the design gives about 19%).
  A determinism test passes.

- [x] **M1.5 Moons and belts.** Generate moons inside the Hill sphere and
  asteroid and comet belts, per
  [design/galaxy.md](design/galaxy.md#moons-and-belts).
  Done when: invariant tests over 1 000 systems: every moon lies inside 1/3
  of its planet's Hill radius; no belt crosses a planet's orbit (periapsis
  to apoapsis).

- [x] **M1.6 Home system.** Generate system index 0 as the home system:
  force a G or K main-sequence star (age 3 to 8 Gyr), then force a home
  world into the habitable zone with the `earthlike` properties of
  `start.home` ([settings.md](settings.md#player-start)), biosphere level 3,
  per [design/galaxy.md](design/galaxy.md#home-system). Store the system in
  `World`. M7 replaces "index 0" with the galaxy-level choice.
  Done when: for 100 seeds the home world meets every `earthlike` criterion
  and the system still passes the M1.4 invariants.

- [ ] **M1.7 System map drawing.** Draw the star, orbits (ellipses as line
  segments), bodies (minimum pixel radius), labels without overlap. Colors
  per [interface.md](interface.md#visual-style).
  Done when: the label-overlap logic is a tested plain function; a human
  confirms the home system is visible, moves at speed 2 and higher, and
  moons appear when zoomed in.

- [x] **M1.8 Selection and details.** Click selects a body; the details
  panel (plain text for now) shows its name, type, mass, radius, orbit,
  temperature. Home key centers on the selection. F follows the selection.
  Done when: hit testing (screen point to body) is a tested function.

## M2 Home world economy

Goal: the home world has deposits, facilities, a stockpile, population, and
construction. See [design/economy.md](design/economy.md).

- [x] **M2.1 UI toolkit basics.** In `internal/ui`: panel, label, button,
  vertical list, tooltip. Immediate mode. Draw with `vector` and the text
  helper from M0.5.
  Done when: the details panel from M1.8 uses the toolkit; layout math has
  tests.

- [x] **M2.2 Screen frame.** Top bar, nav bar, details panel, event log
  area, per [interface.md](interface.md#screen-layout). Nav buttons and
  F-keys switch screens (empty placeholders for screens not built yet).
  Done when: the frame layout (panel rectangles for a given window size,
  including the narrow-window overlay case) is a tested function; every
  F-key from the interface table switches to its screen.

- [x] **M2.3 Resources and deposits.** Resource enum, the resources step
  of generation (deposits per body), and a stockpile type with add and take
  that never goes negative.
  Done when: tests show take never drives a stockpile below zero and
  reports the amount actually taken; deposit generation passes a
  determinism test; icy bodies get volatiles and metallic asteroids get
  metals in a statistical test.

- [x] **M2.4 Colonies and facilities.** Colony type, facility type table,
  and the home world's starting colony with a starting facility set.
  Done when: a new world has one colony on the home world with the
  starting facilities; a test checks the facility table has no duplicate
  IDs and every facility has inputs, outputs, workers and power defined.

- [x] **M2.5 Production step.** Daily production per the 4-step process in
  [design/economy.md](design/economy.md#colonies),
  including power balance.
  Done when: table-driven tests cover full supply, a short input (output
  scales down), a power shortfall (all output scales down), and no workers.

- [x] **M2.6 Population.** Pops, monthly growth, needs, food consumption.
  Done when: tests show growth with enough food, decline in famine, and
  population never below zero; a 100-year run of the home world with the
  default facilities ends with between 0.5 and 3 times the starting
  population (a slow test, skipped under `-short`).

- [x] **M2.7 Construction.** Construction queue and capacity; player
  commands (`sim.Command`) to add, remove and reorder items, applied at
  once also while paused.
  Done when: tests cover each command, including invalid ones (unknown
  facility, index out of range) being rejected with an error; an item
  completes after the expected number of days.

- [ ] **M2.8 Economy and colony screens.** Tables for stockpiles,
  production, facilities, queue (F3, F4).
  Done when: table sorting and filtering are tested plain functions; a
  human confirms the screens show the home colony's data.

- [x] **M2.9 Automation for construction.** Manual, Advised and Automatic
  modes and a priority policy.
  Done when: tests show Manual never adds items, Advised creates proposals
  only, and Automatic adds items that follow the policy's priorities.

- [x] **M2.10 Event log.** Event type with severity; events for shortages,
  finished construction, population milestones; auto-pause per event type
  with defaults by severity (see
  [interface.md](interface.md#time-and-alerts)).
  Done when: tests show events are recorded with their game time, and that
  an urgent event sets the pause flag while an info event does not.

Done when (milestone): a 50-year run at full automation keeps the home
world alive and growing (a slow test, skipped under `-short`), and the tick
benchmark stays within budget.

## M3 Research

Goal: research per [design/technology.md](design/technology.md).

- [x] **M3.1 Tech table and effects.** `Tech` struct, effect kinds, an
  initial table of about 10 technologies per field including the core
  chains.
  Done when: a test checks the table: unique IDs, every prerequisite
  exists, no prerequisite cycles, every prerequisite of a core technology
  is core, FTL travel requires FTL communication.

- [x] **M3.2 Research points and focus.** Points from colonies, focus
  weights, daily accumulation.
  Done when: tests show points split across fields in proportion to the
  weights, and all-zero weights split evenly.

- [x] **M3.3 Breakthrough draw.** Threshold, eligible pool, core first
  (lowest ID on ties), weighted draw with weight 0 treated as 1, tech luck
  settings.
  Done when: tests show a core technology is always taken when eligible;
  under `harsh` luck the order of non-core technologies differs across
  seeds; under `normal` luck every technology is eventually drawn.

- [x] **M3.4 Effects applied.** Unlocks and modifiers reach production,
  construction and facility lists.
  Done when: a test per effect kind shows the effect changes the targeted
  number or list after the technology is learned, and not before.

- [ ] **M3.5 Research screen.** Focus sliders, progress bars, sub-area
  counts, list of known technologies (F5).
  Done when: slider value mapping is a tested function; a human confirms
  the screen shows progress and known technologies.

- [x] **M3.6 Research automation.** Focus set by policy.
  Done when: tests show the Automatic mode sets focus weights that follow
  the policy, and Manual leaves them alone.

## M4 Save and setup

Goal: keep a game and configure a new one. Game setup keys for parts of
the game that do not exist yet (galaxy, life, aliens, politics) stay
`planned` in [settings.md](settings.md) until the milestone that builds
them.

- [x] **M4.1 Save and load.** `World` saved as gzip JSON with a top-level
  version and the RNG state (see
  [architecture.md](architecture.md#determinism)).
  Done when: a round-trip test shows "save, load, run N ticks" gives the
  same world as "run N ticks"; a save with another version fails with a
  clear error.

- [x] **M4.2 Save files.** Save folder, quick save (Ctrl+S), quick load
  (Ctrl+L, asks for confirmation), autosave every `saves.autosave_months`
  keeping `saves.autosave_keep` files, a list of saves with empire name,
  game date and file date.
  Done when: tests cover autosave rotation and the save list order (in a
  temporary folder).

- [x] **M4.3 Application settings.** `internal/settings`: the file format
  and loading rules from [settings.md](settings.md#file-format). Apply the
  display settings, the save settings and `controls.invert_zoom`.
  Done when: tests cover each loading rule (missing file, missing key,
  unknown key, out of range, bad JSON).

- [ ] **M4.4 Menus.** Main menu at start (new game, load game, settings,
  quit); game menu on Escape (resume, save, load, settings, main menu,
  quit).
  Done when: a human confirms the menus work.

- [ ] **M4.5 New game setup.** Seed (editable, with a random button),
  empire name, tech luck.
  Done when: a test shows the same seed and setup give the same world; a
  human confirms the screen.

- [ ] **M4.6 Load and settings screens.** Load screen with the save list
  and delete; settings screen for the application settings built in M4.3.
  Done when: a human confirms both screens.

## M5 In-system expansion

Goal: ships and colonies inside the home system, per
[design/ships.md](design/ships.md) and
[design/economy.md](design/economy.md). Maintenance, crew experience and
combat wait for later milestones (see the open questions in ships.md).

- [x] **M5.1 Components and classes.** Component table (drives, tanks,
  supplies, crew, sensors, cargo, colony module, relay), each unlocked from
  the start or by a technology; ship classes as component counts; derived
  numbers (mass, acceleration, delta-v, cargo, crew, cost, build work);
  starting classes.
  Done when: tests check the table (every technology-unlocked component
  matches an `UnlockComponent` effect) and the derived numbers of a class,
  including the rocket equation.

- [x] **M5.2 Shipyards and ships.** A colony with a shipyard builds ships
  from classes through its own queue; ships exist in `World` with a
  location (in orbit of a body), crew, supplies and propellant.
  Done when: tests show a ship is built after its work is done and its
  goods are paid, and not before.

- [x] **M5.3 Sublight travel.** Brachistochrone trips with a delta-v cap,
  aimed at where the target body will be at arrival (fixed-point
  iterations); position along the trip as a function of time; propellant
  use.
  Done when: tests check trip time and delta-v against the formulas in
  ships.md, the arrival point is within 0.1% of the trip length of the
  target's position at arrival, and a trip longer than the ship's supplies
  is refused.

- [x] **M5.4 Supplies and refueling.** Supplies run down away from
  colonies; ships at a colony with a spaceport refuel and resupply from
  its stock.
  Done when: tests cover use, refueling and running out.

- [x] **M5.5 Survey.** Survey level per body; the home world starts
  surveyed, the rest of the home system observed; deposits are hidden
  until an orbital survey; a ship with survey sensors in orbit raises the
  level over time.
  Done when: tests show deposits are hidden before and shown after a
  survey, and survey time follows the sensor numbers.

- [x] **M5.6 Colonization.** A colony ship founds a colony (settlement,
  habitat or outpost by body; later only colony modules found colonies, see
  ships.md) with its colonists and cargo; a construction
  ship adds facilities in place.
  Done when: tests show founding creates a colony of the right type with
  the ship's people and goods, and the ship is used up.

- [x] **M5.7 Freighters and logistics.** Cargo loading and unloading;
  automated logistics by policy (keep N days of food and goods per colony,
  send surplus to the capital).
  Done when: tests show a colony short of food gets food from the capital
  by freighter in Automatic mode, and nothing moves in Manual mode.

- [x] **M5.8 Light lag.** Commands with a delivery time from the light
  travel time; queued commands apply at their tick; the client shows remote
  ships and colonies as "last known" with the age of the information.
  Done when: tests show a command to a body at 5 AU applies after
  5 × 499 s rounded up to the next tick, and at once for the capital.

- [x] **M5.9 FTL relays.** Relay facility and relay component after the
  entanglement relay technology; colonies and ships with a relay get
  orders and report at once.
  Done when: tests show the delay is gone with a relay at both ends and
  stays with a relay at one end only.

- [ ] **M5.10 Fleets screen and ship automation.** Ships on the system map;
  fleets screen (F7) with ships, orders and classes; ship automation
  (survey ships survey the nearest unsurveyed body; freighters follow the
  logistics policy and bring colony surplus back to the capital).
  Done when: tests cover the automation choices; a human confirms the
  screen and the map.

## M6 Politics

Goal: politics per [design/politics.md](design/politics.md). Seceded
colonies become passive computer polities (polity AI comes in M9).

- [x] **M6.1 Factions and government.** Factions with size, power,
  satisfaction and cabal influence; demands computed from the world;
  government forms with coalition rules; named leaders with 2 or 3 traits;
  the starting society.
  Done when: tests show each faction's satisfaction follows its demand, and
  each form gives power to the factions it favors.

- [x] **M6.2 Stability and unrest.** Colony stability from satisfaction,
  living conditions and policing, with a breakdown; unrest stages
  (strikes, riots, insurgency, secession) and their effects on output.
  Done when: tests cover the breakdown sums and each stage's effect.

- [x] **M6.3 Influence and cabal actions.** Monthly influence income; sway,
  propaganda, back the leader, suppress, coup, reform.
  Done when: tests cover the income and each action's cost and effect.

- [x] **M6.4 Compliance.** The cabal's influence over the government
  decides whether orders are carried out; with low influence, orders are
  ignored and automation follows the government's preferences.
  Done when: tests show orders always apply at high influence, are
  sometimes ignored at low influence, and automation switches to the
  government's preferences.

- [x] **M6.5 Regime change.** Elections and succession by form, coups,
  revolutions; new governments start with less cabal influence.
  Done when: tests trigger each kind of change from its cause.

- [x] **M6.6 Secession and loss.** A colony in the secession stage long
  enough leaves for a new computer polity; the player loses with no
  population left; an end summary.
  Done when: tests show secession moves the colony out of the player's
  control, and the loss fires with the right summary.

- [ ] **M6.7 Politics screen and automation.** F6 screen with government,
  factions, stability breakdowns and actions; political automation spends
  influence by policy.
  Done when: tests cover the automation choices; a human confirms the
  screen.

## M7 Galaxy and FTL travel

Goal: a galaxy of star systems per [design/galaxy.md](design/galaxy.md),
and FTL travel per [design/ships.md](design/ships.md#ftl-travel). Alien
civilization hosts wait for M8.

- [x] **M7.1 Galaxy layout.** `World.Systems` with positions in
  light-years and a star summary from the star step; the four shapes; the
  density setting; at least 1 ly between systems; `galaxy.systems`,
  `galaxy.shape` and `galaxy.density` on the new game screen.
  Done when: tests show the median nearest-neighbor distance follows the
  density, no two systems are closer than 1 ly, and the same seed gives the
  same galaxy.

- [x] **M7.2 Home system and companions.** The galaxy-level pass picks the
  home system by the rules in galaxy.md; the companion step adds companion
  stars and limits planets around binaries.
  Done when: tests show the home system meets the rules (or is forced), and
  companion shares and separations follow galaxy.md.

- [x] **M7.3 Lazy systems.** Bodies belong to a system; a system's bodies
  are generated the first time a ship is sent there, and are the same
  whatever order systems are generated in.
  Done when: a test generates two systems in both orders and gets the same
  bodies, and a save round trip keeps generated systems.

- [x] **M7.4 Observation.** Systems are detected by apparent brightness
  from the player's colonies and ships; sensor technology raises the
  sensitivity; companions resolve by angular separation.
  Done when: tests cover detection at the starting sensitivity, after a
  sensor technology, and binary resolution by distance.

- [x] **M7.5 FTL travel.** Warp drive and warp fuel tank components; ships
  fly sublight to the warp limit, warp in a straight line at their FTL
  speed, and fly sublight to the target; fuel, supplies and course
  changes; ships in warp without a relay are out of contact; light lag
  between systems.
  Done when: tests cover the warp limit, trip legs and duration, fuel use,
  refused trips, course changes with and without a relay, and lag.

- [ ] **M7.6 Galaxy map.** F2 shows detected systems colored by class and
  sized by brightness, owned and visited systems, and ships in warp with
  course lines; selecting a system shows its summary; double click opens
  its system map. Fleets can send ships to other systems.
  Done when: a human confirms the screen.

- [x] **M7.7 Interstellar logistics.** Automatic logistics serves colonies
  in other systems with FTL freighters.
  Done when: a test colony in another system receives a delivery.

## M8 Alien life

Goal: biospheres up to level 3 per [design/life.md](design/life.md).
Sapient species and the galaxy-level placement of civilizations come in M9.

- [x] **M8.1 Life generation.** The life step: candidate bodies, the
  `life.abundance` setting (on the new game screen), levels 1 to 3 climbing
  with star age, ocean moons capped at 3; remote anomalies with abiotic
  false positives; biochemistry, body plans and a short description.
  Done when: statistical tests show the life chance per candidate follows
  the setting, complex life only around old G, K and early M stars, and a
  share of anomalies without life.

- [x] **M8.2 Recognizing life.** Biosphere knowledge per body: unknown,
  anomaly, possible biosphere, confirmed, studied; landed surveys; survey
  automation follows up anomalies; the details panel shows only knowledge.
  Done when: tests cover every transition, including a false positive
  turning out lifeless.

- [ ] **M8.3 Handling life.** Study (research), protect (faction
  satisfaction), exploit (biomass, faction reactions) and sterilize
  (faction anger) for confirmed biospheres; the F8 Species screen lists
  known life and offers the actions.
  Done when: tests cover each action's effect; a human confirms the screen.

## M9 Alien civilizations

Goal: sapient species per [design/life.md](design/life.md), as abstract
polities (see the decisions there). Diplomacy is minimal: first contact and
an attitude. Treaties, trade (barter) and technology from aliens come later.

- [x] **M9.1 Placement.** The galaxy-level pass picks host systems by the
  rules in life.md, with `life.civilizations` and `life.max_alien_level`
  on the new game screen; level 7 civilizations claim 1 to 5 nearby
  systems; per-system generation forces their home world.
  Done when: tests show hosts meet the rules, levels respect the cap, and
  a host system's home world carries the civilization.

- [x] **M9.2 Species and polities.** Each civilization is a species with a
  name, a description, psychology traits correlated with its ecology, and
  a technology lead; it is an abstract polity with territory, population,
  a government form and stability.
  Done when: tests cover trait ranges and correlations, and the lead's
  range per level.

- [x] **M9.3 Contact.** Pre-industrial worlds are found by surveys,
  industrial ones by radio with sensor technology, spacefaring ones when a
  ship visits, interstellar ones also when their territory nears the
  player's; contact sets an attitude (friendly to hostile) from traits and
  circumstances. Aliens' worlds cannot be colonized.
  Done when: tests cover each way of contact and the attitude rules.

- [x] **M9.4 Alien AI and seceded polities.** Monthly: population growth,
  expansion of interstellar civilizations by their expansion trait,
  stability and regime changes, attitude drift. Seceded colonies run on
  their own automation, apart from the player's policies.
  Done when: tests cover growth, expansion into free systems only, and a
  seceded colony following its own policy.

- [ ] **M9.5 Screens.** F8 lists known civilizations with what the player
  knows; the galaxy map shows known alien territory.
  Done when: a human confirms the screens.

## M10 Conflict

Goal: war with alien polities and seceded colonies, per the decisions in
[design/ships.md](design/ships.md#conflict).

- [x] **M10.1 Warships.** Weapon, armor and troop bay components unlocked
  by military technologies; ships have hit points and troops; Sentinel,
  Lancer and Legion starting classes; old saves migrate.
  Done when: tests cover class stats and the technology gate.

- [x] **M10.2 War and fleets.** Declare war and offer peace; AI war and
  peace; abstract alien fleets built from population, capped, and sent
  to player colonies in range.
  Done when: tests cover declaration, peace acceptance and fleet dispatch.

- [x] **M10.3 Combat and blockades.** Hourly Lanchester combat between
  fleets and player ships and defense installations; blockades cut
  logistics and stability; spaceports repair.
  Done when: tests cover battle outcomes and defenses shielding ships.

- [x] **M10.4 Invasion.** Garrisons, daily ground combat, capture of
  colonies by aliens and by the player.
  Done when: tests cover both directions and warships blocking a landing.

- [x] **M10.5 Defense automation.** Idle warships defend blockaded
  colonies; Advised proposes.
  Done when: tests cover both modes.

- [ ] **M10.6 Screens.** F8 war and peace buttons and war losses; F7
  defense automation and ship combat stats; enemy fleets on the system
  map and in body details.
  Done when: a human confirms the screens.

## M11 Sketch revisions (outline)

Changes from the human's later edits to [sketch.md](sketch.md). Settle the
open questions in the design docs first.

- [x] **M11.1 Politics rework.** Remove influence points, cabal influence,
  compliance, sway and the player's coup. Free actions with diminishing
  returns; faction loyalty drives support, coups, stability and output;
  leader candidates. See design/politics.md at `0783de8`. Replaced by M15.
  Done when: tests cover actions, fatigue, coups, loyalty output and
  automation, and old saves load.
- [ ] **M11.2 Politics screen.** F6 without the cabal: loyalty, coup risk,
  candidates, reforms, faction actions.
  Done when: a human confirms the screen.
- [x] **M11.3 Class design rules.** Add and retire classes; validation
  with unique names; suggested upgrades from known components; design
  automation (Advised proposes, Automatic adds). See
  [design/ships.md](design/ships.md#ship-design).
  Done when: tests cover adding, refusals, retiring and suggestions.
- [ ] **M11.4 Class designer screen.** F7 designer: start from a class or
  suggestion, component counts, name, derived numbers, save.
  Done when: a human confirms the screen.
- [x] **M11.5 Terraforming rules.** Terraformer facility, seven options,
  quick warming that fades, permanent long changes, recomputed
  temperature, water and habitability, native life terraformed over. See
  design/galaxy.md at `cfe0bbf`. Replaced by M14.7.
  Done when: tests cover each option's change and limits, fading, the
  needs of each option, and native life.
- [ ] **M11.6 Terraforming screen.** Pick the option on F4; body details
  show the changes.
  Done when: a human confirms the screen.

## M12 Catastrophes and depth

Dangerous facility accidents, decadence, demographic collapse, natural
disasters, knowledge decay. See
[design/politics.md](design/politics.md#catastrophes-and-decay).

- [x] **M12.1 Policies.** Safety regulation, pronatalism and artificial
  wombs as toggles with consequences.
  Done when: tests cover availability and each consequence.
- [x] **M12.2 Demographics.** Prosperity, falling fertility and decadence
  with their effects.
  Done when: tests show a prosperous colony's births fall below deaths,
  decadence rising and falling, and its effects.
- [x] **M12.3 Accidents and disasters.** Accident risk from dangerous
  technologies with three outcomes; impacts, flares and supervolcanoes;
  the disasters difficulty.
  Done when: tests cover each outcome, interception, flare shielding,
  the volcanic food cut and the difficulty factor.
- [x] **M12.4 Knowledge decay.** Forget the latest technology after years
  of low research.
  Done when: tests cover forgetting, its effects and relearning.
- [ ] **M12.5 Screens.** Policies on F6, society hints on F4, disasters on
  the new game screen.
  Done when: a human confirms the screens.

## M13 Polish

Sprites, sound, music, balance passes, contextual hints for new players,
performance work for large galaxies.

Decided (human): this round builds the planned settings that need no
assets, and a performance pass. Art stays vector shapes. Sound, music, key
bindings, new-player hints and other species wait.

- [x] **M13.1 Difficulty.** `difficulty.unrest` and `difficulty.aliens`.
  Done when: tests show both scale what they say.
- [x] **M13.2 Galaxy age and metallicity.** `galaxy.age`, `galaxy.metallicity`.
  Done when: tests show the star and planet shares shift.
- [x] **M13.3 Player start.** `start.home`, `start.government`,
  `start.system` (Sol).
  Done when: tests check each home quality's ranges, the starting form and
  the Sol system's bodies.
- [ ] **M13.4 Interface settings.** `ui.tooltip_delay_ms`, `ui.edge_scroll`,
  `ui.zoom_to_cursor`, `ui.autopause`, `controls.pan_speed`, on the settings
  screen.
  Done when: settings tests pass and a human confirms the behavior.
- [ ] **M13.5 Performance.** Profile a 2000-system galaxy over years of
  game time and fix the hot spots.
  Done when: a benchmark shows the gain and a human confirms the game runs
  smoothly at top speed.
  Measured: the simulation is cheap (a game year of a fresh 2000-system
  galaxy in 2 ms; a month of a 41-year save in 3 ms). The galaxy map drew
  2000 systems at 11 FPS: text between vector fills broke batching, and
  antialiased vector circles cost about 4 ms per 1000. Labels now draw
  after the shapes, and stars and rings are cached tinted sprites: 60 FPS
  at top speed.
- [ ] **M13.6 Music.** Requested by the human ahead of the other audio:
  one endless synthesized space-ambient piece in the menus and in game,
  with `audio.master` and `audio.music` on the settings screen. See
  [architecture.md](architecture.md#audio).
  Done when: synthesis and settings tests pass and a human confirms the
  music plays and sounds right.

## M14 Redesign

Goal: the human's redesign of the economy, terraforming, ships and
technology ([human_design/](human_design/)), as specified in
[economy.md](design/economy.md), [terraforming.md](design/terraforming.md),
[ships.md](design/ships.md), [technology.md](design/technology.md),
[tech-list.md](tech-list.md) and [interface.md](interface.md#economy-screen-f4).
Politics (now M15) and combat wait for the human's rework; here they only
follow the new economy.

Decided (human): output grows with the square root of workers and each
colony builds with its own industry; no light lag, only contact or none; the
list of 11 facilities is complete; saves need not work across versions.

Rules for this milestone:

- Work on one branch, `redesign`, merged when M14.10 is done: between M14.3
  and M14.9 the game builds and passes its tests but is not balanced and
  some screens are bare.
- Delete what a task replaces in the same task, tests included. Do not keep
  old and new side by side.
- Every task updates the documents where it finds them wrong, and removes
  "not built yet" from the parts it builds.
- Before M14.1, the human confirms the "Assumptions to confirm" in the
  design documents and the effects in tech-list.md.

- [x] **M14.1 Saves without migrations.** Raise `SaveVersion`, refuse other
  versions with a clear message on the load screen, delete the migration
  functions and the flags in `World` that serve only them.
  Done when: a round-trip test passes and a test shows an old version is
  refused.
- [x] **M14.2 Climate and richness.** One climate function in `sim` for
  temperature, albedo, radiation and habitability, used by `gen` and the
  daily step; richness per body instead of deposits; health strain;
  population limits; home worlds in their new ranges.
  Done when: table tests give the values of the examples in terraforming.md
  within 1 K and 1 point, generation statistics still pass, and every home
  quality lands in its range over 200 seeds.
- [x] **M14.3 Jobs.** The four jobs with targets, actual shares and labor
  movement; needs, industry and research points; population growth and
  decadence from them; allocation automation. Removes goods, stockpiles,
  production, power, staffing, logistics, freighters, cargo and mines, with
  their screens reduced to plain numbers. Until M14.4 and M14.5, old
  facilities that remain and ships cost points at a flat rate per tonne.
  Done when: tests cover each need below and above 1, the square root, the
  speed of movement by government and stability, open-space habitats at 0,
  and an automatic home world that stays stable for 100 years.
- [x] **M14.4 Facilities and projects.** The 11 facilities as yes or no,
  one project queue per colony for facilities and ships,
  construction automation, tearing down.
  Done when: tests cover the queue's order and carry-over, prices by area,
  the automation's order and what it never builds.
- [x] **M14.5 Ship modules and fuel.** The 46 modules, hulls and automation
  by size, prices in points, new starting classes, designer rules, free
  fuel and supplies at colonies, helium-3 only from giants, fuel scoops,
  repairs. Removes the old components.
  Done when: tests check every module against the table in ships.md, all
  starting classes are valid with the delta-v given there, and a warp scout
  refuels at a giant and comes home.
  Added later (human): the waste recycling module, which feeds people aboard
  without supplies.
- [x] **M14.6 Habitats and construction ships.** Several colonies per body,
  the six habitat types, building by shipyard, by construction ship and in
  belts, moving people at a body, von Neumann copies in points. A colony is
  found by its ID, never by its body.
  Done when: tests cover each place and price, half richness, a helium-3
  supply from a giant's habitat, and an empty habitat filled from below.
- [x] **M14.7 Terraforming.** Atmospheric processor targets and effort,
  magnetic field generator, comets and asteroids by tug with their
  automation, native life. Removes the old options.
  Done when: tests take Mars through the steps of the table in
  terraforming.md, cover leaking air, a field that fails, and life that dies.
- [x] **M14.8 Contact.** Contact or none for ships and colonies, refusal of
  orders, last known state, relay chains and ranges, behavior out of
  contact. Removes `lag.go` and pending orders.
  Done when: tests cover a chain of relay ships, a lost link, a colony that
  builds its own relay, and commands refused.
- [x] **M14.9 Technology.** Lines with new starts and cores, focus switch,
  thresholds, all effects of tech-list.md; politics, disasters, uprisings,
  life and defense follow the new economy.
  Done when: a test checks the effects table against tech-list.md, every
  module, facility and habitat has exactly one source, tests cover the
  focus shares and each changed rule in politics.md, and the end of
  all lines comes after 400 to 500 years on average over 12 automatic games.
- [x] **M14.10 Screens.** F3, F4, F5, F7 and F9 as specified, body details,
  galaxy list, new game and load screens; icons of removed things deleted.
  Done when: layout tests pass and a human confirms the screens.
- [ ] **M14.11 Balance.** Measured and tuned; waits for a human to play a
  game. Automatic games over 900 years on several seeds, and games with a
  scripted player who founds colonies: population, decadence, stability,
  factions in power, coups, independence, technology dates. The results are in
  [economy.md](design/economy.md#the-home-world-over-centuries),
  [politics.md](design/politics.md#measured) and
  [technology.md](design/technology.md#breakthroughs).
  Changed: missing indulgences and life support lower decadence five times
  slower; coups against a stable government succeed more often; the Mason has
  stores for 20 years. Added later (human): the people obey the job targets
  only as far as the world is stable, see
  [economy.md](design/economy.md#allocation), and colonies on worlds without
  habitability have to build
  living space, which became
  [infrastructure](design/economy.md#infrastructure): the industry that projects
  leave over builds it, it decays, and it raises output on habitable worlds. Decided (human): the Mason stays at 2 points a day, and
  the decline of the home world stays.
  Done when: the results are written into the design documents and a human
  has played a game.

## M15 Politics rework

Goal: the human's politics ([human_design/politics.md](human_design/politics.md)),
as specified in [politics.md](design/politics.md),
[ships.md](design/ships.md#contact), [economy.md](design/economy.md#allocation)
and [interface.md](interface.md#politics-screen-f6).

Decided (human): nothing of the old politics stays that the human text does
not name (interest groups, government forms, leaders, elections, revolutions,
propaganda, suppression, reforms); each world is limited by its own faction in
power; policies stay, cost stability or loyalty, and the capital's faction
forbids some; stability and loyalty show as words only.

Rules for this milestone:

- Work on one branch, merged when M15.7 is done.
- Delete what a task replaces in the same task, tests included.
- Every task removes "not built yet" and "until M15" from the documents where
  it builds the part.
- Before M15.1, the human confirms the "Assumptions to confirm" in politics.md.

- [x] **M15.1 Factions in power and stability.** Remove interest groups, forms,
  leaders, actions, reforms, regime changes and the old politics automation
  (`politics.go`, `actions.go`, `regime.go`, `politicsauto.go`), the output
  lost to disloyal groups, and secession from low stability. A faction in
  power per colony and per polity; its limits on targets in every allocation
  mode; the speed of changing jobs by faction; stability from living
  conditions with the new stages; `start.faction` on the new game screen
  instead of the form. Policies keep only their effects on the economy
  for now. F6 shrinks to policies and a plain list of worlds. `SaveVersion` 11.
  Done when: tests cover each limit with targets below and above it, a need
  that moves past a target, both needs not fitting under populists, automatic
  allocation under each faction, and the stability of an automatic home world
  under each faction (about 80 under populists and moralists and 60 under
  militarists, without fortifications).
- [x] **M15.2 Loyalty.** Loyalty per world with all its parts, the share of
  natives, the words, the capital as reference, also after it moved.
  Done when: table tests give the examples in politics.md within 1 point,
  and tests cover natives with births, arrivals and deaths, a garrison that
  comes and goes, and a capital that falls.
- [x] **M15.3 Coups.** Chance, pretender, success, the loss of stability that
  fades, the pause of ten years, a coup in the capital.
  Done when: tests cover the chance at stability 85, 50 and 0, the weights of
  the pretenders, success and failure, the new limits after a coup, and the
  loyalty of a colony before and after a coup in the capital.
- [x] **M15.4 Contact by system and secession.** One relay links a system for
  everything in it; pieces of the network; secession of colonies cut off at the
  monthly step, one polity per piece, unknown to the player until contact is
  back; polities with several worlds under automation; the construction
  automation builds one relay per system; automated ships stay where their
  relay is the last one.
  Done when: tests cover a system linked by a ship only, a gap shorter than a
  month, a relay lost to riots, two systems that split off together, an empty
  colony that stays, a ship without a relay in a linked system, and the event
  when contact is back.
- [x] **M15.5 Independence and return.** Demands with grant and deny, the
  time limit, declarations that others join, war; polities that lost contact
  ask to rejoin; politics automation in three modes.
  Done when: tests cover each answer and none, a rebellion of two worlds, a
  world retaken by force, the chance to rejoin by years and strength, and each
  automation mode.
- [x] **M15.6 Policies and technologies.** Prices in stability and loyalty,
  forbidden policies, the new effects of policies and technologies,
  biospheres, bombardment and scuttling; tech-list.md and its test follow.
  Done when: a test compares the policy table with politics.md, tests cover
  each changed technology and a policy switched off by a coup in the capital,
  and no interest group is left in code or documents.
- [x] **M15.7 Screens.** F6 as specified, words and causes on F3, F4 and F6, the
  limits on the sliders of F4, polities that left on F8, confirmations before
  a relay is given up, events that pause.
  Done when: layout tests pass, a test shows that no screen text or event
  contains a number for stability or loyalty, and a human confirms the screens.

## M16 Combat rework

Goal: the armed forces and battles of
[human_design/combat.md](human_design/combat.md), as specified in
[design/ships.md](design/ships.md#conflict).

- [x] **M16.1 Armed forces.** Militia, armies and marine battalions: mobilize,
  demobilize, carry, land and storm; which habitats take armies; losses of each
  kind; the Goliath army transport; alien invasion fleets.
  Done when: tests cover each limit on mobilizing and carrying, units with
  losses, several ships that land together, and which polities bring armies.
- [x] **M16.2 Battles.** Range, distance, hits and misses, missiles that fly with
  the best drive known, interception against missiles only, the munitions
  factory and its place in construction and defense automation, boarding.
  Old saves arm their ships from their classes.
  Done when: tests cover the hit chances, jamming and interception, a battle
  that closes in, missiles that run out and are restocked, and boarding by both
  sides.
- [x] **M16.3 Training.** Time to train armies and marines, reservists who train
  faster and get fewer, those in training sent home first.
  Done when: tests cover each time, a unit made of reservists and recruits, and
  what a conquest and scrapping a ship do to them.
- [x] **M16.5 Robots.** Robot armies and marines: projects from swarm robotics that
  take no people, and need no supplies aboard ships.
  Done when: tests cover building, carrying, hunger, fighting and civil wars.
- [x] **M16.6 Prize crews.** Troop bays for boarding, damage by it, marines who stay
  on a captured ship as its crew, and the orders and automation that send them
  back.
  Done when: tests cover who boards, the damage, the crew under fire, each order,
  automation and a colony that gives a crew.
- [ ] **M16.4 Screens and balance.** The forces on F4, robot armies, soldiers on F7, ranges,
  missiles and the distance of a battle in the details; built and tested, waits
  for a human to look at them and to fight a war.

## M17 Patronage and civil wars

Goal: the additions to [human_design/politics.md](human_design/politics.md) and
[human_design/economy.md](human_design/economy.md), as specified in
[design/politics.md](design/politics.md#civil-wars) and
[design/economy.md](design/economy.md#patronage).

- [x] **M17.1 Patronage.** The fifth job, its part of loyalty, automatic
  allocation, F3 and F4.
  Done when: tests cover the loyalty by share and richness, the capital, and what
  automation pays.
- [x] **M17.2 Civil wars.** Where soldiers were trained, the chance, who joins,
  the daily fighting, both ends, changing sides.
  Done when: tests cover each part of the chance, units that are split and
  rounded, soldiers from elsewhere at the colony and in orbit, the capital and
  the last world lost, and the price of changing sides.
- [x] **M17.3 Patronage in the capital.** It raises stability there, also in
  automatic allocation.
  Done when: tests cover the stability by share, that decadence does not rise,
  and what automation pays.
  Replaced by M17.5: patronage there buys loyalty, as elsewhere.
- [ ] **M17.4 Screens and balance.** Built and tested; waits for a human to look
  at the screens and to live through a civil war.
- [x] **M17.5 Central government.** Its own faction and coups, a capital whose local
  government can be disloyal and leave, as specified in
  [design/politics.md](design/politics.md#central-government). Old saves give it
  the capital's faction.
  Done when: tests cover both kinds of coup and their loyalty, each part of the
  capital's loyalty, a capital that leaves, the last world that cannot, and an
  old save.
- [x] **M17.6 Expected patronage.** The share that a local government takes for
  granted, loyalty lost below it, its effect on coups, what automation pays.
  Done when: tests cover the loyalty at, above and below that share, both effects
  on coups, and automatic allocation.

## M18 Bombardment and aliens

Goal: orbital bombardment from [human_design/combat.md](human_design/combat.md)
and all of [human_design/aliens.md](human_design/aliens.md), as specified in
[design/ships.md](design/ships.md#orbital-bombardment) and
[design/life.md](design/life.md#handling-alien-life).

- [x] **M18.1 Alien worlds.** A colony in each system that aliens hold, the
  population limit, conquest, species that can be ruled and those that cannot,
  two species on a world, what traits change. Old saves get the colonies on
  loading.
  Done when: tests cover the colonies, the limit, both ends of a conquest, a mixed
  world and an old save.
- [x] **M18.2 Bombardment.** The share of a world or habitat, living space and
  its repair, defense lasers of enemies, aliens that bombard, kinetic bombardment.
  Done when: tests cover a world and a habitat, a destroyed habitat, both sides.
- [x] **M18.3 Information and uplift.** Detection, what teaches us about a
  species, who makes agreements, what limits a species, uplift.
  Done when: tests cover each source, both kinds without diplomacy, and an uplift
  from start to end.
- [x] **M18.4 Alien warships.** Designs from the module table, fleets at home in
  peace, the limit on fleets.
  Done when: tests check the designs by the rules for ours and the number of
  fleets.
- [ ] **M18.5 Screens and balance.** F8, F7 and the details are built and tested;
  they wait for a human to look at them, to fight aliens and to uplift some.

## M19 More factions

Goal: the seven new factions of
[human_design/politics.md](human_design/politics.md) and the starting technologies
of [human_design/technology.md](human_design/technology.md), as specified in
[design/politics.md](design/politics.md#factions) and
[design/technology.md](design/technology.md#known-at-the-start).

- [x] **M19.1 Factions.** What makes each rise, its limits on targets, its weight in
  coups and civil wars, what it wants and rejects, and what that does to loyalty.
  Done when: tests cover each reason to rise, the limits for every target, each
  part of loyalty and each weight.
- [x] **M19.2 Starting technologies.** One in each field, never forgotten.
  Done when: tests check the lines, that every module and facility comes from one
  technology, and an old save.
- [ ] **M19.3 Screens and balance.** The faction list on F6, the tooltips and two
  icons on F5 are built; they wait for a human to look at them. Decided (human): a home
  world under hedonists or luddites may forget nearly everything, see
  [design/politics.md](design/politics.md#under-hedonists-and-luddites).

## M20 Trade goods

Goal: the trade goods of [human_design/economy.md](human_design/economy.md) and the
cargo hold of [human_design/ships.md](human_design/ships.md), as specified in
[design/economy.md](design/economy.md#trade-goods) and
[design/ships.md](design/ships.md#cargo).

- [x] **M20.1 Goods and cargo.** What worlds make, store and use, the cargo hold, a
  freighter among the starting classes, orders to load and unload. Old saves get the
  class and automatic trade.
  Done when: tests cover output, use, both stores, both orders and an old save.
- [x] **M20.2 Trade automation.** Automatic, advised and manual freighters.
  Done when: tests cover the choice of worlds, each reason to stay, and all modes.
- [x] **M20.4 Exchange on one world.** Two colonies of ours on one world, of humans and
  of another species, exchange goods without freighters.
  Done when: tests cover who takes part, how much moves, and what stays for export.
- [ ] **M20.3 Screens and balance.** F4, F7, F9, the details and the designer show
  goods; they wait for a human to look at them and to run some freighters.

## M21 Ship orders

Goal: the ship selection and orders of
[human_design/interface.md](human_design/interface.md), as specified in
[interface.md](interface.md#fleets-screen-f7) and
[design/ships.md](design/ships.md#orders-for-a-ship).

- [x] **M21.1 Orders.** What to do on arrival, cancelling, refuelling at the nearest
  refinery or giant, for single ships and fleets.
  Done when: tests cover each order for the arrival, a refused and a failed one,
  cancelling before and after leaving, and a fleet that turns back.
- [x] **M21.2 F7 and maps.** The columns for orders here and elsewhere, picking by
  double click, Shift on the system map, the number of selected ships on the button.
  Done when: tests pick destinations on both maps and give and cancel an order.
- [x] **M21.3 Ships on the galaxy map.** A mark for the ships in each system, selected
  by click, box and Shift.
  Done when: tests select ships in orbit and in warp, and count them on the button.
- [x] **M21.5 Filters of the galaxy list.** Survey, habitability that can be improved or
  not, richness, colonies.
  Done when: tests cover each choice, and which worlds can be improved.
- [ ] **M21.4 Screens.** They wait for a human to look at them.

## M22 Terraformers

Goal: the terraformer module of [human_design/ships.md](human_design/ships.md) and
[human_design/terraforming.md](human_design/terraforming.md), as specified in
[design/ships.md](design/ships.md#terraformers) and
[design/terraforming.md](design/terraforming.md#deployed-terraformers).

- [x] **M22.1 Module and deployment.** The module, deploying in orbit or on arrival, the
  processor without people, and a colony ship that makes it a proper colony.
  Done when: tests cover where it can deploy, its speed, a stranded crew, that nobody
  can settle there, what the colony keeps, and the warning of the designer.
- [ ] **M22.2 Screens and balance.** The buttons on F7, F4 and F2 and the price and
  mass of the module wait for a human to look at them.

## M23 Subject species

Goal: aliens in our polity as crews, colonists and soldiers, with their own idea of
what is habitable, after [human_design/aliens.md](human_design/aliens.md) and as
specified in [design/life.md](design/life.md#subject-species).

- [x] **M23.1 People of other species.** The species of crews, colonists, passengers
  and soldiers; colonies that they found or join; resettlement; their strength;
  their needs in habitability, health and terraforming.
  Done when: tests cover who can join which colony, empty colonies, liners, mixed
  forces, demobilizing, and habitability and targets for both species.
- [ ] **M23.2 Screens and balance.** The lines on the sidebar, F4, F7 and F8 and the
  numbers of the traits wait for a human to look at them.
- [x] **M23.3 Enemies on one world.** Colonies of ours and of a polity at war with us on
  the same world fight on the ground at once, militia included, until one falls.
  Done when: tests cover both outcomes, peace, soldiers who land there, habitats, people
  who cannot be ruled, and the texts.

## M24 Halos

Goal: the halos of [human_design/interface.md](human_design/interface.md), as specified
in [interface.md](interface.md#galaxy-map).

- [x] **M24.1 Halos on both maps.** Rings by whose colonies are there.
  Done when: tests cover each kind, unknown polities, and several at one place.
- [ ] **M24.2 Screens.** The colors and widths wait for a human to look at them.

## M25 Rules of engagement

Goal: the settings for bombardment and troop drops of
[human_design/combat.md](human_design/combat.md), as specified in
[design/ships.md](design/ships.md#orbital-bombardment).

- [x] **M25.1 Bombardment and troop drops.** Ships bombard nothing, military targets or
  everything; troops land by themselves or on order, also on arrival. Old saves
  keep their orders to bombard.
  Done when: tests cover what each setting hits, when it stops, its price, both ways
  to land, and an old save.
- [ ] **M25.2 Screens and balance.** The buttons on F7 and the tenth of the harm and
  price wait for a human to look at them.

## M26 Colonization by itself

Goal: the per-ship switch of [human_design/automation.md](human_design/automation.md), as
specified in [design/ships.md](design/ships.md#automatic-colonization).

- [x] **M26.1 Automatic colonization.** Colony ships found colonies by themselves on the
  most habitable world in their system or anywhere they can get to, if told to.
  Done when: tests cover the choice of the world for both modes, what keeps a ship
  from going, and an empty ship.
- [ ] **M26.2 Screens.** The buttons on F7 wait for a human to look at them.

## M27 Tankers

Goal: the refueling module of [human_design/ships.md](human_design/ships.md), as
specified in [design/ships.md](design/ships.md#tankers).

- [x] **M27.1 Refueling module.** Ships that fill the tanks of others, on order or on
  arrival.
  Done when: tests cover what the tanker keeps, sharing, who gets fuel, and the
  order for the arrival.
- [ ] **M27.2 Screens and balance.** The buttons on F7 and the module's mass, crew and
  price wait for a human to look at them.
