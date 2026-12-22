"""Writes Kelmouth and the Wolf Rocks (the chapter of fog and lights):
    python3 tools/art/kelmouth.py assets/maps/detail
writes kelmouth.tmj (the harbour town and its drowned low quarter),
kelmouth_1.tmj and kelmouth_2.tmj (the undercroft and Kelmouth's ward),
wolf_rocks.tmj (the rocks and their great lamp) and wolf_cave.tmj (the
fog-caller's cave). The town's inn is tools/art/inn.py's (see regen.py).
Ordinary Tiled maps afterwards.

Each map is painted from rectangles onto a background, one character a
tile:
  =  flagstones (the harbour's)
  .  grass     ,  cobbles    s  sand      _  floor     #  wall or rock
  w  a drowned street: under deep water until the basin drains
  ~  deep sea  C  crag       T  a tree    F  rubble (solid)
  M X  a dark way through (warps)         <  >  steps (warps)
  B  a boat    N  a note on a lectern     H  the flame hearth
  K  a chest (CHESTS)        d  a door    E  a light-stone (opens doors)
  R  a ward (2x2, its top-left)
  h l t a  creatures: fog hound, drowned sailor, tidecaller, tide adept
  G  the fogmaw              Z  Corvane, the fog-caller
The fog and its lamps, beacons and mirrors are listed per map (see
internal/scene/fog.go); scene's TestFogSolvable checks they can be solved."""
import os, random, sys
import edges, tmj

outdir = sys.argv[1]
G = tmj.firstgids("worlds", "dungeon", "town")
GE = tmj.firstgids("worlds", "dungeon", "town", "edges")   # for maps with edges
E = edges.Edges(GE["edges"])
WORLDS, DUNGEON, TOWN = G["worlds"], G["dungeon"], G["town"]


def W(name): return WORLDS + tmj.named("worlds", name)
def town(g): return TOWN + g - 1    # Tiny Town gids as in greyfell.py (from 1)


GRASS = [town(1), town(2), town(3)]
COBBLE, TREE_TOP, TREE, SIGNPOST = town(44), town(5), town(17), town(84)
CHEST, STEPS = DUNGEON + 89, DUNGEON + 37
RED = {"roof": [53, 54, 54, 55], "wall": [65, 66, 68, 67], "door": [77, 89, 91, 80]}
BLUE = {"roof": [49, 50, 50, 51], "wall": [61, 62, 64, 63], "door": [73, 85, 86, 76]}
KINDS = {"h": "fog_hound", "l": "drowned_sailor", "t": "tidecaller", "a": "tide_adept", "G": "fogmaw", "Z": "fog_caller"}
# Floor, wall and wall face, by a map's style.
STYLES = {"cellar": (W("archive floor"), W("archive wall"), W("archive face")),
          "cave": (W("sand"), DUNGEON + 0, DUNGEON + 12)}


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


def edge(plan, ground, deco, outdoor, rnd):
    """Lays the sheet of edges (edges.py) over a map's plain ground: shores,
    rocks and cave walls that join up, and floors that vary."""
    H, WD = len(plan), len(plan[0])

    def at(x, y):   # off the map it goes on as at its rim
        return plan[min(max(y, 0), H - 1)][min(max(x, 0), WD - 1)]

    def top(x, y):  # solid rock with no floor in front of it
        return at(x, y) == "#" and (y + 1 >= H or at(x, y + 1) in "#E")

    for y in range(H):
        for x in range(WD):
            c, i = plan[y][x], y * WD + x
            if c in "~B":
                ground[i] = E.tile("sea", lambda dx, dy: at(x + dx, y + dy) not in "~B")
            elif c == "C":
                deco[i] = E.tile("crag", lambda dx, dy: at(x + dx, y + dy) not in "CM")
                ground[i] = E.pick("beach", rnd)
            elif top(x, y):
                ground[i] = E.tile("cave top", lambda dx, dy: not top(x + dx, y + dy))
            elif c in "#E":
                ground[i] = E.named(f"cave face {(at(x - 1, y) not in '#E') + 2 * (at(x + 1, y) not in '#E') + 4 * rnd.randrange(2)}")
            elif outdoor:
                ground[i] = E.pick("beach", rnd)
            else:
                ground[i] = E.named("cave floor under wall") if at(x, y - 1) in "#E" else E.pick("cave floor", rnd)


