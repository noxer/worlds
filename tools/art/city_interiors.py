"""Writes the inside of the inns and shops of generated towns and cities,
in the RPG Urban style:
    python3 tools/art/city_interiors.py assets/maps/detail
writes city_inn.tmj and city_shop.tmj. Every town and city has its own
instance of them (see internal/scene/villages.go); the game puts the keeper
on the spawn "keeper" and the way out ("way_back") leads back out of the
door the party came in by. Map property "generated": reached by generated
doors only."""
import json, os, sys

outdir = sys.argv[1]
URBAN = 1
WALL, FLOOR = 109, 36          # a tan flat roof (solid) as the walls; sidewalk slabs as the floor
WINDOW = 362                   # a framed window, on the back wall
COUNTER, BENCH, BIN, STAIRS = 384, 381, 280, 326
CRATES = [300, 301, 302, 303, 304, 273, 274, 275, 276, 277]

def build(name, plan, deco_of, props, spawns):
    H, W = len(plan), len(plan[0])
    assert all(len(r) == W for r in plan), name
    ground, deco, objs = [], [], []
    def obj(oname, typ, x, y, facing=None):
        objs.append({"id": len(objs) + 1, "name": oname, "type": typ, "x": x * 16, "y": y * 16, "width": 16, "height": 16,
                     "rotation": 0, "visible": True,
                     "properties": [{"name": "facing", "type": "string", "value": facing}] if facing else []})
    for y, row in enumerate(plan):
        for x, c in enumerate(row):
            ground.append(URBAN + (WALL if c in "#w" else FLOOR))
            d = deco_of(c, x, y)
            deco.append(URBAN + d if d is not None else 0)
            if c == "E":
                obj("exit", "way_back", x, y)
    for sname, (x, y, f) in spawns.items():
        assert plan[y][x] in ".", (name, sname)
        obj(sname, "spawn", x, y, f)
    m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
         "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
         "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
         "properties": [{"name": "generated", "type": "bool", "value": True}] + props,
         "tilesets": [{"firstgid": URBAN, "source": "../../tilesets/rpgurban.tsj"}],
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
    with open(os.path.join(outdir, name + ".tmj"), "w") as f:
        f.write(json.dumps(m, indent=1) + "\n")

def furniture(c, x, y):
    return {"w": WINDOW, "c": COUNTER, "b": BENCH, "t": BIN, "s": STAIRS}.get(c) if c != "x" else CRATES[x % len(CRATES)]

# The inn: a lobby with the keeper at the end of the reception counter,
# benches to wait on and the stairs up to the rooms (the party comes down
# them in the morning).
build("city_inn", [
    "############",
    "#w..w..w..w#",
    "#.........s#",
    "#..........#",
    "#ccc.......#",
    "#..........#",
    "#.....bb..t#",
    "#..........#",
    "#####E######",
], furniture,
    [{"name": "inn", "type": "string", "value": "the inn"},
     {"name": "morning", "type": "string", "value": "Morning. You come down the stairs to the smell of coffee."}],
    {"keeper": (4, 4, "down"), "entrance": (5, 7, "up"), "bed": (9, 3, "down"), "guest": (9, 6, "left")})

# The shop: crates of goods along the walls, the keeper at the end of the
# counter.
build("city_shop", [
    "############",
    "#w..w..w..w#",
    "#.xxxxxxxx.#",
    "#..........#",
    "#cccc......#",
    "#.........x#",
    "#x........x#",
    "#.........t#",
    "#####E######",
], furniture, [], {"keeper": (5, 4, "down"), "entrance": (5, 7, "up")})
