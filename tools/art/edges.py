"""Draws assets/tiles/edges.png and assets/tilesets/edges.tsj: the edges
between two kinds of ground, and the variants that keep a wide floor from
repeating itself.

    python3 tools/art/edges.py assets/tiles/edges.png assets/tilesets/edges.tsj

An edge set has a tile for each way its neighbours can lie: 47 of them. A
tile's mask says which of its eight neighbours are the other kind (N=1,
NE=2, E=4, SE=8, S=16, SW=32, W=64, NW=128); a corner only counts if
neither side next to it does, as it doesn't show otherwise. The tiles are
called "<set> <mask>". A pixel's colour follows from its distance to the
other ground, wobbled by a noise that repeats every tile, so neighbours
always join.

For the map scripts:
    e = edges.Edges(gid)                       # the tileset's firstgid
    e.tile("sea", lambda dx, dy: is_land(x + dx, y + dy))
    e.border(x, y, ("quay", is_stone), ("sea", is_sand))   # by what it lies against
    e.pick("cave floor", rnd)                  # one of its variants
    e.wall("cave", x, y, is_rock, rnd)         # a wall's top or its front

Ground that floods (basins and tides) is drawn as it is at low water; the
game puts the high-water set in its place, with the same neighbours (see
floodSets in internal/scene/edges.go)."""
import functools, json, math, random, sys
import tmj

BITS = {(0, -1): 1, (1, -1): 2, (1, 0): 4, (1, 1): 8, (0, 1): 16, (-1, 1): 32, (-1, 0): 64, (-1, -1): 128}


def canonical(mask):
    """mask without the corners that a side next to them hides."""
    for corner, sides in ((2, 1 | 4), (8, 4 | 16), (32, 16 | 64), (128, 64 | 1)):
        if mask & sides:
            mask &= ~corner
    return mask


MASKS = sorted({canonical(m) for m in range(256)})
assert len(MASKS) == 47


class Edges:
    """Looks up the sheet's tiles for a map script."""

    def __init__(self, firstgid):
        self.first = firstgid
        self.ids = {p["value"]: t["id"] for t in tmj.tileset("edges")["tiles"] for p in t["properties"] if p["name"] == "name"}

    def tile(self, name, other):
        """The gid of a set's tile; other(dx, dy) says whether that
        neighbour is the other kind."""
        return self.first + self.ids[f"{name} {canonical(sum(b for (dx, dy), b in BITS.items() if other(dx, dy)))}"]

    def border(self, x, y, *sets):
        """The gid for ground that can lie against several others: sets are
        (name, is_other) pairs. One beside it goes before one at a corner,
        and else the order counts; with nothing round it, the first."""
        near = lambda is_other, steps: any(is_other(x + dx, y + dy) for dx, dy in steps)
        sides = [d for d in BITS if not (d[0] and d[1])]
        for steps in (sides, list(BITS)):
            for name, is_other in sets:
                if near(is_other, steps):
                    return self.tile(name, lambda dx, dy: is_other(x + dx, y + dy))
        return self.tile(sets[0][0], lambda dx, dy: False)

    def pick(self, name, rnd):
        """The gid of one of a floor's variants: mostly the plain first."""
        n = sum(k.startswith(name + " ") and k[len(name) + 1:].isdigit() for k in self.ids)
        k = 0 if rnd.random() < 0.6 else rnd.randrange(1, n)
        if k >= len(SPOTS) and rnd.random() < 0.5:   # the ones that catch the eye
            k = rnd.randrange(len(SPOTS))
        return self.first + self.ids[f"{name} {k}"]

    def wall(self, name, x, y, is_rock, rnd):
        """The gid of a wall: its front where there is floor below it, and
        else its top."""
        if not is_rock(x, y + 1):
            ends = (not is_rock(x - 1, y)) + 2 * (not is_rock(x + 1, y))
            return self.named(f"{name} face {ends + 4 * rnd.randrange(2)}")
        top = lambda x, y: is_rock(x, y) and is_rock(x, y + 1)
        return self.tile(name + " top", lambda dx, dy: not top(x + dx, y + dy))

    def floor(self, name, x, y, is_rock, rnd):
        """The gid of a floor: in the shadow right under a wall."""
        return self.named(name + " under wall") if is_rock(x, y - 1) else self.pick(name, rnd)

    def coast(self, kind, x, y, rnd, grass, wall="cave", floor="beach"):
        """The ground of a place by the sea, and what stands on it, as gids
        (0: nothing). kind(x, y) is "grass", "cobbles", "stone" (paving),
        "floor", "wall", "crag", "sea", or, dry at low water, "mud" and
        "reef"; grass() draws a tile of grass."""
        def lies(*kinds): return lambda x, y: kind(x, y) in kinds

        k = kind(x, y)
        if k == "grass":
            return grass(), 0
        if k == "cobbles":
            return self.tile("cobbles", lambda dx, dy: kind(x + dx, y + dy) in ("grass", "crag")), 0
        if k == "stone":
            return self.floor("flags", x, y, lies("wall"), rnd), 0
        if k == "wall":
            return self.wall(wall, x, y, lies("wall"), rnd), 0
        if k == "sea":
            if any(kind(x + dx, y + dy) == "floor" for dx, dy in ((0, -1), (1, 0), (0, 1), (-1, 0))):
                return self.tile("sea", lambda dx, dy: kind(x + dx, y + dy) in ("floor", "stone")), 0
            return self.border(x, y, ("quay", lies("stone")), ("sea", lies("floor"))), 0
        if k == "mud":
            borders = (("street", lies("stone")), ("flat sand", lies("floor")), ("flat surf", lies("sea")))
            if any(is_other(x + dx, y + dy) for _, is_other in borders for dx, dy in BITS):
                return self.border(x, y, *borders), 0
            return self.named(f"flat plain {rnd.choice([0, 1, 2] * 6 + [3, 4])}"), 0
        if k == "reef":
            return self.tile("reef", lambda dx, dy: kind(x + dx, y + dy) not in ("reef", "wall", "crag")), 0
        if k == "crag":   # on the ground it stands on, which shows at its edge
            rock = self.tile("crag", lambda dx, dy: kind(x + dx, y + dy) != "crag")
            near = {kind(x + dx, y + dy) for dx, dy in BITS}
            if "grass" in near:
                return grass(), rock
            under = next((n for n in ("floor", "stone", "mud", "sea") if n in near), "")
            return {"stone": self.named("flags 0"), "mud": self.named("flat plain 0"),
                    "sea": self.named("sea 0")}.get(under, self.named("beach 0")), rock
        assert k == "floor", k
        return self.floor(floor, x, y, lies("wall"), rnd), 0

    def named(self, name):
        return self.first + self.ids[name]


