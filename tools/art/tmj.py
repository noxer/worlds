"""Shared helpers for the map generators in tools/art: writing Tiled maps
(.tmj), their objects, and looking tiles up by name.

    import tmj
    G = tmj.firstgids("worlds", "dungeon")          # {"worlds": 1, "dungeon": 257}
    WALL = tmj.named("worlds", "archive wall")      # 188, from worlds.tsj
    objs = tmj.Objects()
    objs.spawn("entrance", 4, 7, "up")
    objs.warp("exit", 4, 8, "main", "inn_door")
    tmj.write(path, w, h, G, ground, deco, objects=objs, properties=[("title", "A room")])

Every map has the same four layers: ground, deco, overhead (drawn over the
party: layer property "overhead") and objects. Coordinates are in tiles;
tile objects (those with a gid) have their y at their bottom edge, as
Tiled has it. Property lists are (name, value) pairs, with the type
inferred (bool, int, float, string), or (name, type, value) triples for
other types; a dict works too."""
import json, os

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
TILESETS = os.path.join(ROOT, "assets", "tilesets")
# Short names for the tilesets, and their files under assets/tilesets.
FILES = {
    "worlds": "worlds.tsj",
    "dungeon": "tinydungeon.tsj",
    "town": "tinytown.tsj",
    "urban": "rpgurban.tsj",
    "water": "water.tsj",
    "battle": "tinybattle.tsj",
    "edges": "edges.tsj",
    "people": "people.tsj",
    "country": "country.tsj",
}
TILE = 16

_loaded = {}


def tileset(name):
    """The parsed .tsj of a tileset (by short name)."""
    if name not in _loaded:
        with open(os.path.join(TILESETS, FILES[name])) as f:
            _loaded[name] = json.load(f)
    return _loaded[name]


def tilecount(name):
    return tileset(name)["tilecount"]


def named(ts, name):
    """The local id of the tile whose "name" property is name (as the
    game's Tilesets.Named)."""
    for t in tileset(ts).get("tiles", ()):
        for p in t.get("properties", ()):
            if p["name"] == "name" and p["value"] == name:
                return t["id"]
    raise KeyError(f"{FILES[ts]}: no tile named {name!r}")


def names(ts, *names):
    """named() for several tiles at once, as a tuple."""
    return tuple(named(ts, n) for n in names)


def firstgids(*names, **fixed):
    """The firstgid of each tileset, in order, each after the last one's
    tiles. fixed pins a tileset's firstgid (for maps made with a gap; the
    output must not change), which must not overlap the one before."""
    out, gid = {}, 1
    for n in names:
        first = fixed.pop(n, gid)
        assert first >= gid, (n, first, gid)
        out[n] = first
        gid = first + tilecount(n)
    assert not fixed, fixed
    return out


def person(gids, name):
    """The gid of one of the story's people (people.py)."""
    return gids["people"] + named("people", name)


def prop(name, value, typ=None):
    if typ is None:
        typ = ("bool" if isinstance(value, bool) else "int" if isinstance(value, int)
               else "float" if isinstance(value, float) else "string")
    return {"name": name, "type": typ, "value": value}


def props(items=()):
    """A Tiled property list from a dict, or from (name, value) pairs and
    (name, type, value) triples."""
    if isinstance(items, dict):
        items = items.items()
    return [prop(i[0], i[1]) if len(i) == 2 else prop(i[0], i[2], i[1]) for i in items]


def tilelayer(i, name, w, h, data, overhead=False):
    d = {"id": i, "name": name, "type": "tilelayer", "visible": True, "opacity": 1, "x": 0, "y": 0,
         "width": w, "height": h, "data": list(data)}
    if overhead:
        d["properties"] = [prop("overhead", True)]
    return d


def tilesets(gids):
    return [{"firstgid": g, "source": "../../tilesets/" + FILES[n]} for n, g in gids.items()]


