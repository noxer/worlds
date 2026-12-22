"""Writes the drowned archive under Draymoor:
    python3 tools/art/archive.py assets/maps/detail
writes archive_1.tmj (the stacks), archive_2.tmj (the reading rooms) and
archive_3.tmj (the vault of the sea-ward). Ordinary Tiled maps afterwards.

Each level is painted from rectangles onto solid wall, one character a
tile:
  #  wall                 .  floor             
  w  wet floor: a basin's walkway (dry at low water, deep at high)
  p  dry pit: a basin's pit (solid at low water, swum at high)
  s  shallow water, always  ~  deep water, always
  H  bookshelf (solid)    F  fallen books (solid)   g  loose pages
  N  a lectern with a note to read (NOTES, in reading order)
  <  stairs up, >  stairs down: warps (WARPS, in reading order)
  X  the way back out to Draymoor (archive_1)
  W  a sluice wheel (SLUICES: its basin, in reading order)
  P  plate on floor       Q  plate on wet floor     B  crate
  d  puzzle door          K  locked door (LOCKS)    C  chest (CHESTS)
  c  silt crab   e  brine eel   k  drowned clerk   M  the warden
  R  the sea-ward (2x2, its top-left)
Basins are rectangles (BASINS). Puzzle objects follow
internal/scene/puzzle.go, basins and sluices internal/scene/basins.go."""
import os, random, sys
import edges, tmj

outdir = sys.argv[1]
G = tmj.firstgids("worlds", "dungeon", "edges")
E = edges.Edges(G["edges"])
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
SHELF, FALLEN, LECTERN, PAGES = tmj.names("worlds", "bookshelf", "fallen books", "lectern", "pages")
WARD = tmj.named("worlds", "ward broken")    # the broken sea-ward's top-left (2x2: +1, +16, +17)
TUNNEL = tmj.named("worlds", "door open")    # a dark opening
PLATE, BLOCK, DOOR = tmj.names("worlds", "plate", "block", "door closed")
STAIRS = 37                      # tinydungeon steps
CHEST = 89                       # tinydungeon chest
SPRITES = dict(zip("cekM", tmj.names("worlds", "silt crab", "brine eel", "drowned clerk", "warden")))
KINDS = {"c": "silt_crab", "e": "brine_eel", "k": "drowned_clerk", "M": "warden"}
# The sheet's layout these maps were made with.
assert (WORLDS, DUNGEON) == (1, 257)
assert (SHELF, FALLEN, LECTERN, PAGES, WARD, TUNNEL, PLATE, BLOCK, DOOR) == (198, 199, 200, 201, 204, 168, 164, 166, 167)
assert list(SPRITES.values()) == [208, 209, 210, 211]


class Level:
    def __init__(self, w, h):
        self.w, self.h = w, h
        self.g = [["#"] * w for _ in range(h)]

    def fill(self, x0, y0, x1, y1, c="."):
        for y in range(y0, y1 + 1):
            for x in range(x0, x1 + 1):
                self.g[y][x] = c
        return self

    def put(self, x, y, c):
        self.g[y][x] = c
        return self

    def rows(self):
        return ["".join(r) for r in self.g]