# --- drawing ------------------------------------------------------------------------

def hexa(s, a=255): return (int(s[0:2], 16), int(s[2:4], 16), int(s[4:6], 16), a)


CLEAR = (0, 0, 0, 0)
INK = hexa("2b1d23")
SAND, SAND_HI, SAND_SH = hexa("e6ce96"), hexa("f4e2b4"), hexa("ccb27a")
WET, WET_SH = hexa("b09c74"), hexa("968460")
FOAM = hexa("e4f4f8")
SEA = [hexa("54a8c4"), hexa("3c80ac"), hexa("245c8c")]   # shallow, sloping, deep
SEA_HI = [hexa("96d2e4"), hexa("62a4c8"), hexa("4884b0")]
ROCK, ROCK_HI, ROCK_SH, ROCK_DK = hexa("807870"), hexa("a49c90"), hexa("5c5650"), hexa("443e40")
TOP, TOP_HI = hexa("352c34"), hexa("453a42")             # solid rock, seen from above
CAVE = {"rock": ROCK, "hi": ROCK_HI, "sh": ROCK_SH, "dk": ROCK_DK, "top": TOP, "top_hi": TOP_HI}
MINE = {"rock": hexa("9a5644"), "hi": hexa("bd6c4a"), "sh": hexa("763b36"), "dk": hexa("55303a"),
        "top": hexa("3f2631"), "top_hi": hexa("4e303a")}
BRICK, BRICK_HI, BRICK_SH = hexa("464e60"), hexa("626c80"), hexa("303646")     # the archive's
FLAG, FLAG_HI, FLAG_SH = hexa("848c96"), hexa("9ea6ae"), hexa("686e7a")        # flagstones
POOL = [hexa("489496"), hexa("30707e"), hexa("1e4a5c")]  # still water indoors
POOL_HI = [hexa("7ec4c4"), hexa("589aa4"), hexa("3c7080")]
LAKE = [hexa("2c4a68"), hexa("20364f"), hexa("182a44")]
LAKE_HI = [hexa("5a7c98"), hexa("44607e"), hexa("34526f")]
DIRT, DIRT_HI, DIRT_SH, DIRT_DK = hexa("eaa56c"), hexa("fec99c"), hexa("cf8254"), hexa("a4603f")
GRASS, GRASS_SH = hexa("84c669"), hexa("65a556")
COBBLE, COBBLE_HI, COBBLE_SH, COBBLE_GAP = hexa("a9b4c6"), hexa("c0cbdc"), hexa("8b9bb4"), hexa("6f8468")
FOG, FOG_HI, FOG_SH = hexa("bac6d0"), hexa("ccd6de"), hexa("a8b5c1")
DAMP, DAMP_HI, DAMP_SH = hexa("c4aa7c"), hexa("d6be90"), hexa("a89068")


