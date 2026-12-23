"""Draws assets/tiles/walk.png, the people of people.py walking, and writes
its tileset assets/tilesets/walk.tsj:
    python3 tools/art/walk.py assets/tiles/walk.png assets/tilesets/walk.tsj
A row each, in the order of PEOPLE: facing down, up and to the side (right;
the game mirrors it), each standing and in two steps. The tiles are named
"<name> down|up|side 0-2" (entity.Walker looks them up), and the first is the
one drawn in people.py. VIEWS says how each part of a person looks from
behind and from the side; a new part there needs a line here."""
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

# In clothes down to the ground only a foot shows.
LONG_STEP = (None, [(15, 5, "bb")], [(15, 9, "bb")])
LONG_SIDE = (None, [(15, 10, "bb")], [(15, 4, "bb")])
CHILD_STEP = (None, [(14, 5, "llllbb"), (15, 5, "bb"), (15, 7, "####")], [(14, 5, "bbllll"), (15, 5, "####bb")])
CHILD_SIDE = (None, [(14, 5, "llllll"), (15, 5, "bb##bb")], [(14, 5, "blllll"), (15, 5, "b###bb")])


def rows(part, last): return [l for l in part if l[0] <= last]
def below(part, first): return [l for l in part if l[0] >= first]


# Heads.
BACK_HAIR = [(3, 5, "HhhhhH"), (4, 4, "HhhhhhhH"), (5, 4, "hhhhhhhh"), (6, 4, "hhhhhhhh"), (7, 4, "hhhhhhhh"), (8, 4, "HhhhhhhH"), (9, 5, "HHssHH")]
SIDE_FACE = [(5, 7, "SSSSS"), (6, 7, "SSSSS"), (7, 7, "SSSES"), (8, 6, "sSSsEs"), (9, 6, "ssSSs")]
SIDE_OLD = SIDE_FACE[:2] + [(7, 7, "SSSSS"), (8, 6, "sSSEEs"), (9, 6, "ssSSs")]
SIDE_HAIR = [(3, 5, "HhhhhH"), (4, 4, "HhhhhhhH"), (5, 4, "hhhhhShh"), (6, 4, "hhhH"), (7, 4, "hhh"), (8, 4, "Hh"), (9, 5, "H")]
BACK_BRAIDS = [(3, 5, "hhHHhh"), (4, 4, "hhhHhhhh"), (5, 4, "hhhHhhhh"), (6, 4, "hhhhHhhh"), (7, 3, "hhhhHhhhhh"), (8, 3, "hHhhHhhhHh"),
               (9, 3, "H.HssssH.H"), (10, 3, "h........h"), (11, 3, "a........a")]
SIDE_BRAID = [(8, 5, "hh"), (9, 5, "hH"), (10, 5, "hh"), (11, 5, "aa")]
SPIKES = [(1, 7, "h"), (2, 5, "h.hh.h")]
BACK_CURLY = [(2, 5, "hhHhh"), (3, 4, "hHhhhHhh"), (4, 3, "hhhHhhhhHh"), (5, 3, "HhhhHhhhhH"), (6, 3, "hhHhhhhHhh"), (7, 3, "HhhhhHhhhH"),
              (8, 4, "hHhhhhHh"), (9, 5, "HhHHhH")]
SIDE_CURLY = [(2, 5, "hhHhh"), (3, 4, "hHhhhHhh"), (4, 3, "hhhHhhhhH"), (5, 3, "HhhHhhShH"), (6, 3, "hhHhH"), (7, 3, "Hhhh"), (8, 3, "hHh"), (9, 4, "Hh")]
BACK_LONG = [(3, 5, "HhhhhH"), (4, 4, "hhhhhhhh")] + [(r, 3, "hhhhhhhhhh") for r in range(5, 9)] + [
    (9, 3, "hhhhHhhhhh"), (10, 3, "HhhhhhHhhH"), (11, 4, "HhHhhHhH")]
