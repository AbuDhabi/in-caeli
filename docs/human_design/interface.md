# Interface

## Galaxy screen

Systems should be indicated with halos depending on polities with colonies there. Different
colors for own colonies, neutral human colonies, neutral alien colonies and hostile colonies
of any race.

## System screen

The same halo color coding as in the galaxy screen should apply to bodies in the system
view, so the player has a clear idea where important things are.

### List Mode

In list mode, filtering bodies should be possible by:
- Survey (any, unsurveyed, orbital only, orbital or landed, landed)
- Habitability (any, unimprovable 0, improvable 0, >=1)
- Richness
- Colonization (any, no colonies, has any colony, has our colony)

## Ship selection

Ships listed on Fleet screen can be selected singly, or more than one with Ctrl or Shift (as
is common selection convention for these keys).

## Fleets

Ships can be grouped into fleets with showable/hideable members. Fleets can be ordered to do
something as a whole.

## Ship orders at location

Available as a list in the Fleet screen. This is things the ship can do where it currently is,
and those that don't require any specific location. These include, but are not limited to:
- Scuttle
- Scrap at nearest shipyard
- Refuel at nearest refinery
- Refuel at nearest giant (if ship has scoops)
- Load/unload cargo/passengers

## Ship to go elsewhere and do something

In another column next to the orders at location, there should first be an option to pick the
destination from the galaxy map. When clicked the user is switched to the galaxy map, where he
can select either on the list the specific destination body or double click a star on the map
whereupon the system view opens and the user can double click the destination body. Once 
selected, the view switches back to the fleet screen with the selection indicated at both the
ship's list item and under the destination picker button. Initially, the ship is ordered just
to go to the body. Under the picker and selected destination, things to do at the destination
are listed as buttons with the go-to option indicated as selected. The user can select a 
different action to do at the location. There should also be a "cancel order" button when
there is an order given.

As an alternative to the galaxy screen selection, there is also a select destination on the 
system map. The system is the one where the ship currently happens to be, and which one it is
should be clearly shown. If this option is used, a similar procedure as above should be used,
with the exception of skipping the galaxy selection step and going directly to the system
step.

## Galaxy and system map ship selection

Ships can be selected by click-and-drag rectangle selection, and shift-clicking them in
addition or replacement to the rectangle method. When ships are selected this way, indicate
it with a number on the Fleet screen button label to indicate to the user that they have
ships selected and can order them from there.

Very similarly, it should be possible to select ships on the galaxy map.
