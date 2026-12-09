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
