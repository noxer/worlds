"""Draws assets/tiles/walk.png, the party walking, and writes its tileset
assets/tilesets/walk.tsj:
    python3 tools/art/walk.py assets/tiles/walk.png assets/tilesets/walk.tsj
A row each, in the order of WALKERS: facing down, up and to the side (right;
the game mirrors it), each standing and in two steps. The tiles are named
"<name> down|up|side 0-2" (entity.Walker looks them up). Parts, letters and
colours are those of people.py, and the first tile is the one drawn there."""
import json, sys
from PIL import Image
import people as p

FACINGS = ("down", "up", "side")


def mirrored(part): return [(r, 16 - c - len(s), s[::-1]) for r, c, s in part]
def upper(part): return [l for l in part if l[0] < 14 and l not in p.HANDS]   # a body without legs and hands


# Seen from the front or behind: a foot up, and the other side's hand.
STEP_LEGS = [(14, 5, "ll##bb"), (15, 5, "bb")]
STEP_HANDS = [(11, 2, "SS"), (12, 2, "SS"), (12, 12, "SS"), (13, 12, "SS")]
LEGS = (None, STEP_LEGS, mirrored(STEP_LEGS))
HANDS = (None, STEP_HANDS, mirrored(STEP_HANDS))
# From the side, walking to the right.
SIDE_LEGS = ([(14, 6, "llll"), (15, 6, "bbbb")],
             [(14, 5, "llllll"), (15, 4, "bbb##bbb")],
             [(14, 4, "blllll"), (15, 4, "b"), (15, 8, "bbb")])
SIDE_ARM = ([(11, 7, "CC"), (12, 7, "CC"), (13, 7, "SS")],
            [(11, 7, "CC"), (12, 8, "CC"), (12, 10, "SS"), (13, 10, "S")],
            [(11, 7, "CC"), (12, 5, "CC"), (12, 3, "SS"), (13, 4, "S")])
CARRYING = [(11, 7, "CC"), (12, 8, "CCC"), (12, 11, "SS"), (13, 11, "SS")]   # the same in every step

# Heads.
BACK_HAIR = [(3, 5, "HhhhhH"), (4, 4, "HhhhhhhH"), (5, 4, "hhhhhhhh"), (6, 4, "hhhhhhhh"), (7, 4, "hhhhhhhh"), (8, 4, "HhhhhhhH"), (9, 5, "HHssHH")]
SIDE_FACE = [(5, 7, "SSSSS"), (6, 7, "SSSSS"), (7, 7, "SSSES"), (8, 6, "sSSsEs"), (9, 6, "ssSSs")]
SIDE_HAIR = [(3, 5, "HhhhhH"), (4, 4, "HhhhhhhH"), (5, 4, "hhhhhShh"), (6, 4, "hhhH"), (7, 4, "hhh"), (8, 4, "Hh"), (9, 5, "H")]
BACK_BRAIDS = [(3, 5, "hhHHhh"), (4, 4, "hhhHhhhh"), (5, 4, "hhhHhhhh"), (6, 4, "hhhhHhhh"), (7, 3, "hhhhHhhhhh"), (8, 3, "hHhhHhhhHh"),
               (9, 3, "H.HssssH.H"), (10, 3, "h........h"), (11, 3, "a........a")]
SIDE_BRAID = [(8, 5, "hh"), (9, 5, "hH"), (10, 5, "hh"), (11, 5, "aa")]

# Bodies: the front's, but for what differs.
TUNIC_BACK = [(10, 4, "cCccccCc")] + p.TUNIC[-3:]
COAT_BACK = [(10, 4, "cccccccc"), (11, 3, "cccccccccc"), (12, 4, "CccCcccC"), (13, 4, "#ccCccc#")]
PLATE_BACK = [(10, 4, "mMmmmmMm")] + p.PLATE[-3:]
OVERALLS_BACK = p.OVERALLS[-5:-1]
TUNIC_SIDE = [(10, 5, "cccccc"), (11, 5, "cccccc"), (12, 5, "CccccC"), (13, 5, "aaaaaa")]
COAT_SIDE = [(10, 5, "ccccuu"), (11, 5, "cccccu"), (12, 5, "Cccccu"), (13, 5, "Cccccu")]
PLATE_SIDE = [(10, 5, "MmmmmM"), (11, 5, "mmmmmm"), (12, 5, "MmmmmM"), (13, 5, "cacccc")]
OVERALLS_SIDE = [(10, 5, "ccuccc"), (11, 5, "ccuuuc"), (12, 5, "uuuuuu"), (13, 5, "Uuuuuu")]

