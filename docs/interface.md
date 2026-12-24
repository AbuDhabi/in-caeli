# User interface

Specification of the In Caeli user interface: screens, layout, controls and
principles. Implementation notes are in [architecture.md](architecture.md#client).

Status: specification. Nothing below is built yet unless the
[roadmap](roadmap.md) marks it done.

## Principles

1. **Information first.** This is a strategy sim. Clear text, numbers and
   simple shapes beat decoration. Placeholder vector graphics are fine for a
   long time.
2. **Automate anything.** Every management area has an automation setting
   (see [Automation](#automation)). The player picks what to manage by hand.
3. **Keyboard and mouse both work.** Every screen is reachable by a key.
   Every frequent action has a key. The mouse does everything else.
4. **Nothing important is hidden.** Every number the simulation uses for a
   decision the player cares about can be inspected in a tooltip that shows
   how it was computed ("Stability 54 = base 50 + policing 12 - famine 8").
   As implemented: tooltips are terse references, not tutorials. Every
   button, automation mode, policy, setting on the new game screen and
   table column whose meaning is not obvious has one: mode buttons say what
   each mode does, build buttons give costs and output, ship classes and
   components their numbers, and colony, stock, facility, event and galaxy
   list tables tip their headers (and the stock table its short goods).
   Tooltips also show over menu screens.
   Resources show as small colored icons, drawn with vector shapes about
   the size of the text, in place of their names: in the top bar, the F4
   stock and facility tables, build buttons, queue and proposals, F7 cargo
   and facility rows, and the designer's cost lines. Hovering an icon shows
   the resource's name, and table filters match it. Tooltips and sentences
   (notices, body details) keep the names.
5. **The player is uncertain.** Where the simulation hides information
   (unknown technologies, unidentified life, unsurveyed bodies) the UI shows
   it as unknown, not as zero.
6. **Time is under control.** The player can pause at any moment, and
   important events pause the game by themselves.

## Screen layout

All in-game screens share one frame:

```
+---------------------------------------------------------------+
| Top bar: date | speed | key resources | alerts | menu         |
+--------+------------------------------------------+-----------+
|        |                                          |           |
| Nav    |            Main view                     | Details   |
| bar    |   (map or management screen)             | panel     |
|        |                                          |           |
+--------+------------------------------------------+-----------+
| Event log (collapsible)                                       |
+---------------------------------------------------------------+
```

- **Top bar**: game date, speed control, a few key empire numbers, alert
  icons, and the game menu button. As built: date, speed, and the
  population of all the player's colonies.
- **Nav bar**: buttons for the main screens, each with its key.
- **Main view**: the current map or management screen.
- **Details panel**: information about the selected object. Collapsible.
  Which selection it shows depends on the screen: F1, F2, F3, F4, F8, F9
  and F10 show the selected body (F1, F2, F3, F8, F9 and F10 the selected
  ship when no body is selected); F7 shows only the selected ship; F5 and
  F6 have no details panel and give its room to the main view. The
  selection itself is kept across screens. A body with a colony starts
  with a few lines on it: for the player's own colonies the type,
  population and whole facilities, for others the owner.
  For a body, habitability comes with its problems and the terraforming
  options that fix each. Long lines wrap to the panel's width, preferring
  to break after a comma; a "Label   value" line continues under its
  value. Details too tall for the panel scroll with the mouse wheel (three
  lines a step), with a scroll bar at the right edge; the scroll resets
  when the panel shows another object.
  Below a body's details (or a visited system's, on the galaxy map), and
  always in view when they scroll:
  "Rename" opens a text field (Enter saves, Esc cancels) and the die button
  (⚄, "Random name" on hover) rolls a new name. Names are unique among bodies and systems, ignoring
  case, and at most 40 characters. Renaming a system's star renames the
  system. Children still named by the default pattern follow their parent:
  renaming "Gliese 1234" makes "Gliese 1234 b" "Newname b", its moon
  "Newname b I", and the belts and companion likewise; children the player
  renamed keep their names, as does a child whose new name is taken. A colony always carries
  its body's name, so renaming the body renames the colony.
- **Event log**: recent events, newest first. Click an event to jump to its
  object. Collapsible.

The frame resizes with the window. Panels have minimum widths; below them,
the details panel overlays the main view instead.

## Screens

### Outside a game

| Screen | Purpose |
|--------|---------|
| Main menu | New game, load game, settings, quit. Before a game starts, these screens sit on a dimmed background picture (`assets/menu.jpg`, drawn by `assets/src/menu_background.py`). |
| New game setup | Galaxy and difficulty options (see [settings.md](settings.md#game-setup)), seed, start |
| Load game | List of saves with date, empire name, game date; delete save |
| Settings | Application settings (see [settings.md](settings.md#application-settings)), including master and music volume as percentages with - and + buttons |

### In a game

| Key | Screen | Purpose |
|-----|--------|---------|
| F1 | System map | Orbits, bodies, ships and stations of one star system; enemy fleets are red diamonds below their body |
| F2 | Galaxy map | Star systems, known routes, territory, fleets in FTL transit |
| F3 | Colonies | Table of all colonies with population, output, stability. Click a row to select the colony's body; double click opens it on F4. |
| F4 | Economy | Stockpiles, production, consumption, construction queues of the colony on the selected body; build button tooltips give the build time with one yard, and for power plants the MW one would make at this colony; plants that would make none here are not listed. When the selected body has none of the player's colonies, the view says so and lists the player's colonies with their population (click one to show it; the list scrolls with the mouse wheel), and < and > select the last and the first colony. Once a colony is shown, < and > step through the colonies (wrapping), selecting each one's body; they never select a body without a colony. Selecting a colony's body anywhere also makes it the colony F7 builds ships at. The colony's name is followed by its population (tooltip: needs met last month). "Resettlement: none/source/destination" marks the colony for passenger liners. "Terraforming: <option>" (once terraformers are known, on worlds that can be terraformed) cycles through the options this world allows; body details show the change since terraforming began. In the facility list, counts show hundredths of facilities moved by freighters (2.6), and a row with only a partial facility shows no staff; mines show the deposit left in parentheses. Facilities the colony lacks have rows with a count of 0, so their target can be set: those whose technology is known, that suit the body and that freighters can move. A deposit that cannot be mined yet has a row with 0 mines and no target. Rows with nothing built have no weight. Its Weight column has - and + for each facility's staffing weight (not power plants); "Staffing: automatic/manual" switches the colony between automatic weights and the player's, and changing a weight switches it to manual. Its Target column has - and + for the whole facilities the colony wants (not administrative centers); "Facility targets: automatic/manual" switches between automatic targets and the player's, and changing a target switches it to manual. Automated logistics moves facilities above a target to colonies below theirs. Under the stockpile, "Needs met" shows the share met of power (last day), food, housing, safety and consumer goods (last month), red below 80% (hardship) and green from 95% (prosperity). Under it, "Local effects" shows what acts on the colony's workforce: the free workers, red below the million automation needs to grow; "Society: driven/comfortable/complacent/decadent", hinting at the colony's decadence and saying when births have fallen below deaths; and the gravity strain (×1.00 at 1 g). Each line has a tooltip. Three columns: stockpile with the needs and local effects, facilities, and construction (automation, with the category weights right under "Construction: <mode>" and a show/hide button on that row to collapse them, as on the terraforming row, then the build buttons and the queue, each a list that scrolls with the mouse wheel; a show/hide button on the Build and on the Queue header collapses that list, the other list then takes the space, and each colony remembers it in the save). With terraforming known, "Terraforming (weights)" lists each option with - and + for its weight and a status in parentheses (needed, or too thin or too thick for the atmosphere; ok, upkeep: ok only while it runs, done, no need, n/a) (tooltip: rate, limits, daily goods, and why it is idle), and a target pressure row. A hide/show button on its header collapses the section; each colony remembers it in the save. Build buttons list only facilities whose technology is known, and have tooltips: what the facility makes or does, its staff and power, and its build cost and points. During a machine uprising the third column starts with the share the machines hold (tooltip: both sides' strength and what helps) and a button that closes or reopens the labs or factories they come from. |
| F5 | Research | One column per field: the field's label, focus slider and progress bar, one row each, above its technologies in the field's line order: a filled slot with its icon for each known one (tooltip: field, sub-area, core or starting, effect), an empty slot in place for each one not known, missed or not reached yet; the column header gives known of all; each column scrolls with the mouse wheel |
| F6 | Politics | Government (coalition loyalty, coup risk, reform), leader candidates, reforms, factions with loyalty and please, smear and suppress buttons, under them the policy toggles (those whose technology is known, total mobilization only during a war; the list scrolls with the mouse wheel), colony stability. With more than 25% of the workers idle, the government column shows the idle share and what it costs labor. Every button has a terse tooltip: its effects in numbers, the factions it angers (trait shifts for candidates, losers of power for reforms, satisfaction shifts and excluded policies for policies), and the current fatigue |
| F7 | Fleets | Ships and fleets, orders, ship classes. Long ship, order and destination lists scroll with the mouse wheel. A freighter at one of the player's colonies can load up to 100 t of any good the colony has in stock, and unload what it carries. Below that, one line per facility at the colony (name and count) with load buttons +0.01, +0.1 and +1 (capped by the count and the hold), and one line per facility aboard with -0.01, -0.1 and -1 to unload; tooltip: hold space per facility and that partial facilities do not work. Ship details list facilities aboard. A ship with a von Neumann module and a probe core at a belt has "Copy itself (<time>)", and shows its progress while it works. Ship class build buttons show the build time with all of the colony's shipyards on that ship; the designer shows it for one shipyard. < and > next to "Build at" pick the colony that builds ships; selecting a colony's body anywhere (F4 included) also picks it. M10: a "Defense" automation row; a "Resettlement" automation row; M11: "Design a ship class" opens the class designer in place of the four columns (a name of a class with no ships built or queued shows "Saving overwrites <class>"; see [ships.md](design/ships.md)); ship details show hull, firepower and troops. Orders also offer "Tow <ship>" (with a tow rig, for ships at the same body), "Release <ship>", "Scrap at the nearest shipyard", and "Scuttle" (asks for confirmation; tooltip: people aboard and the loyalty they cost). Scrap and Scuttle sit right below "Automatic", above the docked orders, so a long cargo and facility list never scrolls them out of view. Ctrl+click in the ship list adds or removes a ship and Shift+click selects a range; with several ships selected, the orders column offers "Scrap all at the nearest shipyard" and the destinations column "Send all to" the bodies of the last-picked ship's system, home, and the galaxy map selection. Each ship plans its own trip; refusals are counted in a notice. "Automatic: on/off" in a ship's orders switches it between automatic and manual (see [ships.md](design/ships.md)); with several selected, "Set all automatic" and "Set all manual". The ship list marks manual ships "(manual)", as do ship details. Below it, armed ships have "Bombard: on/off" once kinetic bombardment is known (see [ships.md](design/ships.md#military-technologies)). Under "Automatic", a helium-3 skimmer shows "skimming helium-3" or "bringing helium-3 to <colony>" (see [ships.md](design/ships.md#gas-giant-harvesting)); the designer and class tooltips show skimming and propellant refining rates. Class tooltips show the power used and made by reactors and by solar arrays at 1 AU; ship details show the share of its power use a ship has where it is (see [ships.md](design/ships.md#ship-power)). |
| F8 | Species | Known life: biospheres, alien species, contacts, diplomacy. M8: a list of bodies with known or suspected life and the biosphere policies. M9: known civilizations with level, form, territory, attitude, description and traits. M10: "Declare war" and "Offer peace" buttons for each contacted polity, and the losses of a war. A world that machines took is listed without a peace button until it is retaken. |
| F9 | Automation | All automation settings in one place. Built: every empire-wide area (research focus, politics, ship design, survey, logistics, defense, resettlement) with its mode, which a click cycles, and buttons to accept pending proposals; a second column lists each colony's construction mode and proposals, with "Set all colonies to" one mode. Next to each colony's mode, "Body" selects the colony's body and "Economy" also opens F4 on it. Policies stay on the screen named in each row. |
| F10 | Event log | Full searchable history of events. Built: a table of every event (date, level, text with "(auto)" for automation), newest first, sortable by column, filtered by any text in the filter box, scrolled with the mouse wheel. Clicking an event about a colony selects the colony's body; double click opens it on F4. |

The galaxy map exists from the start and shows everything the player has
detected (see [design/galaxy.md](design/galaxy.md#observation)): most stars
from the first day, dimmer and smaller objects as sensors improve or
observatories get closer.

### System map

- Draws the star(s), orbits as ellipses, bodies as circles, ships and
  stations as small markers.
- Bodies use a minimum on-screen radius so they stay clickable; labels hide
  when they would overlap.
- Asteroid and comet belts draw as faint rings. Clicking on or near a ring
  selects the belt (a body drawn over it wins) and outlines its edges;
  centering on a belt (Home, the galaxy list) centers on its star.
- The camera follows the selected body (a belt: its star) as it moves,
  checked every update. Panning does nothing while a body of the shown
  system is selected; to look at a fixed point, deselect it (click empty
  space or Escape). A body selected on another screen (F3, F9, F10) is
  followed when F1 shows its system; a body in another system is not.
- Zoom spans from the whole system to a single moon system. Zoom follows the
  cursor, or the selected body while one is followed.
- Orbit lines of moons fade out when zoomed far out.
- Unsurveyed bodies show only what can be observed from afar (orbit, rough
  size, rough type).

### Galaxy map

- Draws detected star systems as points colored by stellar class (O blue to
  M red), sized by brightness. An unresolved binary shows as one star.
- Shows explored status, owned systems, known alien territory, and ships in
  warp at their current positions with their course lines.
- Selecting a system shows its summary in the details panel; double click
  opens its system map (explored systems only).
- As implemented (M7): explored systems have a thin ring, systems with a
  colony a green ring; names show for owned and selected systems and when
  zoomed in. Fleets (F7) offers "send to" the system selected on the galaxy
  map for ships with a warp drive. Systems of known civilizations have a
  purple ring (M9).
- A "List" button at the top left (or L) swaps the map for a tree of the
  detected systems, nearest home first. Each explored system lists its
  bodies: stars, planets, then moons and belts under their parent, with
  kind, survey level, habitability and known deposits ("?" before an
  orbital survey). Unexplored systems are rows without bodies. Buttons
  cycle three filters: survey (any, unsurveyed, orbital+, landed),
  habitability (any, ≥1, ≥30) and deposit (any, any known, one raw
  resource); a text box filters by body name, or by system name for a
  whole system. Parents of matching bodies stay as dim rows; systems
  without a match, and unexplored systems while a filter is set, hide.
  Click a system's arrow to collapse it. Click selects a system or body;
  double click opens the system map on it. "Map" (or L) returns.

### Management screens

Tables with sortable columns are the default form. Every row links to its
object (click to select, double click to open its map). Every table has a
text filter box and scrolls with the mouse wheel.

## Controls

### Global

| Input | Action |
|-------|--------|
| Space | Pause / resume |
| 1 2 3 4 | Set speed 1 to 4 |
| = / - and keypad + / - | Speed up / slow down |
| F1 to F10 | Open screen (see table above) |
| Escape | Close dialog, clear selection, then open game menu |
| Ctrl+S | Quick save (does not also pan; plain keys ignore Ctrl combinations) |
| Ctrl+L | Quick load (asks for confirmation) |
| F12 | Toggle debug overlay |

### Map screens

| Input | Action |
|-------|--------|
| Left click | Select object |
| Ctrl+left click | Add a ship to the selection, or remove it (system map) |
| Left drag | Select the ships in the box; with Ctrl, add them (system map) |
| Double click | Open object (body detail, system map) |
| Right click | Context menu: orders for selected ships, actions on target |
| Right drag, middle drag | Pan |
| W A S D, arrow keys | Pan |
| Mouse wheel, Page Up / Page Down | Zoom |
| Home | Center on selected object, or on the home world |
| Tab | Cycle through objects of the current kind |

All keys are rebindable (see [settings.md](settings.md#controls)).

### Text boxes

Text boxes (filters, seed, empire name, renames, class names) edit like
ordinary text inputs. While one has focus, global and map keys are ignored.
The caret blinks and the selection is highlighted.

| Input | Action |
|-------|--------|
| Left click | Put the caret; with Shift, select up to the click |
| Left drag | Select |
| Left / Right | Move the caret one character |
| Ctrl+Left / Ctrl+Right | Move to the start of the previous word / the end of the next |
| Home / End | Move to the start / end |
| Shift with any move | Select |
| Ctrl+A | Select all |
| Backspace / Delete | Delete the selection, or one character |
| Ctrl+Backspace / Ctrl+Delete | Delete to the start of the word / the end of the next word |

Typing replaces the selection. Arrows, Backspace and Delete repeat when
held: first after 400 ms, then 30 times a second. Words are runs of letters
and digits. There is no clipboard: Ebitengine has no clipboard API.

## Time and alerts

- The top bar shows speed as a number (0 = paused, 1 to 4).
- Events have a severity: **info**, **notable**, **urgent**.
- Each event type has an auto-pause setting. Defaults: urgent events pause,
  notable and info do not. The player changes this per event type. Built (M13): Settings, then "Auto-pause: Open" lists every
  event type with a toggle.
- Urgent events also show a popup with a short text and buttons for the
  usual responses ("Go to", "Dismiss", and event-specific choices).

## Automation

The sketch asks for "plenty of options to automate almost anything". The UI
model:

- Each management area (colony construction, research focus, ship
  logistics, surveying, budget, policing, and so on) has a **mode**:
  - **Manual**: nothing happens without player orders.
  - **Advised**: the game proposes actions; the player confirms them.
  - **Automatic**: the game acts under a **policy** the player sets.
- Policies are a few sliders or choices per area (for example construction:
  priorities for industry, housing, research, defense). Not scripts.
- Automation can be set globally per area and overridden per colony, fleet
  or ship. Built per ship: a manual ship gets no automated jobs (F7).
- The automation screen (F9) lists all areas with their mode and policy.
- Actions taken by automation appear in the event log with an "auto" mark,
  so the player can see what happened and why.

The game must be playable with everything on Automatic; the player then
steers through policies and politics alone.

## Visual style

- Dark background (space), light text, a small set of accent colors.
- Stellar class colors follow real star colors (O blue, B blue-white,
  A white, F yellow-white, G yellow, K orange, M red).
- Color is never the only carrier of meaning; pair it with an icon, a shape
  or text, so the game stays usable with color vision deficiency.
- Default font: Go Regular and Go Mono (embedded). UI scale is a setting.

## Accessibility basics

- UI scale from 75% to 200%.
- All text at least 12 px at 100% scale.
- Rebindable keys.
- Tooltips stay open while the cursor is over them.
- No information conveyed by sound alone.
