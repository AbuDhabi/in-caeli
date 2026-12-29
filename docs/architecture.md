# Architecture

Technical architecture of In Caeli. This document records decisions. When
code and this document disagree, fix one of them in the same change.

Game design lives in [design/](design/). Build and test instructions live in
[building.md](building.md) and [testing.md](testing.md).

## Overview

In Caeli is a single-player, single-binary Go program built on Ebitengine v2.
It has two halves with a hard boundary between them:

- **Simulation** (`internal/sim`, `internal/gen`): the game world and its
  rules. Pure Go. Never imports Ebitengine. Fully deterministic.
- **Client** (`internal/game`, `internal/ui`): window, input, rendering and
  user interface. Reads simulation state and sends commands to it. Owns no
  game rules.

```
main.go              entry point: window setup, ebiten.RunGame
internal/sim/        world state, tick loop, commands, save/load
internal/gen/        procedural generation (galaxy, systems, life)
internal/game/       ebiten.Game: screens, camera, rendering
internal/ui/         small immediate-mode widget toolkit
internal/settings/   application settings: load, save, defaults
assets/              embedded fonts, images, audio
docs/                documentation
```

Create a package only when the roadmap task that needs it starts. Do not
create empty packages ahead of time. Subpackages of `internal/sim` (for
example `internal/sim/politics`) are fine when a domain grows past a few
files, but they must not import each other in cycles; shared types go in
`internal/sim`.

Dependency direction (an arrow means "may import"):

```
main -> game -> ui
main -> settings
game -> sim, gen, settings
gen  -> sim
sim  -> (standard library only)
```

`sim` and `gen` must not import `game`, `ui`, `settings` or Ebitengine.

## Simulation

### State

All game state lives in one `sim.World` value. Everything the game needs to
continue from a save is reachable from `World`. No package-level mutable
variables in `sim` or `gen`.

Entities are plain structs stored in slices, referenced by typed integer IDs
(`type BodyID int32`), not by pointers. IDs never get reused within one game.
This keeps save files simple and avoids dangling pointers.

### Time

- Game time is an `int64` count of seconds since the game start epoch
  (`sim.Time`). Do not use `time.Time` or `time.Duration` in the simulation.
- The simulation advances in fixed **ticks of one game hour** (3600 s).
- Slow subsystems run on boundaries, not every tick:
  - every tick: ship movement, combat, events with hour precision
  - daily (every 24 ticks): jobs' output, terraforming, projects, research
    progress
  - monthly (every 30 days): job allocation, population growth, politics
- Calendar: 30-day months, 360-day years, for simple arithmetic. The year
  count starts at 1. The one display format is `Time.String()`:
  `Y1 M01 D01 00:00`.

### Speed control

The client controls speed by choosing how many ticks to run per `Update`
call (Ebitengine calls `Update` 60 times per second):

| Speed  | Ticks per Update | Game time per real second |
|--------|------------------|---------------------------|
| Pause  | 0                | 0                         |
| 1      | 1 every 15th     | 4 hours                   |
| 2      | 1                | 2.5 days                  |
| 3      | 6                | 15 days                   |
| 4      | 24               | 60 days                   |

Events can auto-pause the game (see [interface.md](interface.md)). If a frame
cannot finish its ticks in time, run fewer ticks; never skip ticks inside
the simulation.

### Determinism

The same seed and the same command sequence must produce the same world,
bit for bit, on the same platform. Rules:

- Randomness comes only from `*rand.Rand` (`math/rand/v2`, PCG source)
  values derived from the game seed. Never use the global `rand` functions.