SIDE_LONG = SIDE_HAIR + [(6, 3, "hhhhh"), (7, 3, "hhhh"), (8, 3, "hhhh"), (9, 3, "hhhh"), (10, 3, "hhh"), (11, 3, "HhH")]
BACK_BOB = [(3, 5, "hhhhhh"), (4, 4, "hhhhhhhh"), (5, 3, "hhhhhhhhhh"), (6, 3, "hhhhhhhhhh"), (7, 3, "hhhhhhhhhh"), (8, 3, "HHHHHHHHHH"), (9, 5, "ssssss")]
SIDE_BOB = SIDE_HAIR + [(6, 3, "hhhhh"), (7, 3, "hhhhh"), (8, 3, "HHHHH")]
BUN = [(1, 6, "hhhh"), (2, 6, "HhhH")]
BACK_BALD = [(3, 5, "SSSSSS"), (4, 4, "SSSSSSSS"), (5, 4, "SSSSSSSS"), (6, 4, "hSSSSSSh"), (7, 4, "hhhhhhhh"), (8, 4, "HhhhhhhH"), (9, 5, "ssssss")]
SIDE_BALD = [(3, 5, "SSSSSS"), (4, 4, "SSSSSSSS"), (5, 4, "SSS"), (6, 4, "hhS"), (7, 4, "hhS"), (8, 4, "Hh"), (9, 5, "s")]
SIDE_BEARD = [(8, 7, "h"), (8, 11, "h"), (9, 7, "hhhhh"), (10, 8, "HhH")]
SIDE_LONG_BEARD = SIDE_BEARD[:3] + [(10, 8, "hhhh"), (11, 9, "hhh"), (12, 9, "hhH"), (13, 10, "H")]

# Bodies: the front's, but for what differs.
TUNIC_SIDE = [(10, 5, "cccccc"), (11, 5, "cccccc"), (12, 5, "CccccC"), (13, 5, "aaaaaa")]
COAT_BACK = [(10, 4, "cccccccc"), (11, 3, "cccccccccc"), (12, 4, "CccCcccC"), (13, 4, "#ccCccc#")]
COAT_SIDE = [(10, 5, "ccccuu"), (11, 5, "cccccu"), (12, 5, "Cccccu"), (13, 5, "Cccccu")]
PLATE_SIDE = [(10, 5, "MmmmmM"), (11, 5, "mmmmmm"), (12, 5, "MmmmmM"), (13, 5, "cacccc")]
OVERALLS_SIDE = [(10, 5, "ccuccc"), (11, 5, "ccuuuc"), (12, 5, "uuuuuu"), (13, 5, "Uuuuuu")]
APRON_BACK = [(10, 4, "cuccccuc"), (11, 3, "cccuccuccc"), (12, 4, "CcuuuucC"), (13, 4, "#cuuuuc#")]
APRON_SIDE = [(10, 5, "cccccu"), (11, 5, "cccuuu"), (12, 5, "CccuuU"), (13, 5, "ccuuuU")]
JERSEY_SIDE = [(10, 5, "cccccc"), (11, 5, "uuuuuu"), (12, 5, "cccccc"), (13, 5, "uuuuuu")]
DRESS_SIDE = [(10, 5, "cccccu"), (11, 5, "cccccc"), (12, 5, "CccccC"), (13, 5, "aaaaaa"), (14, 5, "cccccc"), (15, 4, "CcCccCcC")]
ROBE_BACK = COAT_BACK + [(14, 4, "cccCcccc"), (15, 4, "CCccccCC")]
ROBE_SIDE = COAT_SIDE + [(14, 5, "cccccu"), (15, 4, "CCccccuC")]
SKIRT_BACK = [(10, 5, "cuccuc"), (11, 4, "cccuuccc"), (12, 4, "CccuuccC"), (13, 4, "#uuuuuu#"), (14, 4, "cccuuccc"), (15, 4, "CcCUUCcC")]
SKIRT_SIDE = [(10, 5, "cccucu"), (11, 5, "cccuuu"), (12, 5, "CccuuU"), (13, 5, "uuuuuu"), (14, 5, "cccuuu"), (15, 4, "CcCcuuUU")]
CHILD_BODY_SIDE = [(12, 6, "cccc"), (13, 6, "cSSc"), (14, 6, "llll"), (15, 6, "bbbb")]
# part: (behind, from the side, what moves: "legs", "hem" or "child").
BODIES = [
    (p.TUNIC, [(10, 4, "cCccccCc")] + p.TUNIC[-3:], TUNIC_SIDE, "legs"),
    (p.COAT, COAT_BACK, COAT_SIDE, "legs"),
    (p.APRON, APRON_BACK, APRON_SIDE, "legs"),
    (p.PLATE, [(10, 4, "mMmmmmMm")] + p.PLATE[-3:], PLATE_SIDE, "legs"),
    (p.JERSEY, p.JERSEY[-4:], JERSEY_SIDE, "legs"),
    (p.OVERALLS, p.OVERALLS[-5:-1], OVERALLS_SIDE, "legs"),
    (p.DRESS, [(10, 5, "cccccc")] + p.DRESS[-5:], DRESS_SIDE, "hem"),
    (p.ROBE, ROBE_BACK, ROBE_SIDE, "hem"),
    (p.SKIRT_APRON, SKIRT_BACK, SKIRT_SIDE, "hem"),
    (p.CHILD, p.CHILD, CHILD_BODY_SIDE, "child"),
]

