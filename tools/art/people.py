"""Draws assets/tiles/people.png, the party and the story's people, one
sprite each, and writes its tileset assets/tilesets/people.tsj:
    python3 tools/art/people.py assets/tiles/people.png assets/tilesets/people.tsj
They have the proportions, the shading and the thick outline of Kenney's
Tiny Dungeon people, whom they stand beside, and like them only a front. A
person is a line in PEOPLE at the end: the name (the tile's "name"
property, by which maps and game look it up), the parts to draw over each
other, and the colours. New people go at the end of the list: the maps hold
the tiles' numbers.

A part is a list of (row, column, letters); each letter is a role, "." is
nothing. S s skin, E eyes, h H hair, c C cloth, u U a second cloth, l legs,
b boots, a A accent, m M metal, w W wood, # outline; the capital is the
darker (S is the lighter skin). The outline round the figure is added."""
import json, sys
from PIL import Image

INK = "3f2631"


def hexa(s): return tuple(int(s[i:i + 2], 16) for i in (0, 2, 4)) + (255,)


# Colours: (light, dark).
SKIN = {"fair": ("f7c282", "e19a65"), "tan": ("e4a672", "bd6c4a"), "brown": ("b86f50", "8f4d3f"), "deep": ("8f5a48", "6b3d3a"),
        "ghost": ("cfe6ee", "9cc3d4")}
RED, ORANGE, YELLOW = ("e4534b", "b03a42"), ("f28a3c", "c8642f"), ("fbc750", "dc9436")
GREEN, FOREST, SEA = ("63b85a", "3e8948"), ("3e8948", "2a6350"), ("45c4a8", "2b8f86")
BLUE, NAVY, SKY = ("4a86cf", "33609c"), ("40598c", "2e4068"), ("7cc4e8", "4f97c8")
PURPLE, PINK, WINE = ("9b4ca3", "733a80"), ("d176d0", "a452a8"), ("a0405c", "742f4a")
WHITE, STEEL, SLATE = ("e8edf4", "c0cbdc"), ("c0cbdc", "8b9bb4"), ("7487a0", "526080")
BROWN, UMBER, SAND = ("bd6c4a", "8f4d3f"), ("8f4d3f", "763b36"), ("ead0a0", "cda574")
BLACK, GOLDEN, GINGER = ("5c4a5e", "46364a"), ("f5c65e", "d89a42"), ("e5813c", "bd5a34")
GREY = ("aab4c4", "8b9bb4")

FACE = [(5, 4, "SSSSSSSS"), (6, 4, "SSSSSSSS"), (7, 4, "SSESSSES"), (8, 4, "sSEsssEs"), (9, 5, "ssSSSs")]
OLD_FACE = FACE[:2] + [(7, 4, "SSSSSSSS"), (8, 4, "sEEsssEE"), (9, 5, "ssSSSs")]
HANDS = [(12, 2, "SS"), (12, 12, "SS"), (13, 2, "SS"), (13, 12, "SS")]
LEGS = [(14, 5, "ll##ll"), (15, 5, "bb##bb")]