def build(name, lv, title, music, style="cellar", outdoor=False, warps={}, chests=(), notes=(), npcs=(), houses=(),
          spawns=None, signs=(), fogs=(), lamps=(), beacons=(), mirrors=(), eyes=(), locks=(), basins=(), ward=None,
          edged=False):
    plan, H, WD = lv.g, lv.h, lv.w
    rnd = random.Random(name)
    ground, deco, over, objs = [0] * (WD * H), [0] * (WD * H), [0] * (WD * H), tmj.Objects()
    floor, wall, face = STYLES[style]
    counts = {}

    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]

    for y in range(H):
        for x in range(WD):
            c, i = plan[y][x], y * WD + x
            below = plan[y + 1][x] if y + 1 < H else "#"
            ground[i] = {".": rnd.choice(GRASS + [GRASS[0]] * 3), "=": W("archive floor"), ",": COBBLE, "w": W("wet sand"), "~": W("sea deep"),
                         "s": W("sand shells") if rnd.random() < 0.08 else W("sand"),
                         "#": wall if below == "#" else face}.get(c, floor)
            if c == "C":
                ground[i], deco[i] = W("sand"), W("crag")
            elif c == "T":
                ground[i], deco[i] = rnd.choice(GRASS), TREE
                if y > 0:
                    over[i - WD] = TREE_TOP
            elif c == "F":
                deco[i] = W("rubble")
            elif c == "B":
                ground[i], deco[i] = W("sea shallow"), W("boat")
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
            elif c == "K":
                item, text = chests[count("K") - 1]
                objs.pickup(f"chest_{counts['K']}", x, y, CHEST, item, text)
            elif c == "d":
                objs.door(f"door_{count('d')}", x, y, W("door closed"))
            elif c == "E":
                objs.add(f"eye_{count('E')}", "eye", x, y, [("target", eyes[counts["E"] - 1])])
                ground[i] = face
            elif c == "R" and isinstance(ward, dict):
                objs.rect("ward", "ward", x, y, 2, 2, **ward)
            elif c == "R":   # a whole one, only to look at: ward is its dialog
                for k, (dx, dy) in enumerate(((0, 0), (1, 0), (0, 1), (1, 1))):
                    objs.sign(f"ward_{k + 1}", x + dx, y + dy, ward)
            elif c in KINDS:
                objs.enemy(f"{name}_{KINDS[c]}_{count(c)}", x, y, W(KINDS[c].replace("_", " ")), KINDS[c])
    if edged:
        edge(plan, ground, deco, outdoor, rnd)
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
        objs.npc(nname, x, y, DUNGEON + sprite, dialog, facing, **({"hide_if": hide} if hide else {}))
    for k, (x0, y0, x1, y1, until) in enumerate(basins):
        objs.rect(f"basin_{k + 1}", "basin", x0, y0, x1 - x0 + 1, y1 - y0 + 1, until=until)
    for k, (x0, y0, x1, y1, until) in enumerate(fogs):
        objs.rect(f"fog_{k + 1}", "fog", x0, y0, x1 - x0 + 1, y1 - y0 + 1, until=until)
    for k, (x, y, radius, *fixed) in enumerate(lamps):
        deco[y * WD + x] = W("fog lamp lit" if fixed else "fog lamp")
        objs.add(f"lamp_{k + 1}", "lamp", x, y, [("radius", float(radius))] + ([("fixed", True)] if fixed else []))
    for k, (x, y, key) in enumerate(locks):
        ground[y * WD + x] = floor
        deco[y * WD + x] = 0
        objs.lock(f"lock_{k + 1}", x, y, W("door closed"), key, True)
    for k, (x, y, facing) in enumerate(beacons):
        objs.add(f"beacon_{k + 1}", "beacon", x, y, facing=facing)
    for k, (x, y, slash) in enumerate(mirrors):
        objs.add(f"mirror_{k + 1}", "mirror", x, y, slash=slash)
    for sname, (x, y, f) in (spawns or {}).items():
        assert plan[y][x] in ".,=s_", (name, sname, plan[y][x])
        objs.spawn(sname, x, y, f)
    props = [("title", title), ("music", music)] + ([("lighting", "outdoor")] if outdoor else [])
    tmj.write(os.path.join(outdir, name + ".tmj"), WD, H, GE if edged else G, ground, deco, over, objs, props)