# Hats and things.
SCARF_SIDE = ([(10, 5, "aaaaaa"), (11, 4, "aA"), (12, 4, "A")], [(10, 5, "aaaaaa"), (10, 3, "aa"), (11, 2, "aA")], [(10, 5, "aaaaaa"), (10, 3, "aA"), (11, 3, "A")])
QUIVER_BACK = [(8, 9, "m"), (9, 9, "wm"), (10, 8, "Www"), (11, 7, "Www"), (12, 7, "WW")]
QUIVER_SIDE = [(8, 3, "m"), (9, 3, "wm"), (10, 3, "Ww"), (11, 4, "Ww"), (12, 5, "W")]
BAND_BACK = [(5, 4, "aaaaaaaa"), (6, 7, "aA"), (7, 8, "a"), (8, 8, "A")]
BAND_SIDE = [(5, 4, "aaaaaaaa"), (6, 3, "a"), (7, 2, "A")]
MINER_BACK = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "aaaaaaaa"), (5, 3, "AAAAAAAAAA")]
CROWN = p.CAP[:3]
HOOD_BACK = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa")] + [(r, 3, "aaaaaaaaaa") for r in range(4, 9)] + [(9, 3, "aaaaAAaaaa"), (10, 4, "AaaaaaaA")]
HOOD_SIDE = [(2, 5, "aaaaaa"), (3, 4, "aaaaaaaa"), (4, 3, "aaaaaaaaa"), (5, 3, "aaaaaAAAA"), (6, 3, "aaaA"), (7, 3, "aaaA"), (8, 3, "aaaA"), (9, 3, "aaaA"),
             (10, 4, "aaaAAA")]
HELM_BACK = p.HELM[:3] + [(5, 4, "mmmmmmmm"), (6, 4, "mmmmmmmm"), (7, 4, "MMMMMMMM")]
HELM_SIDE = p.HELM[:3] + [(5, 4, "mmmmMMMM"), (6, 4, "mmM"), (7, 4, "MMM")]
KERCHIEF_BACK = CROWN + [(5, 4, "aaaaaaaa"), (6, 3, "aaaaaaaaaa"), (7, 3, "aAaaaaaaAa"), (8, 6, "aaaa"), (9, 7, "AA")]
KERCHIEF_SIDE = CROWN + [(5, 4, "aaaaaAhh"), (6, 3, "aaaA"), (7, 2, "aaA"), (8, 2, "A")]
SHAWL_BACK = [(10, 4, "aaaaaaaa"), (11, 3, "aaaaaaaaaa"), (12, 4, "AaaaaaaA"), (13, 6, "aAAa")]
SHAWL_SIDE = [(10, 5, "aaaaaa"), (11, 4, "aaaaaaa"), (12, 4, "AaaAaA")]


