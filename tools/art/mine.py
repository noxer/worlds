"""Writes the Greyfell Deep and the cave below it:
    python3 tools/art/mine.py assets/maps/detail
writes mine_1.tmj (the upper level), mine_2.tmj (the lower level) and
cave.tmj (the Drowned Hollow, the natural cave the miners broke into).
Ordinary Tiled maps afterwards.

Each map is drawn from a plan, one character a tile:
  #  rock                  =  the rock's face (a wall with floor below it)
  .  floor                 :  loose stones on the floor (walkable)
  %  rubble (solid)        ~  deep water (the cave's lake)
  r  rails on the floor    *  a dark tunnel mouth (a warp: "warps" lists
                              them in reading order)
  S  the arrival spawn     L  lever    P  plate    B  crate
  d  puzzle door           K  locked door (see LOCKS)
  C  a chest (see CHESTS)  b  bat      s  cave spider    t  tunnel rat
  M  the lake's monster (the boss)
Puzzle objects follow internal/scene/puzzle.go; numbers in their names
count along the plan (lever_1, lever_2, ...)."""
import os, random, sys
import tmj

outdir = sys.argv[1]
# water.tsj is listed but unused (and pinned at 401, leaving a gap after
# tinydungeon): the maps were made so, and must not change.
G = tmj.firstgids("worlds", "dungeon", "water", water=401)
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
ROCK, FACE, RUBBLE, FLOOR, FLOOR2, STONES, CHEST = 0, 12, 24, 48, 49, 42, 89   # tinydungeon
TUNNEL = tmj.named("worlds", "door open")         # a dark opening
CAVE_WATER = tmj.named("worlds", "cave water")    # dark, slow, animated
RAIL0 = tmj.named("worlds", "rail 0")             # + N|E|S|W mask: "rail 0".."rail 15"
LEVER, PLATE, BLOCK, DOOR = tmj.names("worlds", "lever off", "plate", "block", "door closed")
assert (WORLDS, DUNGEON, TUNNEL, CAVE_WATER, RAIL0) == (1, 257, 168, 180, 16)
assert (LEVER, PLATE, BLOCK, DOOR) == (162, 164, 166, 167)
N, E, S, Wd = 1, 2, 4, 8
SPRITES = {"b": 120, "s": 122, "t": 124, "M": 123}   # tinydungeon
KINDS = {"b": "bat", "s": "cave_spider", "t": "tunnel_rat", "M": "lake_horror"}

def build(name, plan, title, warps, wiring, locks=None, chests=None, facing="down", spawns=None):
    H, W = len(plan), len(plan[0])
    assert all(len(r) == W for r in plan), name
    rnd = random.Random(name)
    ground, deco, objs = [], [], tmj.Objects()
    counts = {}
    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]
    def at(x, y):
        return plan[y][x] if 0 <= x < W and 0 <= y < H else "#"
    rails = lambda x, y: at(x, y) == "r"
    for y in range(H):
        for x in range(W):
            c = plan[y][x]
            g, d = DUNGEON + rnd.choice([FLOOR] * 5 + [FLOOR2]), 0
            if c == "#":
                g = DUNGEON + (FACE if at(x, y + 1) not in "#=~" and y + 1 < H else ROCK)
            elif c == "=":
                g = DUNGEON + FACE
            elif c == "~":
                g = WORLDS + CAVE_WATER
            elif c == "%":
                d = DUNGEON + RUBBLE
            elif c == ":":
                d = DUNGEON + STONES
            elif c == "r":
                m = (N if rails(x, y - 1) else 0) | (E if rails(x + 1, y) else 0) | (S if rails(x, y + 1) else 0) | (Wd if rails(x - 1, y) else 0)
                d = WORLDS + RAIL0 + m
            elif c == "*":
                g = DUNGEON + FLOOR  # walkable: the warp's trigger
                d = WORLDS + TUNNEL
                to_map, to_spawn = warps[count("*") - 1]  # in reading order
                objs.warp(f"to_{to_map}_{x}_{y}", x, y, to_map, to_spawn)
            elif c == "S":
                objs.spawn("entrance", x, y, facing)
            elif c == "L":
                n = count("L")
                objs.lever(f"lever_{n}", x, y, WORLDS + LEVER, wiring[f"lever_{n}"])
            elif c == "P":
                n = count("P")
                objs.plate(f"plate_{n}", x, y, WORLDS + PLATE, wiring[f"plate_{n}"])
            elif c == "B":
                objs.block(f"crate_{count('B')}", x, y, WORLDS + BLOCK)
            elif c == "d":
                n = count("d")
                objs.door(f"door_{n}", x, y, WORLDS + DOOR, "any" if wiring.get(f"door_{n}") == "any" else None)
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
                objs.enemy(f"{name}_{kind}_{n}", x, y, DUNGEON + SPRITES[c], kind)
            ground.append(g)
            deco.append(d)
    for sname, (x, y, f) in (spawns or {}).items():
        assert plan[y][x] in ".:r", (name, sname, plan[y][x])
        objs.spawn(sname, x, y, f)
    tmj.write(os.path.join(outdir, name + ".tmj"), W, H, G, ground, deco, objects=objs,
              properties=[("title", title), ("music", "mine")])

