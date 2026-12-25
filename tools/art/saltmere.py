"""Writes Saltmere and the Gullet below it:
    python3 tools/art/saltmere.py assets/maps/detail
writes saltmere.tmj (the fishing town on the cliffs, its beach and the
tidal flats), gullet_1.tmj (the sea caves) and gullet_2.tmj (the
Tidecallers' grotto). Saltmere's inn is tools/art/inn.py's:
    python3 tools/art/inn.py assets/maps/detail/saltmere_inn.tmj saltmere_innkeeper inn_door \\
        "the Gull's Rest" "Morning. Gulls on the roof, and the sea loud below the window." 85 saltmere
Ordinary Tiled maps afterwards.

Each map is painted from rectangles onto a background, one character a
tile:
  .  grass     ,  cobbles     s  sand       c  cave floor (sand)   #  rock
  =  flagstones (the quay)
  w  tidal sand: dry when the tide is out, deep sea when it is in
  p  a rock pool: solid when the tide is out, swum over when it is in
  ~  deep sea       C  crag (rocks)     T  a tree
  M  the Gullet's mouth (a warp)     <  >  steps (warps)  X  a way out (warp)
  O  a tide stone (tells the tide, lets you wait)        B  Fenn's boat
  N  a note to read (on a lectern)   R  the ward (2x2, its top-left)
  K  a chest (see CHESTS)            F  fallen rocks (solid)
  c k  creatures: e eel, r crab, t tidecaller, a tide adept, H the high caller
Tides are rectangles (TIDES); houses, NPCs and spawns are listed per map.
The ground is edges.py's."""
import json, os, random, sys
import edges, tmj

outdir = sys.argv[1]
G = tmj.firstgids("worlds", "dungeon", "town", "edges", "people")
WORLDS, DUNGEON, TOWN = G["worlds"], G["dungeon"], G["town"]
E = edges.Edges(G["edges"])
TIDE_STONE, BOAT, TUNNEL, FALLEN = 232, 233, 168, 178   # rubble for fallen rocks
LECTERN, WARD = 200, 206           # the ward, whole (a ward mended's tiles)
STEPS = 37                          # tinydungeon steps
def town(g): return TOWN + g - 1    # Tiny Town gids as in greyfell.py (from 1)
GRASS = [town(1), town(2), town(3)]
TREE_TOP, TREE = town(5), town(17)
RED = {"roof": [53, 54, 54, 55], "wall": [65, 66, 68, 67], "door": [77, 89, 91, 80]}
BLUE = {"roof": [49, 50, 50, 51], "wall": [61, 62, 64, 63], "door": [73, 85, 86, 76]}
# What the ground is, by the plan's characters (else floor).
GROUND = {".": "grass", "T": "grass", ",": "cobbles", "=": "stone", "w": "mud", "p": "reef", "~": "sea", "B": "sea", "C": "crag",
          "#": "wall"}
SPRITES = {"e": (WORLDS, 209), "r": (WORLDS, 208), "t": (WORLDS, 234), "a": (WORLDS, 235), "H": (WORLDS, 236)}
KINDS = {"e": "brine_eel", "r": "silt_crab", "t": "tidecaller", "a": "tide_adept", "H": "high_caller"}


class Level:
    def __init__(self, w, h, bg):
        self.w, self.h = w, h
        self.g = [[bg] * w for _ in range(h)]

    def fill(self, x0, y0, x1, y1, c):
        for y in range(y0, y1 + 1):
            for x in range(x0, x1 + 1):
                self.g[y][x] = c
        return self

    def put(self, x, y, c):
        self.g[y][x] = c
        return self

    def rows(self):
        return ["".join(r) for r in self.g]


