"""Writes Brookhaven's inn, the Sleeping Bee, assets/maps/detail/inn.tmj:
    python3 tools/art/inn.py assets/maps/detail/inn.tmj
An ordinary Tiled map afterwards. One room: the innkeeper at the end of her
counter, beds along the back wall. The spawn "bed" is where the party wakes
after a night here, or after a lost fight (if it was the last inn the
party slept at). Map properties: "inn", its name; "morning", the line when
the party wakes there."""
import json, sys
out = sys.argv[1]
# Optional: the keeper's dialog and the spawn outside the door (on the main
# map) the exit leads to.
KEEPER = sys.argv[2] if len(sys.argv) > 2 else "innkeeper"
DOOR = sys.argv[3] if len(sys.argv) > 3 else "inn_door"
# The inn's name, and what the party is told when it wakes there.
TITLE = sys.argv[4] if len(sys.argv) > 4 else "the Sleeping Bee"
MORNING = sys.argv[5] if len(sys.argv) > 5 else "Morning. Marta's knock wakes you; the room smells of bread."
SPRITE = int(sys.argv[6]) if len(sys.argv) > 6 else 100
# The map the door leads out to (a detail map's name; "main" by default).
EXIT_MAP = sys.argv[7] if len(sys.argv) > 7 else "main"
W, H = 10, 9
DUNGEON = 1
WALL, FACE, TORCH, FLOOR, STEP, TABLE, STOOL, BED, BARREL = 0, 40, 29, 48, 49, 72, 73, 54, 66
plan = [
    "##########",
    "#==t==t==#",
    "#bfbfbfbf#",
    "#ffffffff#",
    "#ffffffrr#",
    "#cccfffff#",
    "#fffftsff#",
    "#ffffffff#",
    "####E#####",
]
assert all(len(r) == W for r in plan) and len(plan) == H
ground, deco, objs = [], [], []
def obj(name, typ, x, y, props=(), gid=None):
    o = {"id": len(objs) + 1, "name": name, "type": typ, "x": x * 16, "y": (y + (1 if gid else 0)) * 16,
         "width": 16, "height": 16, "rotation": 0, "visible": True,
         "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]}
    if gid:
        o["gid"] = gid
    objs.append(o)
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
        deco.append({"b": DUNGEON + BED, "c": DUNGEON + TABLE, "r": DUNGEON + BARREL, "s": DUNGEON + STOOL}.get(c, 0) if y > 1 else 0)
        if y > 1 and c == "t":
            deco[-1] = DUNGEON + TABLE
if KEEPER == "-":  # a generated place's: a guest may sit here (see scene/villages.go)
    obj("guest", "spawn", 7, 6, [("facing", "string", "left")])
if KEEPER == "-":  # a generated place's: the game puts a keeper here
    obj("keeper", "spawn", 4, 5, [("facing", "string", "down")])
else:
    obj(KEEPER, "npc", 4, 5, [("dialog", "string", KEEPER), ("facing", "string", "down")], DUNGEON + SPRITE)
obj("entrance", "spawn", 4, 7, [("facing", "string", "up")])
obj("bed", "spawn", 4, 3, [("facing", "string", "down")])
if DOOR == "-":  # a generated place's: back out of the door the party came in by
    obj("exit", "way_back", 4, 8)
else:
    obj("exit", "warp", 4, 8, [("to_map", "string", EXIT_MAP), ("to_spawn", "string", DOOR)])
m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
     "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
     "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
     "properties": [{"name": "inn", "type": "string", "value": TITLE},
                    {"name": "morning", "type": "string", "value": MORNING}]
                   + ([{"name": "generated", "type": "bool", "value": True}] if DOOR == "-" else []),
     "tilesets": [{"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"}],
     "layers": [
         {"id": 1, "name": "ground", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": ground},
         {"id": 2, "name": "deco", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": deco},
         {"id": 3, "name": "overhead", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": [0] * (W * H),
          "properties": [{"name": "overhead", "type": "bool", "value": True}]},
         {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "draworder": "topdown", "objects": objs}]}
with open(out, "w") as f:
    f.write(json.dumps(m, indent=1) + "\n")
