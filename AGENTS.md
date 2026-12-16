# AGENTS.md

Guidance for AI coding agents working on **In Caeli**, a 2D space exploration
and colonization sim written in Go with [Ebitengine](https://ebitengine.org) v2.

Read this whole file before making changes. When this file and your memory of
an API disagree, trust this file, then trust the source in the Go module cache
(`go doc`), and only then your memory.

## Ground rules

- Make the smallest change that does the task. Do not add features, config
  options, interfaces or packages that the task did not ask for.
- Read the code you are about to change, and grep for its callers, before
  editing. Reuse helpers that already exist in this repo.
- Do not add a third-party dependency without asking the human first. The
  standard library plus Ebitengine covers almost everything. Pre-approved:
  `golang.org/x/image` (already in the module graph through Ebitengine; use
  its `font/gofont/...` packages for fonts).
- Keep the build green. Every change must pass the checks in "Before you
  finish". Do not leave half-done refactors behind.
- If a task is ambiguous, pick the simplest reasonable reading, say which one
  you picked, and continue. Do not stall.
- Never commit, push or rewrite git history unless the human asks.

## Documentation

Design decisions live in `docs/`. Read the relevant ones before you start:

- [docs/roadmap.md](docs/roadmap.md): the task list. Work on the next open
  task unless the human says otherwise. Mark a task `[x]` when it is done.
- [docs/architecture.md](docs/architecture.md): packages, time, units,
  determinism, saves.
- [docs/testing.md](docs/testing.md): what and how to test.
- [docs/interface.md](docs/interface.md) and
  [docs/settings.md](docs/settings.md): UI and settings specifications.
- [docs/design/](docs/design/): game rules (galaxy, life, technology,
  politics, economy, ships).
- [docs/sketch.md](docs/sketch.md): the human-written vision. Never edit it.

Keep docs and code in step. If your change makes a doc wrong, fix the doc in
the same change. If a doc and the task disagree, or a doc lists an "open
question" your task depends on, ask the human instead of guessing. This is
the one exception to "do not stall" above: design decisions belong to the
human.

## Commands

```bash
go run .                 # run the game
go build ./...           # compile everything
go test ./...            # run all tests
go vet ./...             # static checks
gofmt -l .               # list unformatted files (output must be empty)
go mod tidy              # after adding or removing imports
```

Ebitengine v2.10 builds without cgo and without a C compiler on all desktop
platforms. Running the game needs a desktop session (OpenGL and X11
libraries are loaded at run time). Tests need no display. If a build
or run fails for system reasons, see [docs/building.md](docs/building.md)
and report it to the human; do not work around it in code.

## Before you finish

Run all of these and fix every failure:

1. `gofmt -l .` prints nothing (run `gofmt -w .` to fix).
2. `go vet ./...` passes.
3. `go build ./...` passes.
4. `go test -short ./...` passes. Before marking a milestone done, also run
   the full `go test ./...` (it includes slow tests).

You usually cannot see the game window. Do not claim a visual change "works"
unless a test or a human confirmed it. Say what you verified and what you did
not.

## Architecture

Full details: [docs/architecture.md](docs/architecture.md). The key rule:
**simulation logic does not import Ebitengine.**

```
main.go              # entry point: window setup, ebiten.RunGame
internal/sim/        # game state and rules. Pure Go. NO ebiten imports.
internal/gen/        # procedural generation. Pure Go. NO ebiten imports.
internal/game/       # ebiten.Game implementation: screens, camera, rendering
internal/ui/         # small immediate-mode widget toolkit
internal/settings/   # application settings file
assets/              # images, fonts, audio, loaded with //go:embed
```

- `internal/sim` holds the world: bodies, orbits, colonies, resources,
  economy. It must be testable with plain `go test`, no window.
- `internal/game` reads input, sends commands to `sim`, and draws `sim`
  state. It owns no game rules. If you find yourself writing a rule (cost,
  growth, physics) in a `Draw` or `Update` method, move it into `sim`.
- Create a package only when the roadmap task that needs it starts. Do not
  pre-create empty packages.

## Simulation rules

- Fixed time step: one tick = one game hour. Game time is `sim.Time`, an
  `int64` count of seconds. Game speed sets how many ticks run per `Update`
  (speed 1 is one tick every 15th `Update`; see
  [docs/architecture.md](docs/architecture.md#speed-control)). Never use
  `time.Now()` or `time.Time` in the simulation.
- Deterministic. Use a seeded `*rand.Rand` from `math/rand/v2` stored in the
  sim state (or derived per object in `gen`). Do not use the global `rand`
  functions. Do not iterate over a Go map where order affects results; sort
  keys first or use a slice.
- Space is big. Use `float64` for positions and distances in `sim`. Convert to
  `float32` only at the rendering boundary, through the camera.
- SI units (meters, seconds, kilograms) in `sim` state, except galaxy map
  positions, which use light-years. Generation formulas in `gen` use solar
  units (M☉, L☉, AU) and convert to SI with the constants in
  [docs/architecture.md](docs/architecture.md#space-and-units). Write the
  unit in a comment next to every physical constant or struct field:
  `Radius float64 // m`.

## Ebitengine essentials

Import path is always `github.com/hajimehoshi/ebiten/v2` (note the `/v2`).
Subpackages: `.../v2/inpututil`, `.../v2/vector`, `.../v2/text/v2`,
`.../v2/ebitenutil`, `.../v2/audio`.

The game loop is the `ebiten.Game` interface:

```go
type Game struct{ /* ... */ }

func (g *Game) Update() error {                // logic, fixed rate (60/s)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {   // rendering only, may run at a different rate
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// Outside size is in device-independent pixels. Multiply by the device
	// scale factor so text stays sharp on HiDPI screens.
	s := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(outsideWidth) * s), int(float64(outsideHeight) * s)
}

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("In Caeli")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
```

Rules that models often get wrong:

- **State changes go in `Update`, never in `Draw`.** `Draw` must not mutate
  game state; it can be called more or fewer times than `Update`.
- **Do not allocate images per frame.** Never call `ebiten.NewImage` or
  `ebiten.NewImageFromImage` inside `Draw` or `Update` on every frame. Create
  images once (at load time or lazily, then cache) and reuse them.
- `DrawImageOptions.GeoM` applies transforms in call order. To rotate or scale
  around the image center: `Translate(-w/2, -h/2)`, then `Rotate`/`Scale`,
  then `Translate` to the final position.
- Input: use `inpututil.IsKeyJustPressed(ebiten.KeyX)` for one-shot actions
  and `ebiten.IsKeyPressed(ebiten.KeyX)` for held keys. Mouse:
  `ebiten.CursorPosition()`, `inpututil.IsMouseButtonJustPressed(...)`,
  `ebiten.Wheel()`. Read input only in `Update`.
- Shapes: use the `vector` package: `vector.FillRect`, `vector.FillCircle`,
  `vector.StrokeRect`, `vector.StrokeLine`, `vector.StrokeCircle`, and
  `vector.Path` with `vector.FillPath`/`vector.StrokePath` for complex
  shapes. Check signatures with `go doc` rather than guessing.
- Keys: there is no `ebiten.KeyPlus`. `+` is `ebiten.KeyEqual` (with Shift)
  or `ebiten.KeyKPAdd`. When a key has a Ctrl combination (Ctrl+S), check
  that Ctrl is not held before treating the plain key (S) as its own action.
- Text: use `text/v2` (`github.com/hajimehoshi/ebiten/v2/text/v2`) with a
  `text.GoTextFace`. The old `.../v2/text` package (v1) is deprecated.
- For quick debug output only: `ebitenutil.DebugPrint(screen, msg)`.
- The Go fonts have no glyphs for astronomical symbols (⊕, ☉). Write
  "Earth masses" or "solar masses" in UI text; subscripts such as N₂ work.

Deprecated APIs. Do not use the left column:

| Deprecated                      | Use instead                                  |
|---------------------------------|----------------------------------------------|
| `DrawImageOptions.ColorM`       | `DrawImageOptions.ColorScale`                |
| `img.Size()`                    | `img.Bounds().Dx()`, `img.Bounds().Dy()`     |
| `ebiten.SetWindowResizable`     | `ebiten.SetWindowResizingMode`               |
| `.../v2/text` (v1)              | `.../v2/text/v2`                             |
| `ebiten.CurrentTPS`             | `ebiten.ActualTPS`                           |
| `ebiten.CurrentFPS`             | `ebiten.ActualFPS`                           |
| `vector.DrawFilledRect`         | `vector.FillRect`                            |
| `vector.DrawFilledCircle`       | `vector.FillCircle`                          |

`ebitenutil.NewImageFromFile` is not deprecated, but do not use it: load
assets from `//go:embed` (see below) so the game stays a single binary.

When unsure of a signature, run `go doc github.com/hajimehoshi/ebiten/v2/vector`
(or the relevant package/symbol). Do not invent functions.

## Assets

- Embed assets with `//go:embed` so the game is a single binary:

  ```go
  //go:embed assets/*.png
  var assetsFS embed.FS
  ```

- Register image decoders with blank imports: `_ "image/png"`.
- Decode once at startup, convert with `ebiten.NewImageFromImage`, and store
  the result. Do not decode inside the game loop.
- Placeholder art: draw with `vector` primitives instead of adding image
  files, unless the task provides art.

## Tests

- Write tests for `sim` logic: anything with a branch, a loop or math
  (orbits, resource production, costs). Table-driven tests with the standard
  `testing` package. No test frameworks.
- Test files sit next to the code: `foo.go` and `foo_test.go`.
- Tests must not open a window. Do not test `Draw` output. If something in
  `internal/game` needs a test, extract the logic into a plain function (or
  into `sim`) and test that.
- Compare floats with a relative tolerance that fits the units, not `==`
  and not a tiny absolute value: `math.Abs(got-want) <= 1e-9*math.Abs(want)`.
  A distance of 1 AU in meters cannot be compared to an absolute 1e-9. See
  [docs/testing.md](docs/testing.md#rules).
- Slow tests (more than about a second) start with
  `if testing.Short() { t.Skip("slow") }`.

## Go style

- Format with `gofmt`. Follow standard Go naming: `MixedCaps`, short receiver
  names, no `Get` prefix on getters.
- Return errors; wrap with `fmt.Errorf("load ship sprite: %w", err)`. Only
  `main` may call `log.Fatal`. Do not `panic` for recoverable errors.
- Prefer plain structs and slices. No interface until there are two real
  implementations, unless a roadmap task asks for one by name. No
  getters/setters for plain fields.
- Keep comments for the "why" and for units. Do not narrate the "what".
- Target the Go version in `go.mod`. Modern features are fine: generics,
  `min`/`max` builtins, `for i := range n`, `slices`, `maps`, `math/rand/v2`.

## Common mistakes checklist

Before you finish, confirm you did not:

- [ ] Put game rules or state changes in `Draw`.
- [ ] Import ebiten from `internal/sim`.
- [ ] Call `ebiten.NewImage` every frame.
- [ ] Use `time.Now()` or global `rand` in simulation code.
- [ ] Use a deprecated API from the table above.
- [ ] Add a dependency, package or abstraction nobody asked for.
- [ ] Leave `gofmt`, `go vet`, `go build` or `go test` failing.