def build(name, lv, title, music, lighting=None, warps=(), tides=None, chests=None, notes=(), npcs=(),
          houses=(), spawns=None, signs=()):
    plan = lv.rows()
    H, W = len(plan), len(plan[0])
    rnd = random.Random(name)
    ground, deco, over, objs = [0] * (W * H), [0] * (W * H), [0] * (W * H), []
    counts = {}

    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]

    def obj(oname, typ, x, y, props=(), gid=None, w=1, h=1):
        o = {"id": len(objs) + 1, "name": oname, "type": typ, "x": x * 16, "y": (y + (1 if gid else 0)) * 16,
             "width": 16 * w, "height": 16 * h, "rotation": 0, "visible": True,
             "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]}
        if gid:
            o["gid"] = gid
        objs.append(o)

    def kind(x, y):   # off the map it goes on as at its rim
        c = plan[min(max(y, 0), H - 1)][min(max(x, 0), W - 1)]
        return "crag" if c == "M" else GROUND.get(c, "floor")

    for y in range(H):
        for x in range(W):
            c, i = plan[y][x], y * W + x
            ground[i], deco[i] = E.coast(kind, x, y, rnd, lambda: rnd.choice(GRASS + [GRASS[0]] * 3))
            if c == "T":
                deco[i] = TREE
                if y > 0:
                    over[i - W] = TREE_TOP
            elif c == "F":
                deco[i] = WORLDS + FALLEN
            elif c == "O":
                deco[i] = WORLDS + TIDE_STONE
                obj(f"tide_stone_{count('O')}", "tide_stone", x, y)
            elif c == "B":
                deco[i] = WORLDS + BOAT
            elif c == "N":
                deco[i] = WORLDS + LECTERN
                obj(f"note_{count('N')}", "sign", x, y, [("dialog", "string", notes[counts['N'] - 1])])
            elif c in "M<>X":
                deco[i] = WORLDS + TUNNEL if c in "MX" else DUNGEON + STEPS
                to_map, to_spawn = warps[count("M<>X") - 1]
                obj(f"to_{to_map}_{x}_{y}", "warp", x, y, [("to_map", "string", to_map), ("to_spawn", "string", to_spawn)])
            elif c == "K":
                n = count("K")
                item, text = chests[f"chest_{n}"]
                obj(f"chest_{n}", "pickup", x, y, [("item", "string", item), ("text", "string", text)], DUNGEON + 89)
            elif c in SPRITES:
                n = count(c)
                sheet, idx = SPRITES[c]
                obj(f"{name}_{KINDS[c]}_{n}", "npc", x, y, [("enemy", "string", KINDS[c]), ("facing", "string", "down")],
                    sheet + idx)
    for y in range(H):
        for x in range(W):
            if plan[y][x] == "R":
                for dx, dy, k in ((0, 0, 0), (1, 0, 1), (0, 1, 16), (1, 1, 17)):
                    deco[(y + dy) * W + x + dx] = WORLDS + WARD + k
    for hx, hy, kind, door in houses:
        for dx in range(4):
            over[hy * W + hx + dx] = town(kind["roof"][dx])
            deco[(hy + 1) * W + hx + dx] = town(kind["wall"][dx])
            deco[(hy + 2) * W + hx + dx] = town(kind["door"][dx])
        if door:  # (to_map, to_spawn) or a sign's dialog
            if len(door) == 2:
                obj(f"door_{hx}_{hy}", "warp", hx + 2, hy + 2, [("to_map", "string", door[0]), ("to_spawn", "string", door[1])])
            else:
                obj(f"door_{hx}_{hy}", "sign", hx + 2, hy + 2, [("dialog", "string", door[0])])
    for sname, x, y, dialog in signs:
        obj(sname, "sign", x, y, [("dialog", "string", dialog)])
        if plan[y][x] in ".s,":  # a signpost, where there is nothing else
            deco[y * W + x] = town(84)
    for nname, x, y, dialog, sprite, facing, hide in npcs:
        props = [("dialog", "string", dialog), ("facing", "string", facing)]
        if hide:
            props.append(("hide_if", "string", hide))
        obj(nname, "npc", x, y, props, tmj.person(G, sprite))
    for tname, (x0, y0, x1, y1) in (tides or {}).items():
        obj(tname, "tide", x0, y0, (), None, x1 - x0 + 1, y1 - y0 + 1)
    for sname, (x, y, f) in (spawns or {}).items():
        obj(sname, "spawn", x, y, [("facing", "string", f)])
    props = [{"name": "title", "type": "string", "value": title}, {"name": "music", "type": "string", "value": music},
             {"name": "offmap", "type": "bool", "value": True}]
    if lighting:
        props.append({"name": "lighting", "type": "string", "value": lighting})
    layer = lambda i, n, data, **kw: dict({"id": i, "name": n, "type": "tilelayer", "visible": True, "opacity": 1,
                                           "x": 0, "y": 0, "width": W, "height": H, "data": data}, **kw)
    m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
         "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
         "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
         "properties": props,
         "tilesets": [{"firstgid": WORLDS, "source": "../../tilesets/worlds.tsj"},
                      {"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"},
                      {"firstgid": TOWN, "source": "../../tilesets/tinytown.tsj"},
                      {"firstgid": G["edges"], "source": "../../tilesets/edges.tsj"},
                      {"firstgid": G["people"], "source": "../../tilesets/people.tsj"}],
         "layers": [layer(1, "ground", ground), layer(2, "deco", deco),
                    layer(3, "overhead", over, properties=[{"name": "overhead", "type": "bool", "value": True}]),
                    {"id": 4, "name": "objects", "type": "objectgroup", "visible": True, "opacity": 1, "x": 0, "y": 0,
                     "draworder": "topdown", "objects": objs}]}
    with open(os.path.join(outdir, name + ".tmj"), "w") as f:
        f.write(json.dumps(m, indent=1) + "\n")
    return plan


