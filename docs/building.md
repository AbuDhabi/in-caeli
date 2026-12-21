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

## Offline builds and read-only caches

In a sandboxed or offline environment the default Go caches may be
read-only (writes fail with `read-only file system`) and the module proxy
unreachable. Point both caches at writable directories inside the
workspace, and disable the proxy and checksum database so the build uses
only what is already downloaded:

```bash
# One time: copy the module cache, since Go refuses to write to the
# original (it is read-only). Keep the default GOPATH; pointing GOPATH at
# an empty directory makes Go try to download every module instead.
cp -r "$(go env GOPATH)/pkg/mod" .qwen/tmp/gomodcache
chmod -R u+w .qwen/tmp/gomodcache

export GOCACHE=$PWD/.qwen/tmp/gocache
export GOMODCACHE=$PWD/.qwen/tmp/gomodcache
export GOPROXY=off GOSUMDB=off
```

With caches inside the workspace, `gofmt -l .` also scans the module
cache and reports hundreds of vendored files. Check only the project's
own files instead:

```bash
git ls-files '*.go' | xargs gofmt -l
```

## Release builds

```bash
go build -trimpath -ldflags "-s -w" -o in-caeli .
```

- `-trimpath` removes local file paths from the binary.
- `-s -w` strips debug information and makes the binary smaller.

Go stamps the module version and git revision into the binary; read them
with `go version -m in-caeli`. Tag releases in git as `vMAJOR.MINOR.PATCH`
(for example `v0.1.0`); an untagged build reports a pseudo-version such as
`v0.0.0-20261216085225-61c8bca91954`. Build from a clean checkout to avoid
the `+dirty` suffix.

## Publishing a release

GitHub Actions builds the downloads in
[.github/workflows/release.yml](../.github/workflows/release.yml). It runs
[scripts/release.sh](../scripts/release.sh), which cross-compiles for
Linux, Windows and macOS on amd64 and arm64 and packs each build into
`in-caeli-<version>-<os>-<arch>.zip` with the license files and the player
instructions in [scripts/release-README.txt](../scripts/release-README.txt).

To publish a release, tag a commit on `main` and push the tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The workflow runs the checks, builds the six zips and creates a GitHub
Release for the tag with generated notes. If a release for the tag already
exists (for example, one written by hand on GitHub), it adds the zips to
that release and keeps its notes. To try the build without
publishing, start the Release workflow by hand from the Actions tab: the
zips appear as a workflow artifact on the run page. To build the same zips
locally, run `scripts/release.sh` (output in `dist/`).

A separate workflow,
[.github/workflows/check.yml](../.github/workflows/check.yml), runs
`gofmt`, `go vet`, `go build` and the short tests on every push to `main`
and on pull requests.

## Running a downloaded release

Download the zip for your system from the
[Releases page](https://github.com/AbuDhabi/in-caeli/releases) and unzip
it. `amd64` is for most PCs and Intel Macs, `arm64` for Apple silicon Macs
and ARM machines. The binaries are not signed, so the system warns on first
start.

- **Windows:** run `in-caeli.exe`. If SmartScreen warns, click
  "More info", then "Run anyway".
- **macOS:** in Terminal, in the unzipped folder, run
  `xattr -d com.apple.quarantine in-caeli`, then `./in-caeli`. Or try to
  open it once, then click "Open Anyway" in System Settings > Privacy &
  Security.
- **Linux:** run `./in-caeli` from a desktop session with OpenGL. If it is
  not executable, run `chmod +x in-caeli` first.

## Cross-compiling

Because no cgo is involved, any desktop target builds from any platform:

```bash
GOOS=windows GOARCH=amd64 go build -o in-caeli.exe .
GOOS=darwin  GOARCH=arm64 go build -o in-caeli-mac-arm64 .
GOOS=linux   GOARCH=amd64 go build -o in-caeli-linux-amd64 .
```

macOS binaries must still be signed and notarized to run without warnings
on other people's Macs. That needs a Mac and an Apple developer account,
so release builds are unsigned.

## Troubleshooting

| Symptom | Cause and fix |
|---------|---------------|
| `go: command not found` | Go is not on `PATH`. Add Go's `bin` directory to `PATH` and open a new shell. |
| `go.mod requires go >= X` and the download fails | Offline or proxy blocked. Install the Go version from `go.mod` by hand. |
| `go` fails opening a file in `~/.cache/go-build` or `pkg/mod` with `read-only file system` | The Go caches are read-only. See [Offline builds and read-only caches](#offline-builds-and-read-only-caches). |
| Window does not open, error mentions `GLX`, `libGL` or the display | No desktop session (SSH, container) or missing graphics drivers. Run on a desktop session. Tests do not need a display. |
| Blurry text on a HiDPI screen | `Layout` does not apply the device scale factor. See [architecture.md](architecture.md#game-loop). |
