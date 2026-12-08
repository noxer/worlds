"""Writes the carrier's cart, assets/maps/detail/cart.tmj:
    python3 tools/art/cart_interior.py assets/maps/detail/cart.tmj
An ordinary Tiled map afterwards. Conventions as on the ferry: map property
"vehicle"; a spawn "aboard"; an object of type "vehicle_exit" at the tail
board (bump: cart_exit); the benches are signs with dialog "cart_seat".
The "ferry sea" tiles round the wagon are transparent: the game draws the
country passing by under them, all round (the cart rides along the middle
row, to the right). The horse walks ahead, the carrier on his bench."""
import json, sys
out = sys.argv[1]
W, H = 13, 7
WORLDS, DUNGEON = 1, 177
DECK, OPEN, BENCH, TAILBOARD = 96, 97, 98, 99
N, E, S, Wd = 1, 2, 4, 8
RAIL = {m: 100 + k for k, m in enumerate((N, E, S, Wd, N | Wd, N | E, S | Wd, S | E))}
HORSE = 170  # "cart front e"
ground = [OPEN] * (W * H)
deco = [0] * (W * H)
def put(layer, x, y, t): layer[y * W + x] = t
x0, y0, x1, y1 = 2, 1, 9, 5   # the wagon's bed, its sides railed
for y in range(y0, y1 + 1):
    for x in range(x0, x1 + 1):
        m = (N if y == y0 else 0) | (S if y == y1 else 0) | (Wd if x == x0 else 0) | (E if x == x1 else 0)
        put(ground, x, y, RAIL[m] if m else DECK)
put(ground, x0, 3, TAILBOARD)
benches = [(x, y) for y in (2, 4) for x in (4, 5, 6)]
for x, y in benches:
    put(ground, x, y, BENCH)
put(deco, 10, 3, HORSE)
objs = []
def obj(name, typ, x, y, props=(), gid=None):
    o = {"id": len(objs) + 1, "name": name, "type": typ, "x": x * 16, "y": (y + (1 if gid else 0)) * 16,
         "width": 16, "height": 16, "rotation": 0, "visible": True,
         "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]}
    if gid:
        o["gid"] = gid
    objs.append(o)
obj("aboard", "spawn", 4, 3, [("facing", "string", "right")])
obj("tailboard", "vehicle_exit", x0, 3, [("bump", "string", "cart_exit")])
for x, y in benches:
    obj(f"bench_{x}_{y}", "sign", x, y, [("dialog", "string", "cart_seat")])
obj("carrier", "npc", 8, 3, [("dialog", "string", "carrier"), ("facing", "string", "right")], DUNGEON + 110)
def gid(t): return t + WORLDS if t else 0
m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
     "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
     "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
     "properties": [{"name": "vehicle", "type": "string", "value": "cart"}],
     "tilesets": [{"firstgid": WORLDS, "source": "../../tilesets/worlds.tsj"},
                  {"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"}],
     "layers": [
         {"id": 1, "name": "ground", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": [gid(t) for t in ground]},
         {"id": 2, "name": "deco", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": [gid(t) for t in deco]},
         {"id": 3, "name": "overhead", "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "width": W, "height": H, "data": [0] * (W * H),
          "properties": [{"name": "overhead", "type": "bool", "value": True}]},
         {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1, "x": 0, "y": 0,
          "draworder": "topdown", "objects": objs}]}
with open(out, "w") as f:
    f.write(json.dumps(m, indent=1) + "\n")
