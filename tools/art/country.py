"""Draws assets/tiles/country.png, what the small places out in the country
have of their own (a windmill, a travelling show, an old stone), and writes
its tileset assets/tilesets/country.tsj:
    python3 tools/art/country.py assets/tiles/country.png assets/tilesets/country.tsj
A thing bigger than a tile is cut into tiles called "<name> <column>,<row>";
the empty ones are left out. New things go at the end of THINGS: the maps
hold the tiles' numbers."""
import math, sys
from PIL import Image, ImageDraw
import tmj

INK = "#3f2631"
WOOD, WOOD_SH, WOOD_DK = "#bd6c4a", "#8f4d3f", "#763b36"
STONE, STONE_SH, STONE_DK = "#c0cbdc", "#8b9bb4", "#5a6988"
RED, RED_SH = "#e4534b", "#b03a42"
CREAM, CREAM_SH = "#f6e9cf", "#dcc39c"
GOLD, GOLD_SH = "#fbc750", "#dc9436"
MOSS, MOSS_SH = "#63b85a", "#3e8948"
BLUE, BLUE_SH = "#4a86cf", "#33609c"
FUR, FUR_SH, FUR_HI = "#7a4a3a", "#5d3630", "#a5694a"
COLUMNS = 16


def canvas(w, h):
    im = Image.new("RGBA", (16 * w, 16 * h), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


def outlined(im):
    """A dark line round everything drawn, inside the canvas."""
    out, src = im.copy(), im.load()
    px = out.load()
    for y in range(im.height):
        for x in range(im.width):
            if src[x, y][3] == 0 and any(0 <= x + dx < im.width and 0 <= y + dy < im.height and src[x + dx, y + dy][3]
                                         for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                px[x, y] = (0x3f, 0x26, 0x31, 255)
    return out


def windmill():
    """The tower, 3 by 4: a tapering body of stone, a cap of shingles."""
    im, d = canvas(3, 4)
    for y in range(16, 63):   # the body
        half = 13 + (y - 16) * 7 // 47
        for x in range(24 - half, 24 + half):
            light = STONE if x < 24 + half // 3 else STONE_SH
            row, k = y // 5, (x + (y // 5) * 4) % 9
            if y % 5 == 0 or k == 0:
                light = STONE_SH if light == STONE else STONE_DK
                if (row * 7 + (x + row * 4) // 9 * 5) % 3 and y % 5:
                    light = STONE if x < 24 + half // 3 else STONE_SH
            d.point((x, y), light)
    for y in range(2, 17):    # the cap
        half = min(16, 4 + y)
        for x in range(24 - half, 24 + half):
            d.point((x, y), RED_SH if y % 4 == 1 or (x + y // 4 * 3) % 6 == 0 else RED)
    d.rectangle((7, 16, 40, 17), fill=INK)
    d.rectangle((18, 48, 29, 62), fill=INK)      # the door's frame
    d.rectangle((19, 49, 28, 62), fill=WOOD)
    for x in (22, 25):
        d.line((x, 49, x, 62), fill=WOOD_SH)
    d.rectangle((26, 55, 27, 56), fill=GOLD)
    for x, y in ((12, 38), (32, 38)):            # windows
        d.rectangle((x, y, x + 5, y + 6), fill=INK)
        d.rectangle((x + 1, y + 1, x + 4, y + 5), fill=GOLD_SH)
        d.line((x + 1, y + 3, x + 4, y + 3), fill=INK)
    return outlined(im)


def sails(k, frames=4):
    """The four sails, 5 by 5, turned k steps of a quarter turn."""
    im, d = canvas(5, 5)
    c = 39.5
    for blade in range(4):
        a = math.radians(90 * blade + 90 * k / frames + 12)
        ux, uy, vx, vy = math.cos(a), math.sin(a), -math.sin(a), math.cos(a)
        def at(r, s): return (c + ux * r + vx * s, c + uy * r + vy * s)
        for y in range(80):
            for x in range(80):
                dx, dy = x - c, y - c
                r, s = dx * ux + dy * uy, dx * vx + dy * vy
                if 9 <= r <= 37 and 0 <= s <= 9:
                    lattice = int(r) % 6 == 0 or int(s) % 4 == 3
                    im.putpixel((x, y), tuple(int((CREAM_SH if lattice else CREAM)[i:i + 2], 16) for i in (1, 3, 5)) + (255,))
        d.line((at(0, -0.5), at(38, -0.5)), fill=WOOD_SH, width=2)
    d.ellipse((35, 35, 44, 44), fill=WOOD)
    d.ellipse((38, 38, 41, 41), fill=INK)
    return outlined(im)


def big_top():
    """The show's tent, 5 by 4, red and cream."""
    im, d = canvas(5, 4)
    for y in range(6, 30):            # the roof
        half = 4 + (y - 6) * 33 // 23
        for x in range(40 - half, 40 + half):
            k = int((x - 40) / half * 4.5 + 9.5)
            d.point((x, y), (RED if k % 2 else CREAM) if y < 26 else (RED_SH if k % 2 else CREAM_SH))
    for x in range(5, 75):            # the wall
        k = (x + 2) // 7
        for y in range(33, 62):
            d.point((x, y), (RED_SH if y > 57 else RED) if k % 2 else (CREAM_SH if y > 57 else CREAM))
    for x in range(3, 77):            # scallops
        for y in range(29, 33 + (2 if x % 7 in (2, 3, 4, 5) else 0)):
            d.point((x, y), GOLD if y < 32 else GOLD_SH)
    d.polygon([(40, 36), (31, 62), (48, 62)], fill=INK)   # the way in
    d.line((40, 0, 40, 6), fill=WOOD_DK)
    d.polygon([(41, 0), (48, 2), (41, 4)], fill=BLUE)
    return outlined(im)


def wagon():
    """A painted wagon, 3 by 2."""
    im, d = canvas(3, 2)
    d.rectangle((4, 8, 43, 23), fill=BLUE)
    d.rectangle((4, 20, 43, 23), fill=BLUE_SH)
    for x in range(2, 46):
        top = 3 + abs(x - 24) // 8
        d.line((x, top, x, 8), fill=GOLD if x % 6 < 3 else RED)
    d.rectangle((9, 11, 17, 18), fill=INK)
    d.rectangle((10, 12, 16, 17), fill=CREAM)
    d.line((13, 12, 13, 17), fill=INK)
    d.rectangle((29, 11, 38, 23), fill=INK)
    d.rectangle((30, 12, 37, 23), fill=WOOD)
    d.point((36, 18), GOLD)
    for x in (11, 34):
        d.ellipse((x - 6, 18, x + 6, 30), fill=INK)
        d.ellipse((x - 5, 19, x + 5, 29), fill=GOLD_SH)
        d.ellipse((x - 3, 21, x + 3, 27), fill=INK)
        d.line((x - 4, 24, x + 4, 24), fill=GOLD_SH)
        d.line((x, 20, x, 28), fill=GOLD_SH)
    return outlined(im)


def cage():
    """A cage on wheels, 2 by 2, its door open."""
    im, d = canvas(2, 2)
    d.rectangle((2, 3, 29, 6), fill=WOOD)
    d.line((2, 6, 29, 6), fill=WOOD_SH)
    d.rectangle((2, 7, 29, 22), fill="#262b44")
    for x in range(3, 30, 4):
        if not 17 <= x <= 25:
            d.line((x, 7, x, 22), fill=STONE)
    d.rectangle((2, 22, 29, 25), fill=WOOD_SH)
    d.rectangle((4, 20, 14, 21), fill=GOLD_SH)    # straw
    for x in (8, 23):
        d.ellipse((x - 4, 22, x + 4, 30), fill=INK)
        d.ellipse((x - 3, 23, x + 3, 29), fill=WOOD)
        d.point((x, 26), INK)
    return outlined(im)


def bear():
    im, d = canvas(1, 1)
    d.ellipse((2, 6, 13, 15), fill=FUR)
    d.ellipse((3, 1, 12, 9), fill=FUR)
    for x in (3, 11):
        d.rectangle((x - 1, 1, x + 1, 3), fill=FUR)
        d.point((x, 2), FUR_HI)
    d.rectangle((6, 6, 9, 8), fill=FUR_HI)
    d.rectangle((7, 6, 8, 6), fill=INK)
    d.point((5, 5), INK); d.point((10, 5), INK)
    d.ellipse((5, 10, 10, 14), fill=FUR_HI)
    d.rectangle((3, 13, 5, 14), fill=FUR_SH); d.rectangle((10, 13, 12, 14), fill=FUR_SH)
    d.line((4, 9, 11, 9), fill=RED)       # a ribbon
    return outlined(im)


def stone(awake):
    """The Moot Stone, and what it is by night."""
    im, d = canvas(1, 1)
    d.polygon([(3, 14), (2, 7), (4, 2), (9, 1), (12, 3), (13, 9), (13, 14)], fill=STONE_SH)
    d.polygon([(4, 12), (3, 7), (5, 3), (8, 2), (7, 8), (8, 13)], fill=STONE)
    d.line((10, 5, 11, 9), fill=STONE_DK)
    d.line((3, 14, 13, 14), fill=STONE_DK)
    for x, y in ((4, 3), (5, 2), (6, 2), (7, 1), (8, 1), (5, 3), (9, 2)):
        d.point((x, y), MOSS)
    d.point((10, 3), MOSS_SH); d.point((3, 12), MOSS_SH); d.point((4, 13), MOSS)
    if awake:
        d.rectangle((4, 6, 6, 7), fill=INK); d.rectangle((9, 6, 11, 7), fill=INK)
        d.point((5, 6), GOLD); d.point((10, 6), GOLD)
        d.rectangle((7, 7, 8, 9), fill=STONE_DK)
        d.line((5, 11, 10, 11), fill=INK)
        d.rectangle((1, 9, 2, 12), fill=STONE_SH); d.rectangle((13, 9, 14, 12), fill=STONE_SH)
    else:
        for x in (5, 7, 9):               # letters nobody can read
            d.line((x, 8, x, 10), fill=STONE_DK)
    return outlined(im)


def stall(cloth, shade, goods):
    im, d = canvas(1, 1)
    for x in range(1, 15):
        c = cloth if x // 2 % 2 else CREAM
        d.line((x, 1, x, 5), fill=c)
        d.point((x, 5), shade if x // 2 % 2 else CREAM_SH)
    d.line((2, 6, 2, 9), fill=WOOD_DK); d.line((13, 6, 13, 9), fill=WOOD_DK)
    d.rectangle((1, 9, 14, 14), fill=WOOD)
    d.line((1, 14, 14, 14), fill=WOOD_SH); d.line((1, 11, 14, 11), fill=WOOD_SH)
    for i, c in enumerate(goods):
        d.rectangle((3 + 3 * i, 7, 4 + 3 * i, 8), fill=c)
    return outlined(im)


def millstones():
    """The running stone on its bed, 2 by 2, and the spindle."""
    im, d = canvas(2, 2)
    d.ellipse((1, 9, 30, 30), fill=STONE_DK)
    d.ellipse((1, 5, 30, 26), fill=STONE_SH)
    d.ellipse((3, 5, 28, 23), fill=STONE)
    for k in range(8):
        a = math.radians(45 * k + 20)
        d.line((15.5 + 5 * math.cos(a), 14 + 3.5 * math.sin(a), 15.5 + 11 * math.cos(a), 14 + 8 * math.sin(a)), fill=STONE_SH)
    d.ellipse((12, 11, 19, 17), fill=INK)
    d.rectangle((14, 0, 17, 14), fill=WOOD)
    d.line((17, 0, 17, 14), fill=WOOD_SH)
    return outlined(im)


def gear():
    """The great wheel under the cap, 2 by 2."""
    im, d = canvas(2, 2)
    for k in range(12):
        a = math.radians(30 * k)
        x, y = 15.5 + 13 * math.cos(a), 15.5 + 13 * math.sin(a)
        d.rectangle((x - 1.5, y - 1.5, x + 1.5, y + 1.5), fill=WOOD_SH)
    d.ellipse((3, 3, 28, 28), fill=WOOD)
    d.ellipse((7, 7, 24, 24), fill=(0, 0, 0, 0))
    d.line((15, 5, 15, 26), fill=WOOD_SH, width=3)
    d.line((5, 15, 26, 15), fill=WOOD_SH, width=3)
    d.ellipse((11, 11, 20, 20), fill=WOOD)
    d.ellipse((14, 14, 17, 17), fill=INK)
    return outlined(im)


def sack(many):
    im, d = canvas(1, 1)
    def one(x, y):
        d.ellipse((x, y + 3, x + 7, y + 9), fill=CREAM_SH)
        d.ellipse((x, y + 2, x + 5, y + 8), fill=CREAM)
        d.rectangle((x + 2, y, x + 5, y + 2), fill=CREAM_SH)
        d.line((x + 2, y + 2, x + 5, y + 2), fill=WOOD)
    if many:
        one(4, 1); one(1, 5); one(7, 5)
    else:
        d.ellipse((2, 5, 13, 14), fill=CREAM_SH)
        d.ellipse((2, 4, 10, 13), fill=CREAM)
        d.rectangle((5, 1, 10, 4), fill=CREAM_SH)
        d.line((5, 4, 10, 4), fill=WOOD)
        d.line((5, 9, 8, 9), fill=WOOD_SH)
    return outlined(im)


def ladder():
    im, d = canvas(1, 1)
    for y in range(1, 16, 3):
        d.rectangle((4, y, 11, y), fill=WOOD)
    for x in (3, 11):
        d.rectangle((x, 0, x + 1, 15), fill=WOOD_SH)
    return outlined(im)


def trapdoor():
    im, d = canvas(1, 1)
    d.rectangle((1, 1, 14, 14), fill=WOOD_SH)
    d.rectangle((3, 3, 12, 12), fill="#262b44")
    for y in (5, 8, 11):
        d.line((5, y, 10, y), fill=WOOD)
    d.line((5, 3, 5, 12), fill=WOOD); d.line((10, 3, 10, 12), fill=WOOD)
    return outlined(im)


def tracks():
    im, d = canvas(1, 1)
    for x, y in ((3, 9), (10, 3)):
        d.rectangle((x, y, x + 3, y + 2), fill=MOSS_SH)
        for k in (0, 2):
            d.point((x + k, y - 2), MOSS_SH)
        d.point((x + 3, y - 1), MOSS_SH)
    return im


def boards(k):
    """A wooden floor."""
    im, d = canvas(1, 1)
    d.rectangle((0, 0, 15, 15), fill="#d9925f")
    for y in (3, 7, 11, 15):
        d.line((0, y, 15, y), fill=WOOD)
    for i, y in enumerate((0, 4, 8, 12)):
        x = (5 * i + 7 * k + 3) % 16
        d.line((x, y, x, y + 2), fill=WOOD)
    if k == 1:
        for x, y in ((4, 5), (5, 6), (6, 5), (11, 10), (12, 9), (9, 13)):
            d.point((x, y), CREAM)    # flour
    return im


def spoked(d, x, y):
    """A cart's wheel, 8 across, with its top left corner at (x, y)."""
    d.ellipse((x, y, x + 7, y + 7), fill=INK)
    d.ellipse((x + 1, y + 1, x + 6, y + 6), fill=GOLD_SH)
    d.rectangle((x + 3, y + 1, x + 4, y + 6), fill=WOOD_SH)
    d.rectangle((x + 1, y + 3, x + 6, y + 4), fill=WOOD_SH)
    d.rectangle((x + 3, y + 3, x + 4, y + 4), fill=INK)


def handcart(broken):
    """A carter's cart from the side, 2 by 1; broken, its front wheel is off
    and that corner is down."""
    im, d = canvas(2, 1)
    def drop(x):   # how far the bed has sunk at x
        return x * 4 // 31 if broken else 0
    for x in range(3, 29):
        k = drop(x)
        d.line((x, 6 + k, x, 10 + k), fill=WOOD)
        d.point((x, 6 + k), "#d9925f")
        d.point((x, 10 + k), WOOD_SH)
        if x % 7 == 2:
            d.line((x, 7 + k, x, 10 + k), fill=WOOD_SH)
    for x in range(5, 25):   # the load under its cover
        top = 2 + (abs(2 * x - 29) // 7) ** 2 // 2
        for y in range(min(top, 5), 6):
            d.point((x, y + drop(x)), CREAM_SH if x % 6 == 4 or y == 5 else CREAM)
    d.line((28, 8 + drop(28), 31, 8 + drop(31)), fill=WOOD_DK)   # the shaft
    im = outlined(im)
    d = ImageDraw.Draw(im)
    spoked(d, 4, 8)
    if not broken:
        spoked(d, 19, 8)
    return im


def loose_wheel():
    im, d = canvas(1, 1)
    spoked(d, 4, 7)
    return im


def parcel():
    im, d = canvas(1, 1)
    d.rectangle((3, 7, 12, 14), fill="#d9a066")
    d.rectangle((3, 12, 12, 14), fill="#b9804e")
    d.line((3, 10, 12, 10), fill=CREAM)      # the string, and its bow
    d.line((7, 7, 7, 14), fill=CREAM)
    for x, y in ((5, 5), (6, 6), (9, 5), (8, 6)):
        d.point((x, y), CREAM)
    d.rectangle((9, 12, 11, 13), fill=CREAM)  # the label
    return outlined(im)


def milestone():
    im, d = canvas(1, 1)
    d.rounded_rectangle((4, 3, 11, 14), radius=3, fill=STONE)
    d.rectangle((10, 5, 11, 14), fill=STONE_SH)
    d.rectangle((4, 13, 11, 14), fill=STONE_SH)
    for y, x1 in ((6, 9), (8, 8), (10, 9)):
        d.line((6, y, x1, y), fill=STONE_DK)
    for x, y in ((3, 14), (5, 14), (12, 14)):
        d.point((x, y), MOSS)
    return outlined(im)


DOOR = ("windmill", 1, 3)   # the way in: a lock and a warp go there

# name, picture, whether one can't walk there.
THINGS = [
    ("windmill", windmill(), True),
    *((f"sails {k}", sails(k), False) for k in range(4)),
    ("big top", big_top(), True),
    ("wagon", wagon(), True),
    ("cage", cage(), True),
    ("bear", bear(), False),
    ("moot stone", stone(False), False),
    ("stone troll", stone(True), False),
    ("stall red", stall(RED, RED_SH, (GOLD, MOSS, GOLD, RED)), False),
    ("stall blue", stall(BLUE, BLUE_SH, (CREAM, STONE, CREAM, GOLD)), False),
    ("millstones", millstones(), True),
    ("great wheel", gear(), True),
    ("sack", sack(False), True),
    ("sacks", sack(True), True),
    ("ladder", ladder(), False),
    ("trapdoor", trapdoor(), False),
    ("tracks", tracks(), False),
    ("boards", boards(0), False),
    ("boards floury", boards(1), False),
    ("handcart", handcart(False), True),
    ("handcart broken", handcart(True), True),
    ("loose wheel", loose_wheel(), True),
    ("milestone", milestone(), True),
    ("parcel", parcel(), True),
]


def main(png, tsj):
    cells, tiles = [], []
    for name, im, solid in THINGS:
        w, h = im.width // 16, im.height // 16
        for y in range(h):
            for x in range(w):
                t = im.crop((16 * x, 16 * y, 16 * x + 16, 16 * y + 16))
                if t.getextrema()[3][1] == 0:
                    continue
                tiles.append({"id": len(cells), "properties": tmj.props([("name", name if w == h == 1 else f"{name} {x},{y}")]
                                                                       + ([("solid", True)] if solid and (name, x, y) != DOOR else []))})
                cells.append(t)
    rows = -(-len(cells) // COLUMNS)
    sheet = Image.new("RGBA", (16 * COLUMNS, 16 * rows), (0, 0, 0, 0))
    for i, t in enumerate(cells):
        sheet.paste(t, (i % COLUMNS * 16, i // COLUMNS * 16))
    sheet.save(png)
    tmj.dump(tsj, {"type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "country",
                   "tilewidth": 16, "tileheight": 16, "tilecount": COLUMNS * rows, "columns": COLUMNS,
                   "image": "../tiles/country.png", "imagewidth": 16 * COLUMNS, "imageheight": 16 * rows,
                   "margin": 0, "spacing": 0, "tiles": tiles})


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