# Bodies, with legs or down to the ground.
TUNIC = LEGS + HANDS + [(10, 4, "cCuuuuCc"), (11, 3, "cccccccccc"), (12, 4, "CccccccC"), (13, 4, "#aaaaaa#")]
COAT = LEGS + HANDS + [(10, 4, "ccuuuucc"), (11, 3, "cccuuuuccc"), (12, 4, "CccuuccC"), (13, 4, "#cCuuCc#"), (14, 5, "C.##.C")]
APRON = LEGS + HANDS + [(10, 4, "cCuccuCc"), (11, 3, "cccuuuuccc"), (12, 4, "CuuuuuuC"), (13, 4, "#uuuuuu#"), (14, 5, "UuuuuU")]
DRESS = HANDS + [(10, 5, "cuuuuc"), (11, 4, "cccccccc"), (12, 4, "CccccccC"), (13, 4, "#aaaaaa#"), (14, 4, "cccccccc"), (15, 4, "CcCccCcC")]
ROBE = HANDS + [(10, 4, "cccuuccc"), (11, 3, "ccccuucccc"), (12, 4, "CccuuccC"), (13, 4, "#ccuucc#"), (14, 4, "cccuuccc"), (15, 4, "CCcuucCC")]
SKIRT_APRON = HANDS + [(10, 5, "cuccuc"), (11, 4, "ccuuuucc"), (12, 4, "CuuuuuuC"), (13, 4, "#uuuuuu#"), (14, 4, "cuuuuuuc"), (15, 4, "CcUUUUcC")]
PLATE = LEGS + HANDS + [(10, 4, "mMuuuuMm"), (11, 2, "mmmmmmmmmmmm"), (12, 2, "MMMmmmmmmMMM"), (13, 4, "#acccca#")]
JERSEY = LEGS + HANDS + [(10, 5, "cccccc"), (11, 3, "uuuuuuuuuu"), (12, 4, "cccccccc"), (13, 4, "#uuuuuu#")]
OVERALLS = LEGS + HANDS + [(10, 4, "cuccccuc"), (11, 3, "ccuccccucc"), (12, 4, "CuuuuuuC"), (13, 4, "#uuuuuu#"), (14, 5, "uU##Uu")]
# A child's stands lower and is narrower; the head goes two rows down.
CHILD = [(12, 5, "cccccc"), (13, 4, "SccccccS"), (14, 5, "llllll"), (15, 5, "bb##bb")]

# Hair.
SHORT = [(3, 5, "HhhhhH"), (4, 4, "HhhhhhhH"), (5, 4, "hhShhhSh"), (6, 4, "h")]
PARTED = [(3, 5, "hhhhHh"), (4, 4, "hhhhHhhh"), (5, 4, "hhhHSSSh"), (6, 4, "hH....." "h")]
SPIKY = [(1, 7, "h"), (2, 5, "h.hh.h"), (3, 4, "hhhhhhhh"), (4, 4, "HhhhhhhH"), (5, 4, "hHShHShH"), (6, 4, "H")]
CURLY = [(2, 5, "hhHhh"), (3, 4, "hHhhhHhh"), (4, 3, "hhhHhhhhHh"), (5, 3, "HhhShHhShH"), (6, 3, "hh......hh"), (7, 3, "H........H")]
LONG = [(3, 5, "HhhhhH"), (4, 4, "hhhhhhhh"), (5, 3, "hhhhhShhhh"), (6, 3, "hhh.....hh"), (7, 3, "hh.......h"), (8, 3, "hh.......h"),
        (9, 3, "hhh.....hh"), (10, 3, "Hh......hH")]
BOB = [(3, 5, "hhhhhh"), (4, 4, "hhhhhhhh"), (5, 3, "hhhhhhhhhh"), (6, 3, "hhh....hhh"), (7, 3, "hh......hh"), (8, 3, "HH......HH")]
FRINGE = [(3, 5, "hhhhhh"), (4, 4, "hhhhhhhh"), (5, 4, "HhhhhhhH"), (6, 4, "hSSSSSSh"), (7, 3, "h"), (7, 12, "h")]
BUN = [(1, 6, "hhhh"), (2, 6, "HhhH"), (3, 5, "hhhhhh"), (4, 4, "hhhhhhhh"), (5, 4, "hhHSSHhh"), (6, 4, "h......h")]
TAIL = [(3, 5, "HhhhhH"), (4, 4, "hhhhhhhh"), (5, 4, "hhhhhShh"), (6, 4, "hh"), (4, 2, "hh"), (5, 1, "hhh"), (6, 1, "hh"), (7, 1, "hh"), (8, 1, "Hh"), (9, 2, "H")]
BRAIDS = [(3, 5, "hhHHhh"), (4, 4, "hhhHhhhh"), (5, 4, "hhSSSShh"), (6, 4, "h......h"), (7, 3, "h........h"), (8, 3, "h........h"),
          (9, 3, "H........H"), (10, 3, "h........h"), (11, 3, "a........a")]