def ahead(part): return [(r, 13, s) for r, _, s in part]


# part: (behind, from the side). None: not to be seen. A tuple has one for
# each of the three frames.
VIEWS = [
    (p.FACE, None, SIDE_FACE), (p.OLD_FACE, None, SIDE_OLD),
    (p.SHORT, BACK_HAIR, SIDE_HAIR), (p.PARTED, BACK_HAIR, SIDE_HAIR), (p.FRINGE, BACK_HAIR, SIDE_HAIR),
    (p.SPIKY, SPIKES + BACK_HAIR, SPIKES + SIDE_HAIR), (p.CURLY, BACK_CURLY, SIDE_CURLY),
    (p.CURLY[3:], below(BACK_CURLY, 5), below(SIDE_CURLY, 5)),   # under a cap
    (p.LONG, BACK_LONG, SIDE_LONG), (p.BOB, BACK_BOB, SIDE_BOB), (p.BUN, BUN + BACK_HAIR, BUN + SIDE_HAIR),
    (p.TAIL, BACK_HAIR + mirrored(p.TAIL[3:]), SIDE_HAIR + p.TAIL[4:]), (p.TAIL[4:], mirrored(p.TAIL[4:]), p.TAIL[4:]),
    (p.BRAIDS, BACK_BRAIDS, SIDE_HAIR + SIDE_BRAID), (p.BALD, BACK_BALD, SIDE_BALD),
    (p.STUBBLE, None, [(9, 8, "hhhh")]), (p.BEARD, None, SIDE_BEARD), (p.LONG_BEARD, None, SIDE_LONG_BEARD),
    (p.LONG_BEARD[:4], None, rows(SIDE_LONG_BEARD, 11)), (p.MOUSTACHE, None, [(8, 11, "h"), (9, 10, "hh")]),
    (p.CAP, CROWN + [(5, 4, "AAAAAAAA")], CROWN + [(5, 4, "aaaaAAAAAA")]), (p.WIDE, p.WIDE, p.WIDE), (p.KNIT, p.KNIT, p.KNIT),
    (p.HOOD, HOOD_BACK, HOOD_SIDE), (p.HELM, HELM_BACK, HELM_SIDE), (p.MINER, MINER_BACK, MINER_BACK + [(3, 11, "Y"), (4, 11, "YY")]),
    (p.BAND, BAND_BACK, BAND_SIDE), (p.KERCHIEF, KERCHIEF_BACK, KERCHIEF_SIDE),
    (p.CAPTAIN, [(2, 4, "aaaaaaaa"), (3, 4, "aaaaaaaa"), (4, 4, "mmmmmmmm")],
     [(2, 4, "aaaaaaaa"), (3, 4, "aaaaaaaY"), (4, 4, "mmmmmmmm"), (5, 7, "######")]),
    (p.SCARF, mirrored(p.SCARF), SCARF_SIDE), (p.GLASSES, None, [(7, 8, "MM"), (8, 9, "M"), (7, 11, "M"), (8, 11, "M")]), (p.PATCH, [(5, 4, "########")], None),
    (p.QUIVER, QUIVER_BACK, QUIVER_SIDE), (p.STAFF, mirrored(p.STAFF), ahead(p.STAFF)), (p.SPEAR, mirrored(p.SPEAR), ahead(p.SPEAR)),
    (p.LANTERN, mirrored(p.LANTERN), p.LANTERN), (p.HAMMER, mirrored(p.HAMMER), [(9, 11, "mmm"), (10, 11, "MMM"), (11, 12, "w"), (14, 12, "w")]),
    (p.BOOK, None, [(10, 10, "aaa"), (11, 10, "AAA")]), (p.SASH, mirrored(p.SASH), [(10, 5, "aa"), (11, 7, "aa"), (12, 9, "aa")]),
    (p.SHAWL, SHAWL_BACK, SHAWL_SIDE),
    (p.CROWN, p.CROWN, p.CROWN), (p.SASH[:1], None, None), ([(10, 5, "aaaaa")], [(10, 5, "aaaaaa")], [(10, 6, "aaaaa")]),   # a neckerchief
]
CARRIED = [p.STAFF, p.SPEAR, p.LANTERN, p.HAMMER, p.BOOK]