def build(name, lv, title, warps=(), sluices=(), basins=None, wiring=None, locks=None, chests=None,
          notes=(), spawns=None, facing=None):
    plan = lv.rows()
    H, W = len(plan), len(plan[0])
    rnd = random.Random(name)
    ground, deco, objs = [], [], tmj.Objects()
    counts = {}
    wiring, locks, chests, spawns, facing = wiring or {}, locks or {}, chests or {}, spawns or {}, facing or {}

    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]

    def at(x, y):   # off the map it goes on as at its rim
        return plan[min(max(y, 0), H - 1)][min(max(x, 0), W - 1)]

    def rock(x, y): return at(x, y) == "#"
    def against(name, x, y, same): return E.tile(name, lambda dx, dy: at(x + dx, y + dy) not in same + "#")

    for y in range(H):
        for x in range(W):
            c = plan[y][x]
            g, d = 0, 0
            if c == "#":
                g = E.wall("brick", x, y, rock, rnd)
            elif c in "wQ":
                g = against("sunken", x, y, "wQp")
                if g == E.named("sunken 0") and c == "w":
                    g = E.named(f"sunken plain {rnd.randrange(3)}")
            elif c == "p":
                g = against("pit", x, y, "p")
            elif c == "s":
                g = against("basin", x, y, "swQp~")
            elif c == "~":
                g = against("basin deep", x, y, "swQp~")
            else:
                g = E.floor("flags", x, y, rock, rnd)
            if c == "#":
                pass
            elif c == "H":
                d = WORLDS + SHELF
            elif c == "F":
                d = WORLDS + FALLEN
            elif c == "g":
                d = WORLDS + PAGES
            elif c == "N":
                d = WORLDS + LECTERN
                objs.sign(f"note_{count('N')}", x, y, notes[counts['N'] - 1])
            elif c in "<>X":
                d = DUNGEON + STAIRS if c != "X" else WORLDS + TUNNEL
                if c == "X":
                    objs.way_back(x, y)
                else:
                    to_map, to_spawn = warps[count("<>") - 1]
                    objs.warp(f"to_{to_map}_{x}_{y}", x, y, to_map, to_spawn)
            elif c == "W":
                objs.add(f"sluice_{count('W')}", "sluice", x, y, basin=sluices[counts['W'] - 1])
            elif c in "PQ":
                n = count("P")
                objs.plate(f"plate_{n}", x, y, WORLDS + PLATE, wiring[f"plate_{n}"])
            elif c == "B":
                objs.block(f"crate_{count('B')}", x, y, WORLDS + BLOCK)
            elif c == "d":
                objs.door(f"door_{count('d')}", x, y, WORLDS + DOOR)
            elif c == "K":
                n = count("K")
                item, keep = locks[f"lock_{n}"]
                objs.lock(f"lock_{n}", x, y, WORLDS + DOOR, item, keep)
            elif c == "C":
                n = count("C")
                item, text = chests[f"chest_{n}"]
                objs.pickup(f"chest_{n}", x, y, DUNGEON + CHEST, item, text)
            elif c in SPRITES:
                n = count(c)
                kind = KINDS[c]
                objs.enemy(f"{name}_{kind}_{n}", x, y, WORLDS + SPRITES[c], kind, facing.get(c, "down"))
            elif c == "R":
                objs.rect("ward", "ward", x, y, 2, 2)
            ground.append(g)
            deco.append(d)
    # The ward's other three quarters.
    for y in range(H):
        for x in range(W):
            if plan[y][x] == "R":
                for dx, dy, k in ((0, 0, 0), (1, 0, 1), (0, 1, 16), (1, 1, 17)):
                    deco[(y + dy) * W + x + dx] = WORLDS + WARD + k
    for bname, (x0, y0, x1, y1) in (basins or {}).items():
        objs.rect(bname, "basin", x0, y0, x1 - x0 + 1, y1 - y0 + 1)
    for sname, (x, y, f) in spawns.items():
        assert plan[y][x] in ".gs", (name, sname, plan[y][x])
        objs.spawn(sname, x, y, f)
    tmj.write(os.path.join(outdir, name + ".tmj"), W, H, G, ground, deco, objects=objs,
              properties=[("title", title), ("music", "archive")])
    return plan


# --- The stacks ------------------------------------------------------------------
# The stairs down are behind a door on a landing, across a channel of pits.
# The door opens for the plate in the basin's walkways. Let the water down,
# push the crate along the walkways onto the plate; let it up again, and
# swim the channel (from the west hall) to the landing.
lv = Level(24, 18)
lv.fill(1, 2, 4, 15)                       # the west hall
lv.fill(11, 2, 15, 3).put(13, 2, ">")      # the stairs room
lv.put(13, 4, "d")
lv.fill(11, 5, 15, 5)                      # the landing
lv.fill(5, 6, 15, 6, "p")                  # the channel
lv.fill(5, 7, 9, 10)                       # the reading corner
lv.fill(11, 7, 15, 10, "w").put(13, 8, "Q")  # the walkways, the plate
lv.fill(17, 2, 22, 11)                     # the east hall
lv.put(13, 11, ".")                        # the way into the walkways
lv.fill(1, 12, 22, 15)                     # the south hall
lv.put(11, 16, "X")
lv.put(13, 13, "B").put(8, 14, "W")
lv.fill(1, 2, 4, 2, "H").fill(17, 2, 22, 2, "H").put(19, 2, ".")
lv.fill(18, 5, 21, 5, "H").fill(18, 8, 21, 8, "H")
lv.put(2, 9, "H").put(3, 9, "H").put(6, 8, "N").put(19, 10, "F").put(4, 13, "g").put(20, 14, "g")
lv.put(3, 4, "k").put(2, 7, "e").put(20, 3, "k").put(21, 6, "c").put(19, 13, "c").put(17, 15, "e")
build("archive_1", lv, "The drowned archive: the stacks",
      warps=[("archive_2", "arrival")],
      sluices=["low_stacks"],
      basins={"low_stacks": (5, 6, 15, 10)},
      wiring={"plate_1": "door_1"},
      notes=["archive_note_stacks"],
      spawns={"entrance": (11, 15, "up"), "stairs_top": (13, 3, "down")})