def wobble(x, y, salt=0, size=4):
    """Smooth noise from 0 to 1 that repeats every 16 pixels."""
    def at(i, j):
        n = 16 // size
        return random.Random(f"{i % n},{j % n},{salt}").random()
    fx, fy = x / size, y / size
    i, j = math.floor(fx), math.floor(fy)
    u, v = fx - i, fy - j
    u, v = u * u * (3 - 2 * u), v * v * (3 - 2 * v)
    return (at(i, j) * (1 - u) + at(i + 1, j) * u) * (1 - v) + (at(i, j + 1) * (1 - u) + at(i + 1, j + 1) * u) * v


wobble = functools.lru_cache(None)(wobble)


def away(mask, x, y):
    """The distance from pixel (x, y), which may lie a little outside the
    tile, to the nearest neighbour of the other kind."""
    best = 99.0
    for (dx, dy), b in BITS.items():
        side = mask & b
        if dx and dy:   # a corner is the other kind too if a side next to it is
            side = side or (mask & BITS[dx, 0] and mask & BITS[0, dy])
        if not side:
            continue
        ax, bx, ay, by = 16 * dx, 16 * dx + 15, 16 * dy, 16 * dy + 15
        ex, ey = max(ax - x, 0, x - bx), max(ay - y, 0, y - by)
        best = min(best, math.hypot(ex, ey))
    return best


def draw(colour):
    from PIL import Image
    im = Image.new("RGBA", (16, 16), CLEAR)
    for y in range(16):
        for x in range(16):
            im.putpixel((x, y), colour(x, y))
    return im


WAVES = ((1, 2), (8, 6), (12, 11), (3, 12))


def wave(x, y, frame):
    """The little dashes on open water."""
    return any(y == wy and 0 <= x - (wx + 3 * frame) % 13 <= 3 for wx, wy in WAVES)


def water(mask, frame, depths, his, foam=FOAM, bank=(SAND, SAND_SH, WET, WET_SH), steps=(8, 10.5)):
    """Water with land round it: sand reaching in, a wet bank below it
    where one looks at it from the front, foam, shallows, the deep."""
    ground, rim, wet, wet_rim = bank

    def land(x, y): return away(mask, x, y) < 1.4 + 2.2 * wobble(x, y)
    def below(x, y): return any(land(x, y - k) for k in (1, 2, 3))

    def surf(x, y, r):
        return any(land(x + dx, y + dy) or below(x + dx, y + dy) for dx in range(-r, r + 1) for dy in range(-r, r + 1)
                   if abs(dx) + abs(dy) <= r)

    def colour(x, y):
        if land(x, y):
            return rim if not land(x, y + 1) or not land(x + 1, y) or not land(x - 1, y) else ground
        if below(x, y):
            return wet_rim if not below(x, y + 1) else wet
        d = away(mask, x, y) + 1.5 * wobble(x, y, 1)
        if surf(x, y, 1 + (frame and wobble(x, y, 2) > 0.5)):
            return foam if (x + 2 * y + 5 * frame) % 11 < 8 else his[0]
        depth = 0 if d < steps[0] else 1 if d < steps[1] else 2
        return (his if wave(x, y, frame) else depths)[depth]
    return draw(colour)


def sea(mask, frame): return water(mask, frame, SEA, SEA_HI)
def shallows(mask, frame): return water(mask, frame, SEA[:1] * 3, SEA_HI[:1] * 3)


def lake(mask, frame):
    return water(mask, frame, LAKE, LAKE_HI, foam=LAKE_HI[0], bank=(DIRT, DIRT_SH, DIRT_SH, DIRT_DK), steps=(5, 8))


def drop(mask, frame):
    """Deep sea beside the shallows, with no land between them."""
    def colour(x, y):
        d = away(mask, x, y) + 1.5 * wobble(x, y, 1)
        depth = 0 if d < 3 else 1 if d < 6 else 2
        return (SEA_HI if wave(x, y, frame) else SEA)[depth]
    return draw(colour)


