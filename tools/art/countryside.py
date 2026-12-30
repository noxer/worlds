"""Writes the small places out in the country, each with a story of its own
that nobody has to follow (docs/decisions/step-31.md):
    python3 tools/art/countryside.py assets/maps/patches assets/maps/detail
writes the patches mill.tmj (Harrow's mill, on the path to Redbridge),
moot.tmj (the Moot Stone, on the path to Garwick), show.tmj (the travelling
show, on the path to Marbridge) and wood.tmj (the wild bees' wood, south of
it), placed in main.world, and the inside of the mill, mill_1.tmj and
mill_2.tmj. Ordinary Tiled maps afterwards.

A patch paints only what it needs: a cell left empty is the generator's, so
its edges are ragged and the country runs on into it."""
import os, random, sys
import edges, tmj

G = tmj.firstgids("town", "dungeon", "worlds", "people", "country")
TOWN = {"grass": 1, "tuft": 2, "flowers": 3, "cobble": 44, "tree_top": 5, "tree": 17, "small": 29, "bush": 6, "gold": 28,
        "mushrooms": 30, "sign": 84, "well_top": 93, "well": 105, "hive": 95, "fence_l": 81, "fence": 82, "fence_r": 83}
BLUE = {"roof": [49, 50, 50, 51], "wall": [61, 62, 64, 63], "door": [73, 85, 86, 76]}
BANDIT, ARCHER = G["dungeon"] + 111, G["dungeon"] + 86
DOOR = G["worlds"] + tmj.named("worlds", "door closed")


def country(name): return G["country"] + tmj.named("country", name)


