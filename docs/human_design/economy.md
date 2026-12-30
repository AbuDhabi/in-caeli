# Economy

Planetary economies need to have a population with accurate number of people; no abstract pops. 
Allocation of these people into jobs is the bulk of the economic gameplay. Only a fraction of the
population is mature and fit to work (children, elderly, ill, etc - might not be). Manipulation of
the knobs does not yield instant results; political and technological factors affect the rate at
which actual worker allocations align with targets.

## Worker allocation

The jobs are:
1. Life Support: the bare necessities of subsistence.
    - On high habitability worlds, this means food production and distribution, sanitation and 
      pollution control.
    - On low habilitability worlds, this additionally means keeping air inside and breathable, 
      water available, temperature right, etc.
    - On maximum habitability worlds, it's a small fraction of the population. On minimally 
      habitable ones, vast majority must do this to survive.
    - Above required levels, small bonus to population growth. Below required levels - deaths, 
      loss of decadence, instability.
2. Indulgences: consumer goods and services people want but don't need.
    - Minimum required level set primarily by decadence.
    - Below required levels, instability and loss of decadence.
    - Above required levels, stability and gain of decadence.
3. Industry: production capacity available to the government.
    - Required to build facitilies and space ships.
4. Research: generates research points which unlock new technologies.
5. Patronage: Transfers of wealth to government supporters keep them loyal.
    - Some amount is expected by local governments; affects loyalty and coup chance.
    - See also: [human_design/politics.md](human_design/politics.md)

Each of these has an output, and the output for a given amount of people can change with 
location (eg. world richness) and unlocked technology.

Certain facilities (such as the atmospheric processor) may have additional uses for life support
over the bare necessities of survival.

Industry output not allocated momentarily to construction goes towards infrastructure.

## Infrastructure

Infrastructure of a world is an abstraction of its critical and less-critical systems and
facilities. Leftover industry output (not used to build things at the moment) goes into
build up and maintenance of infrastructure. Infrastructure is on a scale of zero to the
maximum population a planet can hold. The cost of building infrastructure is fixed per point,
but investment has to counter a decay which is slow at low levels, but very rapid at high
levels of infrastructure.

On uninhabitable worlds (minimum habitability value), infrastructure determines how many
people can live there at all. On these worlds, maintenance is covered (assumed under the high
life support allocations) for infrastructure actually used, but may decrease for the extra
living space.

On habitable worlds, it gives a bonus to all outputs proportional to how complete it is (ie.
vs the maximum value it can have), up to 25% bonus to life support, indulgences, industry and 
research.

## Decadence

Decadence is a measure of how collectively effective a population is. With low decadence, the
population reproduces quickly and desires few luxuries; indulgences allocation is low. With 
high decadence, population reproduces slowly (which can be too slow for replacement, never mind
growth) and requires massive allocation of indulgences. Decadence is independent of stability,
but tends to coincide with it. Over time, decadence tends to rise, possibly kept in check by low
world habitability, ground combat, orbital bombardment and policies.

## Stability

See also [human_design/politics.md](human_design/politics.md)

Stability represents the placidity and obedience of the population to the government. Low
stability means unrest, disorder and disobedience. High stability means order, internal peace
and following orders.

Maximum stability means, among other things, that the job allocations will actually be obeyed
(eventually). Less than that means some compromise between that and what the population requires
in terms of life support and indulgences, proportional to the instability. At minimum value,
deviance from life support and indulgences are essentially ignored, and other allocations change
very slowly. More stability - quicker changes, closer to the targets. Less stability - slower
changes, compromised to some extent by life support and indulgences requirements.

## Resources

Natural resources are treated abstractly, per type of world. Rocky worlds have abundant mineral
and/or liquid resources to fuel spacefaring economies. Icy worlds are poor, but still capable of
supporting industry to a lesser extent. Richer worlds provide more output of every job allocated,
it's much the same kind of effect that technologies have (but technologies only improve things).

## Trade Goods

Economies naturally generate trade goods in proportion to their size. This represents refined
resources, consumer goods, utility machines, components, electronics, etc. Trade goods are 
useless on the world they were created on, but boost output on other worlds.

The maximum amount of their own generated trade goods, in tons, that a world can store is equal
to the current population. Similarly, foreign trade goods can be stored up to that same amount,
but are a separate capacity.

When a world has trade goods from another world in storage, it uses them to boost output. One
ton of foreign trade goods doubles the output of 1 worker for 100 days, and gets used up
gradually.

If there are two colonies on a world, for instance due to conquest or uplift of another species,
the two colonies automatically exchange trade goods without need for freighters.

## Facilities

Facilities are a binary distinction; either a world has something, or it doesn't. Industry output
is used to build them.

1. Atmospheric processor (changes atmosphere, see [human_design/terraforming.md](human_design/terraforming.md)).
2. Magnetic field generator (generates magnetic field, see [human_design/terraforming.md](human_design/terraforming.md)).
3. Shipyard (allows construction of space ships, see [human_design/ships.md](human_design/ships.md)).
4. Entanglement relay (allows instant communication without range limits).
5. Propulsion laser (combined with the laser sail ship module, allows reducing propellant costs to/from world, see [human_design/ships.md](human_design/ships.md)).
6. Automated mine (increases industry output by 25%).
7. Automated research lab (increases research output by 25%, dangerous: can cause AI uprising).
8. Automated factory (increases industry output by 25%, dangerous: can cause AI uprising).
9. Fortifications (doubles ground combat power).
10. Defense laser (can attack enemy ships in orbit).
11. Fuel refinery (supplies propellant for ships, and helium-3 if in a habitat around a ice or gas giant).
12. Munitions factory (resupplies ship munitions).

## Founding

Founding a colony requires a colony module (see [human_design/ships.md](human_design/ships.md)), but works
whether or not colonists are loaded into the colony ship - the population becomes either the colonists and
the ship's crew, just the ship's crew, or nobody in case the ship was fully automated. New colonies
get a free entaglement relay even if the ship didn't have one (the relay is priced into the colony module).