# --- The reading rooms -----------------------------------------------------------
# Two basins. The stairs down are behind a lock whose key lies on an island
# in the east basin's walkways, which only the east room's wheel lets down.
# The east room is behind a door on the far side of the west basin's
# channel, opened by the plate in the west basin's walkways.
lv = Level(28, 20)
lv.fill(1, 2, 9, 9)                        # the west room (arrival)
lv.put(2, 2, "<")
lv.put(10, 3, "K").put(11, 3, ">")
lv.put(5, 10, ".")                         # the way into the walkways
lv.fill(1, 10, 1, 15)                      # the corridor down to the channel
lv.fill(3, 11, 7, 14, "w").put(5, 13, "Q")
lv.fill(2, 15, 14, 15, "p")                # the channel
lv.put(15, 15, ".").put(15, 14, "d")       # the landing, the door
lv.fill(13, 2, 26, 13)                     # the east room
lv.put(21, 14, ".")                        # the way into the east walkways
lv.fill(17, 15, 25, 18, "w").put(25, 18, "C")
lv.put(5, 8, "B").put(7, 4, "W").put(14, 12, "W")
lv.fill(4, 2, 9, 2, "H").fill(13, 2, 26, 2, "H").put(19, 2, ".")
lv.fill(16, 5, 19, 5, "H").fill(22, 5, 25, 5, "H").fill(16, 9, 19, 9, "H").fill(22, 9, 25, 9, "H")
lv.put(2, 6, "N").put(20, 7, "N").put(8, 8, "F").put(24, 12, "F").put(17, 11, "g").put(3, 3, "g")
lv.put(2, 8, "k").put(7, 7, "c").put(20, 4, "e").put(24, 11, "c").put(18, 7, "k").put(25, 7, "e")
build("archive_2", lv, "The drowned archive: the reading rooms",
      warps=[("archive_1", "stairs_top"), ("archive_3", "arrival")],
      sluices=["west_pool", "east_pool"],
      basins={"west_pool": (2, 11, 14, 15), "east_pool": (17, 15, 25, 18)},
      wiring={"plate_1": "door_1"},
      locks={"lock_1": ("vault_key", False)},
      chests={"chest_1": ("vault_key", "A drowned clerk's strongbox, wedged among the books. Inside: a heavy key stamped with a wave.")},
      notes=["archive_note_reading", "archive_note_ward"],
      spawns={"arrival": (2, 3, "down"), "stairs_top": (9, 4, "left")})

# --- The vault of the sea-ward ---------------------------------------------------
# The ward's room is behind a door over a moat of shallow water. The door
# opens for the plate in the basin's walkways: let the water down, push the
# crate onto it, and swim the moat from the walkways. The warden waits
# before the ward.
lv = Level(24, 18)
lv.fill(4, 2, 19, 6)                       # the ward's room
lv.put(11, 7, "d")
lv.fill(9, 8, 17, 8, "s")                  # the moat
lv.fill(12, 9, 20, 10, "w").put(16, 9, "Q")
lv.put(16, 11, ".")
lv.fill(1, 12, 22, 15)                     # the antechamber
lv.put(2, 12, "<")
lv.put(16, 13, "B").put(8, 13, "W")
lv.put(11, 3, "R")
lv.put(11, 5, "M").put(5, 2, "C").put(18, 2, "H").put(17, 2, "H").put(5, 6, "g").put(18, 6, "F")
lv.put(4, 14, "N").put(21, 15, "c").put(8, 15, "e")
build("archive_3", lv, "The drowned archive: the vault of the sea-ward",
      warps=[("archive_2", "stairs_top")],
      sluices=["vault_pool"],
      basins={"vault_pool": (12, 9, 20, 10)},
      wiring={"plate_1": "door_1"},
      chests={"chest_1": ("tidesteel_blade", "An archivist's sword case, sealed in wax. The blade inside is bright as the day it went in.")},
      notes=["archive_note_vault"],
      spawns={"arrival": (2, 13, "down")})