MENDED = "kelmouth_mended"   # the flag that lifts Kelmouth's fog and drains its streets
WOLF = "defeated.wolf_cave_fog_caller_1"   # and the Wolf Rocks'

# --- Kelmouth -----------------------------------------------------------------------
# The high town on its terrace (the inn, the lamplighter's, the chandler's
# and cottages); steps down to the quay, where the boat lies. East of the
# quay the low quarter: raised streets between drowned ones, all of it in
# fog, with lamps along the way to the undercroft's door. A spur leads to
# Merrow's strongbox.
lv = Level(44, 30, "~")
lv.fill(0, 0, 43, 9, ".").fill(1, 6, 42, 6, ",")
for x in (0, 43):
    for y in range(1, 10, 2):
        lv.put(x, y, "T")
for x in (3, 12, 18, 25, 32, 39):
    lv.put(x, 8, "T")
lv.fill(8, 7, 9, 9, ",")
lv.fill(0, 10, 43, 11, "C").fill(8, 10, 9, 11, ",")
lv.fill(1, 12, 14, 14, ",")                    # the quay
lv.fill(4, 15, 6, 18, ",").put(7, 18, "B")     # the pier
lv.put(13, 12, "H")
lv.fill(15, 12, 43, 27, "w").fill(0, 28, 43, 28, "C").fill(15, 28, 43, 29, "C")
lv.fill(0, 28, 14, 29, "~")
lv.fill(15, 13, 27, 14, ",")                   # the raised streets
lv.fill(26, 13, 27, 23, ",").fill(26, 22, 39, 23, ",")
lv.fill(18, 20, 27, 20, ",").fill(18, 19, 20, 20, ",")
for x, y in ((17, 12), (21, 12), (25, 15), (28, 19), (31, 21), (35, 21), (24, 21)):
    lv.put(x, y, ",")                          # lamps' plinths
lv.put(20, 19, "K")
lv.fill(36, 18, 41, 21, "C").put(35, 21, ",").put(38, 21, "M")
lv.put(38, 14, "K").put(30, 16, "F").put(21, 25, "F").put(33, 26, "F")
for y in range(12, 30):
    lv.g[y] = ["=" if c == "," else c for c in lv.g[y]]
lv.put(12, 11, "=").put(12, 10, "M")                            # the lamplighters' stair, behind a lock
build("kelmouth", lv, "Kelmouth", "village", outdoor=True,
      warps={(12, 10): ("kelmouth_2", "stair"), (38, 21): ("kelmouth_1", "entrance")},
      locks=[(12, 11, "lamp_key")],
      chests=[("smugglers_silver", "Wedged between the stones where the water stood: a smuggler's bundle of silver spoons and candlesticks."),
              ("merrows_box", "An iron strongbox with a brass M on the lid. Locked, heavy, and dry.")],
      houses=[(4, 2, BLUE, ("kelmouth_inn", "entrance")), (12, 2, RED, ("kelmouth_door_lamps",)),
              (19, 2, BLUE, ("kelmouth_door_nessa",)), (26, 2, RED, ("kelmouth_door_merrow",)),
              (34, 2, BLUE, ("kelmouth_door_cottage",)),
              (32, 14, RED, ("kelmouth_door_drowned",)), (28, 24, BLUE, ("kelmouth_door_drowned",))],
      npcs=[("fenn_kelmouth", 5, 17, "fenn_kelmouth", 98, "up", ""),
            ("odalys", 14, 7, "odalys", 84, "down", ""),
            ("nessa", 21, 7, "nessa", 99, "down", ""),
            ("aldous_home", 22, 7, "aldous_home", 100, "down", "!keeper_found"),
            ("merrow", 28, 7, "merrow", 86, "down", "")],
      signs=[("sign_low", 14, 12, "kelmouth_sign_low")],
      fogs=[(18, 12, 43, 29, MENDED)],
      basins=[(15, 12, 43, 27, MENDED)],
      lamps=[(17, 12, 4.5), (21, 12, 4.5), (25, 15, 4.5), (28, 19, 4.5), (31, 21, 4.5), (35, 21, 4.5), (24, 21, 4.5),
             (39, 22, 4.2, True)],
      spawns={"quay": (5, 16, "up"), "inn_door": (6, 5, "down"), "undercroft_door": (38, 22, "down"),
              "stair_door": (12, 12, "down")})