BALD = [(3, 5, "SSSSSS"), (4, 4, "SSSSSSSS"), (6, 4, "h......h"), (7, 4, "h......h")]
# Beards.
STUBBLE = [(9, 5, "hhSShh")]
BEARD = [(8, 4, "h..hhh.h"), (9, 4, "hhhsshhh"), (10, 5, "HhhhhH")]
LONG_BEARD = [(8, 4, "h..hhh.h"), (9, 4, "hhhhhhhh"), (10, 5, "hhhhhh"), (11, 5, "hhHhhh"), (12, 6, "hhHh"), (13, 6, "HhhH"), (14, 7, "HH")]
MOUSTACHE = [(8, 7, "hhh"), (9, 6, "hhshh")]
# Hats. The hair under them is drawn first.
CAP = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "aaaaaaaa"), (5, 4, "AAAAAAAAA")]
WIDE = [(1, 6, "aaaa"), (2, 5, "aaaaaa"), (3, 5, "AAAAAA"), (4, 2, "aaaaaaaaaaaa"), (5, 3, "AAAAAAAAAA")]
KNIT = [(1, 7, "mm"), (2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "aaaaaaaa"), (5, 4, "MmMmMmMm")]
HOOD = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 3, "aaaaaaaaaa"), (5, 3, "aaAAAAAAaa"), (6, 3, "aA......Aa"), (7, 3, "a........a"),
        (8, 3, "a........a"), (9, 3, "aA......Aa"), (10, 4, "aAAAAAAa")]
HELM = [(2, 5, "mmmmmm"), (3, 4, "mmmmmmmm"), (4, 4, "mmmmmmmm"), (5, 4, "MMMMMMMM"), (6, 4, "M......M"), (7, 4, "M......M")]
MINER = [(2, 5, "aaaaaa"), (3, 4, "aaaYYaaa"), (4, 4, "aaaYYaaa"), (5, 3, "AAAAAAAAAA")]
BAND = [(5, 4, "aaaaaaaa"), (6, 3, "A")]
KERCHIEF = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "aaaaaaaa"), (5, 4, "AAhhhhAA"), (6, 3, "aA......Aa"), (7, 3, "a........a")]
CAPTAIN = [(2, 4, "aaaaaaaa"), (3, 4, "aaaYYaaa"), (4, 4, "mmmmmmmm"), (5, 4, "########")]
# Things worn and held.
SCARF = [(10, 4, "aaaaaaaa"), (11, 9, "aA"), (12, 9, "A")]
GLASSES = [(7, 5, "MEM"), (7, 9, "MEM"), (8, 5, "MEM"), (8, 9, "MEM"), (7, 8, "M")]
PATCH = [(6, 9, "##"), (7, 9, "###"), (8, 9, "##")]
QUIVER = [(8, 13, "m"), (9, 12, "mw"), (10, 12, "Ww"), (11, 13, "w")]
STAFF = [(6, 14, "Y"), (7, 14, "Y"), (8, 14, "w"), (9, 14, "w"), (10, 14, "W"), (11, 14, "w"), (12, 14, "w"), (13, 14, "w"), (14, 14, "W"), (15, 14, "w")]
SPEAR = [(4, 14, "m"), (5, 14, "m"), (6, 14, "M")] + STAFF[2:]
LANTERN = [(11, 13, "m"), (12, 12, "mmm"), (13, 12, "YYY"), (14, 12, "YYY"), (15, 12, "MMM")]
HAMMER = [(9, 12, "mmm"), (10, 12, "MMM"), (11, 13, "w"), (12, 12, "Sw"), (13, 12, "SW"), (14, 13, "w")]
BOOK = [(12, 9, "aaaa"), (13, 9, "aYYa"), (14, 9, "AAAA")]
SASH = [(10, 4, "a"), (11, 5, "aa"), (12, 7, "aa"), (13, 9, "aa")]
SHAWL = [(10, 4, "aaaaaaaa"), (11, 3, "aaaAaaAaaa"), (12, 4, "A.aAAa.A")]


