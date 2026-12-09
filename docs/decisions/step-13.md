# Step 13: decisions

Your choices were:
- new city-style interiors for town inns and shops;
- farms, camps and ruins as the points of interest, without caves;
- wild groups that move only a few tiles;
- fetch jobs and named beasts (I read "both" that way, without escorts).

Below are the calls I made within those, with the reason for each.

## 13.0: towns and cities

- **The inn and the shop:** the two buildings whose doors are nearest the
  middle of the town's square or the city's station plaza. Building
  layouts stay as they were; only those two doors change. There are no
  signposts, because city buildings have shopfronts.
- **New interiors in the RPG Urban style** (`tools/art/city_interiors.py`).
  RPG Urban has no proper interior set, so they are improvised:
  - sidewalk slabs as the floor, the tan flat roof as walls, framed
    windows on the back wall;
  - **inn:** a reception counter, benches, a bin, and stairs up to the
    rooms, which the party comes down in the morning;
  - **shop:** crates of produce along the walls.
  - The crates, bench, counter, bins and stairs are now solid in the
    tileset. None of them is used in the generated streets.
- **Keepers** look like the city crowd. The shop is "<Town> Market", and
  inn names, prices and stock work as in villages.
- **The notice board** stands on the square or plaza, on a row kept free
  of trees and benches.
  - Some towns' centres fall outside their own plan, on water. Glenminster
    is one, so it has no square. There the board goes on the nearest open
    plaza or lawn, with free tiles all round, and the inn and shop are
    the buildings nearest the town's centre.
- **Deliveries from towns go by bus,** to neighbouring towns on the road
  network, and from cities by train. That is further than village
  parcels, so they pay more: the pay grows with distance as before. The
  notice says "by bus" or "by train".

## 13.1: farms, camps and ruins

- **The points of interest already existed** in the settlement data:
  small places, one per 1 km cell (70% of cells), on dry land and away
  from bigger places. Nothing was drawn for them. Now each is, by the
  seed, a **farm** (40%), a **bandit camp** (30%) or a **ruin** (30%).
- **Small, fixed layouts** round the centre (`infra/poi.go`). Nothing is
  laid on a path that happens to cross, or on water, and no trees grow on
  them.
  - **Farm:** a farmhouse (a village house), two fenced fields of crops, a
    barrel and the farmer.
  - **Camp:** a dirt clearing, three tents (Tiny Battle's huts), a log
    pile, a strongbox and three guards.
  - **Ruin:** a square of old flagstones inside broken stone walls (never
    blocked in the middle of a side, so there's always a way in), a chest
    and guards.
- **Filled in while the party is near,** like the wild groups:
  - **The farmer** has a name from the seed. They warn of the nearest
    camp or ruin within 1.5 km, with its direction, and spare two honey
    cakes once per farm.
  - **The guards** come back a day after being beaten, like wild groups.
    By distance from Brookhaven:

    | Distance | Camp guards | Ruin guards |
    |---|---|---|
    | nearest | bandits | wisps |
    | further out | bandits with an archer | spiders and wisps |
    | further still | bandits with an archer | spiders and bats |
    | beyond 9 km | raiders | raiders with spiders |

  - **The chest can be taken once,** for good (saved like the hand-placed
    chests). It holds coins plus an item, both better farther out:

    | Distance | Camp chest | Ruin chest |
    |---|---|---|
    | nearest | 12 coins and a tonic | 15 coins and smelling salts |
    | beyond 9 km | 45 coins and smelling salts | 60 coins and a mail shirt |

    Ruins pay better than camps.
- **The art is improvised from Tiny Town and Tiny Battle,** with no
  campfire. A small set of camp and ruin tiles (tents, a fire, rubble,
  columns) would lift them.

## 13.2: wandering

- **Wild groups, and the guards of camps and ruins, mill about:** now and
  then (every one to three seconds) a member steps one tile, never more
  than 3 tiles from its spot. A step it can't take turns it to face that
  way instead.
- **They still fight only on sight,** like before. Moving round makes
  them harder to sneak past: their line of sight changes as they turn.
- **They don't chase the party yet,** as you asked: just a few tiles.

## 13.3: fetch jobs and bounties

- **Boards now offer three jobs a day:** a clearing, a delivery, and a
  third that is a fetch or a bounty, chosen by the seed and the day.
- **Fetch:**
  - **The job:** bandits' stolen goods from a camp, or an old relic from a
    ruin, 300 m to 1.5 km from the board.
  - **The item:** while the job is in hand, a bundle (Tiny Dungeon's grey
    chest) lies beside the place's chest. Taking it marks the job done,
    and the pay is claimed at the board, which takes the item.
  - **The guards are still there,** so it's usually a fight.
  - **Pay:** 15 coins and 12 XP, +10 each per tier farther out.
- **Bounty:**
  - **The beast:** it has a name from the seed ("Hollow Tom One-Eye") and
    is out in open country 300 m to 1.2 km away. It exists only once the
    job is taken, and only while the party is near.
  - **The fight:** it carries its name, and the boss music plays.
  - **Three kinds** by distance, each with its own armour drop:

    | Distance | Beast | HP | Fights with | Drops |
    |---|---|---|---|---|
    | nearer | dread bat | 30 | bites, a stunning spit | Batwing cloak (guard 1, HP +4) |
    | further out | broodmother spider | 50 | fangs, webs | Spider-silk vest (guard 2, HP +2) |
    | beyond 9 km | ogre | 80 | claw, tail sweep | Ogre hide (guard 3, HP +4, not for Bryn) |

    The armour gives players a reason to hunt farther out.
  - **Pay:** the bounty is twice the beast's coins plus 20, and half its
    XP plus 10, on top of the fight's own XP, coins and drop.
- **Not done:**
  - giving up a job (you're stuck with it until done; at most three);
  - time limits on jobs;
  - more beast sprites: the dread bat and the broodmother reuse the bat
    and spider sprites, and the ogre is Tiny Dungeon's cyclops;
  - checking beast fights with the balance simulation. The broodmother
    and ogre sit between the mine's spiders and the lake horror.
