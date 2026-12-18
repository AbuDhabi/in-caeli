# Building

How to build and run In Caeli from source.

## Requirements

- **Go**: the version named in [go.mod](../go.mod) or newer. If your Go is
  older but at least 1.21, the `go` command downloads the right toolchain
  by itself.
- **No C compiler.** Ebitengine v2.10 builds without cgo on Linux, macOS and
  Windows. It loads the system graphics libraries at run time.
- **To run** (not to build): a desktop session with OpenGL. On Linux this
  means the usual desktop libraries (`libGL`, `libX11` and its extensions),
  which every desktop installation has. Wayland desktops run the game
  through XWayland.

Audio needs no C headers either. On Linux, Ebitengine's audio library
(oto) talks to PulseAudio (or PipeWire's PulseAudio server) in pure Go and
falls back to ALSA's `libasound.so.2`, loaded at run time, so builds need
nothing extra.

### Installing Go on Linux

The `golang-go` package on Ubuntu 24.04 and Linux Mint 22 is Go 1.22, which
is too old. Either:

- install a versioned package such as `golang-1.26-go` and add
  `/usr/lib/go-1.26/bin` to `PATH`, or
- use the official archive from <https://go.dev/dl/>.

### macOS and Windows

Install Go from <https://go.dev/dl/>. Nothing else is needed.

## Commands

Run all commands from the repository root.

| Task                     | Command                    |
|--------------------------|----------------------------|
| Run the game             | `go run .`                 |
| Build a binary           | `go build -o in-caeli .`   |
| Compile all packages     | `go build ./...`           |
| Static checks            | `go vet ./...`             |
| Check formatting         | `gofmt -l .` (must print nothing) |
| Fix formatting           | `gofmt -w .`               |
| Run fast tests           | `go test -short ./...`     |
| Run all tests            | `go test ./...`            |
| Tidy dependencies        | `go mod tidy`              |

The built binary `in-caeli` (or `in-caeli.exe`) sits in the repository root
and is ignored by git.

## Release builds

```bash
go build -trimpath -ldflags "-s -w" -o in-caeli .
```

- `-trimpath` removes local file paths from the binary.
- `-s -w` strips debug information and makes the binary smaller.

The game reads its version and git revision with
`runtime/debug.ReadBuildInfo`, so no `-X` linker flags are needed. Tag
releases in git as `vMAJOR.MINOR.PATCH` (for example `v0.1.0`); an untagged
build reports a pseudo-version such as `v0.0.0-20261216085225-61c8bca91954`.
Build from a clean checkout to avoid the `+dirty` suffix.

## Cross-compiling

Because no cgo is involved, any desktop target builds from any platform:

```bash
GOOS=windows GOARCH=amd64 go build -o in-caeli.exe .
GOOS=darwin  GOARCH=arm64 go build -o in-caeli-mac-arm64 .
GOOS=linux   GOARCH=amd64 go build -o in-caeli-linux-amd64 .
```

macOS binaries must still be signed and notarized to run without warnings
on other people's Macs. That needs a Mac and an Apple developer account.

## Troubleshooting

| Symptom | Cause and fix |
|---------|---------------|
| `go: command not found` | Go is not on `PATH`. Add Go's `bin` directory to `PATH` and open a new shell. |
| `go.mod requires go >= X` and the download fails | Offline or proxy blocked. Install the Go version from `go.mod` by hand. |
| Window does not open, error mentions `GLX`, `libGL` or the display | No desktop session (SSH, container) or missing graphics drivers. Run on a desktop session. Tests do not need a display. |
| Blurry text on a HiDPI screen | `Layout` does not apply the device scale factor. See [architecture.md](architecture.md#game-loop). |
