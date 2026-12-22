# Technologies

All 150 technologies, by field, in line order (the order breakthroughs reach
them). "Core" technologies are always unlocked. Entries marked "(no effect
yet)" unlock only a name: no code uses the policy, action or component.
Output bonuses (+x%) are all in effect.

Snapshot of `internal/sim/tech.go` at commit f4e83ca; the Physics and
Engineering lists were revised after it and are implemented as written here.

## Physics

1. Entanglement relay (core): FTL communication; relay ship component; relay station facility.
2. Fusion reactor (core): +25% power; fusion reactor ship component; nuclear plants stop burning fissiles.
3. Fusion drive (core): fusion drive component.
4. Gravimetric sensors: +50% survey speed.
5. Warp drive (core): warp drive ship component (warp speed 0.1), warp fuel tank ship component.
6. Gas giant harvesting (core): helium-3 mining at gas giants; helium-3 skimmer and propellant refinery components.
7. Interferometric telescopes: detection range +1, survey telescope (survey 3).
8. Perovskite solar cells: +10% solar power.
9. Multiplexed entanglement: 50% fewer relays needed per unit of population.
10. Compact relays: miniature relays and ship component relays +50% range.
11. Laser sails: Laser sail facility, laser sail ship component; having both reduces propellant cost of acceleration and deceleration from/to body.
12. Neutrino detectors: detection range +1, +50% survey speed.
13. Tuned warp coils: tuned warp drive (warp speed 0.15).
14. Room-temperature superconductors: +15% power, +25% industry.
15. Gravitational wave astronomy: detection range +1, +50% survey speed.
16. Pulsed fusion propulsion: pulsed fusion drive ship component.
17. Long-coherence entanglement: miniature relays and ship component relays no longer have limited range; standard size facilities converted to small (refund half the resource difference).
18. Aneutronic fusion: +25% power.
19. Shaped-field warp drive: shaped-field warp drive (warp speed 0.25).
20. Solar gravitational lens: detection range +1, +50% survey speed.
21. Antimatter catalysis: +30% power. Dangerous: nuclear plant accidents; enables the safety regulation policy.
22. Magnetic nozzles: non-warp drive speed +50%.
23. Lattice warp fields: lattice warp drive (warp speed 0.4).
24. Antimatter drive: antimatter drive ship component.
25. Casimir cavity storage: +50% power.

## Engineering

1. Orbital assembly (core): shipyard facility, ship construction module (miniature construction yard when in orbit).
2. Closed-loop life support (core): habitat facility (1.65 gravity strain).
3. Automated mining (core): +20% mining, automated mine facility (requires no staff, but still requires power).
4. Modular construction: +25% construction capacity.
5. Carbon nanotube production: +10% industry.
6. Rotating habitats (core): nullifies habitat gravity strain.
7. Asteroid capture (core): allows towing (with tug component) asteroids/comets from belts to add unmined resources to body (even ones it did not have initially).
8. Regolith sintering: +10% construction capacity.
9. Deep crust drilling: +15% mining.
10. In-orbit additive manufacturing: +50% ship construction speed.
11. Space elevator: +15% construction capacity.
12. Inflatable habitats: inflatable habitat facility (much cheaper and lighter than standard habitats).
13. Metastable metallic hydrogen: +25% exhaust velocity of spacecraft.
14. Lunar mass drivers: +20% mining.
15. Graphene laminates: +20% industry.
16. Kilometer-scale trusses: -25% required hull points per ship size.
17. Asteroid hollowing: hollow asteroid habitats (allow construction of habitats directly from unmined resources at asteroid/comet belts).
18. Plasma ore separation: +25% industry.
19. Self-healing alloys: self-healing hull component (ships with it repair hull damage without repair facilities).
20. Arcologies: arcology facility (increases maximum population limit of body better than habitats).
21. Rotating skyhooks: skyhook launches (doubles the effective amount of spaceports for loading/unloading time).
22. Orbital rings: +40% construction capacity.
23. Solar furnaces: +50% mining.
24. O'Neill cylinders: O'Neill cylinder facility (enormous type of habitat with integral solar power and farms).
25. Diamondoid structures: +50% industry.

## Computing

1. Industrial robotics (core): +15% industry.
2. Planetary data networks (core): +10% research.
3. Scientific machine learning (core): +10% research.
4. Autonomous probes: autonomous probe core (uncrewed automated ships).
5. Logistics optimization: +5% industry; "automated logistics planning" (no effect yet).
6. Quantum cryptography: secure communications policy (no effect yet).
7. Predictive maintenance: +5% power, +5% mining.
8. Digital twins: +10% construction capacity.
9. Delay-tolerant networking: +5% research.
10. Neuromorphic processors: +10% research.
11. Swarm robotics: +10% mining.
12. Homomorphic encryption: private data commons policy (no effect yet).
13. Exocortex implants: +10% research.
14. Fault-tolerant quantum computing: +10% research.
15. Robot scientists: +10% research.
16. Zero-knowledge auditing: transparent ledgers policy (no effect yet).
17. Molecular assemblers: +20% industry.
18. Quantum internet: +5% research.
19. Strong AI: +30% research. Dangerous: research lab accidents; enables the safety regulation policy.
20. Self-replicating machines: +30% industry. Dangerous: factory accidents.
21. Swarm intelligence: coordinated drone swarms (no effect yet).
22. Whole-brain emulation: uploaded minds policy (no effect yet).
23. Algorithmic administration: AI ministers policy (no effect yet).
24. Post-quantum cryptanalysis: codebreaking (no effect yet).
25. Reversible computing: +10% power.