def walled(mask, fill, face, foam=None, frame=0):
    """Ground or water sunk below stone paving: the stone's front along the
    north, and its edge along the other sides. fill(x, y, d) colours what
    is down there, d pixels from the nearest stone."""
    n, e, so, w = mask & 1, mask & 4, mask & 16, mask & 64

    def colour(x, y):
        if n and y < face:
            if y == 0:
                return FLAG_HI
            if y == face - 1:
                return INK
            seam = (x + 4 * (y // 3 % 2)) % 8 == 0 or y % 3 == 0
            return BRICK if seam else FLAG_SH
        if so and y == 15 or w and x == 0 or e and x == 15:
            return FLAG_HI if so and y == 15 else FLAG_SH
        if w and x == 1 or e and x == 14 or so and y == 14:
            return INK
        for corner, cx, cy in ((2, 15, 0), (8, 15, 15), (32, 0, 15), (128, 0, 0)):
            if mask & corner and abs(x - cx) + abs(y - cy) < 2:
                return INK if (x, y) != (cx, cy) else FLAG_SH
        d = min([y - face + 1] * bool(n) + [x - 1] * bool(w) + [14 - x] * bool(e) + [14 - y] * bool(so) + [away(mask, x, y)])
        if foam and d == 1 and (x + y + 4 * frame) % 9 < 6:
            return foam
        return fill(x, y, d)
    return draw(colour)


def quay(mask, frame):
    def fill(x, y, d):
        depth = 1 if d + 1.5 * wobble(x, y, 1) < 4 else 2
        return (SEA_HI if wave(x, y, frame) else SEA)[depth]
    return walled(mask, fill, 6, SEA_HI[0], frame)


def basin(mask, frame, deep):
    def fill(x, y, d):
        depth = min(1, d > 3) + 1 if deep else 0
        return (POOL_HI if wave(x, y, frame) else POOL)[depth]
    return walled(mask, fill, 4, POOL_HI[0], frame)


def mud(x, y, salt=0):
    """A drained sea bed, damp and rippled."""
    n = wobble(x, y, 20 + salt)
    if (y + int(3 * wobble(x, 0, 21))) % 8 == 3 and n > 0.45:
        return WET_SH
    return hexa("bfab82") if n > 0.8 else WET


def puddled(x, y, salt):
    """Mud with a puddle left in it."""
    d = math.hypot((x - 8) / 1.7, y - 8 - salt % 3)
    if d < 2.6:
        return SEA_HI[0] if (x, y) in ((6, 7 + salt % 3), (7, 7 + salt % 3)) else SEA[0]
    return WET_SH if d < 3.4 else mud(x, y)


def street(mask): return walled(mask, lambda x, y, d: WET_SH if d <= 1 else mud(x, y), 5)


def flat_sand(mask):
    """A tidal flat where dry sand begins."""
    def land(x, y): return away(mask, x, y) < 1.2 + 3 * wobble(x, y)

    def colour(x, y):
        if land(x, y):
            return SAND if land(x, y + 1) and land(x - 1, y) and land(x + 1, y) else SAND_SH
        return mud(x, y)
    return draw(colour)


def flat_surf(mask, frame):
    """A tidal flat where the sea begins."""
    def colour(x, y):
        d = away(mask, x, y) - 2.5 * wobble(x, y, 3) - frame * wobble(x, y, 2)
        return SEA[1] if d < 0.6 else SEA[0] if d < 2 else FOAM if d < 3 else WET_SH if d < 4.2 else mud(x, y)
    return draw(colour)


def reef(mask):
    """Rocks and the pools between them, left by the tide. One can't cross
    them, so they have an outline."""
    rnd = random.Random("reef")
    seeds = [(x + rnd.uniform(-1.5, 1.5), y + rnd.uniform(-1.5, 1.5), k)
             for k, (x, y) in enumerate(((3, 3), (11, 2), (7, 8), (15, 9), (3, 13), (11, 14)))]

    def solid(x, y): return away(mask, x, y) > 1 + 2 * wobble(x, y, 3)

    def cell(x, y):
        """The two nearest boulders' distances, and which is nearest."""
        ds = sorted((math.hypot(x - sx - 16 * i, (y - sy - 16 * j) * 1.2), k, y - sy - 16 * j)
                    for sx, sy, k in seeds for i in (-1, 0, 1) for j in (-1, 0, 1))
        return ds[0], ds[1][0]

    def colour(x, y):
        if not solid(x, y):
            return mud(x, y)
        if not all(solid(x + dx, y + dy) for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
            return INK
        (d, k, dy), second = cell(x, y)
        if second - d < 0.9:
            return ROCK_DK
        if k == 2:
            return SEA_HI[1] if dy < -1.5 else SEA[1]
        if k == 5 and dy > 0.5:
            return hexa("5c6e4a")                                    # weed
        return ROCK_HI if dy < -2 else ROCK_SH if dy > 2 else ROCK
    return draw(colour)


def flagstone(x, y):
    """The paving's pattern (worlds_sheet.py's archive floor)."""
    if x == 0 or y == 0 or y == 8 or x == 8 and y < 8 or x == 4 and y > 8:
        return FLAG_SH
    return FLAG_HI if y in (1, 9) else FLAG


def damp(c): return (c[0] * 3 // 4, c[1] * 7 // 8, c[2] * 7 // 8, 255)


def sunken(mask, puddle=0):
    """A basin's walkways, let down: paving still wet, below the floor."""
    def fill(x, y, d):
        px, py = (11, 11) if puddle % 2 else (5, 6)
        if puddle and math.hypot((x - px) / 1.6, y - py) < 2.2:
            return POOL_HI[0] if (x, y) == (px - 1, py - 1) else POOL[0]
        return POOL[1] if d <= 0 else damp(flagstone(x, y))
    return walled(mask, fill, 5)


def pit(mask):
    """A basin's pit, let down: a long way down, silt at the bottom."""
    def fill(x, y, d):
        if d < 2:
            return hexa("1e1a1c")
        return hexa("544c42") if wobble(x, y, 11) > 0.72 else hexa("342e2c")
    return walled(mask, fill, 9)


def cobbles(mask):
    """A cobbled way through grass."""
    rnd = random.Random("cobbles")
    seeds = [((i + 0.5 + 0.5 * (j % 2) + rnd.uniform(-0.17, 0.17)) * 16 / 3, (j + 0.5 + rnd.uniform(-0.12, 0.12)) * 4, i + 3 * j)
             for j in range(4) for i in range(3)]

    def grass(x, y): return away(mask, x, y) < 0.8 + 2.4 * wobble(x, y, 13)

    def colour(x, y):
        if grass(x, y):
            return GRASS if grass(x, y + 1) and grass(x + 1, y) and grass(x - 1, y) else GRASS_SH
        ds = sorted((math.hypot((x - sx - 16 * i) * 0.8, y - sy - 16 * j), k, y - sy - 16 * j)
                    for sx, sy, k in seeds for i in (-1, 0, 1) for j in (-1, 0, 1))
        (d, k, dy), second = ds[0], ds[1][0]
        if second - d < 0.75:
            return COBBLE_GAP
        return COBBLE_HI if dy < -0.6 else COBBLE_SH if k % 5 == 0 or dy > 1.3 else COBBLE
    return draw(colour)


def earth(mask):
    """A dirt way or a bare patch in grass: worn in the middle, pebbles
    along the edge."""
    def grass(x, y): return away(mask, x, y) < 0.8 + 3 * wobble(x, y, 17)

    def colour(x, y):
        if grass(x, y):
            return GRASS if grass(x, y + 1) and grass(x + 1, y) and grass(x - 1, y) and grass(x, y - 1) else GRASS_SH
        if grass(x, y - 1):
            return DIRT_SH
        if away(mask, x, y) < 6 and wobble(x, y, 18, 2) > 0.88:
            return DIRT_SH if (x + y) % 3 else DIRT_HI
        return DIRT
    return draw(colour)


LUSH, LUSH_HI, LUSH_SH = hexa("78ba5f"), hexa("8fce72"), hexa("5c9c4c")


def blade(x, y, k):
    """Tufts of high grass."""
    for tx, ty in (((2, 4), (9, 2), (12, 9), (5, 11)), ((6, 3), (13, 5), (2, 9), (10, 13)),
                   ((3, 2), (11, 7), (6, 13)), ((8, 5), (1, 12), (13, 12)))[k % 4]:
        if (x, y) in ((tx, ty), (tx + 2, ty), (tx + 1, ty + 1)):
            return LUSH_SH
        if (x, y) == (tx + 1, ty):
            return LUSH_HI
    return None


def meadow(mask, k=0, flowers=False):
    """Higher, darker grass, thinning out into the common kind."""
    def colour(x, y):
        if flowers:
            for fx, fy, c in ((4, 4, "f4b8d0"), (11, 6, "ffffff"), (6, 12, "f4b8d0"), (13, 13, "ffffff")):
                if abs(x - fx) + abs(y - fy) == 1:
                    return hexa(c)
                if (x, y) == (fx, fy):
                    return hexa("f2c14a")
        d = away(mask, x, y) - 5 * wobble(x, y, 19)
        if d < 1 or d < 3 and (x + y) % 2:
            return GRASS
        return blade(x, y, k) or LUSH
    return draw(colour)


def crag_mouth():
    """The dark way into a rock, to lay over it."""
    def colour(x, y):
        d = math.hypot((x - 7.5) / 0.95, min(0, y - 9))
        return hexa("0e0c12") if d < 5 else INK if d < 6 else ROCK_SH if d < 7 and y < 14 else CLEAR
    return draw(colour)


def fog_edge(mask, frame):
    """Clear ground beside the fog: the fog billows in over it."""
    def colour(x, y):
        d = away(mask, x, y) - 5 * wobble(x + 2 * frame, y, 14, 8) - 1.5 * wobble(x, y + frame, 15)
        if d < 0.5:
            return FOG
        if d < 1.6:
            return FOG_HI
        if d < 3:
            return FOG_HI[:3] + (170,)
        if d < 5.5 and (x + y) % 2 == 0:
            return FOG[:3] + (120,)
        return CLEAR
    return draw(colour)


CRACKS = {(3, 5), (4, 5), (5, 6), (11, 11), (12, 11), (12, 12), (9, 2), (6, 13)}


def rock_grain(x, y):
    """The top of a rock: plain, with a few cracks lit from above."""
    x, y = x % 16, y % 16
    return ROCK_SH if (x, y) in CRACKS else ROCK_HI if (x, y - 1) in CRACKS else ROCK


def crag(mask):
    """A mass of rock standing on whatever is under it: a lit rim, and its
    face where it ends towards the viewer."""
    def solid(x, y): return away(mask, x, y) > 1 + 1.6 * wobble(x, y, 3)
    def face(x, y): return not all(solid(x, y + k) for k in range(1, 7))
    def outline(x, y): return not (solid(x - 1, y) and solid(x + 1, y) and solid(x, y - 1) and solid(x, y + 1))

    def colour(x, y):
        if not solid(x, y):
            return CLEAR
        if outline(x, y):
            return INK
        if face(x, y):
            if not face(x, y - 1):
                return ROCK_DK
            return ROCK_SH if (x + int(3 * wobble(x, y, 5))) % 5 else ROCK_DK
        if any(outline(x + dx, y + dy) or face(x + dx, y + dy) for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
            return ROCK_HI
        return rock_grain(x, y)
    return draw(colour)


def cave_top(mask, c):
    """Solid rock from above, dark, with a rim of stone where it ends."""
    def colour(x, y):
        d = away(mask, x, y)
        rim = 3.4 + 1.8 * wobble(x, y, 4)
        if d <= 1:
            return INK
        if d <= 2:
            return c["hi"]
        if d <= rim:
            return c["rock"]
        if d <= rim + 1:
            return c["sh"]
        return c["top_hi"] if wobble(x, y, 6, 2) > 0.86 else c["top"]
    return draw(colour)


def cave_face(k, c):
    """The front of a cave's wall. Bit 0 of k: it ends at the left; 1: at
    the right. The rest picks one of two patterns of cracks."""
    left, right, salt = k & 1, k & 2, 10 + k // 4

    def colour(x, y):
        if left and x == 0 or right and x == 15:
            return INK
        if y >= 14 + (wobble(x, 0, salt) > 0.6):
            return INK
        if y == 0:
            return c["sh"]
        # Boulders: cells of a wobbled grid, lit from above.
        row = int(y + 2 * wobble(x, y, salt)) // 5
        col = int(x + 2 * wobble(x, y, salt + 1) + 4 * (row % 2)) % 16
        cell_x, cell_y = col % 8, int(y + 2 * wobble(x, y, salt)) % 5
        if cell_x == 0 or cell_y == 4:
            return c["dk"]
        return c["hi"] if cell_y == 0 and cell_x > 1 else c["sh"] if cell_y == 3 or y > 10 else c["rock"]
    return draw(colour)


def brick_top(mask):
    """A built wall from above: a course of dressed stone along its edge."""
    def colour(x, y):
        d = away(mask, x, y)
        if d <= 1:
            return INK
        if d <= 2:
            return BRICK_HI
        if d <= 4:
            along = y if mask & (4 | 64) and not mask & (1 | 16) else x
            return BRICK_SH if along % 8 == 3 else BRICK
        if d <= 5:
            return hexa("252a38")
        return BRICK if (x, y) in ((3, 4), (10, 2), (6, 11), (13, 9)) else BRICK_SH
    return draw(colour)


def brick_face(k):
    """The front of a built wall; k as cave_face's, the second pattern
    with a few bricks missing and weed in the joints."""
    left, right, worn = k & 1, k & 2, k & 4

    def colour(x, y):
        if left and x == 0 or right and x == 15 or y == 15:
            return INK
        row = y // 5
        if y % 5 == 0 or x % 8 == (4 if row % 2 == 0 else 0):
            return BRICK_SH
        if worn and (row == 1 and 1 <= x <= 7 or row == 2 and x > 12):
            return hexa("3a4150")
        if worn and row == 2 and x in (6, 7, 9) and y < 14:
            return hexa("48704e")
        return BRICK_HI if y % 5 == 1 else BRICK
    return draw(colour)


def speckled(base, hi, sh, spots, extra=None):
    from PIL import ImageDraw
    im = draw(lambda x, y: base)
    for x, y in spots:
        im.putpixel((x, y), sh)
        im.putpixel(((x + 1) % 16, y), hi)
    if extra:
        extra(ImageDraw.Draw(im), hi, sh)
    return im


def ripples(d, hi, sh):
    for x, y in ((2, 4), (8, 9), (3, 13)):
        d.line((x, y, x + 2, y - 1), fill=sh)
        d.line((x + 3, y - 1, x + 5, y), fill=sh)


def pebbles(d, hi, sh):
    for x, y, w in ((3, 5, 2), (10, 3, 1), (8, 11, 2)):
        d.rectangle((x, y, x + w, y + 1), fill=ROCK)
        d.line((x, y, x + w - 1, y), fill=ROCK_HI)
        d.line((x, y + 2, x + w, y + 2), fill=sh)


def patch(d, hi, sh):
    d.ellipse((3, 5, 11, 10), fill=sh)
    d.ellipse((4, 5, 11, 9), fill=tuple((a + b) // 2 for a, b in zip(hi, sh)))


def shell(d, hi, sh):
    d.ellipse((4, 4, 7, 6), fill=(244, 236, 226, 255))
    d.point((5, 5), fill=sh)
    d.ellipse((10, 10, 12, 12), fill=(236, 170, 150, 255))


def puddle(d, hi, sh):
    d.ellipse((3, 5, 12, 11), fill=sh)
    d.ellipse((4, 6, 11, 10), fill=SEA[1])
    d.line((6, 7, 8, 7), fill=SEA_HI[1])


SPOTS = [((2, 3), (9, 6), (13, 12), (5, 11), (11, 1)), ((4, 2), (12, 7), (1, 9), (8, 13)), ((7, 4), (14, 2), (3, 14))]


def flags(k):
    """Paving: plain (and laid the other way round), cracked, mossy, a
    slab gone, wet."""
    def colour(x, y):
        if k == 1:
            x = (x + 8) % 16
        if k == 2:
            y = (y + 8) % 16
        c = flagstone(x, y)
        if k == 3 and (x, y) in ((10, 10), (11, 11), (11, 12), (12, 13), (13, 13), (14, 14), (2, 3), (3, 4), (4, 4), (5, 5), (5, 6)):
            return hexa("565c68")
        if k == 4 and c == FLAG_SH and wobble(x, y, 16) > 0.45:
            return hexa("56785a")
        if k == 5 and 0 < x < 8 and 0 < y < 8:
            return hexa("565c68") if y == 1 else hexa("6e6a64") if (x * 3 + y * 5) % 7 else hexa("5a5650")
        if k == 6 and math.hypot((x - 9) / 1.8, y - 11) < 2.6:
            return damp(damp(c))
        return c
    return draw(colour)


def shaded(im):
    """A floor right under a wall: in its shadow."""
    im = im.copy()
    for y in range(4):
        for x in range(16):
            if y < 2 + 2 * wobble(x, 0, 9):
                im.putpixel((x, y), tuple(int(c * 0.72) for c in im.getpixel((x, y))[:3]) + (255,))
    return im


def variants(name, looks):
    return [(f"{name} {k}", [im], []) for k, im in enumerate(looks)] + [(f"{name} under wall", [shaded(looks[0])], [])]


def floors(name, base, hi, sh, extras):
    return variants(name, [speckled(base, hi, sh, spots) for spots in SPOTS] +
                    [speckled(base, hi, sh, SPOTS[k % 3], x) for k, x in enumerate(extras)])


def sheet():
    """Every tile: (name, frames, properties). New ones go at the end: the
    maps have the tiles' numbers, and would all have to be written again."""
    solid, deep, shallow = [("solid", True)], [("terrain", "deep")], [("terrain", "shallow")]

    def edged(name, one, properties=(), frames=1):
        return [(f"{name} {m}", [one(m, f) if frames > 1 else one(m) for f in range(frames)], list(properties)) for m in MASKS]

    out = edged("sea", sea, deep, 2) + edged("sea shallows", shallows, shallow, 2) + edged("sea drop", drop, deep, 2)
    out += edged("quay", quay, deep, 2) + edged("lake", lake, deep, 2)
    out += edged("basin deep", lambda m, f: basin(m, f, True), deep, 2) + edged("basin", lambda m, f: basin(m, f, False), shallow, 2)
    # Ground that floods, and more looks for where nothing is round it.
    out += edged("street", street) + edged("flat sand", flat_sand) + edged("flat surf", flat_surf, frames=2)
    out += edged("reef", reef, solid) + edged("sunken", sunken) + edged("pit", pit, solid)
    out += [(f"flat plain {k}", [draw(functools.partial(puddled, salt=k) if k > 2 else lambda x, y: mud(x, y, k))], []) for k in range(5)]
    out += [(f"sunken plain {k}", [sunken(0, k)], []) for k in range(3)]
    out += edged("crag", crag, solid) + edged("cobbles", cobbles) + edged("fog", fog_edge, frames=2)
    for name, c in (("cave", CAVE), ("mine", MINE)):
        out += edged(name + " top", functools.partial(cave_top, c=c), solid)
        out += [(f"{name} face {k}", [cave_face(k, c)], solid) for k in range(8)]
    out += edged("brick top", brick_top, solid) + [(f"brick face {k}", [brick_face(k)], solid) for k in range(8)]
    out += floors("beach", SAND, SAND_HI, SAND_SH, (ripples, shell, pebbles, patch))
    out += floors("cave floor", DAMP, DAMP_HI, DAMP_SH, (ripples, pebbles, patch, puddle))
    out += floors("dirt", DIRT, DIRT_HI, DIRT_SH, (ripples, pebbles, patch))
    out += variants("flags", [flags(k) for k in range(7)])
    # The open world's (world.Looks).
    out += edged("earth", earth) + edged("meadow", meadow)
    out += [(f"earth plain {k}", [im], []) for k, im in enumerate(
        [speckled(DIRT, DIRT_HI, DIRT_SH, SPOTS[k % 3][:3 - k % 2], None) for k in range(3)] + [speckled(DIRT, DIRT_HI, DIRT_SH, SPOTS[0][:2], ripples)])]
    out += [(f"meadow plain {k}", [meadow(0, k)], []) for k in range(4)] + [("meadow flowers", [meadow(0, 1, True)], [])]
    out += [("crag mouth", [crag_mouth()], solid)]
    # Hallow's streets, which flood like the flats round them.
    out += [(f"paving {k}", [flags(k)], []) for k in range(7)]
    return out


def main(png, tsj):
    from PIL import Image
    tiles, images = [], []
    for name, frames, properties in sheet():
        first = len(images)
        images += frames
        for k in range(len(frames)):
            e = {"id": first + k, "properties": tmj.props(([("name", name)] if k == 0 else []) + properties)}
            if len(frames) > 1 and k == 0:
                e["animation"] = [{"tileid": first + j, "duration": 800} for j in range(len(frames))]
            tiles.append(e)
    rows = -(-len(images) // 16)
    im = Image.new("RGBA", (256, 16 * rows), CLEAR)
    for k, t in enumerate(images):
        im.paste(t, (16 * (k % 16), 16 * (k // 16)))
    im.save(png)
    tmj.dump(tsj, {"type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "edges",
                   "tilewidth": 16, "tileheight": 16, "tilecount": 16 * rows, "columns": 16,
                   "image": "../tiles/edges.png", "imagewidth": 256, "imageheight": 16 * rows,
                   "margin": 0, "spacing": 0, "tiles": tiles})


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
