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
| `seed` | uint64 | random | any | done | Seed for all generation. Same seed and same settings give the same galaxy. Shown so players can share it. |
| `galaxy.systems` | int | 300 | 50 to 2000 | done | Number of star systems. The galaxy is stylized: these stand for the notable stars of a whole galaxy (see [design/galaxy.md](design/galaxy.md#galaxy-layout)). |
| `galaxy.shape` | enum | `disk` | `disk`, `spiral`, `cluster`, `ring` | done | Layout of systems on the galaxy map. |
| `galaxy.density` | enum | `normal` | `sparse`, `normal`, `dense` | done | Typical distance to the nearest neighbor system: 10, 6 or 4 light-years. |
| `galaxy.age` | enum | `normal` | `young`, `normal`, `old` | done | Shifts star shares: more massive stars and fewer white dwarfs when young, the reverse when old. See [design/galaxy.md](design/galaxy.md#stars). [Fe/H] and star shares follow [design/galaxy.md](design/galaxy.md#stars). |
| `galaxy.metallicity` | enum | `normal` | `low`, `normal`, `high` | done | Shifts heavy element content: more and larger planets when high. Shifts mean [Fe/H] by -0.3 (low) or +0.2 (high); giant planets follow [Fe/H]. |

### Life

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `life.abundance` | enum | `rare` | `very_rare`, `rare`, `common` | done | Chance that a suitable body has life. See [design/life.md](design/life.md). |
| `life.civilizations` | int | 4 | 0 to 20 | done | Target number of sapient alien civilizations. The generator places fewer if not enough suitable host stars exist. |
| `life.max_alien_level` | enum | `interstellar` | `primitive`, `industrial`, `spacefaring`, `interstellar` | done | Highest level an alien civilization may start at: biosphere level 4, 5, 6 or 7 (see [design/life.md](design/life.md#biosphere-levels)). Interstellar civilizations may be far more advanced than the player. |

### Player start

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `start.species` | enum | `human` | `human` | planned | Player species. Only humans at first. |
| `start.home` | enum | `earthlike` | `earthlike`, `marginal`, `harsh` | done | Quality of the home world. `earthlike`: 0.7 to 1.5 M⊕, 0.7 to 1.5 atm N₂-O₂, oceans on 50 to 80% of the surface, habitability 85 or more. `marginal`: 0.5 to 2.5 M⊕, near an edge of the habitable zone, thin (0.5 to 0.65 atm) or thick (1.8 to 2.3 atm) air, oceans on 20 to 50%, habitability 65 to 85. `harsh`: high gravity (1.5 to 2.5 M⊕, which strains health) or strong seasons, oceans on 5 to 20%, habitability 55 to 75. All three are breathable. Habitability: [design/terraforming.md](design/terraforming.md#habitability). Code: `forceHome` in `internal/gen/planets.go`. |
| `start.system` | enum | `generated` | `generated`, `sol` | done | `sol` places the real Solar System as the home system. Earth is the home world; the Sun, the planets, Ceres, Pluto, the major moons and both belts carry their real names and rounded real values. |
| `start.faction` | enum | `populists` | `populists`, `militarists`, `moralists` | planned (M15) | Faction in power on the home world at the start, see [design/politics.md](design/politics.md#factions). Replaces `start.government` (form of government, default `republic`), which the game still has. |
| `start.empire_name` | string | `Terran Union` | 1 to 40 characters | done | Display name. Changeable during the game (from M6). |

### Difficulty

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `difficulty.unrest` | enum | `normal` | `low`, `normal`, `high` | done | How fast unrest grows from bad conditions. Scales every negative part of stability, and from M15 of loyalty: x0.5 (low), x1, x1.5 (high). |
| `difficulty.disasters` | enum | `normal` | `rare`, `normal`, `frequent` | done | Frequency of accidents and natural disasters: chances x0.5, x1 or x2. Set on the new game screen and stored in the save. See [design/politics.md](design/politics.md#catastrophes-and-decay). |
| `difficulty.aliens` | enum | `normal` | `passive`, `normal`, `aggressive` | done | Behavior of alien civilizations. `passive`: aliens never declare war and build fleets at half rate in a war; `aggressive`: twice the chance to declare war and 1.5 times the fleets. |
| `difficulty.tech_luck` | enum | `normal` | `all`, `kind`, `normal`, `harsh` | done | Base chance that a breakthrough unlocks a non-core tech instead of missing it for good: `harsh` 35%, `normal` 50%, `kind` 65%, `all` 100% (nothing is missed). At least half of all techs unlock at every setting. See [design/technology.md](design/technology.md). |

## Application settings

### Display

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `display.fullscreen` | bool | false | | done | Fullscreen mode. |
| `display.window_width` | int | 1280 | 800 to 7680 | done | Window width in pixels when not fullscreen. Saved on exit. |
| `display.window_height` | int | 720 | 600 to 4320 | done | Window height in pixels when not fullscreen. Saved on exit. |
| `display.vsync` | bool | true | | done | Vertical sync. |
| `display.ui_scale` | float | 1.0 | 0.75 to 2.0 | done | Player's multiplier on the size of all UI elements. Applied on top of the monitor's device scale factor, which the game always uses. |

### Interface

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `ui.tooltip_delay_ms` | int | 2000 | 0 to 2000 | done | Delay before a tooltip appears. The cursor must rest this long. |
| `ui.edge_scroll` | bool | false | | done | Pan the map when the cursor touches the window edge. Both maps; speed follows `controls.pan_speed`. |
| `ui.zoom_to_cursor` | bool | true | | done | Zoom toward the cursor instead of the screen center. Mouse wheel zoom on both maps. |
| `ui.autopause` | map | see [interface.md](interface.md#time-and-alerts) | per event type | done | Which event types pause the game. Stored as event kind keys (such as `war`, `life_support`) to true or false; kinds not listed keep the default. Set on the settings screen's auto-pause page; it overrides the per-save values. |

### Saves

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `saves.autosave_months` | int | 12 | 0 to 120 | done | Game months between autosaves. 0 turns autosave off. |
| `saves.autosave_keep` | int | 5 | 1 to 50 | done | Number of autosaves kept; the oldest by file time is deleted, across all games. |

### Audio

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `audio.master` | float | 0.8 | 0.0 to 1.0 | done | Master volume, a linear gain. 0 mutes. Steps of 0.1 on the settings screen. |
| `audio.music` | float | 0.6 | 0.0 to 1.0 | done | Music volume, multiplied by the master volume. 0 mutes the music. See [architecture.md](architecture.md#audio). |
| `audio.effects` | float | 0.8 | 0.0 to 1.0 | planned | Sound effect volume. There are no sound effects yet. |

### Controls

| Key | Type | Default | Range | Status | Description |
|-----|------|---------|-------|--------|-------------|
| `controls.bindings` | map | see [interface.md](interface.md#controls) | action to key | planned | Key binding per action. Action names are stable strings such as `pause`, `speed_up`, `screen_system_map`. |
| `controls.pan_speed` | float | 1.0 | 0.25 to 4.0 | done | Keyboard pan speed multiplier. Also scales edge scrolling. |
| `controls.invert_zoom` | bool | false | | done | Reverse the mouse wheel zoom direction. |

## File format

`settings.json` holds only application settings, as one JSON object that
mirrors the dotted keys. So far only the settings marked done are in the
file (`internal/settings`):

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
