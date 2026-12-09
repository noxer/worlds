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
