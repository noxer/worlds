"""Writes the template of the generated caves:
    python3 tools/art/wild_cave.py assets/maps/detail/wild_cave.tmj
All rock: the game carves each cave into an instance of it when the party
goes in (internal/gen/cave.go, internal/scene/caves.go). What it keeps is
the size, the arrival spawn ("entrance", near the bottom) and the way out
below it (back out of the cave's mouth)."""
import json, sys

W, H = 40, 30
EX, EY = 20, 27          # gen.Cave's entrance: keep in step with scene/caves.go
WORLDS, DUNGEON = 1, 257
ROCK = 0
objs = []
def obj(name, typ, x, y, props=()):
    objs.append({"id": len(objs) + 1, "name": name, "type": typ, "x": x * 16, "y": y * 16,
                 "width": 16, "height": 16, "rotation": 0, "visible": True,
                 "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]})
obj("entrance", "spawn", EX, EY, [("facing", "string", "up")])
obj("exit", "way_back", EX, EY + 1)
layer = lambda i, name, data, **kw: dict({"id": i, "name": name, "type": "tilelayer", "visible": True, "opacity": 1,
                                          "x": 0, "y": 0, "width": W, "height": H, "data": data}, **kw)
m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
     "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
     "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
     "properties": [{"name": "title", "type": "string", "value": "A cave"},
                    {"name": "generated", "type": "bool", "value": True},
                    {"name": "music", "type": "string", "value": "mine"}],
     "tilesets": [{"firstgid": WORLDS, "source": "../../tilesets/worlds.tsj"},
                  {"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"}],
     "layers": [layer(1, "ground", [DUNGEON + ROCK] * (W * H)),
                layer(2, "deco", [0] * (W * H)),
                layer(3, "overhead", [0] * (W * H), properties=[{"name": "overhead", "type": "bool", "value": True}]),
                {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1, "x": 0, "y": 0,
                 "draworder": "topdown", "objects": objs}]}
with open(sys.argv[1], "w") as f:
    f.write(json.dumps(m, indent=1) + "\n")