# Hats and things.
SCARF_BACK = mirrored(p.SCARF)
SCARF_SIDE = ([(10, 5, "aaaaaa"), (11, 4, "aA"), (12, 4, "A")], [(10, 5, "aaaaaa"), (10, 3, "aa"), (11, 2, "aA")], [(10, 5, "aaaaaa"), (10, 3, "aA"), (11, 3, "A")])
QUIVER_BACK = [(8, 9, "m"), (9, 9, "wm"), (10, 8, "Www"), (11, 7, "Www"), (12, 7, "WW")]
QUIVER_SIDE = [(8, 3, "m"), (9, 3, "wm"), (10, 3, "Ww"), (11, 4, "Ww"), (12, 5, "W")]
BAND_BACK = [(5, 4, "aaaaaaaa"), (6, 7, "aA"), (7, 8, "a"), (8, 8, "A")]
BAND_SIDE = [(5, 4, "aaaaaaaa"), (6, 3, "a"), (7, 2, "A")]
SPEAR_BACK = mirrored(p.SPEAR)
SPEAR_SIDE = [(r, 13, s) for r, _, s in p.SPEAR]
MINER_BACK = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "aaaaaaaa"), (5, 3, "AAAAAAAAAA")]
MINER_SIDE = MINER_BACK + [(3, 11, "Y"), (4, 11, "YY")]

# name: (behind: body, the rest), (from the side: body, the rest, carries).
# A tuple of parts has one for each of the three frames.
WALKERS = {
    "ari": ((TUNIC_BACK, [BACK_HAIR, SCARF_BACK]), (TUNIC_SIDE, [SIDE_FACE, SIDE_HAIR, SCARF_SIDE], False)),
    "bryn": ((TUNIC_BACK, [BACK_HAIR, mirrored(p.TAIL[3:]), QUIVER_BACK]), (TUNIC_SIDE, [SIDE_FACE, SIDE_HAIR, p.TAIL[4:], QUIVER_SIDE], False)),
    "cato": ((COAT_BACK, [BACK_HAIR, BAND_BACK, SPEAR_BACK]), (COAT_SIDE, [SIDE_FACE, SIDE_HAIR, BAND_SIDE, SPEAR_SIDE], True)),
    "dagny": ((PLATE_BACK, [BACK_BRAIDS]), (PLATE_SIDE, [SIDE_FACE, SIDE_HAIR, SIDE_BRAID], False)),
    "wil": ((OVERALLS_BACK, [BACK_HAIR, MINER_BACK]), (OVERALLS_SIDE, [SIDE_FACE, SIDE_HAIR, MINER_SIDE], False)),
}


def frames(name):
    """The nine tiles of a person, by facing."""
    parts, colours = next((parts, colours) for n, parts, colours in p.PEOPLE if n == name)
    (back, on_back), (side, on_side, carries) = WALKERS[name]
    def of(part, k): return part[k] if isinstance(part, tuple) else part
    out = []
    for k in range(3):
        if k == 0:
            front = parts
        else:
            # Arms go with the legs, but not one that carries something.
            front = [LEGS[k], p.HANDS if carries else HANDS[k], upper(parts[0])] + parts[1:]
        out.append(front)
    for k in range(3):
        out.append([LEGS[k] or p.LEGS, HANDS[k] if k and not carries else p.HANDS, back] + [of(x, k) for x in on_back])
    for k in range(3):
        out.append([SIDE_LEGS[k], side] + [of(x, k) for x in on_side] + [CARRYING if carries else SIDE_ARM[k]])
    return [p.person(x, **colours) for x in out]


def main(out, tsj):
    columns = 3 * len(FACINGS)
    sheet = Image.new("RGBA", (16 * columns, 16 * len(WALKERS)), (0, 0, 0, 0))
    tiles = []
    for y, name in enumerate(WALKERS):
        for x, im in enumerate(frames(name)):
            sheet.paste(im, (16 * x, 16 * y))
            tiles.append({"id": y * columns + x, "properties": [
                {"name": "name", "type": "string", "value": f"{name} {FACINGS[x // 3]} {x % 3}"}]})
    sheet.save(out)
    with open(tsj, "w") as f:
        f.write(json.dumps({
            "type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "walk",
            "tilewidth": 16, "tileheight": 16, "tilecount": columns * len(WALKERS), "columns": columns,
            "image": "../tiles/walk.png", "imagewidth": sheet.width, "imageheight": sheet.height, "margin": 0, "spacing": 0,
            "tiles": tiles}, indent=1) + "\n")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
