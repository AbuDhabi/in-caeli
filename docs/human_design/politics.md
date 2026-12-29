# Politics

## Stability

See also [human_design/economy.md](human_design/economy.md)

Stability is the representation of the orderliness and placidity of the general population (per
world or habitat). Low stability means the masses are angry about something, as distinct from the
elites. It is represented internally as a number, but to the player as a verbal category, hiding
the exact number.

## Central Government

Each world has a local government, whereas above them all sits the central government. It has a
seat on the capital world, but even on the capital world there a distinct local interests. The
central government has a faction alignment just like local governments, but does not need to be
the same faction as the local government of the capital world (this does cause the usual loyalty
problem, however).

## Loyalty

Each world has a loyalty metric, representing the local government's loyalty to the central 
government. It is also only verbally communicated to the player, much like decadence and stability.

Factors affecting loyalty between capital and other worlds:
- Relative strength (tiny colonies more loyal than populous ones).
- Relative decadence (less decadent societies resent rule by more decadent ones).
- Travel distance (closer worlds more loyal).
- Military ships in system (naval garrison increases loyalty).
- Native population (immigrants from homeworld more loyal than people born there).
- Faction in power (same faction is more loyal than cross-faction).
- Current investment in Patronage.

If loyalty drops low enough, a world may seek to demand independence (which the player may grant
or deny; in the latter case, causing further drop in loyalty), and/or to declare independence, 
(with or without other colonies also suffering from low loyalty), forming a new polity at war with
the player's central government.

## Factions

The general form and restrictions of the government is determined by what faction happens to be
at the reins of power, and thereby what ideological self-restrictions that imposes. This includes
but isn't limited to limits on jobs allocations and what policies can be enacted. Factions have
preferences for policies even when they aren't the ones setting them, which can make them more
or less happy than normal.

The three base factions (available at start of game) are: Populists, Militarists, Moralists.

Further factions can be unlocked with technology or due to conditions being met:
- Transhumanists: Society technology unlocks.
- Xenophobes: Finding intelligent aliens unlocks.
- Hedonists: Reaching maximum Decadence on any world unlocks.
- Luddites: Experiencing any dangerous technology-related accident unlocks.
- Uprights: Society technology unlocks.
- Technocrats: Society technology unlocks.
- Algocrat: Computing technology unlocks.

### Populists

Populists seek to please the masses of people (while retaining power and comfort for themselves,
of course). If they are in power, allocations to life support and indulgences cannot be
voluntarily lowered below required levels.

### Militarists

Militarists seek to increase and maintain the polity's military strength, despising weakness.
While they are in power, indulgences cannot be higher than half the required level.

### Moralists

Moralists seek to promote moral behaviour and look suspiciously upon novelty. While they are in
power, indulgences cannot be targeted higher than the required level and research allocation
cannot be higher than life support.

### Transhumanists

Transhumanists want to become superhuman in any and all senses. While they are in power, they
demand any and all policies related to their interests be in effect, and will be less loyal for
every one that is not.

### Xenophobes

Xenophobes believe all alien life is a potential threat to their existence, and seek to wipe it
out. When in power, they will be increasingly disloyal for tolerating or being friendly towards
aliens.

### Hedonists

Hedonists seek pleasure and demand all luxuries possible. While they are in power, all jobs not
needed for life support need to be allocated to indulgences.

### Luddites

Luddites fear technology and want less of it. When in power, they require that research allocation
be set to zero. They will be upset if any dangerous facilities are extant within their control.

### Uprights

Uprights seek to minimize corruption. While they are in power, they receive a modest bonus to 
loyalty, and become less loyal with Patronage allocation instead of more.

### Technocrats

Technocrats seek to advance research in all directions. When in power, research allocation must
be the highest allocation, or second highest if the highest is taken up by required life support
(not excess life support).

### Algocrats

Algocrats wish to be ruled by machines. When in power, their loyalty depends on their favored
policies being in effect and are made additionally happier if automated facilities are in use.

## Coups

Occasionally, a world government may suffer a coup d'etat. When this happens, the world stays
part of the same polity, but may be more or less loyal, and every coup temporarily decreases
stability of the place it affects. Not every coup is successful - if it is, the new faction rises
to power; if it isn't, the old faction stays in power and the pretender faction is suppressed.

This may even happen to the capital, changing the local government there, or to the central
government, replacing the faction thereof.

Coups are increasingly more likely as stability decreases. Patronage also affects coup chance;
the more support the local government receives, the less likely coups are and less likely they
are to succeed.

## Patronage

Ruling elites typically expect to receive some level of patronage in exchange for loyalty. The
Patronage job allocation does just this - the more you assign to it, the more loyalty you receive,
but the allocation does nothing else, so it competes with actually productive allocations.

Local governments demand some level of allocation at which they receive neither a bonus nor
penalty to loyalty. This level is dependent on stability - the more stable a world, the less
they expect.

## Civil wars

High decadence (moderately) and low stability (strongly) raise the probability of a civil war 
beginning on a world. One of the non-ruling factions rises in rebellion against the local 
government, with their initial strength rising with high decadence (strongly) and low stability 
(moderately). If they lose, the status quo is regained (minus casualties, and changes in
decadence due to warfare, etc). If they win, the rebels become a newly independent polity
at war with the central government.

Armies and marines which originated (ie. were trained from) the world's population, and are
actually stationed there at the time of the beginning of the civil war, join the rebels in 
proportion to which the population rebels (rounded in favor of the government). Rebels and
government forces get militia as per their controlled population in the normal ratio. Any
forces trained off-world always remain loyal to the central government in civil wars.

Before the local civil war is concluded, the player may choose to switch sides, at a cost of 
loyalty (significant) and stability (minor) on every world. If this is chosen, the sides flip:
the rebels become the new government (but still control exactly as much of the world as they 
had when this occurred), while the former local government becomes the rebels. Armies and
marines involved flip accordingly (with exception to off-world troops).

An active civil war on one world is an additional factor in civil wars starting elsewhere (in 
addition to decadence and stability).

## Relays

Within the capital system, entanglement relays are not essential, since light speed communications
are sufficiently fast. Everything out of the system needs an entanglement relay in order to stay
connected. If it isn't, contact is lost - you don't know where it is, what it's doing and cannot
command it. This means that if for some reason a colony (or multiple colonies) outside of the 
capital system would lose its relay, it automatically secedes and becomes an independent polity.
Until you get another relay in the system, you don't know what's happening there. There needs to
be just one relay per system, even if it's just a limited ship relay - those count too, in their
limits.

Relays are a network, which can split into multiple chunks, too, with natural consequences.

Contact can be re-established later, but the former subjects may or may not want to rejoin their
former overlords, particularly if it has been a long time since losing contact. More likely if it
wasn't very long and the detached parts aren't very strong compared to the central government's 
controlled colonies.
