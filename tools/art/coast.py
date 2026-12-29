"""What the hand-planned chapters on the coast share (kelmouth.py, hollow.py,
counting.py):
Level, a plan of characters, and build(), which writes it as a Tiled map with
its people, enemies and puzzle pieces. A plan's characters:
  _ s floor        . grass      T tree        , cobbles     = stone street
  # wall           C crag       ~ sea         w a street that floods (basins)
  p paving in it   f campfire
  L bookshelf
  B boat           F rubble     H flame hearth              N lectern (notes)
  R ward (2x2)     K chest      d door (of a puzzle)        E light-stone
  M X < > ways out (warps)      O the way back out to the open country
  and the enemies of KINDS"""
import os, random, sys
import edges, tmj

outdir = sys.argv[1]
G = tmj.firstgids("worlds", "dungeon", "town", "edges", "people")
E = edges.Edges(G["edges"])
WORLDS, DUNGEON, TOWN = G["worlds"], G["dungeon"], G["town"]


def W(name): return WORLDS + tmj.named("worlds", name)
def town(g): return TOWN + g - 1    # Tiny Town gids as in greyfell.py (from 1)


GRASS = [town(1), town(2), town(3)]
TREE_TOP, TREE, SIGNPOST = town(5), town(17), town(84)
CHEST, STEPS, GRAVE = DUNGEON + 89, DUNGEON + 37, DUNGEON + 65
RED = {"roof": [53, 54, 54, 55], "wall": [65, 66, 68, 67], "door": [77, 89, 91, 80]}
BLUE = {"roof": [49, 50, 50, 51], "wall": [61, 62, 64, 63], "door": [73, 85, 86, 76]}
KINDS = {"h": "fog_hound", "l": "drowned_sailor", "t": "tidecaller", "a": "tide_adept", "G": "fogmaw", "Z": "fog_caller",
         "k": "drowned_knight", "b": "bell_wraith", "S": "tide_mother", "A": "drowned_king",
         "y": "tallyman", "g": "bailiff", "Q": "reckoner"}
# Floor and wall (sets of edges.py), by a map's style.
STYLES = {"cellar": ("flags", "brick"), "cave": ("cave floor", "cave"), "rocks": ("beach", "cave")}
# What the ground is, by the plan's characters (else floor).
GROUND = {".": "grass", "T": "grass", ",": "cobbles", "=": "stone", "w": "mud", "p": "mud", "~": "sea", "B": "sea", "C": "crag",
          "#": "wall", "E": "wall"}


class Level:
    def __init__(self, w, h, bg="#"):
        self.w, self.h = w, h
        self.g = [[bg] * w for _ in range(h)]

    def fill(self, x0, y0, x1, y1, c="_"):
        for y in range(y0, y1 + 1):
            for x in range(x0, x1 + 1):
                self.g[y][x] = c
        return self

    def put(self, x, y, c):
        self.g[y][x] = c
        return self