# --- Saltmere -----------------------------------------------------------------------
# The town on the cliff top: a lane of houses (the inn, the harbourmaster's,
# Bryony's, Wenna's shop, a cottage), a path down the cliff to the beach
# and the quay where Fenn's boat lies; east of the beach the tidal flats,
# and across them, in a crag, the Gullet's mouth.
lv = Level(40, 30, "~")
lv.fill(0, 0, 39, 10, ".")                  # the cliff top
lv.fill(1, 6, 38, 6, ",")                   # the lane
for x in (0, 39):
    for y in range(0, 11, 2):
        lv.put(x, y + 1, "T")
for x in (2, 10, 17, 24, 31, 37):
    lv.put(x, 9, "T")
lv.fill(0, 11, 39, 12, "C").fill(9, 11, 9, 12, ",")   # the cliff, the path down
lv.fill(1, 13, 22, 17, "s")                 # the beach
lv.fill(4, 18, 6, 21, "=")                  # the quay
lv.put(7, 21, "B")
lv.fill(23, 13, 37, 27, "w")                # the tidal flats
for x, y in ((26, 16), (27, 16), (30, 19), (31, 19), (25, 22), (33, 26), (28, 25), (24, 18)):
    lv.put(x, y, "p")
lv.fill(33, 19, 38, 23, "C").fill(34, 24, 37, 24, "C").put(35, 24, "M")
lv.put(22, 14, "O")
lv.fill(20, 18, 22, 19, "s")                # a spit of sand by the flats
build("saltmere", lv, "Saltmere", "village", lighting="outdoor",
      warps=[("gullet_1", "entrance")],
      tides={"flats": (23, 13, 37, 27)},
      houses=[(4, 2, RED, ("saltmere_inn", "entrance")), (11, 2, BLUE, ("saltmere_door_ilse",)),
              (18, 2, RED, ("saltmere_door_bryony",)), (25, 2, BLUE, ("saltmere_door_wenna",)),
              (32, 2, RED, ("saltmere_door_cottage",))],
      npcs=[("fenn_saltmere", 5, 20, "fenn_saltmere", "fenn", "right", ""),
            ("ilse", 14, 7, "ilse", "ilse", "down", ""),
            ("bryony", 21, 7, "bryony", "bryony", "down", ""),
            ("tam_home", 22, 7, "tam_home", "tam", "down", "!tam_found"),
            ("wenna", 27, 7, "wenna", "wenna", "down", "")],
      signs=[("sign_gullet", 21, 16, "saltmere_sign_gullet")],
      spawns={"quay": (5, 19, "up"), "shore": (21, 15, "right"), "gullet_mouth": (35, 25, "down"),
              "inn_door": (6, 5, "down")})

