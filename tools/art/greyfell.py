"""Writes Greyfell, the mining village south of Brookhaven, as a patch:
    python3 tools/art/greyfell.py assets/maps/patches/greyfell.tmj
An ordinary Tiled map afterwards (placed in main.world). The carrier's
road comes in at the north gate, where the cart stops; houses round a
square with a well; the inn (the Copper Kettle) and the store; and in the
south the hillside with the old mine's mouth.

Tile numbers are gids: Tiny Town from 1, Tiny Dungeon from 133, the worlds
sheet from 265 (as in town.tmj)."""
import json, random, sys

out = sys.argv[1]
W, H = 36, 28
TOWN, DUNGEON, WORLDS = 1, 133, 265
GRASS = [1, 2, 3]
COBBLE = 44
TREE_TOP, TREE, SMALL_TREE, BUSH = 5, 17, 29, 6
SIGN, WELL, WELL_TOP = 84, 105, 93
LAMP, LANTERN = WORLDS + 2, WORLDS + 3
FENCE_L, FENCE, FENCE_R = 81, 82, 83
STONE_FACE = 127            # a wall of dressed stone: the quarried hillside
TREE_TRUNKLESS = 7          # a round tree crown, for the woods on the hill
MINE_MOUTH = WORLDS + 168   # "door open": a dark doorway between stone posts
RED = {"roof": [53, 54, 54, 55], "wall": [65, 66, 68, 67], "door": [77, 89, 91, 80]}   # door in column 2
BLUE = {"roof": [49, 50, 50, 51], "wall": [61, 62, 64, 63], "door": [73, 85, 86, 76]}  # door in column 2

rnd = random.Random(48)
ground = [rnd.choice(GRASS + [1, 1, 1]) for _ in range(W * H)]
deco = [0] * (W * H)
over = [0] * (W * H)
objs = []

def at(layer, x, y, v):
    layer[y * W + x] = v

