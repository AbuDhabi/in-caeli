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
  standard library plus Ebitengine covers almost everything.
- Keep the build green. Every change must pass the checks in "Before you
  finish". Do not leave half-done refactors behind.
- If a task is ambiguous, pick the simplest reasonable reading, say which one
  you picked, and continue. Do not stall.
- Never commit, push or rewrite git history unless the human asks.

## Commands

```bash
go run .                 # run the game
go build ./...           # compile everything
go test ./...            # run all tests
go vet ./...             # static checks
gofmt -l .               # list unformatted files (output must be empty)
go mod tidy              # after adding or removing imports
```

Linux build needs system packages for Ebitengine (cgo, OpenGL, X11, ALSA):

```bash
sudo apt install gcc libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
```

If a build fails with missing `X11/...` or `GL/...` headers, that is the
cause. Report it to the human; do not try to work around it in code.

## Before you finish

Run all of these and fix every failure:

1. `gofmt -l .` prints nothing (run `gofmt -w .` to fix).
2. `go vet ./...` passes.
3. `go build ./...` passes.
4. `go test ./...` passes.

You usually cannot see the game window. Do not claim a visual change "works"
unless a test or a human confirmed it. Say what you verified and what you did
not.

## Architecture

The key rule: **simulation logic does not import Ebitengine.**

```
main.go            # entry point: window setup, ebiten.RunGame
internal/sim/      # game state and rules. Pure Go. NO ebiten imports.
internal/game/     # ebiten.Game implementation: input, rendering, UI
assets/            # images, fonts, audio, loaded with //go:embed
```

- `internal/sim` holds the world: bodies, orbits, colonies, resources,
  economy. It advances with a `Step()`/`Tick()`-style function that takes a
  fixed time step. It must be testable with plain `go test`, no window.
- `internal/game` reads input, calls into `sim`, and draws `sim` state. It
  owns no game rules. If you find yourself writing a rule (cost, growth,
  physics) in a `Draw` or `Update` method, move it into `sim`.
- Add new packages only when a file in an existing package gets truly large
  or a clear new boundary appears. Do not pre-create empty packages.

## Simulation rules

- Fixed time step. Ebitengine calls `Update` at a fixed rate (default 60 TPS).
  Advance the sim by a constant `dt` per tick, never by wall-clock time.
  Game speed (pause, 1x, 4x...) = number of sim steps per `Update`, or a
  scaled constant `dt`; never `time.Now()`.
- Deterministic. Use a seeded `*rand.Rand` from `math/rand/v2` stored in the
  sim state. Do not use the global `rand` functions in `sim`. Do not iterate
  over a Go map where order affects results; sort keys first or use a slice.
- Space is big. Use `float64` for positions and distances in `sim`. Convert to
  `float32` only at the rendering boundary. Keep a camera (offset + zoom) in
  `internal/game` to map world coordinates to screen pixels.
- Units: document units in a comment next to each physical constant or struct
  field (for example `// meters`, `// seconds`, `// kg`). Pick one unit system
  and keep it.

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
	return outsideWidth, outsideHeight          // logical screen size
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
- Shapes: use the `vector` package (`vector.DrawFilledRect`,
  `vector.DrawFilledCircle`, `vector.StrokeLine`, `vector.StrokeCircle`, or
  `vector.Path` for complex shapes). These functions take an `antialias bool`
  argument; check the signature with `go doc` rather than guessing.
- Text: use `text/v2` (`github.com/hajimehoshi/ebiten/v2/text/v2`) with a
  `text.GoTextFace`. The old `.../v2/text` package (v1) is deprecated.
- For quick debug output only: `ebitenutil.DebugPrint(screen, msg)`.

Deprecated APIs. Do not use the left column:

| Deprecated                      | Use instead                                  |
|---------------------------------|----------------------------------------------|
| `DrawImageOptions.ColorM`       | `DrawImageOptions.ColorScale`                |
| `img.Size()`                    | `img.Bounds().Dx()`, `img.Bounds().Dy()`     |
| `ebiten.SetWindowResizable`     | `ebiten.SetWindowResizingMode`               |
| `.../v2/text` (v1)              | `.../v2/text/v2`                             |
| `ebiten.CurrentTPS`             | `ebiten.ActualTPS`                           |
| `ebiten.CurrentFPS`             | `ebiten.ActualFPS`                           |
| `ebitenutil.NewImageFromFile`   | `//go:embed` + `image.Decode` + `ebiten.NewImageFromImage` |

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
- Compare floats with a tolerance (`math.Abs(got-want) < 1e-9`), not `==`.

## Go style

- Format with `gofmt`. Follow standard Go naming: `MixedCaps`, short receiver
  names, no `Get` prefix on getters.
- Return errors; wrap with `fmt.Errorf("load ship sprite: %w", err)`. Only
  `main` may call `log.Fatal`. Do not `panic` for recoverable errors.
- Prefer plain structs and slices. No interface until there are two real
  implementations. No getters/setters for plain fields.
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