# The upper level: the old workings. The rails run from the mouth down to
# the iron gate before the shaft. The gate's key is in the foreman's
# office (west), whose door opens when the crate in the store (east) is
# pushed onto the plate in the passage between them. Bats roost in the
# galleries, rats in the store.
build("mine_1", [
    "#################################",
    "###############*#################",
    "###############S#################",
    "#####...........r..........######",
    "#####.b.........r.......b..######",
    "#####..####.####r#######...######",
    "#####..#.....###r####......######",
    "###....#..C..d..r..P.......######",
    "###.....#....###r###....B..######",
    "###.....#######.r.##..t....######",
    "###.............r.##.......######",
    "#####...########r############..##",
    "#####..........br............K..*",
    "#####.:.......:.rrrrrrrrrrrrr#..#",
    "#####....b..........:........#..#",
    "#########################.....###",
    "#################################",
], "The Greyfell Deep, upper level",
    warps=[("main", "mine_mouth"), ("mine_2", "entrance")],
    wiring={"plate_1": "door_1"},
    locks={"lock_1": ("deep_key", True)},
    chests={"chest_1": ("deep_key", "The foreman's strongbox. Inside, on a nail: the key to the shaft gate.")},
    spawns={"shaft_top": (31, 12, "left")})

# The lower level: tunnels, and at their end the breach into the cave,
# behind a blast door the miners shut as they fled. It opens when both
# levers are pulled, one at the end of each branch, where the spiders now
# nest.
build("mine_2", [
    "#################################",
    "#*S.r..........................##",
    "##..r.....s............##......##",
    "##..r######.#######.####.......##",
    "##..r######.#######.####..s....##",
    "##..r...........##.....#.......##",
    "##..r....s......##..L..###.######",
    "##..rrrrrrrrr...##.....###.######",
    "#####.#####.r...########...######",
    "#####.#####.r..........#...######",
    "#L....#####.r....s.....#...######",
    "#.....#####.r..........d...######",
    "#..s..#####.rrrrrrrr...#.:.######",
    "#.....#####......%.....#...##*###",
    "#######################........##",
    "#################################",
], "The Greyfell Deep, lower level",
    warps=[("mine_1", "shaft_top"), ("cave", "entrance")],
    wiring={"lever_1": "door_1", "lever_2": "door_1"}, facing="right",
    spawns={"breach": (29, 14, "down")})

# The Drowned Hollow: a natural cave round a black lake. The thing that
# lives in the lake waits on the far shore, by the old chest a miner left
# when he ran.
build("cave", [
    "##############################",
    "#######*######################",
    "#######S......:....###########",
    "######.............:...#######",
    "#####....~~~~~~~~.......######",
    "####...~~~~~~~~~~~~~.....#####",
    "###..s~~~~~~~~~~~~~~~~....####",
    "###...~~~~~~~~~~~~~~~~~...####",
    "###...~~~~~~~~~~~~~~~~~...####",
    "###.:..~~~~~~~~~~~~~~~...s.###",
    "####....~~~~~~~~~~~~~......###",
    "#####.....~~~~~~~~~~....:..###",
    "######.s........M.........####",
    "########C......:C.......######",
    "##############################",
], "The Drowned Hollow",
    warps=[("mine_2", "breach")], wiring={},
    chests={"chest_1": ("fathers_pick", "Half under the stones by the water: a miner's pick, the name BRANN burnt into the haft."),
            "chest_2": ("miners_lamp", "A miner's pack, dropped in a hurry. A brass lamp inside, still with oil in it.")})
