# In Caeli

> **Note:** this project was written largely by AI,  under human direction. 
> Disclosed per the papal recommendation in *Magnifica humanitas*.

In Caeli is a space exploration and colonization sim.

Version: **0.1**

Status: Barely started.

## Download

Ready-to-run builds for Windows, macOS and Linux are on the
[Releases page](https://github.com/AbuDhabi/in-caeli/releases). Unzip and
run; no installation is needed. See the `README.txt` inside the zip, or
[docs/building.md](docs/building.md#running-a-downloaded-release), for
first-start warnings on unsigned builds.

## Quickstart (from source)

Install Go (version in [go.mod](go.mod) or newer; see
[docs/building.md](docs/building.md#requirements)). No C compiler is needed.
Then, on a desktop session:

```bash
go run .
```

## Documentation

- [docs/architecture.md](docs/architecture.md) - technical architecture.
- [docs/building.md](docs/building.md) - reference on building the code.
- [docs/testing.md](docs/testing.md) - how tests should work.
- [docs/sketch.md](docs/sketch.md) - broad, human-written outline of the project.
- [docs/roadmap.md](docs/roadmap.md) - detailed implementation plan.
- [docs/interface.md](docs/interface.md) - user interface specification.
- [docs/settings.md](docs/settings.md) - game settings reference.
- [docs/design/](docs/design/) - game design details:
  [galaxy](docs/design/galaxy.md),
  [life](docs/design/life.md),
  [technology](docs/design/technology.md),
  [politics](docs/design/politics.md),
  [economy](docs/design/economy.md),
  [ships](docs/design/ships.md).
- [AGENTS.md](AGENTS.md) - rules for AI coding agents.