def obj(name, typ, x, y, props=()):
    objs.append({"id": len(objs) + 1, "name": name, "type": typ, "x": x * 16, "y": y * 16,
                 "width": 16, "height": 16, "rotation": 0, "visible": True,
                 "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]})

def house(x, y, kind):
    """A house 4 wide: roof on row y (overhead), walls on y+1 and y+2; the
    door at (x+2, y+2). Returns the door."""
    for dx in range(4):
        at(over, x + dx, y, kind["roof"][dx])
        at(deco, x + dx, y + 1, kind["wall"][dx])
        at(deco, x + dx, y + 2, kind["door"][dx])
    return x + 2, y + 2

def cobble(x0, y0, x1, y1):
    for y in range(y0, y1 + 1):
        for x in range(x0, x1 + 1):
            at(ground, x, y, COBBLE)

def tree(x, y):
    at(deco, x, y, TREE)
    at(over, x, y - 1, TREE_TOP)

# The border: woods all round, open at the north gate (17-18).
for x in range(W):
    for y in (0, H - 1):
        if y == 0 and x in (17, 18):
            continue
        at(deco, x, y, rnd.choice([SMALL_TREE, SMALL_TREE, BUSH]))
for y in range(1, H - 1):
    for x in (0, W - 1):
        at(deco, x, y, rnd.choice([SMALL_TREE, TREE if y > 1 else SMALL_TREE, BUSH]))
        if deco[y * W + x] == TREE:
            at(over, x, y - 1, TREE_TOP)

# The hill in the south: a quarried stone face along row 21 (the mine's
# mouth in its middle), and the wooded hill above it, out to the border.
for x in range(1, W - 1):
    at(deco, x, 21, STONE_FACE)
    for y in range(22, H - 1):
        at(deco, x, y, rnd.choice([SMALL_TREE, SMALL_TREE, BUSH, TREE_TRUNKLESS]))
at(deco, 17, 21, MINE_MOUTH)
# The mine's door: locked until Hale hands over his key (a lock piece; see
# internal/scene/puzzle.go), then the way into the mine.
obj("mine_door", "lock", 17, 21, [("key", "string", "mine_key"), ("keep", "bool", True)])
objs[-1]["gid"] = WORLDS + 167
objs[-1]["y"] += 16  # a tile object: y is its bottom
obj("to_mine", "warp", 17, 21, [("to_map", "string", "mine_1"), ("to_spawn", "string", "entrance")])
obj("mine_mouth", "spawn", 17, 22 - 2, [("facing", "string", "down")])
obj("mine_sign", "sign", 19, 20, [("dialog", "string", "mine_sign")])
at(deco, 19, 20, SIGN)
cobble(17, 13, 18, 20)       # the way up to the mine

# The road from the gate down to the square.
cobble(17, 0, 18, 12)
obj("north_gate", "road_end", 17, 0)
obj("cart_stop", "cart_stop", 19, 2)
at(deco, 19, 2, SIGN)
obj("cart_arrival", "spawn", 17, 3, [("facing", "string", "down")])
obj("start_greyfell", "spawn", 18, 14, [("facing", "string", "down")])

# The square with its well.
cobble(12, 12, 23, 16)
at(deco, 15, 14, WELL)
at(over, 15, 13, WELL_TOP)
for (x, y) in ((12, 11), (23, 11), (12, 17), (23, 17)):
    at(deco, x, y, LAMP)
    at(over, x, y - 1, LANTERN)

# The inn (the Copper Kettle), west of the road; the store, east of it.
door = house(6, 4, BLUE)
cobble(door[0], door[1] + 1, door[0], 7)
cobble(door[0], 7, 16, 7)
obj("to_kettle", "warp", door[0], door[1], [("to_map", "string", "kettle"), ("to_spawn", "string", "entrance")])
obj("kettle_door", "spawn", door[0], door[1] + 1, [("facing", "string", "down")])
obj("kettle_sign", "sign", door[0] + 2, door[1] + 1, [("dialog", "string", "kettle_sign")])
at(deco, door[0] + 2, door[1] + 1, SIGN)

door = house(25, 4, RED)
cobble(door[0], door[1] + 1, door[0], 7)
cobble(19, 7, door[0], 7)
obj("to_supplies", "warp", door[0], door[1], [("to_map", "string", "supplies"), ("to_spawn", "string", "entrance")])
obj("supplies_door", "spawn", door[0], door[1] + 1, [("facing", "string", "down")])
obj("supplies_sign", "sign", door[0] - 2, door[1] + 1, [("dialog", "string", "supplies_sign")])
at(deco, door[0] - 2, door[1] + 1, SIGN)

# Homes round the square: the foreman's (west), the widow Brannock's
# (east), two cottages further out.
for x, y, kind, name in ((5, 11, RED, "foreman"), (26, 11, BLUE, "brannock"), (3, 16, BLUE, "cottage_w"), (28, 16, RED, "cottage_e")):
    door = house(x, y, kind)
    cobble(door[0], door[1] + 1, door[0], door[1] + 1)
    obj(name + "_door", "sign", door[0], door[1], [("dialog", "string", "locked_door"), ("solid", "bool", True), ("bump", "string", "locked_door")])
    obj(name + "_home", "spawn", door[0], door[1] + 1, [("facing", "string", "down")])
cobble(7, 13, 11, 13)
cobble(24, 13, 28, 13)

# Gardens, fences and trees to fill the green.
for x in range(3, 8):
    at(deco, x, 9, FENCE if 3 < x < 7 else (FENCE_L if x == 3 else FENCE_R))
for x in range(28, 33):
    at(deco, x, 9, FENCE if 28 < x < 32 else (FENCE_L if x == 28 else FENCE_R))
for (x, y) in ((2, 3), (12, 3), (23, 3), (33, 3), (2, 13), (33, 13), (9, 18), (26, 18), (13, 9), (22, 9)):
    tree(x, y)
for (x, y) in ((4, 7), (11, 5), (24, 5), (31, 7), (10, 16), (25, 16), (14, 19), (21, 19)):
    at(deco, x, y, rnd.choice([SMALL_TREE, BUSH]))

# Places people go during the day (spawns), and the people.
for name, x, y, facing in (("well_side", 16, 15, "left"), ("square_n", 19, 12, "down"), ("square_e", 22, 14, "left"),
                           ("garden_e", 30, 10, "down"), ("gate", 19, 4, "up"), ("mine_watch", 16, 19, "down")):
    obj(name, "spawn", x, y, [("facing", "string", facing)])
def npc(name, x, y, sprite, facing, schedule=""):
    props = [("dialog", "string", name), ("facing", "string", facing)]
    if schedule:
        props.append(("schedule", "string", schedule))
    obj(name, "npc", x, y + 1, props)  # a tile object: y is its bottom
    objs[-1]["gid"] = DUNGEON + sprite
npc("hale", 16, 19, 87, "down", "06:30 foreman_home; 08:00 mine_watch; 12:00 well_side; 13:00 mine_watch; 18:00 square_e; 21:00 foreman_home")
npc("tobin", 16, 15, 88, "left", "07:00 cottage_w_home; 09:00 well_side; 17:00 square_n; 20:00 cottage_w_home")
npc("brannock", 30, 10, 100, "down", "06:00 brannock_home; 09:00 garden_e; 15:00 square_n; 20:00 brannock_home")
npc("wil", 10, 8, 110, "down")
objs[-1]["properties"].append({"name": "hide_if", "type": "string", "value": "wil_joined"})
npc("pip", 19, 4, 85, "up", "07:00 cottage_e_home; 08:00 square_e; 11:00 gate; 15:00 square_n; 19:00 cottage_e_home")

m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
     "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
     "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5,
     "nextobjectid": len(objs) + 1,
     "properties": [{"name": "surround", "type": "string", "value": "land"},
                    {"name": "margin", "type": "int", "value": 4},
                    {"name": "settlement", "type": "string", "value": "village"},
                    {"name": "title", "type": "string", "value": "Greyfell"}],
     "tilesets": [{"firstgid": TOWN, "source": "../../tilesets/tinytown.tsj"},
                  {"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"},
                  {"firstgid": WORLDS, "source": "../../tilesets/worlds.tsj"}],
     "layers": [
         {"id": 1, "name": "ground", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": ground},
         {"id": 2, "name": "deco", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": deco},
         {"id": 3, "name": "overhead", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": over,
          "properties": [{"name": "overhead", "type": "bool", "value": True}]},
         {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "draworder": "topdown", "objects": objs}]}
with open(out, "w") as f:
    f.write(json.dumps(m, indent=1) + "\n")