## Biology

1. Vertical farming (core): +20% farm output.
2. Gene therapy (core): public gene therapy policy (no effect yet).
3. Synthetic photosynthesis (core): +25% farm output.
4. Xenobiology: study alien biospheres (surveys can identify life).
5. Tailored crops: +15% farm output.
6. Gravity adaptation: −50% gravity strain.
7. Biomining: +10% mining.
8. Cryogenic suspension: cryo berths (no effect yet).
9. Precision fermentation: +10% farm output.
10. Gene drives: gene drives (no effect yet).
11. Longevity treatments: longevity treatments policy (no effect yet).
12. Artificial wombs: artificial wombs policy (fertility floor 50%, angers the clergy).
13. Atmospheric processors: terraformer facility and terraforming.
14. Cultured meat: +10% farm output.
15. Radioprotective genes: radiation-hardened colonists policy (no effect yet).
16. Printed organs: organ printing policy (no effect yet).
17. Xenoprotein chemistry: +10% farm output.
18. Pioneer microbes: seed pioneer microbes (no effect yet).
19. Neural regeneration: neural repair policy (no effect yet).
20. Xenopharmacology: xenopharmaceuticals policy (no effect yet).
21. Engineered soil ecosystems: +10% farm output.
22. Pantropy: −25% gravity strain.
23. Biosphere design: designed ecosystems (no effect yet).
24. Alien symbiosis: alien symbionts (no effect yet).
25. Negligible senescence: ageless citizens policy (no effect yet).

## Society

1. Planetary administration (core): colonial charters policy (no effect yet).
2. Mass media analytics (core): state media policy (no effect yet).
3. Predictive policing (core): predictive policing policy (no effect yet).
4. Computational planning: +5% industry; five-year plans policy (no effect yet).
5. Universal higher education: +10% research.
6. Behavioral economics: nudge units policy (no effect yet).
7. Federal charter: federation policy (no effect yet).
8. Cultural preservation: heritage programs policy (no effect yet).
9. Digital government: digital government policy (no effect yet).
10. Citizens' assemblies: citizens' assemblies policy (no effect yet).
11. Memetic engineering: memetic campaigns policy (no effect yet).
12. Total surveillance: total surveillance policy (no effect yet).
13. Universal basic income: basic income policy (no effect yet).
14. Restorative justice: restorative justice policy (no effect yet).
15. Prediction markets: +5% industry.
16. Interstellar law: interstellar code policy (no effect yet).
17. Frontier mythology: frontier myth policy (no effect yet).
18. Social credit: social credit policy (no effect yet).
19. Narrative warfare: narrative warfare policy (no effect yet).
20. Chartered companies: chartered companies policy (no effect yet).
21. Liquid democracy: liquid democracy policy (no effect yet).
22. Xenosociology: contact protocols (no effect yet).
23. Neural privacy law: cognitive liberty policy (no effect yet).
24. Post-scarcity economics: +10% industry.
25. Century planning: century plans policy (no effect yet).

## Military

1. Kinetic interceptors (core): defense facility; kinetic interceptor (attack 10).
2. Space warfare doctrine (core): troop bay; standing navy policy (no effect yet).
3. Composite armor (core): composite armor (HP 100).
4. Coilguns: coilgun (attack 25).
5. High-energy lasers: laser battery (attack 30).
6. Whipple shielding: Whipple shield (HP 40).
7. Boarding doctrine: marine corps policy (no effect yet).
8. Electronic warfare: ECM suite (no effect yet).
9. Close-in laser defense: point defense laser (HP 60).
10. Orbital minefields: lay minefields (no effect yet).
11. Nuclear shaped charges: nuclear shaped charge (attack 40).
12. Railguns: railgun (attack 45).
13. Reactive armor: reactive armor (HP 150).
14. Droplet radiators: heat-sink armor (HP 70).
15. Distributed command: distributed command policy (no effect yet).
16. Kinetic bombardment: orbital bombardment (no effect yet).
17. Ground-based laser batteries: planetary laser batteries (no effect yet).
18. Particle beams: particle beam (attack 60).
19. Boron nitride armor: boron nitride armor (HP 200).
20. Deterrence doctrine: deterrence policy (no effect yet).
21. Bomb-pumped X-ray lasers: X-ray laser warhead (attack 70).
22. Orbital fortresses: orbital fortresses (no effect yet).
23. Plasma magnetospheres: magnetic shield (HP 120).
24. Relativistic kinetic weapons: relativistic kill vehicle (attack 120).
25. Total mobilization: total mobilization policy (no effect yet).
