# In Caeli

> **Note:** this project was written largely by AI,  under human direction. 
> Disclosed per the papal recommendation in *Magnifica humanitas*.

In Caeli is a space exploration and colonization sim.

Version: **0.2**

Status: Still rough.

## Download

Ready-to-run builds for Windows, macOS and Linux are on the
[Releases page](https://github.com/AbuDhabi/in-caeli/releases). Unzip and
run; no installation is needed. See the `README.txt` inside the zip, or
[docs/building.md](docs/building.md#running-a-downloaded-release), for
first-start warnings on unsigned builds.

## From source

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
  [docs/human_design/economy.md](docs/human_design/economy.md) - human-written economy design,
  [docs/human_design/politics.md](docs/human_design/politics.md) - human-written politics design,
  [docs/human_design/technology.md](docs/human_design/technology.md) - human-written technology design,
  [docs/human_design/terraforming.md](docs/human_design/terraforming.md) - human-written terraforming design,
  [docs/human_design/ships.md](docs/human_design/ships.md) - human-written ships design,
  [docs/human_design/combat.md](docs/human_design/combat.md) - human-written combat design,
  [docs/human_design/aliens.md](docs/human_design/aliens.md) - human-written aliens design,
  [docs/human_design/automation.md](docs/human_design/automation.md) - human-written automation design.
- [docs/roadmap.md](docs/roadmap.md) - detailed implementation plan.
- [docs/interface.md](docs/interface.md) - user interface specification.
- [docs/settings.md](docs/settings.md) - game settings reference.
- [docs/design/](docs/design/) - game design details:
  [galaxy](docs/design/galaxy.md),
  [life](docs/design/life.md),
  [technology](docs/design/technology.md),
  [politics](docs/design/politics.md),
  [economy](docs/design/economy.md),
  [ships](docs/design/ships.md),
  [terraforming](docs/design/terraforming.md).
- [AGENTS.md](AGENTS.md) - rules for AI coding agents.
