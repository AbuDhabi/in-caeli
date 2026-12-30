# Broad sketch

In Caeli is a space colonization and exploration simulator. Player leads a planetary (then interplanetary and interstellar) government.



## Inspirations

Sid Meier's Alpha Cenutauri, Master of Orion 1, Steve Walmsley's Aurora 4x, Dwarf Fortress, The Dictator's Handbook.

## Core gameplay

Starting with a single planet, the player leverages that to expand into their own stellar system, and then beyond. This requires
political, economic and military management. Celestial objects need to be explored, colonized, and developed. Once encountered,
alien species need to be handled, depending on their relative level of development. Raw resources need to be converted into usable ones
and various machines, big and small, constructed. Populations need to be kept under control.

The game has no victory condition, you can only lose (or stop playing), but the fun is in the losing.

## User interface

More detail in [docs/human_design/interface.md](docs/human_design/interface.md)

2D graphics. Mouse and keyboard input. There should be plenty of options to automate almost anything, so that the player can focus
on what they find interesting to manage, as opposed to micromanagement of everything.

Saves do not need to be compatible between versions.

## Game universe

Broadly, real-world physics and biology should be followed, with exceptions necessary for fun to be had and the basic idea of the game
to make sense. Some form of relatively fast interstellar travel needs to be possible; alien life - whether microbial or technological -
needs to exist; command and control technology to manage such vast governance - needs to be assumed.

### Galaxy

Procedurally generated. Various settings configurable by the player when setting up a new game. 

#### Solar systems

Distribution of various types of systems should broadly follow known science, and systems generated for the game need to be plausible
from a scientific perspective. Generation process should mimic known principles of celestial lifecycles. Terminology used in game,
such as stellar classes, should be familiar to people interested in the topic.

Limited terraforming should be possible, within reasonable plausibility of what advanced technology and enormous amounts of resources
can do. Both relatively quick and long terraforming options should exist. 

More detail in [docs/human_design/terraforming.md](docs/human_design/terraforming.md)

#### Alien life

Should be there, but not particularly commonplace. Most celestial bodies are to be completely lifeless just as in the real world. A
variety of biological and technological advancement among alien biospheres should be possible, from microbes, through multicellular
xenoflora and xenofauna, up to sapient technological civilizations which may be a gradient of primitive to comparable to the player
in terms of technology. Alien life should often be difficult to recognize at first, but should be plausible in terms of biology and
emergent psychology.

More detail in [docs/human_design/aliens.md](docs/human_design/aliens.md)

#### Technology

Based on real world concepts, including theoretical ones which are plausible but not yet developed by humans. Necessary exceptions:
1. Faster-than-light communications. Otherwise interstellar management is practically impossible, and interplanetary - implausible.
2. Faster-than-light travel. A sacrifice to gameplay, since we don't want a "waiting 500 years" simulator here to get anywhere.

Those two exceptions should be low-hanging fruit; FTL comms should be a research project the player can do shortly after starting
the game (or just unlocked at start); necessary for command and control out of system. FTL travel needs to be gated after FTL comms, 
and allows leaving the home system to explore, exploit and colonize. Only one kind of FTL technology should be possible, not multiple 
competing ways of getting around, but upgrades on the basic technologies should be possible to obtain. What I'm thinking is some kind of 
"entangled particle" technobabble for FTL comms and "spacetime warping" for FTL travel. Sublight travel should also have a place for
in-system movement.

One key mechanic of technological advancement is that the player should be operating mostly blind. They get to pick avenues of focus
for their research, but don't get to pick what kind of technological advances they get. Additionally, they don't get guaranteed 
technologies beyond basic ones in the various categories, but rather get random picks, which means they might struggle in some areas 
in particular games, adding to replayability since no game will have an optimal path to take if they don't get the same techs every 
time.

Space craft are to designable by the user from components unlocked with technology.

More detail in [docs/human_design/technology.md](docs/human_design/technology.md) and [docs/human_design/ships.md](docs/human_design/ships.md)

#### Politics

Known, abstract principles of politics apply and much of the player's job is to keep control and focus, preventing unrest, rebellion,
coups, conquest by alien powers (if and when encountering any suchlike), demographic collapse, world-destroying accidents, decadence
and the like. While the player will remain in control of the game even through coups, revolutions and changes of government (since
the player represents a sort of abstract shadowy cabal steering things from behind the scenes; not literally, loyalty and control are
towards the government, it's just a bullshit explanation how the player steers things), they will lose the game if they lose all their
people.

More detail in [docs/human_design/politics.md](docs/human_design/politics.md)


#### Economy

Some planetary economy management needs to be present, but not micromanaging building farm #3526.

More detail in [docs/human_design/economy.md](docs/human_design/economy.md)