def down(part, n): return [(r + n, c, s) for r, c, s in part]


def person(parts, skin="fair", hair=BROWN, cloth=STEEL, under=BROWN, accent=RED, metal=STEEL, legs=UMBER, boots=BROWN):
    s, h = SKIN[skin], hair
    colours = {"S": s[0], "s": s[1], "E": "262b44", "h": h[0], "H": h[1], "c": cloth[0], "C": cloth[1], "u": under[0], "U": under[1],
               "l": legs[0], "b": boots[0], "a": accent[0], "A": accent[1], "m": metal[0], "M": metal[1], "w": BROWN[0], "W": UMBER[0],
               "Y": "ffe27a", "#": INK}
    px = {}
    for part in parts:
        for r, c, letters in part:
            for i, ch in enumerate(letters):
                if ch != ".":
                    assert 0 <= c + i < 16 and 0 <= r < 16, (r, c, letters)
                    px[c + i, r] = hexa(colours[ch])
    im = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    # The outline: two pixels, its corners off.
    for x, y in px:
        for dx in range(-2, 3):
            for dy in range(-2, 3):
                if abs(dx * dy) < 4 and 0 <= x + dx < 16 and 0 <= y + dy < 16:
                    im.putpixel((x + dx, y + dy), hexa(INK))
    for at, c in px.items():
        im.putpixel(at, c)
    return im


CROWN = [(1, 4, "m.mm.m.m"), (2, 4, "mmmmmmmm"), (3, 4, "MMMMMMMM")]