# --- The Gullet ---------------------------------------------------------------------
# In from the flats into the entrance hall; north up a passage of tidal sand
# (open at low tide) to the chamber with the steps down; west, a lagoon of
# rock pools (swum at high tide) to the ledge where Tam is stranded; east,
# over a strip of tidal sand, a side cave with an old chest.
lv = Level(32, 24, "#")
lv.fill(11, 18, 24, 22, "c")                # the entrance hall
lv.put(16, 23, "X")
lv.put(13, 19, "O")
lv.fill(14, 9, 17, 17, "w")                 # the passage north
lv.fill(10, 2, 22, 8, "c").put(16, 2, ">")  # the north chamber
lv.fill(4, 10, 10, 18, "p")                 # the lagoon
lv.fill(3, 4, 8, 9, "c")                    # Tam's ledge
lv.fill(20, 10, 28, 16, "c").put(23, 17, "w")  # the side cave, and the way to it
lv.put(27, 11, "K").put(24, 15, "F").put(11, 3, "F").put(21, 8, "F")
lv.put(12, 4, "t").put(20, 5, "t").put(22, 20, "r").put(25, 12, "e")
lv.put(19, 3, "O").put(21, 11, "O")       # tide stones in the north chamber and the side cave
build("gullet_1", lv, "The Gullet", "archive",
      warps=[("gullet_2", "arrival"), ("saltmere", "gullet_mouth")],
      tides={"gullet": (3, 9, 28, 18)},
      chests={"chest_1": ("smelling_salts", "A smuggler's box, gone green with the sea. Inside, wrapped in oilcloth: smelling salts and a few old coins.")},
      npcs=[("tam", 5, 5, "tam", "tam", "down", "tam_found")],
      spawns={"entrance": (16, 22, "up"), "shore": (16, 21, "up"), "stairs_top": (16, 3, "down")})

# --- The Tidecallers' grotto --------------------------------------------------------
# Down from the Gullet into the Callers' hall; south, a channel of rock
# pools (swum at high tide) to the cave of the second ward, where the high
# caller is at work with chisel and hammer.
lv = Level(30, 22, "#")
lv.fill(2, 2, 16, 10, "c").put(3, 1, "<")   # the Callers' hall
lv.fill(2, 11, 27, 13, "p")                 # the channel
lv.fill(10, 14, 26, 20, "c")                # the ward's cave
lv.put(5, 10, "O").put(11, 15, "O")       # tide stones in the hall and the ward's cave
lv.put(18, 16, "R").put(24, 19, "K").put(12, 19, "N").put(26, 14, "F")
lv.put(8, 5, "t").put(10, 7, "t").put(12, 4, "a").put(15, 9, "t")
lv.put(16, 16, "H").put(15, 18, "a")
build("gullet_2", lv, "The Tidecallers' grotto", "archive",
      warps=[("gullet_1", "stairs_top")],
      tides={"channel": (2, 11, 27, 13)},
      chests={"chest_1": ("riptide_spear", "The high caller's chest, still wet. A spear of sea-green steel lies on a bed of kelp.")},
      notes=["gullet_ledger"],
      signs=[("ward_1", 18, 17, "gullet_ward"), ("ward_2", 19, 17, "gullet_ward")],
      spawns={"arrival": (3, 2, "down"), "shore": (5, 9, "up")})
