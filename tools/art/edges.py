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
    e.pick("cave floor", rnd)                  # one of its variants"""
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

    def pick(self, name, rnd):
        """The gid of one of a floor's variants: mostly the plain first."""
        n = sum(k.startswith(name + " ") and k[len(name) + 1:].isdigit() for k in self.ids)
        k = 0 if rnd.random() < 0.6 else rnd.randrange(1, n)
        if k >= len(SPOTS) and rnd.random() < 0.5:   # the ones that catch the eye
            k = rnd.randrange(len(SPOTS))
        return self.first + self.ids[f"{name} {k}"]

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


def sea(mask, frame):
    """Deep sea with land round it: sand reaching in, a wet bank below it
    where one looks at it from the front, foam, shallows."""
    def land(x, y): return away(mask, x, y) < 1.4 + 2.2 * wobble(x, y)
    def bank(x, y): return any(land(x, y - k) for k in (1, 2, 3))

    def foam(x, y, r):
        return any(land(x + dx, y + dy) or bank(x + dx, y + dy) for dx in range(-r, r + 1) for dy in range(-r, r + 1)
                   if abs(dx) + abs(dy) <= r)

    def colour(x, y):
        if land(x, y):
            edge = not land(x, y + 1) or not land(x + 1, y) or not land(x - 1, y)
            return SAND_SH if edge else SAND
        if bank(x, y):
            return WET_SH if not bank(x, y + 1) else WET
        d = away(mask, x, y) + 1.5 * wobble(x, y, 1)
        if foam(x, y, 1 + (frame and wobble(x, y, 2) > 0.5)):
            return FOAM if (x + 2 * y + 5 * frame) % 11 < 8 else SEA_HI[0]
        depth = 0 if d < 8 else 1 if d < 10.5 else 2
        for wx, wy in ((1, 2), (8, 6), (12, 11), (3, 12)):   # as the open sea's
            wx = (wx + 3 * frame) % 13
            if y == wy and wx <= x <= wx + 3:
                return SEA_HI[depth]
        return SEA[depth]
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


def cave_top(mask):
    """Solid rock from above, dark, with a rim of stone where it ends."""
    def colour(x, y):
        d = away(mask, x, y)
        rim = 3.4 + 1.8 * wobble(x, y, 4)
        if d <= 1:
            return INK
        if d <= 2:
            return ROCK_HI
        if d <= rim:
            return ROCK
        if d <= rim + 1:
            return ROCK_SH
        return TOP_HI if wobble(x, y, 6, 2) > 0.86 else TOP
    return draw(colour)


def cave_face(k):
    """The front of a cave's wall. Bit 0 of k: it ends at the left; 1: at
    the right. The rest picks one of two patterns of cracks."""
    left, right, salt = k & 1, k & 2, 10 + k // 4

    def colour(x, y):
        if left and x == 0 or right and x == 15:
            return INK
        if y >= 14 + (wobble(x, 0, salt) > 0.6):
            return INK
        if y == 0:
            return ROCK_SH
        # Boulders: cells of a wobbled grid, lit from above.
        row = int(y + 2 * wobble(x, y, salt)) // 5
        col = int(x + 2 * wobble(x, y, salt + 1) + 4 * (row % 2)) % 16
        cell_x, cell_y = col % 8, int(y + 2 * wobble(x, y, salt)) % 5
        if cell_x == 0 or cell_y == 4:
            return ROCK_DK
        return ROCK_HI if cell_y == 0 and cell_x > 1 else ROCK_SH if cell_y == 3 or y > 10 else ROCK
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


def shaded(im):
    """A floor right under a wall: in its shadow."""
    im = im.copy()
    for y in range(4):
        for x in range(16):
            if y < 2 + 2 * wobble(x, 0, 9):
                im.putpixel((x, y), tuple(int(c * 0.72) for c in im.getpixel((x, y))[:3]) + (255,))
    return im


def floors(name, base, hi, sh, extras):
    looks = [speckled(base, hi, sh, SPOTS[0]), speckled(base, hi, sh, SPOTS[1]), speckled(base, hi, sh, SPOTS[2])]
    looks += [speckled(base, hi, sh, SPOTS[k % 3], x) for k, x in enumerate(extras)]
    return [(f"{name} {k}", [im], []) for k, im in enumerate(looks)] + [(f"{name} under wall", [shaded(looks[0])], [])]


def sheet():
    """Every tile: (name, frames, properties). New ones go at the end, so
    that the others keep their numbers."""
    solid, deep = [("solid", True)], [("terrain", "deep")]
    out = [(f"sea {m}", [sea(m, 0), sea(m, 1)], deep) for m in MASKS]
    out += [(f"crag {m}", [crag(m)], solid) for m in MASKS]
    out += [(f"cave top {m}", [cave_top(m)], solid) for m in MASKS]
    out += [(f"cave face {k}", [cave_face(k)], solid) for k in range(8)]
    out += floors("beach", SAND, SAND_HI, SAND_SH, (ripples, shell, pebbles, patch))
    out += floors("cave floor", DAMP, DAMP_HI, DAMP_SH, (ripples, pebbles, patch, puddle))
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