- Generation derives a separate stream per object and per step:
  `rand.New(rand.NewPCG(galaxySeed, uint64(systemIndex)<<8 | uint64(step)))`,
  where `step` is a small constant per pipeline step (star, planets, life,
  and so on; see [design/galaxy.md](design/galaxy.md#pipeline)). A star
  system generates the same way no matter when or in what order it is
  generated, and the cheap star step can run for every system without
  generating planets. This allows lazy generation of systems the player has
  not visited.
- Decisions that need the whole galaxy (home system, alien civilization
  hosts) run in one galaxy-level pass at game start, using only the galaxy
  layout and the star step. Their results are inputs to per-system
  generation.
- The running simulation keeps one RNG in `World`. Keep the `*rand.PCG`
  source itself in `World` next to the `*rand.Rand` that wraps it:
  `encoding/json` saves a `*rand.Rand` as `{}` and loses its state. Save the
  source with `PCG.MarshalBinary` into a `[]byte` field and restore it with
  `UnmarshalBinary`. A save round-trip test must cover this.
- Never iterate over a map where order affects the result. Use slices, or
  sort the keys first.
- No wall-clock time (`time.Now`) and no goroutines inside a tick.

### Commands

The client never writes to `World` directly. Player actions become command
values (`sim.Command`, one struct type per action) passed to
`World.Apply(cmd)`. This gives one place for validation and makes replay
testing possible.

- `sim.Command` is an interface with an unexported `apply` method; each
  action is a struct that implements it (`AddBuildItem`, `RemoveBuildItem`,
  and so on).
- A command is validated and applied **at once**, also while the game is
  paused, so the UI shows its effect immediately.
- A command to a ship or colony out of contact is refused with an error (see
  [design/ships.md](design/ships.md#contact)). There is no light lag and no
  queue of orders under way. `sim/contact.go` finds out at the end of every
  tick what is in contact. `Silent` on a ship or colony out of contact holds
  a copy of its last known state, which the client shows (`KnownShip`,
  `KnownColony`), and the news that waits.
- Replays record each command with the game time at which it was given.

Read access from the client is direct (the client may read `World` fields)
because the simulation and the client run on the same goroutine.

### Space and units

- SI units everywhere in the simulation: meters, seconds, kilograms, watts.
  Document the unit next to every physical field: `Radius float64 // m`.
- Each star system has its own 2D coordinate frame in meters, origin at the
  system barycenter. `float64` keeps sub-meter precision out to about
  4.5e15 m (about 30 000 AU), which covers any planetary system and wide
  binary companions.
- The galaxy has a separate 2D frame in light-years. The game is 2D; the
  galaxy is a thin disk, so the third axis is ignored. Ships between systems
  have positions in this frame (see [design/ships.md](design/ships.md#ftl-travel)).
- Generation formulas in `gen` work in solar and planetary units (M☉, L☉,
  R☉, AU, M⊕) because the design documents state them that way. `gen`
  converts to SI when it creates `sim` values. Use these constants (put them
  in `sim`, with these names):

  | Constant | Value | Unit |
  |----------|-------|------|
  | `AU` | 1.495978707e11 | m |
  | `LightYear` | 9.4607304725808e15 | m |
  | `SpeedOfLight` | 299792458 | m/s |
  | `G` | 6.67430e-11 | m³/(kg·s²) |
  | `SolarMass` | 1.98847e30 | kg |
  | `SolarGM` | 1.32712440018e20 | m³/s² |
  | `SolarRadius` | 6.957e8 | m |
  | `SolarLuminosity` | 3.828e26 | W |
  | `EarthMass` | 5.9722e24 | kg |
  | `EarthRadius` | 6.371e6 | m |
  | `StandardAtmosphere` | 101325 | Pa |
  | `JulianYear` | 3.15576e7 | s (for star ages; the calendar year is 360 days) |

  For a star's gravitational parameter use `SolarGM * massInSolarMasses`
  rather than `G * massInKg`: GM is known far more precisely than G.
- Orbits are Keplerian and **on rails**: a body's position is a pure function
  of time (`Orbit.Position(t)`), computed analytically, with no numerical
  integration. Moons orbit their parent planet. Perturbations are not
  simulated.
- Ships move with simple constant-acceleration trajectories inside a system
  (see [design/ships.md](design/ships.md)). They do not follow gravity.
- Convert to `float32` and to screen pixels only in the client, through the
  camera.

### Save files

- Format: `{"version": <SaveVersion>, "rng": <PCG state>, "world": <World>}` encoded
  with `encoding/json`, compressed with `compress/gzip`
  (`sim.World.Save`, `sim.Load`). JSON keeps saves debuggable; gzip keeps
  them small.
- Every save has a top-level `"version"` integer (`sim.SaveVersion`). Bump it on any
  incompatible change. Saves need not work across versions (sketch): a save
  of another version is refused with a clear error message, the load screen
  shows it as such, and there are no migration functions.
  Never silently load a mismatched save.
- Location: `<os.UserConfigDir()>/in-caeli/saves/`, one `<name>.sav` file
  per save: `quicksave`, `autosave-Y0004-M01` (named by game date; the
  oldest by file time beyond `saves.autosave_keep` are deleted), and `save-Y0004-M01-D15`
  from the game menu. A save is written to a `.tmp` file and renamed, so a
  failed save never destroys the previous one.
- Lazily generated systems that the player has not interacted with are not
  saved; they regenerate from the seed.
  The galaxy list (positions and star summaries) is saved. A system's
  bodies are generated when a ship is first sent there (`sim.GenerateSystem`,
  which `gen` sets, since `sim` cannot import `gen`) and are saved from then on.

## Client

### Game loop

`internal/game.Game` implements `ebiten.Game`:

- `Update`: read input, turn it into UI actions and `sim.Command` values, run
  the number of ticks the speed setting asks for.
- `Draw`: draw the current screen from `World` and client state. Draw never
  mutates `World`.
- `Layout`: returns the outside size multiplied by
  `ebiten.Monitor().DeviceScaleFactor()`. The outside size is in
  device-independent pixels; without this, text is blurry on HiDPI screens.
  There is no fixed logical resolution: the UI handles size changes, the
  device scale and the `display.ui_scale` setting itself.

### Screens

The client is a stack of screens (main menu, new-game setup, galaxy map,
system map, and so on). Each screen is a struct with `Update` and `Draw`
methods. Modal dialogs push onto the stack. See
[interface.md](interface.md) for the list of screens.

### Camera

Map screens have a camera: world center position (`float64`) and zoom
(meters per pixel). All world-to-screen conversions go through the camera.
Zoom spans many orders of magnitude (whole system to a single moon), so use
logarithmic zoom steps.

### UI toolkit

`internal/ui` is a small immediate-mode toolkit written for this game:
panels, labels, buttons, lists, sliders, tooltips, text input. It draws with
the `vector` and `text/v2` packages. No third-party UI library; revisit only
if the toolkit becomes a large share of the code.

Fonts: Go fonts from `golang.org/x/image/font/gofont`, which is already in
the module graph through Ebitengine. Load once with
`text.NewGoTextFaceSource`. DejaVu Sans and DejaVu Sans Mono (embedded in
`assets/`, Bitstream Vera license) are fallbacks through `text.MultiFace` for
glyphs the Go fonts lack, such as the unit symbols M⊕ and M☉.

### Rendering

- Placeholder graphics are drawn with `vector` primitives. Pictures and
  sprites are embedded from `assets/` (package `assets`) and decoded once
  at start; the main menu background is the first. Generated art keeps its
  source script in `assets/src/`.
- Never create images per frame. Cache offscreen images and reuse them.
- Body sizes on maps use a minimum pixel radius so small bodies stay
  visible; the true radius is used only when it is larger.

### Audio

Background music is synthesized at run time in `internal/game/music.go`;
there are no audio files. `musicSynth` is an endless `io.Reader` of 32-bit
float stereo PCM at 44.1 kHz, played by one `audio.Player` from start to
exit, in the menus and in a game, paused or not. It plays slow pad chords
(D dorian, a new chord every 20 to 30 s with long fades) over a low drone,
and every 4 to 14 s a soft bell note on a chord tone through a ping-pong
echo. The chord lengths and bells come from a `math/rand/v2` source seeded
at start, so the piece never repeats exactly. The player's volume is
`audio.master` times `audio.music`. Audio stays out of `internal/sim`.

## Settings

Application settings (resolution, UI scale, key bindings, audio) are
separate from game setup options (galaxy size, seed, and so on). See
[settings.md](settings.md). Application settings live in
`<os.UserConfigDir()>/in-caeli/settings.json`.

## Content data

Game content (technologies, star class tables, building types) is written as
Go tables (slices of structs) in the package that uses it. Go tables are type
checked and need no loader. Move to embedded data files only if modding
becomes a goal.

## Version

The game reads its version and VCS revision at run time with
`runtime/debug.ReadBuildInfo`. No linker flags are needed. Releases are git
tags `vMAJOR.MINOR.PATCH` that match the version in
[README.md](../README.md); untagged builds show a Go pseudo-version.