def map_json(w, h, gids, ground, deco=None, overhead=None, objects=(), properties=()):
    """The map as Tiled writes it. gids: {tileset: firstgid}, in order.
    ground, deco and overhead are lists of gids (0: none)."""
    blank = [0] * (w * h)
    for data in (ground, deco, overhead):
        assert data is None or len(data) == w * h
    return {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
            "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
            "width": w, "height": h, "tilewidth": TILE, "tileheight": TILE,
            "nextlayerid": 5, "nextobjectid": len(objects) + 1,
            "properties": props(properties),
            "tilesets": tilesets(gids),
            "layers": [
                tilelayer(1, "ground", w, h, ground),
                tilelayer(2, "deco", w, h, deco if deco is not None else blank),
                tilelayer(3, "overhead", w, h, overhead if overhead is not None else blank, overhead=True),
                {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1,
                 "x": 0, "y": 0, "draworder": "topdown", "objects": list(objects)}]}


def dump(path, data):
    """Writes JSON as the generators always have: indent 1, a final newline."""
    with open(path, "w") as f:
        f.write(json.dumps(data, indent=1) + "\n")


def write(path, w, h, gids, ground, deco=None, overhead=None, objects=(), properties=()):
    dump(path, map_json(w, h, gids, ground, deco, overhead, objects, properties))


def offset(data, first):
    """Local tile ids to gids: None (and only None) is no tile."""
    return [0 if v is None else v + first for v in data]


class Objects(list):
    """A map's objects, numbered in the order they are added."""

    def add(self, name, typ, x, y, properties=(), gid=None, w=1, h=1, **kw):
        """Any object; keyword arguments are further properties, their
        types inferred."""
        o = {"id": len(self) + 1, "name": name, "type": typ,
             "x": x * TILE, "y": (y + (1 if gid else 0)) * TILE,
             "width": TILE * w, "height": TILE * h, "rotation": 0, "visible": True,
             "properties": props(properties) + props(kw)}
        if gid:
            o["gid"] = gid
        self.append(o)
        return o

    # Places and ways.
    def spawn(self, name, x, y, facing=None):
        return self.add(name, "spawn", x, y, [("facing", facing)] if facing else ())

    def warp(self, name, x, y, to_map, to_spawn):
        return self.add(name, "warp", x, y, to_map=to_map, to_spawn=to_spawn)

    def way_back(self, x, y, name="exit"):
        """Back out of the door the party came in by."""
        return self.add(name, "way_back", x, y)

    def vehicle_exit(self, name, x, y, bump):
        return self.add(name, "vehicle_exit", x, y, bump=bump)

    def sign(self, name, x, y, dialog, **kw):
        return self.add(name, "sign", x, y, dialog=dialog, **kw)

    # People and beasts (gid: the sprite).
    def npc(self, name, x, y, gid, dialog=None, facing="down", **kw):
        p = ([("dialog", dialog)] if dialog else []) + [("facing", facing)]
        return self.add(name, "npc", x, y, p, gid, **kw)

    def enemy(self, name, x, y, gid, kind, facing="down", **kw):
        return self.add(name, "npc", x, y, [("enemy", kind), ("facing", facing)], gid, **kw)

    def pickup(self, name, x, y, gid, item, text):
        return self.add(name, "pickup", x, y, [("item", item), ("text", text)], gid)

    chest = pickup

    # Puzzle pieces (internal/scene/puzzle.go).
    def lever(self, name, x, y, gid, target):
        return self.add(name, "lever", x, y, [("target", target)], gid)

    def plate(self, name, x, y, gid, target):
        return self.add(name, "plate", x, y, [("target", target)], gid)

    def block(self, name, x, y, gid):
        return self.add(name, "block", x, y, (), gid)

    def door(self, name, x, y, gid, mode=None):
        return self.add(name, "door", x, y, [("mode", mode)] if mode else (), gid)

    def lock(self, name, x, y, gid, key, keep):
        return self.add(name, "lock", x, y, [("key", key), ("keep", keep)], gid)

    # Areas: basins, tides, the ward.
    def rect(self, name, typ, x, y, w, h, **kw):
        return self.add(name, typ, x, y, w=w, h=h, **kw)