# --- The undercroft -----------------------------------------------------------------
# Two flames come down here; the way to the stairs takes three. The third
# lies in the north room, in reach with two. A great lamp by the way in,
# small ones on: the great one's flame stays behind until the way back.
lv = Level(30, 25)
lv.fill(2, 17, 7, 21).put(4, 22, "X").put(2, 18, "H").fill(8, 18, 8, 20)
lv.fill(9, 14, 21, 22).fill(22, 17, 25, 21).put(25, 19, ">")
lv.fill(11, 13, 13, 13).fill(9, 4, 20, 12)
lv.put(11, 9, "K").put(20, 15, "K")
lv.put(13, 20, "F").put(18, 14, "F").put(9, 5, "F").put(17, 7, "F")
lv.put(13, 17, "l").put(12, 15, "h").put(14, 11, "l").put(18, 21, "h").put(17, 17, "l")
build("kelmouth_1", lv, "Kelmouth's undercroft", "archive",
      warps={(4, 22): ("kelmouth", "undercroft_door"), (25, 19): ("kelmouth_2", "arrival")},
      chests=[("flame", "A lamplighter's box, dry and warm to the touch. Inside, a third flame burns on nothing at all."),
              ("smelling_salts", "A sea chest with a drowned sailor's things. The smelling salts are still good.")],
      fogs=[(9, 0, 29, 24, MENDED)],
      lamps=[(9, 19, 6.2), (11, 13, 4.2), (16, 19, 2.6), (19, 19, 2.6), (16, 16, 4.2), (23, 18, 3.5, True)],
      spawns={"entrance": (4, 21, "up"), "stairs_top": (24, 19, "left")})

# --- Kelmouth's ward ----------------------------------------------------------------
# Two great lamps light the way to the fogmaw, which lies before the ward.
# The ward's heart has been cut out, and taken to the Wolf Rocks.
lv = Level(34, 22)
lv.fill(2, 8, 6, 13).put(2, 10, "<").fill(7, 9, 8, 11)
lv.fill(9, 4, 23, 18).fill(24, 5, 31, 15).put(26, 4, "X")   # the lamplighters' stair
lv.put(17, 18, "K").put(27, 14, "N").put(28, 8, "R")
lv.put(11, 5, "F").put(13, 16, "F").put(20, 5, "F").put(30, 14, "F")
lv.put(20, 10, "G").put(10, 17, "l").put(18, 7, "h").put(12, 8, "l")
build("kelmouth_2", lv, "The ward under Kelmouth", "archive",
      warps={(26, 4): ("kelmouth", "stair_door"), (2, 10): ("kelmouth_1", "stairs_top")},
      chests=[("lamplighters_coat", "The old lamplighters' locker. One coat hangs in it still, white as the day it was waxed.")],
      notes=["kelmouth_ledger"],
      ward={"flag": MENDED, "heart": "kelmouth_pearl", "boss": "kelmouth_2_fogmaw_1", "seen": "kelmouth_ward_seen",
            "mended": "Kelmouth's ward glows, steady as a lamp in a window.",
            "guarded": "The thing in the fog is between you and the ward.",
            "broken": "The ring of stone is split, and the hollow at its heart is empty. The cuts round it are bright and new: somebody took its pearl, not a month ago.",
            "mending": "You set the pearl back into its hollow. Light runs round the ring, and the stone closes over the cuts. All through the undercroft the fog thins, and is gone. Somewhere above, water is running out of the streets."},
      fogs=[(9, 0, 22, 21, MENDED)],
      lamps=[(9, 10, 6.5), (16, 10, 6.5), (16, 15, 4)],
      spawns={"arrival": (3, 10, "right"), "stair": (26, 5, "down")})

