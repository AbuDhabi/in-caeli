# User interface

Specification of the In Caeli user interface: screens, layout, controls and
principles. Implementation notes are in [architecture.md](architecture.md#client).

Status: specification. Nothing below is built yet unless it says so or the
[roadmap](roadmap.md) marks it done. The screens before the redesign
(milestone M14) are described in git at `cfe0bbf`.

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
   how it was computed ("Research 72 a day = 2 × √(1 296 000 workers / 1 000) × richness 1").
   Exception (human): stability, loyalty and decadence show as words, never as
   numbers. Their tooltips list the causes by weight, marked ++, +, − or −−,
   see [politics.md](design/politics.md#what-the-player-sees). A test looks for
   such numbers in the texts of the game.
   As implemented: tooltips are terse references, not tutorials. Every
   button, automation mode, policy, setting on the new game screen and
   table column whose meaning is not obvious has one: mode buttons say what
   each mode does, build buttons give costs and output, ship classes and
   modules their numbers, and colony, event and galaxy list tables tip
   their headers.
   Tooltips also show over menu screens.
   Jobs and facilities have small colored icons, drawn with vector shapes
   about the size of the text, next to their names on F3 and F4.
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
- **Nav bar**: buttons for the main screens, each with its key. The one for
  Fleets shows the number of selected ships, "F7 Fleets (3)": they can get
  their orders there.
- **Main view**: the current map or management screen.
- **Details panel**: information about the selected object. Collapsible.
  Which selection it shows depends on the screen: F1, F2, F3, F4, F8, F9
  and F10 show the selected body (F1, F2, F3, F8, F9 and F10 the selected
  ship when no body is selected); F7 shows only the selected ship; F5 and
  F6 have no details panel and give its room to the main view. The
  selection itself is kept across screens. A body with a colony starts
  with a few lines on it: for the player's own colonies the type,
  population and whole facilities, for others the owner.
  For a body, habitability comes with its problems and what fixing each
  alone would gain. Long lines wrap to the panel's width, preferring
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
  renamed keep their names, as does a child whose new name is taken. A surface
  colony always carries its body's name, and habitats start with it ("Mars
  habitat 1"), so renaming the body renames them.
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
| Load game | List of saves with date, empire name, game date, 12 at a time, scrolled with the mouse wheel; delete save |
| Settings | Application settings (see [settings.md](settings.md#application-settings)), including master and music volume as percentages with - and + buttons |

### In a game

| Key | Screen | Purpose |
|-----|--------|---------|
| F1 | System map | Orbits, bodies, ships and stations of one star system; enemy fleets are red diamonds below their body |
| F2 | Galaxy map | Star systems, known routes, territory, our ships in systems and in warp |
| F3 | Colonies | Table of our colonies and those that left us, not of alien worlds: name, kind (surface or habitat type), population and limit, habitability, richness, workers in each job, industry and research points, the faction in power, stability and loyalty in words with their causes as tooltips, contact. The jobs' columns are headed by their icons. A habitat shows no habitability. Click a row to select the colony's body; double click opens the colony on F4. Built. |
| F4 | Economy | One colony: its jobs, society, facilities and projects. See [Economy screen](#economy-screen-f4). |
| F5 | Research | One column per field: the field's label with a focus switch, and its progress bar, above its technologies in line order: a filled slot with its icon for each known one (tooltip: field, sub-area, core or start, effect), an empty slot for each one not known, missed or not reached yet; the column header gives known of all; each column scrolls. The focus switch is on for at most one field; its tooltip says that focus doubles this field, halves the others and loses a quarter of all points. The top shows research points a day, the mode of the focus automation and, in Advised mode, a button that accepts its proposal. Built. |
| F6 | Politics | Demands, policies and worlds, see [Politics screen](#politics-screen-f6). |
| F7 | Fleets | Ships, orders and ship classes. See [Fleets screen](#fleets-screen-f7). |
| F8 | Species | Known life: biospheres, alien species, contacts, diplomacy. M8: a list of bodies with known or suspected life and the biosphere policies. M9: known civilizations with level, form, territory, attitude, description and traits; also polities that left the player, with their worlds, and when and why they left. M10: "Declare war" and "Offer peace" buttons, and the losses of a war. The tooltip of "Declare war" names the worlds we share with them, where the colonies would fight at once, and both strengths. A world that machines took is listed without a peace button until it is retaken. M18: how much we know about a species and how to learn more; more is shown the more we know (see [design/life.md](design/life.md#information)); why there is no diplomacy, what keeps them from space, and whether they could be ruled; M23: the conditions they are at home in, and how well they fight; switches to call them and to uplift them. The list scrolls with the mouse wheel. |
| F9 | Automation | All automation settings in one place. The first column has every empire-wide area (research focus, politics, ship design, survey, resettlement, trade, defense, comet towing) with its mode, which a click cycles, and buttons to accept pending proposals. The second has a row per colony with its workers mode and construction mode, the proposals of each under it, and "Set" buttons above that give all colonies one mode. "Body" selects the colony's body and "Economy" also opens F4 on it. Policies stay on the screen named in each row. Built. |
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
- Bodies with colonies, habitats included, have the same [halos](#galaxy-map) as
  systems (human); those of a belt run outside it. A moon that is too close to its
  planet to show gives its halo to the planet.
- The camera follows the selected body (a belt: its star) as it moves,
  checked every update. Panning does nothing while a body of the shown
  system is selected; to look at a fixed point, deselect it (click empty
  space or Escape). A body selected on another screen (F3, F9, F10) is
  followed when F1 shows its system; a body in another system is not.
- Zoom spans from the whole system to a single moon system. Zoom follows the
  cursor, or the selected body while one is followed.
- Orbit lines of moons fade out when zoomed far out.
- Ships are selected with a click or by dragging a box around them; Shift or
  Ctrl adds to the selection. Their number shows on the Fleets button.
- Unsurveyed bodies show only what can be observed from afar (orbit, rough
  size, rough type).

### Galaxy map

- Draws detected star systems as points colored by stellar class (O blue to
  M red), sized by brightness. An unresolved binary shows as one star.
- Shows explored status, owned systems, known alien territory, and ships in
  warp at their current positions with their course lines.
- Our other ships are one mark above the star of their system, with their
  number if there is more than one; so are ships that travel through warp
  together. If only some of them are selected, it says how many, "2 of 7".
- Ships are selected as on the system map: a click on a mark selects all its
  ships, and a box all ships of the marks in it; Shift or Ctrl adds them, and a
  click with either on a mark that is selected already removes its ships. A plain click
  elsewhere clears the selection.
- Selecting a system shows its summary in the details panel; double click
  opens its system map (explored systems only).
- **Halos** (human): rings around a star show whose colonies are in its system, one
  for each kind there is, from the inside: green for ours, yellow for neutral human
  states, purple for neutral aliens, red for hostile ones of any species.
  Hostile is who is at war with us, or in contact and hostile toward us (decision).
  Only polities we know of count; of aliens we know their territory. The details
  panel names all who hold the system and says who is hostile.
- Explored systems without a colony of ours have a thin gray ring inside the
  halos; names show for owned and selected systems and when zoomed in.
- A "List" button at the top left (or L) swaps the map for a tree of the
  detected systems, nearest home first. Each explored system lists its
  bodies: stars, planets, then moons and belts under their parent, with
  kind, survey level, habitability and richness ("?" before an
  orbital survey). Unexplored systems are rows without bodies. Buttons
  cycle four filters (human):
  - Survey: any, unsurveyed, orbital only, orbital or landed, landed.
  - Habitability: any, unimprovable 0, improvable 0, ≥1. A 0 is improvable if an
    [atmospheric processor](design/terraforming.md#atmospheric-processor) could raise
    it with some targets, automatic or set by hand, whether or not the technology is
    known. Giants, belts, scorched worlds, those with too little or too much gravity and those that
    cannot hold air are not.
  - Richness: any, ≥0.5, ≥0.9.
  - Colonies, on the surface and in orbit: any, none, has any, has ours. Those of
    aliens count once we have found their polity.

  A star matches a filter only if a habitat is adrift in its system. A text box
  filters by body name, or by system name for a
  whole system. Parents of matching bodies stay as dim rows; systems
  without a match, and unexplored systems while a filter is set, hide.
  Click a system's arrow to collapse it. Click selects a system or body;
  double click opens the system map on it. "Map" (or L) returns.

### Management screens

Tables with sortable columns are the default form. Every row links to its
object (click to select, double click to open its map). Every table has a
text filter box and scrolls with the mouse wheel.

### Economy screen (F4)

Built. The rules are in [design/economy.md](design/economy.md).

The header names the colony, its body, population and limit, habitability
and richness (a habitat's no habitability). < and > step through the colonies, habitats at the same body
after its surface colony. Selecting a body with several colonies shows the
first; a row of tabs under the header picks the others. A body without a
colony of the player's shows the list of colonies instead. A colony out of
contact shows its last known state with its age, and its buttons are off. A
habitat in tow is listed at the system's star; a line under the header says who
tows it where and when it arrives, and its job targets cannot be changed.

Each column scrolls by itself with the mouse wheel. The terraforming rows,
the projects and the build list each have a show/hide button; the choice is
kept with the save. A text that does not fit is cut, and its tooltip starts
with the whole of it; that holds for every screen with buttons and lines, and for tables.

| Column | Contents |
|--------|----------|
| 1 Jobs and society | Allocation mode, and in Advised mode a button that accepts the proposed targets. Two lines per job: name, workers and the result, then the target with a slider and - and + buttons (1% each) and the actual share. The result is for life support and indulgences the share of the need met (red below 100%), for industry and research points a day, for patronage the loyalty it gives or costs as a mark, red if it costs some; its tooltip has the share that the local government expects. Moving one slider shows how the other targets would change in proportion, and letting go sets them; "lock" on a job keeps its target. Automation ignores locks. The tooltip shows how the need or output is computed; that of the target also says at which share the people settle, if they do not obey it in full. Under them: how fast workers change jobs; policy weights for industry and research; society (driven to decadent, with births below deaths); health strain with its causes; births, deaths and yearly growth; stability and loyalty in words, with their causes as tooltips; the faction in power, whose tooltip names its limits, which are also marked on the sliders; the militia, and the armies and marines with those in training, and - and + to demobilize and mobilize one (the tooltip has the reservists, and the share trained elsewhere), each with a row per day of mobilization orders: people, day ordered, day due; once known, robot armies and marines with a button each that adds a unit to the projects, with price and time; "Resettlement: none/source/destination". |
| 2 Facilities and terraforming | One row per facility that is known or built: its icon, name and state (built, in the queue with progress, or a build button with price and time at the present output). Dangerous ones carry a warning mark. A built one can be torn down after a confirmation. A facility that cannot work here says why, in full in its tooltip. Under them, with an atmospheric processor or magnetic field generator: for pressure, oxygen and greenhouse strength the present value, the target with - and +, automatic or manual, the change a year and the years left; water with the comets still needed; the field on or off; and the habitability now and at the targets. |
| 3 Projects | Construction mode and proposal. Infrastructure: on a habitable world its level and what it adds to output, on another for how many people it is, red when it is full; the tooltip has its decay and what the industry can build a year. [Trade goods](design/economy.md#trade-goods): its own and foreign ones in store, and what the foreign ones add to output; the tooltips have what is made and used up a day and the room for them. The queue: name, points done of all, time left; buttons to move up, down and remove. "Build ships and habitats" lists the classes and habitats that can be built here, with price and time. A habitat made from a belt's rock is marked free and goes on next to the others. The time left counts the projects before it; one that waits for a shipyard or the end of a blockade says so. During a machine uprising this column starts with the share the machines hold and the button that closes the job they come from; during a civil war with the share the rebels hold, both strengths in the tooltip, and a button to side with the rebels, after a confirmation. While the colony fights another on its world, a line names it, with both strengths in the tooltip as far as we know them. |

### Politics screen (F6)

Built. The rules are in [design/politics.md](design/politics.md). Three columns,
each scrolling by itself.

| Column | Contents |
|--------|----------|
| 1 Government | The central government: its faction in power, its seat (the capital), the faction of the local government there, and which of the policies known the central government forbids, in words. **Waiting for an answer**: each demand for independence with "Grant" and "Deny", each polity that wants to rejoin or offers peace with "Accept" and "Refuse", and the time left. The mode of the politics automation, with its proposals in Advised mode. **Factions**: those that exist, with the number of our worlds each rules; the tooltip gives its limits, what else makes it loyal, and which known policies it wants and rejects. |
| 2 Policies | The toggles: those whose technology is known, total mobilization only in a war. A forbidden one is off, dimmed, and says who forbids it. The tooltip names the factions that forbid it and those that want it, as far as they exist, and gives effects in numbers, but the price in stability and loyalty with marks. |
| 3 Worlds | A sortable table: name, faction in power, stability, loyalty, contact. Tooltips on stability and loyalty list the causes; the one on the faction gives its limits, the policies it wants and rejects, and which faction would be the likeliest to try a coup. Click selects the body, double click opens F4. |

A demand for independence, a war with rebels, a civil war, lost contact, an offer of peace and a polity that
wants to rejoin are [urgent events](#time-and-alerts) and pause the game. A coup does not.

### Fleets screen (F7)

Built. The rules are in [design/ships.md](design/ships.md). Four columns,
each scrolling by itself:

1. **Ships**: a scrolling list with name (it starts with the first word of
   the class, and the tooltip has all of it), place, job, "(manual)" and "(no
   contact, <age>)". Ctrl+click adds or removes a ship, Shift+click selects a
   range. [Fleets](design/ships.md#fleets) come first, each as one row with its
   number, size and place, and a button that shows or hides its ships. A click
   on the row selects them all; Ctrl+click adds or removes them.
2. **Orders** of the selected ship where it is: automatic or manual; for a ship with a colony module, where it
   [colonizes by itself](design/ships.md#automatic-colonization): never, in its system or
   anywhere; [bombard](design/ships.md#orbital-bombardment) nothing, military targets or all, and
   what it bombards now; whether [troops drop](design/ships.md#ground-combat) by themselves
   or only on order, and at an enemy colony whether they fight or what stops them, with the
   order to drop them or to call them back; refuel the ships here, or
   from a [tanker](design/ships.md#tankers) here; refuel at the nearest refinery or, with fuel scoops, giant; scrap at the nearest
   shipyard; scuttle (with a confirmation); found a colony or deploy a terraformer here, on an empty world or at a colony; load and
   settle people, with the numbers, where [their species](design/life.md#subject-species) is accepted; load and unload
   [trade goods](design/ships.md#cargo), in tons; land soldiers and load marines or an army, of people or robots; send the marines of a captured ship back to troop ships, the spare ones or all; tow and release a ship, habitat,
   asteroid or comet; copy itself. A ship without contact shows why
   its orders are off. With several ships selected: refuel, scrap or
   scuttle all, all automatic, all manual, where they colonize by themselves, what they bombard and whether troops drop, and load and settle people, goods and soldiers for all of them that orbit
   the colony, with the totals; form a new fleet or add them to a selected one.
   Ships in a fleet can leave it, and a whole fleet can be disbanded.
3. **Go elsewhere**: "Pick on galaxy map", then the system the ship is in, by
   name, and "Pick on system map"; see
   [Picking a destination](#picking-a-destination). Under them the destination,
   the arrival and, for a warp trip, a warning if the system is out of contact or has no
   known giant to refuel at. "Cancel order"
   [calls the trip off](design/ships.md#cancelling-an-order). "On arrival" lists
   [what the ship can do there](design/ships.md#orders-for-the-arrival), first
   "Just go there"; the one it will do is marked, and the list of ships names it
   too. With several ships selected the choice is for those that can do it, or
   for a whole fleet; ships with different destinations can only be sent
   somewhere together or have their orders cancelled.
4. **Building**: for a colony with a shipyard, the classes with price and
   time there, which join its project queue, shown under them as on F4. For
   a ship with construction modules, its own queue and the classes and
   habitats it can build where it is. "Design a ship class" opens the class
   designer in place of the columns.

Ship details show propellant and helium-3, crew, people
aboard, soldiers, supplies in days and for how many people awake, cargo and where it was made, power share, hull, firepower with its range, missiles left,
interception, jamming and contact. A ship
short of [crew or automation](design/ships.md#losing-crew-or-automation) shows
how much is left and the strength it works at. One that drifts for want of them
shows when it is lost; the ship list says that it drifts too. An automated ship
shows a crew of 0, but still its colonists, passengers and soldiers, how full
its stores are when nobody aboard is awake, how many sleep in cryo, and how many
of those awake live on waste recycling. The class
designer shows the same for a full ship, with the crew that automation replaces
and any berths that it leaves unused. Automation
rows for survey, resettlement, trade, defense and comet towing are at the bottom of
column 1.

#### Picking a destination

The buttons open the galaxy map or the map of the ship's system. There a
double click sends the selected ships to what it hits, and F7 comes back with
the destination in both the list of ships and the third column. The ships just go
there at first. A line at the top of the window says so while it lasts.

- On the galaxy map a double click on an explored system opens its map, to pick
  a body there. An unexplored system has no map yet: the ships go to its
  primary star. In the list a click picks a body, and a double click a system,
  in the same way.
- On the system map a click selects a body or belt and shows its details, and a
  double click picks it; ships are ignored. The camera does not follow the
  selected body meanwhile.
- The tooltip of a destination has the warnings of the third column.
- If no ship can go, a notice says why and the map stays open for another try.
- Escape goes back to F7; opening any screen but the two maps ends it too.

## Controls

### Global

| Input | Action |
|-------|--------|
| Space | Pause / resume |
| 1 2 3 4 | Set speed 1 to 4 |
| = / - and keypad + / - | Speed up / slow down |
| F1 to F10 | Open screen (see table above) |
| Escape | Close dialog, stop picking a destination, clear selection, then open game menu |
| Ctrl+S | Quick save (does not also pan; plain keys ignore Ctrl combinations) |
| Ctrl+L | Quick load (asks for confirmation) |
| F12 | Toggle debug overlay |

### Map screens

| Input | Action |
|-------|--------|
| Left click | Select object |
| Shift or Ctrl+left click | Add a ship to the selection, or remove it (system map); all ships of a mark (galaxy map) |
| Left drag | Select the ships in the box; with Shift or Ctrl, add them (both maps) |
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
- Events have a severity: **info**, **notable**, **urgent**. Urgent is what has
  begun or is about to happen and what the player can still act on. What is
  over and done is notable at most, however bad (human).
  - Urgent: life support below the need, a ship out of supplies, growing
    unrest, a demand for independence or an offer that waits for an answer, a
    colony about to govern itself for lack of contact, the start of a war or
    civil war, an enemy fleet that is coming or has arrived, a blockade, the
    start of a bombardment of our worlds or of a ground war with another colony on
    the same world, a machine uprising, the end of the game.
  - Notable: accidents, natural disasters, damage by riots, how battles, wars and
    uprisings went, coups and other changes of government, worlds that left,
    first contact and news of other polities, discoveries of life,
    breakthroughs and forgotten technologies.
- Each event type has an auto-pause setting. Defaults: urgent events pause,
  notable and info do not. The player changes this per event type. Built (M13): Settings, then "Auto-pause: Open" lists every
  event type with a toggle.
- Urgent events also show a popup with a short text and buttons for the
  usual responses ("Go to", "Dismiss", and event-specific choices).

## Automation

The sketch asks for "plenty of options to automate almost anything". The UI
model:

- Each management area (colony allocation and construction, research focus,
  surveying, politics, and so on) has a **mode**:
  - **Manual**: nothing happens without player orders.
  - **Advised**: the game proposes actions; the player confirms them.
  - **Automatic**: the game acts under a **policy** the player sets.
- Policies are a few sliders or choices per area (for example construction:
  priorities for industry, housing, research, defense). Not scripts.
- Automation can be set globally per area and overridden per colony, fleet
  or ship. Built per ship: a manual ship gets no automated jobs (F7), and does
  not [fetch helium-3](design/ships.md#automation-of-ships) when idle.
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
