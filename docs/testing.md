# Testing

How tests work in In Caeli. The short version: test the simulation
thoroughly, keep tests fast and headless, use only the standard `testing`
package.

## Running tests

```bash
go test -short ./...              # fast tests (must pass before any commit)
go test ./...                     # everything, including slow tests
go test ./internal/sim/...        # one package tree
go test -run TestOrbit ./internal/sim   # tests whose name matches
go test -race ./...               # race detector, run occasionally
go test -bench . ./internal/sim   # benchmarks
```

## What to test

| Package | Test? | How |
|---------|-------|-----|
| `internal/sim` | Yes, heavily | Unit tests, determinism tests, replay tests |
| `internal/gen` | Yes | Determinism tests, statistical tests, invariant tests |
| `internal/settings` | Yes | Load/save round trip, defaults, bad input |
| `internal/ui` | Only pure logic | Layout math, text wrapping. Never draw. |
| `internal/game` | Only pure logic | Camera math, input mapping. Never open a window. |
| `main` | No | |

Rule of thumb: code with a branch, a loop or a formula gets a test. Trivial
getters and one-line wrappers do not.

If logic in `internal/game` needs a test, it is a sign the logic belongs in
`internal/sim` or in a plain function. Move it, then test it.

## Rules

- Standard library only: `testing`, plus `math`, `slices`, `reflect` as
  needed. No assertion libraries, no mocking frameworks.
- Test files sit next to the code: `orbit.go` and `orbit_test.go`, same
  package (internal tests). Use a `_test` package only for testing the public
  API on purpose.
- Tests never open a window, never touch the network, never read or write
  outside `t.TempDir()`.
- Tests never use wall-clock time or the global random source. Seed every
  RNG with a fixed value.
- `go test -short ./...` must stay under about 30 seconds. Any test that
  takes more than about one second starts with
  `if testing.Short() { t.Skip("slow") }`. The full `go test ./...` runs
  before a milestone is marked done and may take a few minutes.
- Compare floats with a tolerance. Prefer a relative tolerance; an absolute
  one must fit the units (1 m is tiny for an orbit, huge for a ship part).
  Never compare a large value such as 1 AU in meters (1.5e11) with an
  absolute tolerance like 1e-9: float64 cannot resolve it.

  ```go
  if math.Abs(got-want) > 1e-6*math.Abs(want) {
  	t.Errorf("period = %v s, want %v s", got, want)
  }
  ```

- Error messages say what was computed, what it was, and what was expected:
  `t.Errorf("Population(%d) = %d, want %d", year, got, want)`.

## Table-driven tests

The default form for unit tests:

```go
func TestHabitableZone(t *testing.T) {
	tests := []struct {
		name       string
		luminosity float64 // solar luminosities
		wantInner  float64 // AU
		wantOuter  float64 // AU
	}{
		{"Sun", 1.0, 0.95, 1.37},
		{"dim M dwarf", 0.01, 0.095, 0.137},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, out := HabitableZone(tt.luminosity)
			if math.Abs(in-tt.wantInner) > 0.01 || math.Abs(out-tt.wantOuter) > 0.01 {
				t.Errorf("HabitableZone(%v) = %v, %v; want %v, %v",
					tt.luminosity, in, out, tt.wantInner, tt.wantOuter)
			}
		})
	}
}
```

Use real-world reference values (the Sun, Earth, Jupiter) as test cases
where they exist. They catch unit mistakes. Compute them with the constants
in [architecture.md](architecture.md#space-and-units): for example, Earth's
orbital period from `SolarGM` and `AU` is 365.256 days; a test with relative
tolerance 1e-4 passes, while using `G * SolarMass` instead gives 365.21 days
and fails.

## Special kinds of tests

### Determinism tests

The simulation must be deterministic (see
[architecture.md](architecture.md#determinism)). Every subsystem that uses
randomness gets a test like this:

```go
func TestGenerateSystemDeterministic(t *testing.T) {
	a := GenerateSystem(42, 7)
	b := GenerateSystem(42, 7)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed and index produced different systems")
	}
}
```

For the whole simulation: create a world from a fixed seed, run N ticks
twice, compare the results with `reflect.DeepEqual` or compare hashes of the
saved JSON.

Long runs (for example 50 game years = 432 000 ticks) are slow tests: skip
them under `-short`.

### Replay tests

Once commands exist: record a list of `(tick, command)` pairs, apply them to
a fresh world, and check key results (population, points, known
technologies). These tests catch accidental rule changes. When a rule change
is intended, update the expected values in the same commit and say so in
the commit message.

### Statistical tests for generation

Generation must follow the distributions in [design/galaxy.md](design/galaxy.md)
and [design/life.md](design/life.md). Generate a large sample (for example
10 000 stars) with a fixed seed and check the shares fall within a tolerance:

```go
if share := float64(counts[ClassM]) / n; share < 0.70 || share > 0.82 {
	t.Errorf("M dwarf share = %.3f, want 0.70..0.82", share)
}
```

Keep tolerances wide enough that a correct generator never fails with a
different seed.

### Invariant tests

Check properties that must always hold, over many generated cases:

- planets of a system do not have overlapping orbits
- moons orbit inside their planet's Hill sphere
- job shares are never negative and add up to 100%
- population is never negative; an empty colony makes and needs nothing

### Save round-trip tests

Save a world, load it, compare with `reflect.DeepEqual`. Then run both for
N ticks and compare again. This catches state that is not saved, such as
the RNG state (see [architecture.md](architecture.md#determinism)).

### Benchmarks

The simulation must keep up at the fastest game speed (24 ticks per frame,
see [architecture.md](architecture.md#speed-control)). Keep a benchmark for
the tick of a large late-game world:

```go
func BenchmarkTickLargeWorld(b *testing.B) {
	w := newLargeTestWorld()
	for b.Loop() {
		w.Tick()
	}
}
```

Budget: one tick must take well under 0.5 ms on a typical desktop (24 ticks
in a 16 ms frame, leaving room for drawing).

## Visual and manual checks

Tests cannot check how the game looks. For a visual change:

1. Run `go run .` and look at the result.
2. If you are an AI agent without a view of the screen, say clearly that the
   visual result is not verified, and describe what a human should check.

Debug overlays (toggled with a key, see [interface.md](interface.md)) help
manual checks: tick rate, frame rate, game date, camera position, IDs under
the cursor.
