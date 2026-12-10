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
import json, os, random, sys

outdir = sys.argv[1]
WORLDS, DUNGEON, WATER = 1, 257, 401   # worlds has 256 tiles; tinydungeon 132
ROCK, FACE, RUBBLE, FLOOR, FLOOR2, STONES = 0, 12, 24, 48, 49, 42
TUNNEL = 168          # worlds "door open": a dark opening
DEEP = 92             # water.tsj "deep"
CAVE_WATER = 180      # worlds "cave water": dark, slow, animated
LEVER, PLATE, BLOCK, DOOR = 162, 164, 166, 167
N, E, S, Wd = 1, 2, 4, 8
SPRITES = {"b": 120, "s": 122, "t": 124, "M": 123}
KINDS = {"b": "bat", "s": "cave_spider", "t": "tunnel_rat", "M": "lake_horror"}

def build(name, plan, title, warps, wiring, locks=None, chests=None, facing="down", spawns=None):
    H, W = len(plan), len(plan[0])
    assert all(len(r) == W for r in plan), name
    rnd = random.Random(name)
    ground, deco, objs = [], [], []
    counts = {}
    def count(c):
        counts[c] = counts.get(c, 0) + 1
        return counts[c]
    def obj(oname, typ, x, y, props=(), gid=None):
        o = {"id": len(objs) + 1, "name": oname, "type": typ, "x": x * 16, "y": (y + (1 if gid else 0)) * 16,
             "width": 16, "height": 16, "rotation": 0, "visible": True,
             "properties": [{"name": k, "type": t, "value": v} for k, t, v in props]}
        if gid:
            o["gid"] = gid
        objs.append(o)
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
                d = WORLDS + 16 + m
            elif c == "*":
                g = DUNGEON + FLOOR  # walkable: the warp's trigger
                d = WORLDS + TUNNEL
                to_map, to_spawn = warps[count("*") - 1]  # in reading order
                obj(f"to_{to_map}_{x}_{y}", "warp", x, y, [("to_map", "string", to_map), ("to_spawn", "string", to_spawn)])
            elif c == "S":
                obj("entrance", "spawn", x, y, [("facing", "string", facing)])
            elif c == "L":
                n = count("L")
                obj(f"lever_{n}", "lever", x, y, [("target", "string", wiring[f"lever_{n}"])], WORLDS + LEVER)
            elif c == "P":
                n = count("P")
                obj(f"plate_{n}", "plate", x, y, [("target", "string", wiring[f"plate_{n}"])], WORLDS + PLATE)
            elif c == "B":
                obj(f"crate_{count('B')}", "block", x, y, (), WORLDS + BLOCK)
            elif c == "d":
                n = count("d")
                props = [("mode", "string", "any")] if wiring.get(f"door_{n}") == "any" else []
                obj(f"door_{n}", "door", x, y, props, WORLDS + DOOR)
            elif c == "K":
                n = count("K")
                item, keep = locks[f"lock_{n}"]
                obj(f"lock_{n}", "lock", x, y, [("key", "string", item), ("keep", "bool", keep)], WORLDS + DOOR)
            elif c == "C":
                n = count("C")
                item, text = chests[f"chest_{n}"]
                obj(f"chest_{n}", "pickup", x, y, [("item", "string", item), ("text", "string", text)], DUNGEON + 89)
            elif c in SPRITES:
                n = count(c)
                kind = KINDS[c]
                obj(f"{name}_{kind}_{n}", "npc", x, y, [("enemy", "string", kind), ("facing", "string", "down")], DUNGEON + SPRITES[c])
            ground.append(g)
            deco.append(d)
    for sname, (x, y, f) in (spawns or {}).items():
        assert plan[y][x] in ".:r", (name, sname, plan[y][x])
        obj(sname, "spawn", x, y, [("facing", "string", f)])
    m = {"type": "map", "version": "1.10", "tiledversion": "1.11.0", "orientation": "orthogonal",
         "renderorder": "right-down", "infinite": False, "compressionlevel": -1,
         "width": W, "height": H, "tilewidth": 16, "tileheight": 16, "nextlayerid": 5, "nextobjectid": len(objs) + 1,
         "properties": [{"name": "title", "type": "string", "value": title},
                        {"name": "music", "type": "string", "value": "mine"}],
         "tilesets": [{"firstgid": WORLDS, "source": "../../tilesets/worlds.tsj"},
                      {"firstgid": DUNGEON, "source": "../../tilesets/tinydungeon.tsj"},
                      {"firstgid": WATER, "source": "../../tilesets/water.tsj"}],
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