PEOPLE = [
    # The party.
    ("ari", [TUNIC, FACE, SHORT, SCARF], dict(cloth=BLUE, under=SAND, accent=RED)),
    ("bryn", [TUNIC, FACE, TAIL, QUIVER], dict(hair=GINGER, cloth=GREEN, under=SAND, accent=UMBER, metal=WHITE)),
    ("cato", [COAT, FACE, SHORT, BAND, SPEAR], dict(skin="brown", hair=BLACK, cloth=YELLOW, under=WHITE, accent=RED)),
    ("dagny", [PLATE, FACE, BRAIDS], dict(hair=GOLDEN, cloth=NAVY, under=NAVY, accent=RED, legs=SLATE, boots=NAVY)),
    ("wil", [OVERALLS, FACE, SHORT, MINER], dict(hair=BROWN, cloth=SAND, under=SLATE, accent=ORANGE, legs=SLATE)),
    # Brookhaven and the meadow.
    ("elder_maren", [ROBE, OLD_FACE, BALD, LONG_BEARD, STAFF], dict(hair=WHITE, cloth=PURPLE, under=PINK)),
    ("guard_tobin", [PLATE, FACE, HELM, MOUSTACHE, SPEAR], dict(hair=BROWN, cloth=RED, under=RED, accent=YELLOW, legs=SLATE, boots=SLATE)),
    ("hilde", [APRON, FACE, BUN, HAMMER], dict(skin="tan", hair=RED, cloth=SLATE, under=UMBER)),
    ("lina", [DRESS, FACE, BOB], dict(skin="tan", hair=BLACK, cloth=YELLOW, under=WHITE, accent=WHITE)),
    ("marta", [SKIRT_APRON, FACE, KERCHIEF], dict(hair=BROWN, cloth=RED, under=WHITE, accent=WHITE)),
    ("oskar", [APRON, FACE, BALD, MOUSTACHE], dict(hair=UMBER, cloth=WHITE, under=GREEN)),
    ("wanderer", [ROBE, OLD_FACE, HOOD, LONG_BEARD, STAFF], dict(hair=GREY, cloth=FOREST, under=BROWN, accent=FOREST)),
    # Greyfell.
    ("hale", [COAT, FACE, SHORT, MINER, BEARD], dict(hair=GREY, cloth=NAVY, under=WHITE, accent=YELLOW)),
    ("tobin", [OVERALLS, OLD_FACE, BALD, LONG_BEARD[:4]], dict(hair=WHITE, cloth=RED, under=BROWN)),
    ("brannock", [DRESS, OLD_FACE, BUN, SHAWL], dict(hair=GREY, cloth=BLACK, under=BLACK, accent=PURPLE)),
    ("pip", [CHILD, down(FACE, 2), down(SPIKY, 2)], dict(hair=GOLDEN, cloth=RED)),
    ("odo", [APRON, FACE, BALD, BEARD], dict(skin="tan", hair=GINGER, cloth=ORANGE, under=WHITE)),
    ("frida", [OVERALLS, FACE, BRAIDS], dict(hair=BROWN, cloth=SEA, under=UMBER, accent=YELLOW)),
    ("jory", [COAT, FACE, SHORT, WIDE], dict(skin="tan", hair=GINGER, cloth=BROWN, under=SAND, accent=SAND)),
    # Marbridge and Draymoor.
    ("ysolde", [ROBE, OLD_FACE, LONG, BOOK], dict(skin="brown", hair=WHITE, cloth=WINE, under=GOLDEN, accent=NAVY)),
    ("maren", [COAT, FACE, BUN, GLASSES], dict(hair=GREY, cloth=NAVY, under=WHITE, metal=SKY)),
    ("fenn", [JERSEY, FACE, SHORT, KNIT, STUBBLE], dict(skin="tan", hair=BLACK, cloth=WHITE, under=NAVY, accent=NAVY, legs=SAND)),
    # Saltmere.
    ("ilse", [COAT, FACE, BOB, CAPTAIN], dict(hair=GOLDEN, cloth=NAVY, under=YELLOW, accent=NAVY, metal=WHITE)),
    ("bryony", [SKIRT_APRON, FACE, LONG], dict(skin="brown", hair=UMBER, cloth=SEA, under=SAND)),
    ("tam", [CHILD, down(FACE, 2), down(CURLY, 2)], dict(skin="brown", hair=UMBER, cloth=YELLOW, legs=SLATE)),
    ("wenna", [DRESS, FACE, CURLY, SASH], dict(skin="deep", hair=BLACK, cloth=ORANGE, under=YELLOW, accent=SEA)),
    ("corwin", [APRON, FACE, PARTED, PATCH], dict(hair=GREY, cloth=SLATE, under=SAND)),
    # Kelmouth.
    ("odalys", [COAT, OLD_FACE, LONG, WIDE, LANTERN], dict(skin="deep", hair=WHITE, cloth=SLATE, under=YELLOW, accent=SLATE)),
    ("nessa", [COAT, FACE, FRINGE, TAIL[4:], SCARF], dict(hair=BLACK, cloth=YELLOW, under=NAVY, accent=SEA)),
    ("aldous", [COAT, OLD_FACE, SHORT, KNIT, BEARD], dict(hair=GREY, cloth=YELLOW, under=NAVY, accent=SEA, metal=SEA)),
    ("merrow", [APRON, FACE, PARTED, BEARD], dict(skin="tan", hair=UMBER, cloth=WINE, under=GOLDEN)),
    ("bess", [SKIRT_APRON, FACE, CURLY], dict(hair=GINGER, cloth=PURPLE, under=WHITE)),
    # On the way.
    ("bus_driver", [TUNIC, FACE, SHORT, CAP], dict(cloth=SLATE, under=WHITE, accent=NAVY)),
    ("taxi_driver", [COAT, FACE, CURLY[3:], CAP], dict(skin="deep", hair=BLACK, cloth=BLACK, under=WHITE, accent=YELLOW)),
    ("attendant", [DRESS, FACE, BUN, SASH[:1], [(10, 5, "aaaaa")]], dict(skin="tan", hair=BLACK, cloth=NAVY, under=WHITE, accent=RED)),
    ("deckhand", [JERSEY, FACE, SHORT, BAND], dict(hair=GOLDEN, cloth=WHITE, under=RED, accent=RED, legs=NAVY)),
    # The Hollow Isle.
    ("hedda", [ROBE, OLD_FACE, BRAIDS, SHAWL], dict(hair=WHITE, cloth=NAVY, under=GOLDEN, accent=YELLOW)),
    ("perrin", [TUNIC, FACE, FRINGE, STUBBLE], dict(skin="tan", hair=UMBER, cloth=SEA, under=WHITE, accent=BROWN)),
    ("colm", [ROBE, FACE, CURLY], dict(skin="tan", hair=UMBER, cloth=SEA, under=GOLDEN)),
    ("aurren", [ROBE, OLD_FACE, LONG, BEARD, CROWN], dict(hair=WHITE, cloth=NAVY, under=SEA, metal=YELLOW)),
    # The mail coach's.
    ("wystan", [COAT, FACE, SHORT, CAP, STUBBLE], dict(skin="tan", hair=GINGER, cloth=WINE, under=SAND, accent=GOLDEN)),
    # Out in the country: the mill, the Moot Stone, the travelling show.
    ("tilly", [SKIRT_APRON, FACE, TAIL], dict(hair=BROWN, cloth=SKY, under=WHITE)),
    ("harrow", [APRON, OLD_FACE, BALD, LONG_BEARD[:4]], dict(skin="ghost", hair=("e8f4f8", "b4d4e0"), cloth=("a9cfdd", "7fafc2"),
                                                             under=("dcecf2", "a9cfdd"), legs=("9cc3d4", "7fafc2"), boots=("7fafc2", "7fafc2"))),
    ("merrit", [DRESS, OLD_FACE, KERCHIEF, SHAWL], dict(skin="tan", hair=GREY, cloth=BROWN, under=BROWN, accent=FOREST)),
    ("aldith", [COAT, FACE, BRAIDS, SASH], dict(hair=GINGER, cloth=FOREST, under=WHITE, accent=GOLDEN)),
    ("borin", [COAT, FACE, PARTED, MOUSTACHE, SASH], dict(skin="tan", hair=BLACK, cloth=RED, under=WHITE, accent=WHITE)),
    ("pella", [SKIRT_APRON, FACE, BOB], dict(skin="deep", hair=UMBER, cloth=ORANGE, under=SAND)),
    ("halloran", [COAT, FACE, SHORT, WIDE, MOUSTACHE], dict(hair=BLACK, cloth=RED, under=GOLDEN, accent=BLACK)),
    ("jonna", [OVERALLS, FACE, CURLY, SCARF], dict(skin="brown", hair=BLACK, cloth=WHITE, under=GREEN, accent=ORANGE)),
    ("vesper", [ROBE, OLD_FACE, HOOD], dict(skin="brown", hair=WHITE, cloth=PURPLE, under=GOLDEN, accent=WINE)),
    # At Brookhaven's cart stop.
    ("kit", [OVERALLS, FACE, SHORT, WIDE], dict(skin="brown", hair=BLACK, cloth=GREEN, under=SAND, accent=GOLDEN)),
]
COLUMNS, ROWS = 16, 4


def main(out, tsj):
    names = [n for n, _, _ in PEOPLE]
    assert len(set(names)) == len(names) <= COLUMNS * ROWS
    sheet = Image.new("RGBA", (16 * COLUMNS, 16 * ROWS), (0, 0, 0, 0))
    seen = {}
    for i, (name, parts, colours) in enumerate(PEOPLE):
        im = person(parts, **colours)
        assert im.tobytes() not in seen, f"{name} looks like {seen.get(im.tobytes())}"
        seen[im.tobytes()] = name
        sheet.paste(im, (16 * (i % COLUMNS), 16 * (i // COLUMNS)))
    sheet.save(out)
    with open(tsj, "w") as f:
        f.write(json.dumps({
            "type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "people",
            "tilewidth": 16, "tileheight": 16, "tilecount": COLUMNS * ROWS, "columns": COLUMNS,
            "image": "../tiles/people.png", "imagewidth": 16 * COLUMNS, "imageheight": 16 * ROWS, "margin": 0, "spacing": 0,
            "tiles": [{"id": i, "properties": [{"name": "name", "type": "string", "value": n}]} for i, n in enumerate(names)]},
            indent=1) + "\n")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
