"""Writes a shop's room; by default Brookhaven's general store:
    python3 tools/art/store.py OUT [KEEPER DOOR [SPRITE]]
    python3 tools/art/store.py assets/maps/detail/store.tmj
KEEPER is the keeper's name and dialog, DOOR the spawn outside the shop's
door (on the main map) the exit leads to, SPRITE the keeper's name in
people.py. KEEPER and DOOR "-" make a generated place's shop: a "keeper" spawn
(the game puts the keeper there) and a way_back exit. tools/art/regen.py
has the arguments of each shop (store, supplies, village_shop).

An ordinary Tiled map afterwards. One room: the shopkeeper behind the end
of his counter, shelves and barrels of goods."""
import sys
import tmj
out = sys.argv[1]
KEEPER = sys.argv[2] if len(sys.argv) > 2 else "shopkeeper"
DOOR = sys.argv[3] if len(sys.argv) > 3 else "store_door"
SPRITE = sys.argv[4] if len(sys.argv) > 4 else "oskar"
W, H = 10, 9
G = tmj.firstgids("dungeon", "people")
DUNGEON = G["dungeon"]
WALL, FACE, TORCH, FLOOR, STEP, TABLE, STOOL, SHELF, BARREL = 0, 40, 29, 48, 49, 72, 73, 63, 66
plan = [
    "##########",
    "#==t==t==#",
    "#hfhfrrhh#",
    "#ffffffff#",
    "#ccccffff#",
    "#ffffffrr#",
    "#ffffffff#",
    "#ffffffff#",
    "####E#####",
]
assert all(len(r) == W for r in plan) and len(plan) == H
ground, deco, objs = [], [], tmj.Objects()
for y, row in enumerate(plan):
    for x, c in enumerate(row):
        if c == "#":
            ground.append(DUNGEON + WALL)
        elif c == "=":
            ground.append(DUNGEON + FACE)
        elif c == "t" and y == 1:
            ground.append(DUNGEON + TORCH)
        elif c == "E":
            ground.append(DUNGEON + STEP)
        else:
            ground.append(DUNGEON + FLOOR)
        deco.append({"h": DUNGEON + SHELF, "c": DUNGEON + TABLE, "r": DUNGEON + BARREL, "s": DUNGEON + STOOL}.get(c, 0) if y > 1 else 0)
        if y > 1 and c == "t":
            deco[-1] = DUNGEON + TABLE
if KEEPER == "-":  # a generated place's: the game puts a keeper here
    objs.spawn("keeper", 5, 4, "down")
else:
    objs.npc(KEEPER, 5, 4, tmj.person(G, SPRITE), dialog=KEEPER)
objs.spawn("entrance", 4, 7, "up")
if DOOR == "-":  # a generated place's: back out of the door the party came in by
    objs.way_back(4, 8)
else:
    objs.warp("exit", 4, 8, "main", DOOR)
tmj.write(out, W, H, G, ground, deco, objects=objs,
          properties=[("generated", True)] if DOOR == "-" else [])
