"""Writes the old cellar outside Brookhaven, assets/maps/detail/cellar.tmj:
    python3 tools/art/cellar.py assets/maps/detail/cellar.tmj
An ordinary Tiled map afterwards. Three rooms: the entry (south) with a
lever that opens the first door; a store room (north-east) with a crate to
push onto a pressure plate, which opens the second door; and the back room
(north-west), where three bandits keep Hilde's crate in a chest. The
crate on the plate opens all three doors into the back room at once, so
the party can come in side by side; a lever inside opens them as well, so
nobody is shut in when the crate has been pushed off the plate. Puzzle objects (see internal/scene/puzzle.go): "lever" and
"plate" name the doors they work in "target"; "block" is pushed by walking
into it; "door" opens when every lever and plate wired to it is on."""
import sys
import tmj
out = sys.argv[1]
W, H = 16, 12
G = tmj.firstgids("dungeon", "worlds")
DUNGEON, WORLDS = G["dungeon"], G["worlds"]
WALL, FACE, FLOOR, STEP, CHEST = 0, 40, 48, 49, 89    # tinydungeon tiles
LEVER, PLATE, BLOCK, DOOR = tmj.names("worlds", "lever off", "plate", "block", "door closed")
assert (DUNGEON, WORLDS, LEVER, PLATE, BLOCK, DOOR) == (1, 133, 162, 164, 166, 167)
plan = [
    "################",
    "#fffffl#fffffff#",
    "#fCafff#fffffff#",
    "#ffffffDffBffff#",
    "#ffbfffDfffffff#",
    "#ffffbfDfffffff#",
    "#ffffff#ffffPff#",
    "########D#######",
    "#ffLfffffffffff#",
    "#ffffffffffffff#",
    "#ffffffSfffffff#",
    "#######E########",
]
assert all(len(r) == W for r in plan) and len(plan) == H
# A wall face under each wall that has floor below it, for depth.
ground = []
objs = tmj.Objects()
for y, row in enumerate(plan):
    for x, c in enumerate(row):
        if c == "#":
            below = plan[y + 1][x] if y + 1 < H else "#"
            ground.append(DUNGEON + (FACE if below != "#" and y > 0 else WALL))
        elif c == "E":
            ground.append(DUNGEON + STEP)
        else:
            ground.append(DUNGEON + FLOOR)
        if c == "L":
            objs.lever("lever_1", x, y, WORLDS + LEVER, "door_1")
        elif c == "l":
            # A way out of the back room: the doors open from inside too,
            # whatever became of the crate on the plate.
            objs.lever("lever_2", x, y, WORLDS + LEVER, "door_2a,door_2b,door_2c")
        elif c == "P":
            objs.plate("plate_1", x, y, WORLDS + PLATE, "door_2a,door_2b,door_2c")
        elif c == "B":
            objs.block("crate_1", x, y, WORLDS + BLOCK)
        elif c == "D":
            n = "door_1" if y == 7 else "door_2" + "abc"[y - 3]
            objs.door(n, x, y, WORLDS + DOOR, None if y == 7 else "any")
        elif c in "ab":
            n = sum(1 for o in objs if o["type"] == "npc") + 1
            kind = "bandit_archer" if c == "a" else "bandit"
            objs.enemy(f"bandit_{n}", x, y, DUNGEON + (86 if c == "a" else 111), kind, "right")
        elif c == "C":
            objs.pickup("hilde_crate", x, y, DUNGEON + CHEST, "crate",
                        "A chest, its lid forced. Inside: a crate stamped with Hilde's mark.")
        elif c == "S":
            objs.spawn("entrance", x, y, "up")
        elif c == "E":
            objs.warp("exit", x, y, "main", "cellar_door")
tmj.write(out, W, H, G, ground, objects=objs, properties=[("music", "mine")])