# --- The Wolf Rocks -----------------------------------------------------------------
# Causeways between rocks in the fog, and in the middle the lighthouse's
# great lamp, which still turns. Its beam is the only way across. North, a
# mirror sends it on: west to the keeper's rock, or east, where a second
# mirror sends it down to the cave's mouth.
lv = Level(40, 30, "~")
lv.fill(1, 11, 5, 17, "s").put(1, 18, "B").put(3, 11, "H").put(5, 11, "C").put(1, 11, "C").put(5, 17, "C")
lv.fill(6, 14, 17, 14, "s").fill(16, 13, 20, 16, "s")
lv.fill(18, 6, 18, 12, "s").fill(16, 3, 20, 6, "s")
lv.fill(9, 5, 16, 5, "s").fill(4, 3, 8, 10, "s")
lv.fill(21, 5, 28, 5, "s").fill(28, 3, 32, 7, "s").fill(30, 8, 30, 12, "s").fill(29, 11, 31, 12, "s")
lv.fill(28, 13, 33, 16, "C").put(30, 13, "M")
lv.fill(21, 14, 27, 14, "s").fill(23, 13, 27, 18, "s").put(26, 18, "K")
lv.fill(18, 17, 18, 23, "s").fill(15, 24, 21, 27, "s").fill(22, 25, 28, 26, "s").put(28, 25, "K")
lv.put(4, 10, "~").put(5, 10, "~").put(4, 3, "C").put(8, 3, "C").put(4, 9, "C").put(16, 3, "C").put(32, 3, "C").put(15, 27, "C").put(21, 24, "C").put(27, 17, "C")
lv.put(17, 6, "t").put(19, 4, "h").put(29, 4, "a").put(31, 6, "t").put(18, 25, "l").put(16, 26, "l").put(19, 26, "h").put(25, 14, "h")
build("wolf_rocks", lv, "The Wolf Rocks", "archive", style="cave", outdoor=True, edged=True,
      warps={(30, 13): ("wolf_cave", "arrival")},
      chests=[("harpoon", "A whaler's chest, bolted to the rock. The harpoon inside has kept its edge."),
              ("herb_tonic", "A wreck's medicine chest, washed up on the rocks. One bottle is whole.")],
      npcs=[("fenn_rocks", 2, 17, "fenn_rocks", 98, "up", ""),
            ("aldous", 6, 10, "aldous", 100, "up", "keeper_found")],
      fogs=[(7, 0, 39, 29, WOLF), (0, 0, 6, 9, WOLF), (6, 10, 6, 10, WOLF)],
      lamps=[(6, 7, 4.5), (25, 16, 4.5), (20, 25, 2.6), (23, 25, 2.6), (26, 25, 2.6)],
      beacons=[(18, 14, "left")],
      mirrors=[(18, 5, False), (30, 5, True)],
      spawns={"landing": (2, 16, "right"), "cave_mouth": (30, 12, "up")})

# --- The fog-caller's cave ----------------------------------------------------------
# The beam has to go up to the second mirror and along to the light-stone
# that opens Corvane's door; then the way to the door is dark, and takes
# lamps.
lv = Level(35, 23)
lv.fill(2, 8, 6, 13).put(2, 10, "<").put(3, 8, "H").fill(7, 9, 8, 11)
lv.fill(9, 6, 24, 15).fill(18, 2, 20, 5).fill(21, 2, 29, 4).put(30, 3, "E")
lv.fill(18, 16, 20, 17).fill(15, 18, 23, 20).put(23, 19, "K")
lv.put(25, 10, "d").fill(26, 6, 32, 15)
lv.put(11, 7, "F").put(22, 14, "F").put(16, 20, "F").put(26, 6, "F")
lv.put(14, 9, "t").put(15, 11, "a").put(20, 7, "h").put(18, 8, "h").put(19, 19, "l")
lv.put(29, 10, "Z").put(28, 13, "a").put(30, 7, "R").put(27, 15, "N").put(32, 15, "K")
build("wolf_cave", lv, "The fog-caller's cave", "archive", style="cave", edged=True,
      warps={(2, 10): ("wolf_rocks", "cave_mouth")},
      chests=[("fogpiercer", "Corvane's own chest. A bow of pale driftwood lies in it, strung with something that shines."),
              ("antidote", "A cache of the Tidecallers' stores: salt fish, rope, and an antidote worth keeping.")],
      notes=["wolf_ledger"], ward="wolf_ward", eyes=["door_1"],
      fogs=[(9, 0, 25, 22, WOLF)],
      lamps=[(21, 10, 2.3), (24, 11, 2.3), (21, 18, 3)],
      beacons=[(9, 10, "right")],
      mirrors=[(19, 10, False), (19, 3, False)],
      spawns={"arrival": (3, 10, "right")})
