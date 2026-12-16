# Settings

Reference of all player-facing settings. There are two groups:

- **Game setup**: chosen when starting a new game. Stored inside the save
  file. Cannot change during a game (except where marked).
- **Application settings**: about this computer and this player. Stored in
  `<os.UserConfigDir()>/in-caeli/settings.json`. Changed at any time.

Status column: **planned** = not built yet, **done** = built and working.
Update the status when you build a setting. Add every new setting to this
document in the same change that adds it to the code.

## Game setup

### Galaxy

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `seed` | uint64 | random | any | planned | Seed for all generation. Same seed and same settings give the same galaxy. Shown so players can share it. |
| `galaxy.systems` | int | 300 | 50 to 2000 | planned | Number of star systems. The galaxy is stylized: these stand for the notable stars of a whole galaxy (see [design/galaxy.md](design/galaxy.md#galaxy-layout)). |
| `galaxy.shape` | enum | `disk` | `disk`, `spiral`, `cluster`, `ring` | planned | Layout of systems on the galaxy map. |
| `galaxy.density` | enum | `normal` | `sparse`, `normal`, `dense` | planned | Typical distance to the nearest neighbor system: 10, 6 or 4 light-years. |
| `galaxy.age` | enum | `normal` | `young`, `normal`, `old` | planned | Shifts star shares: more massive stars and fewer white dwarfs when young, the reverse when old. See [design/galaxy.md](design/galaxy.md#stars). |
| `galaxy.metallicity` | enum | `normal` | `low`, `normal`, `high` | planned | Shifts heavy element content: more and larger planets when high. |

### Life

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `life.abundance` | enum | `rare` | `very_rare`, `rare`, `common` | planned | Chance that a suitable body has life. See [design/life.md](design/life.md). |
| `life.civilizations` | int | 4 | 0 to 20 | planned | Target number of sapient alien civilizations. The generator places fewer if not enough suitable host stars exist. |
| `life.max_alien_level` | enum | `interstellar` | `primitive`, `industrial`, `spacefaring`, `interstellar` | planned | Highest level an alien civilization may start at: biosphere level 4, 5, 6 or 7 (see [design/life.md](design/life.md#biosphere-levels)). Interstellar civilizations may be far more advanced than the player. |

### Player start

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `start.species` | enum | `human` | `human` | planned | Player species. Only humans at first. |
| `start.home` | enum | `earthlike` | `earthlike`, `marginal`, `harsh` | planned | Quality of the home world. `earthlike`: 0.7 to 1.5 M⊕, 0.7 to 1.5 atm N₂-O₂, oceans on 50 to 80% of the surface, habitability 85 or more. `marginal`: 0.5 to 2.5 M⊕, near an edge of the habitable zone, thin or thick air, oceans on 20 to 50%, habitability 70 to 84. `harsh`: high gravity (1.5 to 2.5 M⊕) or strong seasons, oceans on 5 to 20%, habitability 70 to 75. All three are breathable. |
| `start.system` | enum | `generated` | `generated`, `sol` | planned | `sol` places the real Solar System as the home system. |
| `start.government` | enum | `republic` | see [design/politics.md](design/politics.md) | planned | Starting form of the visible government. |
| `start.empire_name` | string | `Terran Union` | 1 to 40 characters | planned | Display name. Changeable during the game. |

### Difficulty

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `difficulty.unrest` | enum | `normal` | `low`, `normal`, `high` | planned | How fast unrest grows from bad conditions. |
| `difficulty.disasters` | enum | `normal` | `rare`, `normal`, `frequent` | planned | Frequency of accidents and natural disasters. |
| `difficulty.aliens` | enum | `normal` | `passive`, `normal`, `aggressive` | planned | Behavior of alien civilizations. |
| `difficulty.tech_luck` | enum | `normal` | `kind`, `normal`, `harsh` | planned | How evenly random breakthroughs spread across a research field. `kind` favors techs the player lacks. See [design/technology.md](design/technology.md). |

## Application settings

### Display

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `display.fullscreen` | bool | false | | planned | Fullscreen mode. |
| `display.window_width` | int | 1280 | 800 to 7680 | planned | Window width in pixels when not fullscreen. Saved on exit. (`main.go` hard-codes 1280 for now.) |
| `display.window_height` | int | 720 | 600 to 4320 | planned | Window height in pixels when not fullscreen. Saved on exit. (`main.go` hard-codes 720 for now.) |
| `display.vsync` | bool | true | | planned | Vertical sync. |
| `display.ui_scale` | float | 1.0 | 0.75 to 2.0 | planned | Player's multiplier on the size of all UI elements. Applied on top of the monitor's device scale factor, which the game always uses. |

### Interface

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `ui.tooltip_delay_ms` | int | 400 | 0 to 2000 | planned | Delay before a tooltip appears. |
| `ui.edge_scroll` | bool | false | | planned | Pan the map when the cursor touches the window edge. |
| `ui.zoom_to_cursor` | bool | true | | planned | Zoom toward the cursor instead of the screen center. |
| `ui.autopause` | map | see [interface.md](interface.md#time-and-alerts) | per event type | planned | Which event types pause the game. |

### Saves

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `saves.autosave_months` | int | 12 | 0 to 120 | planned | Game months between autosaves. 0 turns autosave off. |
| `saves.autosave_keep` | int | 5 | 1 to 50 | planned | Number of autosaves kept; the oldest is deleted. |

### Audio

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `audio.master` | float | 0.8 | 0.0 to 1.0 | planned | Master volume. |
| `audio.music` | float | 0.6 | 0.0 to 1.0 | planned | Music volume. |
| `audio.effects` | float | 0.8 | 0.0 to 1.0 | planned | Sound effect volume. |

### Controls

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `controls.bindings` | map | see [interface.md](interface.md#controls) | action to key | planned | Key binding per action. Action names are stable strings such as `pause`, `speed_up`, `screen_system_map`. |
| `controls.pan_speed` | float | 1.0 | 0.25 to 4.0 | planned | Keyboard pan speed multiplier. |
| `controls.invert_zoom` | bool | false | | planned | Reverse the mouse wheel zoom direction. |

## File format

`settings.json` holds only application settings, as one JSON object that
mirrors the dotted keys:

```json
{
  "display": { "fullscreen": false, "window_width": 1280, "window_height": 720 },
  "audio": { "master": 0.8 }
}
```

Loading rules:

- A missing file means all defaults. The file is created on first save.
- A missing key takes its default. Unknown keys are ignored (and dropped on
  the next save).
- A value out of range is clamped to the range and a warning is logged.
- A file that is not valid JSON is renamed to `settings.json.bad`, defaults
  are used, and the player sees a message. Never crash on a bad settings
  file.