class Place:
    def __init__(self, name, w, h):
        self.name, self.w, self.h = name, w, h
        self.rnd = random.Random(name)
        self.ground, self.deco, self.over = [0] * (w * h), [0] * (w * h), [0] * (w * h)
        self.objs = tmj.Objects()
        for y in range(h):
            for x in range(w):
                rim = min(x, y, w - 1 - x, h - 1 - y)
                if rim >= 2 or self.rnd.random() < (0.35, 0.8)[rim]:
                    self.put(self.ground, x, y, self.rnd.choice([1, 1, 1, 1, 2, 2, 3]))

    def put(self, layer, x, y, v): layer[y * self.w + x] = v
    def town(self, x, y, what): self.put(self.deco, x, y, TOWN[what])

    def tree(self, x, y):
        self.town(x, y, "tree")
        self.put(self.over, x, y - 1, TOWN["tree_top"])

    def path(self, *cells):
        for x0, y0, x1, y1 in cells:
            for y in range(y0, y1 + 1):
                for x in range(x0, x1 + 1):
                    self.put(self.ground, x, y, TOWN["cobble"])

    def big(self, name, x, y, w, h):
        """A thing of several tiles from the country sheet."""
        for r in range(h):
            for c in range(w):
                try:
                    self.put(self.deco, x + c, y + r, country(f"{name} {c},{r}"))
                except KeyError:
                    pass   # an empty corner

    def sign(self, x, y, dialog):
        self.town(x, y, "sign")
        self.objs.sign(dialog, x, y, dialog)

    def person(self, name, x, y, facing="down", **kw):
        kw.setdefault("dialog", name)
        self.objs.npc(name, x, y, tmj.person(G, kw.pop("look", name)), facing=facing, **kw)

    def scatter(self, n, *what, keep=()):
        """n small things on free grass, off the cells in keep."""
        taken = set(keep) | {(o["x"] // 16, o["y"] // 16 - (1 if o.get("gid") else 0)) for o in self.objs}
        while n:
            x, y = self.rnd.randrange(1, self.w - 1), self.rnd.randrange(1, self.h - 1)
            i = y * self.w + x
            if self.ground[i] in (1, 2, 3) and not self.deco[i] and not self.over[i] and (x, y) not in taken:
                self.town(x, y, self.rnd.choice(what))
                n -= 1

    def write(self, out, title):
        tmj.write(os.path.join(out, self.name + ".tmj"), self.w, self.h, G, self.ground, self.deco, self.over, objects=self.objs,
                  properties=[("surround", "land"), ("margin", 3), ("wayside", True), ("title", title)])


def mill(out):
    p = Place("mill", 30, 22)
    p.big("windmill", 11, 6, 3, 4)
    p.objs.add("sails", "sails", 11, 6)
    p.objs.lock("mill_door", 12, 9, DOOR, "mill_house_key", True)
    p.objs.warp("to_mill", 12, 9, "mill_1", "entrance")
    p.objs.spawn("mill_step", 12, 10, "down")
    p.path((12, 10, 12, 21), (13, 14, 21, 14))
    for dx in range(4):    # Tilly's cottage
        p.put(p.over, 19 + dx, 10, BLUE["roof"][dx])
        p.put(p.deco, 19 + dx, 11, BLUE["wall"][dx])
        p.put(p.deco, 19 + dx, 12, BLUE["door"][dx])
    p.path((21, 13, 21, 13))
    p.objs.sign("tilly_door", 21, 12, "locked_door", solid=True, bump="locked_door")
    p.person("tilly", 18, 13, "left")
    p.sign(14, 18, "mill_sign")
    p.put(p.deco, 9, 10, country("sacks")); p.put(p.deco, 15, 10, country("sack"))
    for x in range(20, 26):
        p.town(x, 17, "fence_l" if x == 20 else "fence_r" if x == 25 else "fence")
    for x, y in ((4, 6), (6, 15), (25, 8), (26, 13), (3, 11)):
        p.tree(x, y)
    clear = [(x, y) for x in range(8, 18) for y in range(1, 12)] + [(17, 13), (18, 14), (18, 12), (19, 13), (20, 13)]
    p.scatter(12, "small", "bush", "bush", "mushrooms", keep=clear)
    p.write(out, "Harrow's mill")


def moot(out):
    p = Place("moot", 24, 18)
    p.path((8, 6, 15, 11))
    for x, y in ((8, 6), (15, 6), (8, 11), (15, 11)):
        p.put(p.ground, x, y, TOWN["grass"])
    p.path((11, 0, 12, 5))
    p.objs.npc("moot_stone", 11, 8, country("moot stone"), dialog="moot_stone", hide_if="night,stone_gone")
    p.objs.npc("grumm", 11, 8, country("stone troll"), dialog="grumm", hide_if="!night,stone_gone")
    p.objs.sign("moot_hollow", 11, 8, "moot_hollow")      # where it stood
    p.objs.spawn("moot_step", 11, 5, "down")
    p.sign(14, 3, "moot_sign")
    # The market, once the two villages have made peace.
    p.objs.npc("stall_1", 9, 6, country("stall red"), hide_if="!moot_market")
    p.objs.npc("stall_2", 14, 6, country("stall blue"), hide_if="!moot_market")
    p.person("pella", 14, 7, hide_if="!moot_market")
    # The way it has come: hollows in the grass, in a line to the east.
    for x in (17, 19, 21):
        p.put(p.deco, x, 8, country("tracks"))
    for x, y in ((3, 4), (19, 5), (20, 13), (5, 14), (17, 15)):
        p.tree(x, y)
    p.scatter(9, "small", "bush", "bush", "mushrooms", keep=[(x, 8) for x in range(24)])
    p.write(out, "the Moot Stone")


def show(out):
    p = Place("show", 32, 20)
    p.big("big top", 13, 3, 5, 4)
    p.path((15, 7, 16, 19), (7, 10, 24, 11))
    p.big("wagon", 6, 7, 3, 2)
    p.big("wagon", 22, 6, 3, 2)
    p.big("cage", 24, 12, 2, 2)
    for x, y in ((12, 13), (19, 13)):
        p.put(p.deco, x, y, G["worlds"] + tmj.named("worlds", "campfire"))
    p.person("halloran", 14, 8)
    p.person("vesper", 9, 9, "down")
    p.person("jonna", 23, 13, "left")
    p.objs.npc("bruna_home", 22, 14, country("bear"), dialog="bruna_home", hide_if="!bruna_back")
    p.sign(18, 17, "show_sign")
    for x, y in ((26, 15), (27, 17)):
        p.put(p.deco, x, y, country("tracks"))
    for x, y in ((3, 5), (28, 5), (4, 15), (10, 4), (20, 4)):
        p.tree(x, y)
    p.scatter(9, "small", "bush", "gold", keep=[(x, y) for x in range(12, 20) for y in range(6, 14)] + [(22, 13), (21, 14), (23, 14), (22, 15), (26, 14), (9, 10)])
    p.write(out, "the travelling show")


def wood(out):
    p = Place("wood", 30, 24)
    # A ring of trees, open to the north; in it the trappers' camp, and
    # behind a second row the hollow with the bees and the bear.
    rows = [
        "..T..t.T....,,....T..t..T...",
        ".t.TT..t..t.,,.t...TTt.T..t.",
        "T..t.TTT..T.,,.T.TTt..T..T..",
        ".TTT.........,.......TTT..t.",
        ".T......t.............t.TT..",
        "TT...t......,,..........T.t.",
        ".T.......c.....a...t....TT..",
        "TT..........*...........T...",
        ".T...t....b....b.........T..",
        ".TT.....................TT..",
        "T.TTTTTT.........TTTTTTTT...",
        ".t.T...TTT..,,.TTT....T..t..",
        "..T......TT.,.TT.......TT...",
        ".TT..H...............H..T...",
        "T.T.........,,..........TT..",
        "..TT....H..........t...TT...",
        ".T.TT.......BB........TT.t..",
        "...t.TT............TTTT.....",
        ".t..T..TTTTTTTTTTTTT..t..T..",
        "....t..t...T....t..T........",
    ]
    n = 0
    for y, row in enumerate(rows, 2):
        assert len(row) == 28, (y, len(row))
        for x, c in enumerate(row, 1):
            if c != ".":
                p.put(p.ground, x, y, TOWN["grass"])
            if c == "T":
                p.town(x, y, p.rnd.choice(["small", "small", "gold"]))
            elif c == "t":
                p.town(x, y, "bush")
            elif c == ",":
                p.put(p.deco, x, y, country("tracks"))
            elif c == "H":
                p.town(x, y, "hive")
            elif c == "*":
                p.put(p.deco, x, y, G["worlds"] + tmj.named("worlds", "campfire"))
            elif c == "c":
                p.put(p.deco, x, y, G["worlds"] + tmj.named("worlds", "tent"))
            elif c in "ab":
                n += 1
                p.objs.enemy(f"trapper_{n}", x, y, ARCHER if c == "a" else BANDIT, "bandit_archer" if c == "a" else "bandit")
    p.objs.enemy("trapper_4", 14, 13, BANDIT, "bandit", "up")
    p.objs.npc("bruna", 14, 17, country("bear"), dialog="bruna", hide_if="bruna_free,bruna_back")
    p.sign(16, 1, "wood_sign")
    p.write(out, "the bee wood")


# --- Inside the mill ---------------------------------------------------------------------
def inside(out, name, title, plan, things):
    """A room with brick walls and a wooden floor. "#" wall; "." floor; the
    rest is in things: a letter's function(x, y, objs, put)."""
    g = tmj.firstgids("dungeon", "worlds", "edges", "people", "country")
    e, rnd, objs = edges.Edges(g["edges"]), random.Random(name), tmj.Objects()
    h, w = len(plan), len(plan[0])
    assert all(len(r) == w for r in plan)
    rock = lambda x, y: plan[min(max(y, 0), h - 1)][min(max(x, 0), w - 1)] == "#"
    ground, deco = [], [0] * (w * h)
    for y, row in enumerate(plan):
        for x, c in enumerate(row):
            ground.append(e.wall("brick", x, y, rock, rnd) if c == "#" else
                          g["country"] + tmj.named("country", "boards floury" if rnd.random() < 0.25 else "boards"))
            if c not in "#.":
                def put(what, sheet="country", dx=0, dy=0): deco[(y + dy) * w + x + dx] = g[sheet] + tmj.named(sheet, what)
                things[c](x, y, objs, put, g)
    tmj.write(os.path.join(out, name + ".tmj"), w, h, g, ground, deco, objects=objs, properties=[("title", title), ("music", "mine")])


def two_by_two(name):
    def put_it(x, y, objs, put, g):
        for dx, dy in ((0, 0), (1, 0), (0, 1), (1, 1)):
            put(f"{name} {dx},{dy}", dx=dx, dy=dy)
    return put_it


def rooms(out):
    w = lambda what: tmj.named("worlds", what)
    count = {}
    def nth(k):
        count[k] = count.get(k, 0) + 1
        return f"{k}_{count[k]}"
    chest = lambda name, item, text: lambda x, y, objs, put, g: objs.pickup(name, x, y, g["dungeon"] + 89, item, text)
    foe = lambda kind, tile: lambda x, y, objs, put, g: objs.enemy(nth("mill_" + kind), x, y, g["dungeon"] + tile, kind)
    def up(x, y, objs, put, g):
        put("ladder")
        objs.warp("up", x, y, "mill_2", "top")
        objs.spawn("foot", x, y + 1, "down")
    def down(x, y, objs, put, g):
        put("trapdoor")
        objs.warp("down", x, y, "mill_1", "foot")
        objs.spawn("top", x + 1, y, "right")
    common = {
        "s": lambda x, y, objs, put, g: put("sack"),
        "S": lambda x, y, objs, put, g: put("sacks"),
        "r": foe("tunnel_rat", 124), "v": foe("bat", 120),
        "D": lambda x, y, objs, put, g: objs.door("hoist_door", x, y, g["worlds"] + w("door closed")),
        "P": lambda x, y, objs, put, g: objs.plate(nth("scale"), x, y, g["worlds"] + w("plate"), "hoist_door"),
        "B": lambda x, y, objs, put, g: objs.block(nth("crate"), x, y, g["worlds"] + w("block")),
        "N": lambda x, y, objs, put, g: (put("pages", "worlds"), objs.sign("mill_note", x, y, "mill_note")),
    }
    inside(out, "mill_1", "Harrow's mill", [
        "################",
        "#ss...#S......S#",
        "#..X..#...M..N.#",
        "#.....D.......S#",
        "#..s..#........#",
        "#######...h....#",
        "#..r...B......r#",
        "#..P......B....#",
        "#..P...........#",
        "#s........r...S#",
        "#ss....E......s#",
        "########O#######",
    ], {**common, "X": up, "M": two_by_two("millstones"),
        "h": lambda x, y, objs, put, g: objs.npc("harrow", x, y, tmj.person(g, "harrow"), dialog="harrow", facing="up", hide_if="!night,harrow_rest"),
        "E": lambda x, y, objs, put, g: objs.spawn("entrance", x + 1, y, "up"),
        "O": lambda x, y, objs, put, g: objs.warp("exit", x, y, "main", "mill_step")})
    inside(out, "mill_2", "the mill's loft", [
        "##############",
        "#S.....s....S#",
        "#....W.......#",
        "#........v...#",
        "#.X..........#",
        "#......v..C..#",
        "#..........r.#",
        "#sS....w...SS#",
        "##############",
    ], {**common, "X": down, "W": two_by_two("great wheel"),
        "C": chest("last_sack", "last_sack", "A sack of flour, sewn shut and never sent. A tally is pinned to it: \"Merrit, at Redbridge. Fortieth of forty.\""),
        "w": chest("false_weights", "false_weights", "A miller's weights, in a box behind the wheel. They're too light. Somebody has hollowed them out from below.")})


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    for make in (mill, moot, show, wood):
        make(sys.argv[1])
    rooms(sys.argv[2])
