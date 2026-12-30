# Terraforming

## Habitability

Represents how livable a given world is. At minimum level, it's little different from being exposed to the
vacuum of space, and requires extreme measures to survive - therefore high life support allocation. At
maximum level, it is optimal for the given species, and requires minimal life support allocation.

For habitability to have a chance to be above minimum value:
1. World needs a solid surface.
2. Gravity needs to be in the tolerable band for the species.
3. Air pressure needs to be in the tolerable band for the species.

Beyond those, dose-dependent factors are:
1. Temperature.
2. Atmospheric composition, ie. breathability of the air.
3. Moisture (also ice vs water).
4. Radiation.

Once habitability is above minimum, that represents a world where some terrestrial life can live unprotected
and humans can spend at least some time outside without preparations equivalent to stepping into vacuum, and
life support allocations required are lower proportionally to how habitable the world is.

Habitability does not define how many people can live on a world; world size alone does that.

Until a world gets its habitability above minimum, it has strict limits on how many colonists can live there.
The initial colony founded by a colony module equipped ship should provide living space for 10% more than the 
total amount of colonists it could have brought plus crew (regardless if it was loaded). A colony like this
spends its unused industry output on constructing additional living space (infrastructure), up to the maximum 
the world can hold based on its size.

See also: [human_design/economy.md](human_design/economy.md)

## Health

Non-optimal gravity, temperature, moisture, radiation and atmospheric factors also affect the death and 
fertility rates of populations on a world, and can in combination make a world a net population sink.

## Orbital habitats

Orbital habitats are essentially small (or not so small) artificial worlds, and are treated each as a colony.
Amount of population that can live in them is restricted, and life support allocation is equivalent to a 
zero habitability world. When in orbit above an actual world, they get half its resource richness (to account
for the difficulty of getting resources to orbit); otherwise their indulgences, industry and research cannot
be above zero, and everything goes to life support.

See also: [human_design/ships.md](human_design/ships.md)

## Increasing habitability

Technology eventually unlocks the ability to terraform worlds for suitability to the species. 

1. Temperature.
    - Affected by atmospheric pressure and composition (eg. greenhouse gases).
    - Affected by moisture (ice vs water have different albedo).
2. Atmosphere.
    - Pressure can be reduced or increased.
    - Composition can be changed.
    - Facility responsible: Atmospheric processor (requires extra life support output).
3. Moisture.
    - Can be added, but not reduced.
    - Affected by temperature (ice vs water).
    - Method of adding: towed comets/asteroids.
4. Radiation. 
    - Affected by atmospheric pressure.
    - Affected by stellar properties and distance.
    - Affected by lack or presence of magnetic field.
    - Facility responsible: Magnetic field generator (requires extra life support output).

### Terraforming modules

Ships equipped with terraforming modules can deploy (similar to founding a colony) into an an atmospheric 
processor (and a relay facility if the ship has a relay module) on a world. This creates an empty colony
with no infrastructure or population, but the atmospheric processor is automated and can function as though
it had 50k people running it. To upgrade the colony to a proper one, one needs to send an actual colony
ship, in which case the colony gains infrastructure (and population if it was loaded) and retains the 
atmospheric processor (it is converted to a regular one).

Terraforming modules are meant for automated ships, since a crewed ship would leave its crew without means
to live. The designer should warn about this, but not prevent it because terraforming modules can also be 
used to instantly add an atmospheric processor facility to an existing colony. Crew goes to colony 
population; if it has no place to live, it could die.