def views(name, part):
    for front, back, side in VIEWS:
        if part == front:
            return back or [], side or []
        if part == p.down(front, 2):   # a child's
            return p.down(back or [], 2), p.down(side or [], 2)
    raise KeyError(f"{name}: no views of {part}")


def frames(name, parts, colours):
    """The nine tiles of a person, by facing."""
    _, back, side, moves = next(b for b in BODIES if b[0] == parts[0])
    on_back, on_side = zip(*(views(name, x) for x in parts[1:]))
    carries = any(x in CARRIED for x in parts)
    def of(some, k): return [x[k] if isinstance(x, tuple) else x for x in some]
    out = [parts]
    # Arms go with the legs, but not one that carries something.
    hands = [p.HANDS] + [p.HANDS if carries else h for h in HANDS[1:]]
    arm = [CARRYING] * 3 if carries else SIDE_ARM
    if moves == "legs":
        out += [[LEGS[k], hands[k], upper(parts[0])] + parts[1:] for k in (1, 2)]
        out += [[LEGS[k] or p.LEGS, hands[k], back] + of(on_back, k) for k in range(3)]
        out += [[SIDE_LEGS[k], side] + of(on_side, k) + [arm[k]] for k in range(3)]
    elif moves == "hem":
        hem = [[x] if x else [] for x in LONG_STEP]
        out += [[hands[k], [l for l in parts[0] if l not in p.HANDS]] + hem[k] + parts[1:] for k in (1, 2)]
        out += [[hands[k], back] + hem[k] + of(on_back, k) for k in range(3)]
        out += [[side] + ([LONG_SIDE[k]] if k else []) + of(on_side, k) + [arm[k]] for k in range(3)]
    else:
        out += [[rows(parts[0], 13), CHILD_STEP[k]] + parts[1:] for k in (1, 2)]
        out += [[rows(back, 13), CHILD_STEP[k] or below(back, 14)] + of(on_back, k) for k in range(3)]
        out += [[rows(side, 13), CHILD_SIDE[k] or below(side, 14)] + of(on_side, k) for k in range(3)]
    return [p.person(x, **colours) for x in out]


def main(out, tsj):
    columns = 3 * len(FACINGS)
    sheet = Image.new("RGBA", (16 * columns, 16 * len(p.PEOPLE)), (0, 0, 0, 0))
    tiles = []
    for y, (name, parts, colours) in enumerate(p.PEOPLE):
        for x, im in enumerate(frames(name, parts, colours)):
            sheet.paste(im, (16 * x, 16 * y))
            tiles.append({"id": y * columns + x, "properties": [
                {"name": "name", "type": "string", "value": f"{name} {FACINGS[x // 3]} {x % 3}"}]})
    sheet.save(out)
    with open(tsj, "w") as f:
        f.write(json.dumps({
            "type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "walk",
            "tilewidth": 16, "tileheight": 16, "tilecount": columns * len(p.PEOPLE), "columns": columns,
            "image": "../tiles/walk.png", "imagewidth": sheet.width, "imageheight": sheet.height, "margin": 0, "spacing": 0,
            "tiles": tiles}, indent=1) + "\n")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    main(*sys.argv[1:])