def build(name, lv, title, music, style="cellar", outdoor=False, warps={}, chests=(), notes=(), npcs=(), houses=(),
          spawns=None, signs=(), fogs=(), lamps=(), beacons=(), mirrors=(), eyes=(), locks=(), basins=(), ward=None,
          bells=(), peals=(), echoes=(), stones=(), hides={}, glow="", more=()):
    plan, H, WD = lv.g, lv.h, lv.w
    rnd = random.Random(name)
    ground, deco, over, objs = [0] * (WD * H), [0] * (WD * H), [0] * (WD * H), tmj.Objects()
    floor, wall = STYLES[style]

    def kind(x, y):   # off the map it goes on as at its rim
        x, y = min(max(x, 0), WD - 1), min(max(y, 0), H - 1)
        c = plan[y][x]
        if x > 0 and (c in KINDS or c == "f" or c in "FKN" and plan[y][x - 1] == "."):
            c = plan[y][x - 1]   # creatures and things stand on what is beside them
        if c == "M" and "C" in (plan[y][x - 1], plan[y][x + 1]):   # a way into the rock
            return "crag"
        return GROUND.get(c, "stone" if town_map else "floor")

    town_map = any("=" in row for row in plan)
    counts = {}

    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]

    for y in range(H):
        for x in range(WD):
            c, i = plan[y][x], y * WD + x
            ground[i], deco[i] = E.coast(kind, x, y, rnd, lambda: rnd.choice(GRASS + [GRASS[0]] * 3), wall, floor)
            if c == "p":
                ground[i] = E.named(f"paving {rnd.choice([0, 1, 2] * 4 + [3, 4, 5, 6])}")
            if c == "T":
                deco[i] = TREE
                if y > 0:
                    over[i - WD] = TREE_TOP
            elif c == "F":
                deco[i] = W("rubble")
            elif c == "f":
                deco[i] = W("campfire")
            elif c == "L":
                deco[i] = W("bookshelf")
            elif c == "B":
                deco[i] = W("boat")
            elif c == "H":
                deco[i] = W("flame hearth")
                objs.add(f"hearth_{count('H')}", "hearth", x, y)
            elif c == "N":
                deco[i] = W("lectern")
                objs.sign(f"note_{count('N')}", x, y, notes[counts["N"] - 1])
            elif c in "MX<>":
                deco[i] = W("door open") if c in "MX" else STEPS
                to_map, to_spawn = warps[x, y]
                objs.warp(f"to_{to_map}_{x}_{y}", x, y, to_map, to_spawn)
            elif c == "O":
                deco[i] = W("door open")
                objs.way_back(x, y)
            elif c == "K":
                item, text = chests[count("K") - 1]
                objs.pickup(f"chest_{counts['K']}", x, y, CHEST, item, text)
            elif c == "d":
                objs.door(f"door_{count('d')}", x, y, W("door closed"))
            elif c == "E":
                objs.add(f"eye_{count('E')}", "eye", x, y, [("target", eyes[counts["E"] - 1])])
            elif c == "R" and isinstance(ward, dict):
                objs.rect("ward", "ward", x, y, 2, 2, **ward)
            elif c == "R":   # a whole one, only to look at: ward is its dialog
                for k, (dx, dy) in enumerate(((0, 0), (1, 0), (0, 1), (1, 1))):
                    objs.sign(f"ward_{k + 1}", x + dx, y + dy, ward)
                if glow:   # it goes dark once that flag is set
                    objs.add("ward_glow", "ward_glow", x, y, until=glow)
            elif c in KINDS:
                objs.enemy(f"{name}_{KINDS[c]}_{count(c)}", x, y, W(KINDS[c].replace("_", " ")), KINDS[c],
                           **({"hide_if": hides[x, y]} if (x, y) in hides else {}))
    for y in range(H):
        for x in range(WD):
            if plan[y][x] == "R":
                top = W("ward broken" if isinstance(ward, dict) else "ward mended")
                for dx, dy, k in ((0, 0, 0), (1, 0, 1), (0, 1, 16), (1, 1, 17)):
                    deco[(y + dy) * WD + x + dx] = top + k
    for hx, hy, kind, door in houses:
        for dx in range(4):
            over[hy * WD + hx + dx] = town(kind["roof"][dx])
            deco[(hy + 1) * WD + hx + dx] = town(kind["wall"][dx])
            deco[(hy + 2) * WD + hx + dx] = town(kind["door"][dx])
        if len(door) == 2:
            objs.warp(f"door_{hx}_{hy}", hx + 2, hy + 2, *door)
        else:
            objs.sign(f"door_{hx}_{hy}", hx + 2, hy + 2, door[0])
    for sname, x, y, dialog in signs:
        objs.sign(sname, x, y, dialog)
        deco[y * WD + x] = SIGNPOST
    for nname, x, y, dialog, sprite, facing, hide in npcs:
        objs.npc(nname, x, y, W(sprite) if sprite in KINDS.values() else tmj.person(G, sprite), dialog, facing, **({"hide_if": hide} if hide else {}))
    for k, (x0, y0, x1, y1, until) in enumerate(basins):
        objs.rect(f"basin_{k + 1}", "basin", x0, y0, x1 - x0 + 1, y1 - y0 + 1, until=until)
    for k, (x0, y0, x1, y1, until) in enumerate(fogs):
        objs.rect(f"fog_{k + 1}", "fog", x0, y0, x1 - x0 + 1, y1 - y0 + 1, until=until)
    for k, (x, y, radius, *fixed) in enumerate(lamps):
        deco[y * WD + x] = W("fog lamp lit" if fixed else "fog lamp")
        objs.add(f"lamp_{k + 1}", "lamp", x, y, [("radius", float(radius))] + ([("fixed", True)] if fixed else []))
    for k, (x, y, key) in enumerate(locks):
        ground[y * WD + x] = E.named("flags 0")
        deco[y * WD + x] = 0
        objs.lock(f"lock_{k + 1}", x, y, W("door closed"), key, True)
    for k, (x, y, facing) in enumerate(beacons):
        objs.add(f"beacon_{k + 1}", "beacon", x, y, facing=facing)
    for k, (x, y, slash) in enumerate(mirrors):
        objs.add(f"mirror_{k + 1}", "mirror", x, y, slash=slash)
    for k, (x, y, tone) in enumerate(bells):
        objs.add(f"bell_{k + 1}", "bell", x, y, tone=tone)
    for k, (x, y, tune, target, *more_props) in enumerate(peals):
        objs.add(f"peal_{k + 1}", "peal", x, y, tune=tune, **({"target": target} if target else {}), **dict(*more_props))
    for k, (x, y, peal, how) in enumerate(echoes):
        objs.add(f"echo_{k + 1}", "echo", x, y, of=f"peal_{peal}", how=how)
    for sname, x, y, dialog in stones:
        objs.sign(sname, x, y, dialog)
        deco[y * WD + x] = GRAVE
    taken = set()   # nothing stands on anything else
    for x, y, *_ in [*lamps, *beacons, *mirrors, *bells, *peals, *echoes, *(s[1:] for s in (*signs, *stones))]:
        assert (x, y) not in taken and plan[y][x] not in {*KINDS, *"KNFLfHEdTMXO<>"}, (name, x, y, plan[y][x])
        taken.add((x, y))
    for sname, (x, y, f) in (spawns or {}).items():
        assert plan[y][x] in ".,=s_", (name, sname, plan[y][x])
        objs.spawn(sname, x, y, f)
    props = [("title", title), ("music", music)] + ([("lighting", "outdoor")] if outdoor else []) + [("offmap", True)] + list(more)
    tmj.write(os.path.join(outdir, name + ".tmj"), WD, H, G, ground, deco, over, objs, props)
