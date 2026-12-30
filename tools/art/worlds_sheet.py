"""Draws assets/tiles/worlds.png, the project's own tiles (CC0), and writes
its tileset assets/tilesets/worlds.tsj:
    python3 tools/art/worlds_sheet.py assets/tiles/tinybattle.png assets/tiles/worlds.png assets/tilesets/worlds.tsj
    python3 tools/art/worlds_sheet.py --free     # lists the free slots
Every tile is declared once, in the TILES table at the end: its slot (the
tile index, 16 to a row), its name (the "name" property the maps and the
game look it up by; None for a tile that is only drawn, or is part of
another), the function that draws it (16x16), its other properties and its
animation. Two tiles in one slot, or two tiles with one name, stop the
script before it writes anything; adding a tile is adding one entry (take a
slot from --free). The tileset lists the tiles in the table's order.
Rows, roughly:
  0 (0-11): bicycle, scooter, lamp post, "bus stop", the bus seen from above.
  1, 2 (16-47): "rail <mask>" and "pier <mask>", by which sides they connect
    to (N=1, E=2, S=4, W=8); rails are transparent round the track (deco
    layer; a rail over a path is a level crossing), the pier covers the water.
  3 (48-63): the train outside and inside, the ferry outside.
  4 (64-79): the railway fence, "fence <mask>" (deco layer).
  5 (80-86): "ballast", the taxi.
  6, 7 (96-126): the ferry's deck, railing, hull and wheelhouse roof.
  8-10 (128-175): the airliner (3x3 tiles each way), the airport, puzzle
    pieces (levers, plates, blocks, doors, a cellar hatch), the carrier's cart.
  11 (176-187): the wild: campfire, ruins, cave water, tent, cave beasts.
  12-14 (188-214, 220-223): the drowned archive under Draymoor, the 2x2
    sea-ward, the signs over a city's doors.
  14 (224-236): the coast: sand, rock pools, the sea, the Tidecallers.
  15 (240-255): fog, lamps, a lighthouse's beacon, mirrors, light-stones, the
    flame hearth; 13 (215-218) the fog's creatures.
Vehicles two tiles long are named "<vehicle> front|back e|s|n" (west:
"e" mirrored). Deep water lives in water.png."""
import functools, json, math, random, sys
from PIL import Image, ImageDraw
import tmj
INK = (43, 29, 35, 255)
def bike(accent, deck=False):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    # wheels (outlined rings) at the bottom of the tile
    for cx in (4, 12):
        d.ellipse((cx-3, 9, cx+3, 15), outline=INK, fill=(0,0,0,0), width=1)
        d.point((cx, 12), fill=INK)
    if deck:   # scooter: low deck and a tall stem
        d.line((4, 12, 12, 12), fill=INK, width=2)
        d.line((12, 12, 12, 4), fill=accent, width=2)
        d.line((10, 4, 14, 4), fill=INK, width=1)
    else:      # bicycle: diamond frame, saddle and handlebar
        d.line((4, 12, 8, 8), fill=accent, width=1)
        d.line((8, 8, 12, 12), fill=accent, width=1)
        d.line((8, 8, 11, 8), fill=accent, width=1)
        d.line((11, 8, 12, 12), fill=accent, width=1)
        d.line((8, 8, 7, 6), fill=INK, width=1)
        d.line((6, 6, 9, 6), fill=INK, width=1)
        d.line((11, 8, 12, 5), fill=INK, width=1)
        d.line((12, 5, 14, 5), fill=INK, width=1)
    return t

# Lamp post, two tiles high, in the Kenney style: dark outline, flat colours.
IRON, IRON_HI = (74, 72, 92, 255), (112, 110, 132, 255)
GLASS, GLASS_HI = (255, 206, 92, 255), (255, 244, 184, 255)
def rect(d, x0, y0, x1, y1, c):
    d.rectangle((x0, y0, x1, y1), fill=c)
def lamp():
    # post (bottom tile): pole with a wide foot
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    rect(d, 6, 0, 9, 15, INK)
    rect(d, 7, 0, 8, 12, IRON)
    rect(d, 7, 0, 7, 12, IRON_HI)
    rect(d, 4, 11, 11, 15, INK)
    rect(d, 5, 12, 10, 14, IRON)
    rect(d, 5, 12, 10, 12, IRON_HI)
    return t
def lantern():
    # lantern (top tile): roof, glass, and the pole below it
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    rect(d, 6, 13, 9, 15, INK)
    rect(d, 7, 13, 8, 15, IRON)
    rect(d, 7, 0, 8, 1, INK)            # finial
    rect(d, 5, 2, 10, 2, INK)           # roof
    rect(d, 3, 3, 12, 5, INK)
    rect(d, 5, 3, 10, 4, IRON)
    rect(d, 4, 5, 11, 13, INK)          # body
    rect(d, 5, 6, 10, 11, GLASS)
    rect(d, 6, 7, 7, 9, GLASS_HI)
    rect(d, 5, 12, 10, 12, IRON)
    return t
N, E, S, W = 1, 2, 4, 8
SLEEPER, SLEEPER_HI = (120, 78, 46, 255), (156, 104, 62, 255)
STEEL, STEEL_HI = (150, 152, 168, 255), (214, 216, 228, 255)

def put(img, x, y, c):
    if 0 <= x < 16 and 0 <= y < 16:
        img.putpixel((x, y), c)

def rail_tile(mask):
    """Draws a 16x16 rail tile: a 'track space' where the two rails sit 4 and
    11 pixels from the left of a vertical track, with sleepers every 4 px."""
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    def vertical(y0, y1):  # sleepers and rails of a vertical track, rows y0..y1
        for y in range(y0, y1 + 1):
            if y % 4 in (1, 2):
                for x in range(2, 14):
                    put(t, x, y, INK if x in (2, 13) or y % 4 == 2 else SLEEPER_HI if y % 4 == 1 else SLEEPER)
        for y in range(y0, y1 + 1):
            for rx in (4, 11):
                put(t, rx - 1, y, INK); put(t, rx, y, STEEL_HI); put(t, rx + 1, y, INK)
    def rot(img, k):  # rotate by k*90 degrees counter-clockwise
        return img.rotate(90 * k)
    arms = [m for m in (N, E, S, W) if mask & m]
    n_s, e_w = bool(mask & N) and bool(mask & S), bool(mask & E) and bool(mask & W)
    if len(arms) == 2 and not n_s and not e_w:
        # A curve: arcs round the corner between the two sides.
        cx = 16 if mask & E else 0
        cy = 0 if mask & N else 16
        for y in range(16):
            for x in range(16):
                dx, dy = x + 0.5 - cx, y + 0.5 - cy
                r = math.hypot(dx, dy)
                ang = math.degrees(math.atan2(abs(dy), abs(dx)))  # 0..90
                if 1.5 <= r <= 14.5 and any(abs(ang - a) < 5.5 for a in (11, 34, 56, 79)):
                    put(t, x, y, SLEEPER)
        for y in range(16):
            for x in range(16):
                dx, dy = x + 0.5 - cx, y + 0.5 - cy
                r = math.hypot(dx, dy)
                for rr in (4.5, 11.5):
                    if abs(r - rr) < 0.5:
                        put(t, x, y, STEEL_HI)
                    elif abs(r - rr) < 1.5:
                        put(t, x, y, INK)
        return t
    if len(arms) == 3:
        # A junction: the straight line, and curves from the third side
        # to both ends of it (a turnout either way).
        through = N | S if n_s else E | W
        arm = mask & ~through
        t = rail_tile(through)
        ends = (N, S) if through == N | S else (E, W)
        for end in ends:
            t.alpha_composite(rail_tile(arm | end))
        return t
    if len(arms) == 4:
        # A diamond crossing: sleepers both ways, the rails of each line
        # broken where the other's cross them (dark flangeways).
        t = rail_tile(N | S)
        t.alpha_composite(rail_tile(E | W))
        d = ImageDraw.Draw(t)
        d.rectangle((2, 2, 13, 13), fill=INK)          # the crossing plate
        d.rectangle((3, 3, 12, 12), fill=(70, 62, 60, 255))
        for k in (4, 11):                               # east-west rails run through
            d.line((0, k, 15, k), fill=STEEL_HI)
        for x in (4, 11):                               # north-south rails, broken
            for y in range(16):
                near = any(abs(y - k) == 1 for k in (4, 11))
                if near:
                    put(t, x, y, INK)                   # the flangeways
                elif y not in (4, 11):
                    put(t, x, y, STEEL_HI)
        return t
    # Straight pieces and arms from the centre.
    def piece(full, half):  # a vertical track: full height, or the top half
        p = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
        nonlocal t
        keep = t
        t = p
        if full:
            vertical(0, 15)
        elif half:
            vertical(0, 8)
        t = keep
        return p
    layers = []
    if n_s:
        layers.append(piece(True, False))
    else:
        if mask & N: layers.append(piece(False, True))
        if mask & S: layers.append(rot(piece(False, True), 2))
    if e_w:
        layers.append(rot(piece(True, False), 1))
    else:
        if mask & E: layers.append(rot(piece(False, True), 3))
        if mask & W: layers.append(rot(piece(False, True), 1))
    if not layers:
        layers.append(rot(piece(True, False), 1))  # a lone piece: lying east-west
    for l in layers:
        t.alpha_composite(l)
    if len(arms) == 1:  # buffer stop at the open end
        bump = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
        d = ImageDraw.Draw(bump)
        d.rectangle((2, 7, 13, 11), fill=INK)
        d.rectangle((3, 8, 12, 9), fill=(200, 60, 50, 255))
        k = {N: 0, W: 1, S: 2, E: 3}[arms[0]]
        t.alpha_composite(bump.rotate(90 * k))
    return t

PLANK, PLANK_HI, PLANK_DARK = (176, 122, 72, 255), (204, 150, 92, 255), (130, 84, 50, 255)

def pier_tile(mask):
    t = Image.new("RGBA", (16, 16), PLANK)
    across = not (mask & (E | W)) or (mask & (N | S))  # boards run east-west on a north-south pier
    for i in range(16):
        for j in range(16):
            seam = (j % 4 == 3) if across else (i % 4 == 3)
            hi = (j % 4 == 0) if across else (i % 4 == 0)
            if seam:
                t.putpixel((i, j), PLANK_DARK)
            elif hi:
                t.putpixel((i, j), PLANK_HI)
    d = ImageDraw.Draw(t)
    # Outline and shadow on the open sides, posts at their ends.
    if not mask & N: d.rectangle((0, 0, 15, 0), fill=INK)
    if not mask & S: d.rectangle((0, 14, 15, 15), fill=INK); d.rectangle((0, 14, 15, 14), fill=PLANK_DARK)
    if not mask & W: d.rectangle((0, 0, 0, 15), fill=INK)
    if not mask & E: d.rectangle((15, 0, 15, 15), fill=INK)
    for x, y, side in ((1, 13, S | W), (13, 13, S | E)):
        if not mask & S and (not mask & (side & (E | W))):
            d.rectangle((x, y, x + 1, y + 2), fill=INK)
    return t
# --- trains ---------------------------------------------------------------
ROOF, ROOF_HI, ROOF_DARK = (196, 72, 56, 255), (230, 110, 84, 255), (150, 50, 44, 255)
LOCO, LOCO_HI = (58, 96, 140, 255), (92, 136, 186, 255)
GLASS_T = (150, 210, 236, 255)

def car_h(loco=False):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    body, hi = (LOCO, LOCO_HI) if loco else (ROOF, ROOF_HI)
    right = 14 if loco else 15
    d.rectangle((0, 2, right, 13), fill=INK)
    d.rectangle((1, 3, right - 1, 12), fill=body)
    d.rectangle((1, 3, right - 1, 4), fill=hi)
    if loco:  # rounded nose and cab windows at the front (east)
        d.rectangle((right, 4, 15, 11), fill=INK)
        d.rectangle((right - 3, 5, right - 1, 10), fill=GLASS_T)
        d.rectangle((3, 6, 8, 9), fill=(40, 40, 52, 255))  # engine grille
    else:
        for x in (3, 7, 11):  # roof vents
            d.rectangle((x, 7, x + 1, 8), fill=ROOF_DARK)
        d.rectangle((0, 6, 0, 9), fill=(0, 0, 0, 0))  # coupling gaps
        d.rectangle((15, 6, 15, 9), fill=(0, 0, 0, 0))
    return t

FLOOR, FLOOR_HI = (164, 132, 100, 255), (184, 152, 116, 255)
WALL, WALL_HI = (112, 82, 76, 255), (140, 104, 94, 255)
SEAT, SEAT_HI = (64, 92, 150, 255), (96, 128, 186, 255)
def floor():
    t = Image.new("RGBA", (16, 16), FLOOR)
    for y in range(0, 16, 4):
        ImageDraw.Draw(t).line((0, y, 15, y), fill=FLOOR_HI)
    return t
def wall():
    t = Image.new("RGBA", (16, 16), WALL)
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 2), fill=WALL_HI)
    d.rectangle((0, 14, 15, 15), fill=INK)
    return t
def window():
    t = wall()
    d = ImageDraw.Draw(t)
    d.rectangle((1, 3, 14, 12), fill=INK)
    d.rectangle((2, 4, 13, 11), fill=(0, 0, 0, 0))  # the glass: the world shows here
    return t
def seat():
    t = floor()
    d = ImageDraw.Draw(t)
    d.rectangle((2, 2, 13, 13), fill=INK)
    d.rectangle((3, 3, 12, 12), fill=SEAT)
    d.rectangle((3, 3, 12, 5), fill=SEAT_HI)
    return t
def train_door():
    t = Image.new("RGBA", (16, 16), (150, 152, 168, 255))
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 15), outline=INK)
    d.line((7, 1, 7, 14), fill=INK)
    d.rectangle((3, 3, 5, 9), fill=GLASS_T)
    d.rectangle((9, 3, 11, 9), fill=GLASS_T)
    return t
# --- buses ------------------------------------------------------------------
def stop_post():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    rect(d, 7, 0, 8, 15, INK)
    rect(d, 7, 0, 7, 13, IRON_HI)
    rect(d, 5, 13, 10, 15, INK)
    rect(d, 6, 14, 9, 14, IRON)
    # timetable panel on the post
    rect(d, 4, 4, 11, 10, INK)
    rect(d, 5, 5, 10, 9, (240, 240, 232, 255))
    for y in (6, 8):
        rect(d, 6, y, 9, y, (120, 120, 132, 255))
    return t
def stop_sign():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    rect(d, 7, 9, 8, 15, INK)
    rect(d, 7, 9, 7, 15, IRON_HI)
    d.ellipse((2, 0, 13, 11), fill=INK)
    d.ellipse((3, 1, 12, 10), fill=(244, 196, 48, 255))
    d.ellipse((5, 3, 10, 8), fill=(46, 120, 74, 255))
    rect(d, 6, 5, 9, 6, (244, 196, 48, 255))  # a little "H"
    rect(d, 6, 4, 6, 7, (244, 196, 48, 255))
    rect(d, 9, 4, 9, 7, (244, 196, 48, 255))
    return t
def cart_post():
    """The cart stop: a stout wooden post with the timetable on it."""
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    rect(d, 6, 0, 9, 15, INK)
    rect(d, 7, 0, 8, 14, WAGON)
    rect(d, 7, 0, 7, 14, WAGON_HI)
    rect(d, 4, 13, 11, 15, INK)
    rect(d, 5, 14, 10, 14, WAGON_SH)
    rect(d, 3, 3, 12, 10, INK)
    rect(d, 4, 4, 11, 9, CANVAS)
    for y in (5, 7):
        rect(d, 5, y, 10, y, CANVAS_SH)
    return t
def cart_wheel():
    """The wagon wheel on top of it."""
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.ellipse((0, 0, 15, 15), fill=INK)
    d.ellipse((1, 1, 14, 14), fill=(232, 170, 70, 255))
    d.ellipse((3, 3, 12, 12), fill=INK)
    spoke = (244, 206, 120, 255)
    for x, y, x1, y1 in ((7, 3, 8, 12), (3, 7, 12, 8)):
        rect(d, x, y, x1, y1, spoke)
    for a, b in ((4, 5), (10, 11)):
        for c, e in ((4, 5), (10, 11)):
            rect(d, a, c, b, e, spoke)
    rect(d, 6, 6, 9, 9, INK)
    rect(d, 7, 7, 8, 8, (196, 72, 40, 255))
    return t
BUS, BUS_HI, BUS_SH = (52, 140, 92, 255), (92, 180, 128, 255), (34, 100, 64, 255)
BUS_ROOF = (226, 230, 222, 255)
def bus_e():
    """The bus heading east, 32x16: back tile, front tile."""
    t = Image.new("RGBA", (32, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((0, 2, 31, 13), radius=3, fill=INK)
    d.rounded_rectangle((1, 3, 30, 12), radius=2, fill=BUS)
    d.line((2, 3, 29, 3), fill=BUS_HI)
    d.line((2, 12, 29, 12), fill=BUS_SH)
    d.rectangle((3, 4, 25, 11), fill=BUS_ROOF)            # the roof
    d.rectangle((3, 4, 25, 4), fill=(250, 250, 246, 255))
    for x in (8, 14, 20):                                 # roof hatches
        d.rectangle((x, 6, x + 2, 9), fill=(176, 182, 176, 255))
    d.rectangle((4, 6, 6, 9), fill=(120, 126, 120, 255))  # the air-con at the back
    d.rectangle((27, 4, 29, 11), fill=GLASS_T)            # the windscreen
    d.line((28, 5, 28, 10), fill=(200, 236, 248, 255))
    d.point((30, 4), fill=(255, 236, 150, 255))           # headlights
    d.point((30, 11), fill=(255, 236, 150, 255))
    return t

TAXI, TAXI_HI, TAXI_SH = (244, 196, 48, 255), (255, 226, 120, 255), (200, 150, 30, 255)
def taxi_e():
    """The taxi heading east, 32x16: back tile, front tile."""
    t = Image.new("RGBA", (32, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((3, 3, 29, 12), radius=4, fill=INK)
    d.rounded_rectangle((4, 4, 28, 11), radius=3, fill=TAXI)
    d.line((6, 4, 26, 4), fill=TAXI_HI)
    d.line((6, 11, 26, 11), fill=TAXI_SH)
    d.rectangle((19, 5, 22, 10), fill=GLASS_T)          # windscreen
    d.rectangle((8, 5, 10, 10), fill=GLASS_T)           # rear window
    d.rectangle((11, 5, 18, 10), fill=TAXI_HI)          # the roof
    d.rectangle((13, 6, 16, 9), fill=INK)               # the roof sign
    for k, (x, y) in enumerate(((14, 7), (15, 8), (13, 6), (16, 9))):
        d.point((x, y), fill=(250, 250, 246, 255))
    d.point((28, 5), fill=(255, 246, 200, 255))          # headlights
    d.point((28, 10), fill=(255, 246, 200, 255))
    d.point((4, 5), fill=(220, 60, 50, 255))             # tail lights
    d.point((4, 10), fill=(220, 60, 50, 255))
    return t
HEADINGS = ("e", "s", "n")
def two_long(draw, k):
    """Tile k of a vehicle two tiles long, from draw(): the vehicle heading
    east, 32x16, back tile then front tile. k = 2*heading + (0: the front,
    1: the back), headings east, south, north (west: east mirrored)."""
    img = draw()
    heading, back = divmod(k, 2)
    if heading == 0:
        return img.crop((0, 0, 16, 16) if back else (16, 0, 32, 16))
    if heading == 1:   # heading south: back on top
        img = img.rotate(-90, expand=True)
        return img.crop((0, 0, 16, 16) if back else (0, 16, 16, 32))
    img = img.rotate(90, expand=True)   # heading north: front on top
    return img.crop((0, 16, 16, 32) if back else (0, 0, 16, 16))
# --- the ferry ---------------------------------------------------------------
HULL, HULL_SH = (236, 238, 242, 255), (196, 200, 210, 255)
STRIPE = (58, 96, 140, 255)
CABIN, CABIN_HI = (210, 214, 224, 255), (244, 246, 250, 255)
FUNNEL = (196, 72, 56, 255)
def ferry_e():
    """The ferry heading east, 32x16: stern tile, bow tile."""
    t = Image.new("RGBA", (32, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    hull = [(1, 2), (24, 2), (31, 8), (24, 13), (1, 13), (0, 12), (0, 3)]
    d.polygon(hull, fill=INK)
    d.polygon([(2, 3), (24, 3), (29, 8), (24, 12), (2, 12), (1, 11), (1, 4)], fill=HULL)
    d.line((2, 3, 24, 3), fill=STRIPE)
    d.line((2, 12, 24, 12), fill=HULL_SH)
    d.line((24, 3, 29, 8), fill=STRIPE)
    d.rectangle((3, 5, 25, 10), fill=PLANK)     # the deck
    for x in range(3, 26, 3):
        d.line((x, 5, x, 10), fill=PLANK_DARK)
    d.rectangle((5, 4, 16, 11), fill=INK)        # the cabin roof
    d.rectangle((6, 5, 15, 10), fill=CABIN)
    d.rectangle((6, 5, 15, 6), fill=CABIN_HI)
    d.rectangle((9, 7, 11, 9), fill=INK)         # the funnel
    d.rectangle((10, 8, 10, 8), fill=FUNNEL)
    d.point((27, 8), fill=INK)                   # a bollard on the bow
    return t

DECK, DECK_HI, DECK_DARK = (196, 150, 98, 255), (220, 176, 120, 255), (150, 106, 64, 255)
RAIL, RAIL_HI = (236, 238, 242, 255), (255, 255, 255, 255)
def deck():
    t = Image.new("RGBA", (16, 16), DECK)
    d = ImageDraw.Draw(t)
    for y in range(0, 16, 4):
        d.line((0, y + 3, 15, y + 3), fill=DECK_DARK)
        d.line((0, y, 15, y), fill=DECK_HI)
    for y, x in ((0, 5), (4, 12), (8, 2), (12, 9)):  # board ends
        d.line((x, y, x, y + 2), fill=DECK_DARK)
    return t
def bench():
    t = deck()
    d = ImageDraw.Draw(t)
    d.rectangle((1, 3, 14, 12), fill=INK)
    d.rectangle((2, 4, 13, 11), fill=(132, 86, 52, 255))
    for y in (5, 8):
        d.line((2, y, 13, y), fill=(168, 114, 70, 255))
    d.line((2, 11, 13, 11), fill=(96, 62, 40, 255))
    return t
def gangway():
    t = deck()
    d = ImageDraw.Draw(t)
    d.rectangle((2, 0, 13, 15), fill=INK)
    d.rectangle((3, 0, 12, 15), fill=(150, 152, 168, 255))
    for y in range(1, 16, 3):
        d.line((3, y, 12, y), fill=(112, 114, 130, 255))
    d.rectangle((0, 13, 15, 15), fill=INK)          # the gate across it
    d.rectangle((1, 14, 14, 14), fill=(232, 192, 64, 255))
    return t
def rail(mask):
    """Railing at the deck's edge, on the sides in mask (N=1, E=2, S=4,
    W=8: the outer sides)."""
    t = deck()
    d = ImageDraw.Draw(t)
    def bar(x0, y0, x1, y1):
        d.rectangle((x0, y0, x1, y1), fill=INK)
        d.rectangle((x0 + 1, y0 + 1, x1 - 1, y1 - 1), fill=RAIL)
    if mask & N: bar(0, 0, 15, 3)
    if mask & S: bar(0, 12, 15, 15)
    if mask & W: bar(0, 0, 3, 15)
    if mask & E: bar(12, 0, 15, 15)
    # posts where the rails meet and at the middle
    for x, y, m in ((6, 0, N), (6, 12, S), (0, 6, W), (12, 6, E)):
        if mask & m:
            d.rectangle((x, y, x + 3, y + 3), fill=INK)
            d.rectangle((x + 1, y + 1, x + 2, y + 2), fill=RAIL_HI)
    return t
RAIL_MASKS = (N, E, S, W, N | W, N | E, S | W, S | E)
def masked_deck(inside):
    """Deck where inside(x, y), transparent (the sea) elsewhere, with the
    railing along the boundary."""
    base = deck()
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    for y in range(16):
        for x in range(16):
            if inside(x + 0.5, y + 0.5):
                t.putpixel((x, y), base.getpixel((x, y)))
    # Railing: cells inside, within 3 px of an outside cell.
    def near_out(x, y, r):
        for dy in range(-r, r + 1):
            for dx in range(-r, r + 1):
                X, Y = x + dx, y + dy
                if 0 <= X < 16 and 0 <= Y < 16 and not inside(X + 0.5, Y + 0.5):
                    return True
        return False
    out = t.copy()
    for y in range(16):
        for x in range(16):
            if t.getpixel((x, y))[3] == 0:
                continue
            if near_out(x, y, 1):
                out.putpixel((x, y), INK)
            elif near_out(x, y, 3):
                out.putpixel((x, y), RAIL)
            elif near_out(x, y, 4):
                out.putpixel((x, y), INK)
    return out
HULLS = {   # where the deck is, in a hull tile
    "ne": lambda x, y: y >= x,                                  # below the falling diagonal
    "se": lambda x, y: y <= 16 - x,                             # above the rising diagonal
    "e": lambda x, y: y >= x and y <= 16 - x,                   # the tip
    "nw": lambda x, y: (x - 16) ** 2 + (y - 16) ** 2 <= 256,    # rounded corner
    "sw": lambda x, y: (x - 16) ** 2 + y ** 2 <= 256,
}
ROOFC, ROOF_HI2, ROOF_SH = (178, 188, 206, 255), (214, 222, 236, 255), (140, 150, 170, 255)
def roof(mask):
    t = Image.new("RGBA", (16, 16), ROOFC)
    d = ImageDraw.Draw(t)
    for y in range(1, 16, 4):
        d.line((0, y, 15, y), fill=ROOF_SH)
    if mask & N: d.rectangle((0, 0, 15, 1), fill=INK); d.line((0, 2, 15, 2), fill=ROOF_HI2)
    if mask & S: d.rectangle((0, 13, 15, 15), fill=INK); d.line((0, 12, 15, 12), fill=ROOF_SH)
    if mask & W: d.rectangle((0, 0, 1, 15), fill=INK)
    if mask & E: d.rectangle((14, 0, 15, 15), fill=INK)
    return t
ROOF_MASKS = (N | W, N, N | E, W, 0, E, S | W, S, S | E)
def funnel():
    t = roof(0)
    d = ImageDraw.Draw(t)
    d.ellipse((2, 2, 13, 13), fill=INK)
    d.ellipse((3, 3, 12, 12), fill=FUNNEL)
    d.ellipse((5, 5, 10, 10), fill=INK)
    d.ellipse((4, 3, 8, 6), fill=(230, 110, 84, 255))
    return t
# --- aircraft and airports ---------------------------------------------------
FUSE, FUSE_SH = (240, 242, 246, 255), (196, 200, 212, 255)
LIVERY = (44, 88, 160, 255)
WING, WING_SH = (206, 210, 220, 255), (164, 170, 184, 255)
def plane_e():
    t = Image.new("RGBA", (48, 48), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    # wings, swept back, and the tailplane
    for sgn in (1, -1):
        def m(pts): return [(x, 24 + sgn * (y - 24)) for x, y in pts]
        d.polygon(m([(31, 21), (22, 21), (11, 2), (16, 2)]), fill=INK)
        d.polygon(m([(29, 21), (23, 21), (13, 4), (16, 4)]), fill=WING)
        d.line(m([(23, 20), (13, 4)]), fill=WING_SH)
        ey = 11 if sgn == 1 else 35
        d.rectangle((21, ey, 25, ey + 2), fill=INK)  # engines
        d.polygon(m([(11, 21), (5, 21), (1, 12), (4, 12)]), fill=INK)
        d.polygon(m([(10, 21), (6, 21), (3, 14), (4, 14)]), fill=WING)
    d.rounded_rectangle((0, 20, 47, 27), radius=4, fill=INK)
    d.rounded_rectangle((1, 21, 46, 26), radius=3, fill=FUSE)
    d.line((3, 26, 44, 26), fill=FUSE_SH)
    d.line((3, 25, 42, 25), fill=LIVERY)
    for x in range(8, 40, 3):
        d.point((x, 22), fill=(90, 110, 140, 255))  # windows
    d.rectangle((41, 22, 43, 24), fill=(40, 52, 70, 255))  # the cockpit
    d.rectangle((1, 23, 9, 24), fill=LIVERY)  # the fin, seen from above
    return t
def plane(k, i):
    """Tile i (row*3 + column) of the airliner heading east, south or north (k)."""
    img = plane_e().rotate((0, -90, 90)[k])
    r, c = divmod(i, 3)
    return img.crop((16 * c, 16 * r, 16 * c + 16, 16 * r + 16))
# The departures board: a post, and a dark board with amber lines above.
def departures_post():
    post = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    dp = ImageDraw.Draw(post)
    dp.rectangle((6, 0, 9, 15), fill=INK); dp.rectangle((7, 0, 8, 13), fill=IRON); dp.rectangle((4, 13, 11, 15), fill=INK)
    return post
def departures_board():
    board = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    db = ImageDraw.Draw(board)
    db.rectangle((0, 2, 15, 13), fill=INK); db.rectangle((1, 3, 14, 12), fill=(30, 34, 44, 255))
    for y in (5, 8, 11):
        db.line((3, y, 12, y), fill=(255, 186, 60, 255))
    db.rectangle((6, 14, 9, 15), fill=INK)
    return board
ASPH = (70, 72, 82, 255)
def asphalt():
    t = Image.new("RGBA", (16, 16), ASPH)
    rr = random.Random(11)
    for _ in range(24):
        t.putpixel((rr.randrange(16), rr.randrange(16)), (82, 84, 96, 255))
    return t
def runway_mark():
    mark = asphalt(); ImageDraw.Draw(mark).rectangle((0, 7, 15, 8), fill=(240, 240, 236, 255))
    return mark
def runway_edge(south):
    edge_n = asphalt(); de = ImageDraw.Draw(edge_n)
    de.rectangle((0, 1, 15, 2), fill=(240, 240, 236, 255)); de.rectangle((7, 0, 8, 0), fill=(255, 220, 90, 255))
    return edge_n.transpose(Image.FLIP_TOP_BOTTOM) if south else edge_n
def apron():
    apron = Image.new("RGBA", (16, 16), (178, 178, 172, 255))
    da = ImageDraw.Draw(apron)
    da.line((0, 15, 15, 15), fill=(150, 150, 146, 255)); da.line((15, 0, 15, 15), fill=(150, 150, 146, 255))
    return apron
# --- puzzle pieces -------------------------------------------------------------
WOOD, WOOD_HI, WOOD_SH = (150, 98, 56, 255), (186, 128, 76, 255), (108, 68, 40, 255)
SLAB, SLAB_HI, SLAB_SH = (128, 128, 140, 255), (166, 166, 178, 255), (92, 92, 104, 255)
def lever(on):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((3, 9, 12, 14), fill=INK)           # the base
    d.rectangle((4, 10, 11, 13), fill=SLAB)
    d.line((4, 10, 11, 10), fill=SLAB_HI)
    x1 = 12 if on else 3                              # the handle, leaning
    d.line((7, 10, x1, 3), fill=INK, width=3)
    d.line((7, 10, x1, 3), fill=WOOD_HI if on else WOOD)
    d.ellipse((x1 - 2, 1, x1 + 2, 5), fill=INK)
    d.ellipse((x1 - 1, 2, x1 + 1, 4), fill=(220, 70, 50, 255) if on else (140, 60, 50, 255))
    return t
def plate(down):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((2, 3, 13, 13), fill=INK)
    d.rectangle((3, 4, 12, 12), fill=SLAB_SH if down else SLAB)
    if not down:
        d.line((3, 4, 12, 4), fill=SLAB_HI)
        d.line((3, 12, 12, 12), fill=SLAB_SH)
    d.rectangle((6, 7, 9, 9), fill=(80, 80, 92, 255) if down else SLAB_HI)
    return t
def block():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((1, 1, 14, 14), fill=INK)
    d.rectangle((2, 2, 13, 13), fill=WOOD)
    for y in (5, 9):
        d.line((2, y, 13, y), fill=WOOD_SH)
    d.line((2, 2, 13, 2), fill=WOOD_HI)
    d.line((2, 2, 13, 13), fill=WOOD_SH)               # the brace
    d.line((2, 13, 13, 2), fill=WOOD_SH)
    for x, y in ((3, 3), (12, 3), (3, 12), (12, 12)):  # nails
        d.point((x, y), fill=INK)
    return t
def door(open_):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 15), fill=INK)
    if open_:
        d.rectangle((2, 1, 13, 15), fill=(34, 28, 36, 255))   # the dark doorway
        d.rectangle((0, 0, 1, 15), fill=SLAB_SH)
        d.rectangle((14, 0, 15, 15), fill=SLAB_SH)
        return t
    d.rectangle((1, 1, 14, 15), fill=WOOD)
    for x in (5, 10):
        d.line((x, 1, x, 15), fill=WOOD_SH)
    for y in (4, 11):                                 # iron bands
        d.rectangle((1, y, 14, y + 1), fill=SLAB_SH)
    d.rectangle((11, 7, 12, 8), fill=(230, 200, 90, 255))  # the ring
    return t
def hatch():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((1, 2, 14, 14), fill=INK)
    d.rectangle((2, 3, 13, 13), fill=WOOD)
    for x in (5, 9):
        d.line((x, 3, x, 13), fill=WOOD_SH)
    d.line((2, 3, 13, 3), fill=WOOD_HI)
    d.rectangle((6, 7, 9, 8), fill=SLAB_SH)           # the handle
    return t
# --- railway fence and ballast ---------------------------------------------
POST, BAR, BAR_HI = (86, 84, 98, 255), (128, 128, 144, 255), (176, 178, 194, 255)
def fence(mask):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    def bar(x0, y0, x1, y1):
        d.rectangle((x0, y0, x1, y1), fill=INK)
        if x1 - x0 > y1 - y0:
            d.line((x0, y0 + 1, x1, y0 + 1), fill=BAR_HI)
        else:
            d.line((x0 + 1, y0, x0 + 1, y1), fill=BAR_HI)
    for y in (4, 9):  # two rails each way
        if mask & E: bar(8, y, 15, y + 2)
        if mask & W: bar(0, y, 7, y + 2)
    for x in (5, 9):
        if mask & N: bar(x, 0, x + 2, 7)
        if mask & S: bar(x, 8, x + 2, 15)
    d.rectangle((5, 3, 10, 13), fill=INK)   # the post
    d.rectangle((6, 4, 9, 12), fill=POST)
    d.rectangle((6, 4, 9, 5), fill=BAR)
    return t
def ballast():
    rnd = random.Random(7)
    t = Image.new("RGBA", (16, 16), (138, 128, 116, 255))
    for _ in range(70):
        x, y = rnd.randrange(16), rnd.randrange(16)
        t.putpixel((x, y), rnd.choice([(110, 102, 94, 255), (164, 154, 140, 255), (124, 114, 104, 255)]))
    return t
# --- the carrier's cart --------------------------------------------------------
HORSE, HORSE_SH, HORSE_HI = (150, 96, 58, 255), (112, 70, 42, 255), (182, 124, 80, 255)
MANE = (60, 40, 30, 255)
WAGON, WAGON_SH, WAGON_HI = (176, 128, 80, 255), (136, 94, 56, 255), (206, 160, 106, 255)
CANVAS, CANVAS_SH = (236, 226, 196, 255), (204, 190, 156, 255)
def cart_e():
    """The cart heading east, 32x16: the wagon (back tile), the horse (front
    tile), seen from above."""
    t = Image.new("RGBA", (32, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    # The wheels, showing at the wagon's sides.
    for x in (2, 10):
        d.rectangle((x, 1, x + 3, 14), fill=INK)
        d.rectangle((x + 1, 1, x + 2, 14), fill=(96, 76, 60, 255))
    # The wagon bed, its load under a canvas cover.
    d.rectangle((0, 3, 15, 12), fill=INK)
    d.rectangle((1, 4, 14, 11), fill=WAGON)
    d.line((1, 4, 14, 4), fill=WAGON_HI)
    d.line((1, 11, 14, 11), fill=WAGON_SH)
    d.rounded_rectangle((2, 5, 10, 10), radius=2, fill=CANVAS)
    d.line((3, 10, 9, 10), fill=CANVAS_SH)
    for x in (5, 8):
        d.line((x, 5, x, 10), fill=CANVAS_SH)
    d.rectangle((12, 5, 14, 10), fill=WAGON_SH)            # the driver's bench
    # The shafts, along the horse's flanks.
    d.line((15, 3, 25, 3), fill=INK)
    d.line((15, 12, 25, 12), fill=INK)
    # The horse from above: a broad back, the collar, neck and head.
    d.ellipse((15, 4, 27, 11), fill=INK)
    d.ellipse((16, 5, 26, 10), fill=HORSE)
    d.line((17, 6, 25, 6), fill=HORSE_HI)
    d.line((17, 9, 25, 9), fill=HORSE_SH)
    d.rectangle((23, 5, 24, 10), fill=MANE)                # the collar
    d.rectangle((25, 6, 31, 9), fill=INK)                  # neck and head
    d.rectangle((26, 7, 30, 8), fill=HORSE)
    d.line((26, 7, 28, 7), fill=MANE)                      # the mane
    d.point((31, 7), fill=HORSE_HI)                        # the muzzle
    d.point((31, 8), fill=HORSE_HI)
    d.line((14, 7, 15, 8), fill=MANE)                      # the tail
    return t

# --- the country: camps, ruins, the cave's lake, beasts -------------------------
EMBER, FLAME, FLAME_HI, ASH = (196, 72, 40, 255), (240, 136, 40, 255), (255, 216, 96, 255), (90, 84, 80, 255)
STONE, STONE_HI, STONE_SH = (150, 150, 162, 255), (190, 190, 200, 255), (104, 104, 118, 255)
def campfire(frame):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for a, b in (((2, 11), (13, 14)), ((3, 14), (12, 11))):   # two crossed logs
        d.line((a, b), fill=INK, width=3)
        d.line((a, b), fill=WOOD, width=1)
    for x, y in ((1, 12), (14, 12), (4, 15), (11, 15)):     # stones round it
        d.rectangle((x - 1, y - 1, x, y), fill=STONE_SH)
    sway = (0, 1)[frame]
    d.polygon(((5, 12), (8 + sway, 2 + frame), (11, 12)), fill=EMBER)   # the flames
    d.polygon(((6, 12), (8 - sway, 5), (10, 12)), fill=FLAME)
    d.polygon(((7, 12), (8 + sway, 8), (9, 12)), fill=FLAME_HI)
    return t
def rubble():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for x0, y0, x1, y1 in ((1, 8, 7, 14), (6, 5, 13, 12), (9, 10, 15, 15), (3, 3, 8, 8)):
        d.rectangle((x0, y0, x1, y1), fill=INK)
        d.rectangle((x0 + 1, y0 + 1, x1 - 1, y1 - 1), fill=STONE)
        d.line((x0 + 1, y0 + 1, x1 - 1, y0 + 1), fill=STONE_HI)
    return t
def column():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((3, 12, 12, 15), fill=INK)                 # the base
    d.rectangle((4, 13, 11, 14), fill=STONE_SH)
    d.polygon(((5, 12), (5, 3), (7, 1), (9, 4), (11, 2), (11, 12)), fill=INK)   # broken shaft
    d.polygon(((6, 12), (6, 4), (7, 3), (9, 5), (10, 4), (10, 12)), fill=STONE)
    d.line((7, 5, 7, 11), fill=STONE_HI)
    return t
def cave_water(frame):
    t = Image.new("RGBA", (16, 16), (24, 42, 68, 255))
    d = ImageDraw.Draw(t)
    for x, y in ((2, 4), (9, 10), (12, 3), (5, 13)):
        x = (x + frame) % 15
        d.line((x, y, x + 2, y), fill=(52, 82, 118, 255))
    return t
def tent():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.polygon(((1, 14), (8, 2), (15, 14)), fill=INK)
    d.polygon(((2, 13), (8, 4), (14, 13)), fill=CANVAS)
    d.polygon(((8, 4), (14, 13), (8, 13)), fill=CANVAS_SH)
    d.polygon(((6, 13), (8, 8), (10, 13)), fill=(60, 48, 40, 255))   # the flap, open
    d.line((8, 1, 8, 3), fill=INK)                                    # the pole's tip
    return t
def dread_bat():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.polygon(((0, 6), (5, 4), (7, 7), (9, 7), (11, 4), (15, 6), (13, 11), (10, 9), (8, 12), (6, 9), (3, 11)), fill=INK)
    d.polygon(((1, 7), (5, 5), (7, 8), (9, 8), (11, 5), (14, 7), (12, 10), (10, 8), (8, 11), (6, 8), (4, 10)), fill=(84, 52, 96, 255))
    d.point((7, 8), fill=(255, 80, 60, 255))                          # red eyes
    d.point((9, 8), fill=(255, 80, 60, 255))
    return t
def broodmother():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for k, (x, y) in enumerate(((1, 4), (0, 9), (2, 14), (15, 4), (16, 9), (14, 14))):   # legs
        d.line((8, 9, x, y), fill=INK, width=2)
    d.ellipse((3, 5, 13, 15), fill=INK)                               # the body
    d.ellipse((4, 6, 12, 14), fill=(72, 60, 52, 255))
    d.ellipse((5, 1, 11, 7), fill=INK)                                # the head
    d.ellipse((6, 2, 10, 6), fill=(96, 80, 70, 255))
    d.line((6, 10, 10, 10), fill=(200, 40, 40, 255))                  # the mark on its back
    d.line((8, 8, 8, 12), fill=(200, 40, 40, 255))
    for x in (7, 9):
        d.point((x, 4), fill=(255, 220, 90, 255))
    return t
def ogre():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((2, 5, 13, 15), radius=3, fill=INK)          # the bulk
    d.rounded_rectangle((3, 6, 12, 14), radius=2, fill=(122, 140, 70, 255))
    d.rectangle((4, 11, 11, 14), fill=(120, 84, 52, 255))            # hide kilt
    d.rounded_rectangle((4, 0, 11, 7), radius=2, fill=INK)           # the head
    d.rounded_rectangle((5, 1, 10, 6), radius=2, fill=(140, 160, 84, 255))
    d.point((6, 3), fill=INK)
    d.point((9, 3), fill=INK)
    d.line((6, 5, 9, 5), fill=INK)
    d.point((6, 6), fill=(240, 236, 220, 255))                       # tusks
    d.point((9, 6), fill=(240, 236, 220, 255))
    d.rectangle((13, 4, 15, 13), fill=INK)                           # the club
    d.rectangle((14, 5, 14, 12), fill=WOOD)
    return t
ROCK, ROCK_HI, ROCK_SH = (128, 120, 112, 255), (164, 156, 144, 255), (92, 86, 80, 255)
def crag():
    """A rocky outcrop, filling its tile but for rounded corners."""
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((0, 1, 15, 15), radius=4, fill=INK)
    d.rounded_rectangle((1, 2, 14, 14), radius=3, fill=ROCK)
    d.line((3, 4, 8, 3), fill=ROCK_HI)
    d.line((9, 7, 13, 6), fill=ROCK_HI)
    d.line((2, 10, 6, 9), fill=ROCK_HI)
    d.line((4, 12, 9, 13), fill=ROCK_SH)
    d.line((10, 10, 12, 12), fill=ROCK_SH)
    return t
def cave_mouth():
    t = crag()
    d = ImageDraw.Draw(t)
    d.pieslice((3, 4, 12, 20), 180, 360, fill=INK)      # the dark arch
    d.rectangle((3, 12, 12, 15), fill=INK)
    d.pieslice((4, 5, 11, 19), 180, 360, fill=(14, 12, 18, 255))
    d.rectangle((4, 12, 11, 15), fill=(14, 12, 18, 255))
    return t

# --- the drowned archive ----------------------------------------------------------
SLATE, SLATE_HI, SLATE_SH = (70, 78, 96, 255), (98, 108, 128, 255), (48, 54, 70, 255)
FLAG, FLAG_HI, FLAG_SH = (132, 140, 150, 255), (158, 166, 174, 255), (104, 110, 122, 255)
SEA, SEA_HI, SEA_DEEP, SEA_DEEP_HI = (72, 150, 158, 255), (126, 196, 196, 255), (30, 74, 92, 255), (60, 112, 128, 255)
def a_wall():
    t = Image.new("RGBA", (16, 16), SLATE_SH)
    d = ImageDraw.Draw(t)
    for x, y in ((3, 4), (10, 2), (6, 11), (13, 9)):
        d.point((x, y), fill=SLATE)
    return t
def a_face():
    t = Image.new("RGBA", (16, 16), SLATE)
    d = ImageDraw.Draw(t)
    for y in (0, 5, 10, 15):
        d.line((0, y, 15, y), fill=SLATE_SH)
    for row, y in enumerate((0, 5, 10)):
        for x in ((4, 12) if row % 2 == 0 else (0, 8)):
            d.line((x, y, x, y + 5), fill=SLATE_SH)
        d.line((1, y + 1, 14, y + 1), fill=SLATE_HI)
    d.line((0, 15, 15, 15), fill=INK)
    return t
def a_floor(cracked=False):
    t = Image.new("RGBA", (16, 16), FLAG)
    d = ImageDraw.Draw(t)
    d.line((0, 0, 15, 0), fill=FLAG_SH)
    d.line((0, 0, 0, 15), fill=FLAG_SH)
    d.line((0, 8, 15, 8), fill=FLAG_SH)
    d.line((8, 0, 8, 8), fill=FLAG_SH)
    d.line((4, 8, 4, 15), fill=FLAG_SH)
    d.line((1, 1, 7, 1), fill=FLAG_HI)
    d.line((9, 1, 15, 1), fill=FLAG_HI)
    d.line((5, 9, 15, 9), fill=FLAG_HI)
    if cracked:
        d.line((10, 10, 12, 13), fill=FLAG_SH)
        d.line((12, 13, 15, 14), fill=FLAG_SH)
        d.line((2, 3, 5, 6), fill=FLAG_SH)
    return t
def wet_floor():
    t = a_floor()
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 15), outline=(64, 112, 108, 255))       # the waterline's mark
    d.ellipse((2, 3, 7, 6), fill=SEA)
    d.ellipse((9, 10, 14, 13), fill=SEA)
    d.point((4, 4), fill=SEA_HI)
    d.point((11, 11), fill=SEA_HI)
    return t
def dry_pit():
    t = Image.new("RGBA", (16, 16), (52, 46, 44, 255))
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 2), fill=(30, 26, 28, 255))               # the far wall's shadow
    for x, y in ((3, 7), (9, 5), (12, 11), (5, 12)):
        d.line((x, y, x + 2, y), fill=(84, 76, 66, 255))              # silt
    return t
def a_water(deep, frame):
    t = Image.new("RGBA", (16, 16), SEA_DEEP if deep else SEA)
    d = ImageDraw.Draw(t)
    hi = SEA_DEEP_HI if deep else SEA_HI
    for x, y in ((1, 3), (8, 7), (11, 2), (4, 12), (12, 13)):
        x = (x + 2 * frame) % 14
        d.line((x, y, x + 2, y), fill=hi)
    return t
BOOKS = [(170, 60, 56, 255), (64, 104, 160, 255), (196, 168, 80, 255), (84, 136, 84, 255), (140, 84, 140, 255)]
def shelf():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 15), fill=INK)
    d.rectangle((1, 1, 14, 14), fill=WOOD_SH)
    for row, y in enumerate((2, 9)):
        x = 2
        k = row
        while x < 14:
            w = 1 + (k * 7 + x) % 2
            d.rectangle((x, y, min(13, x + w - 1), y + 4), fill=BOOKS[k % len(BOOKS)])
            x += w + (1 if (k + x) % 3 == 0 else 0)
            k += 1
        d.line((1, y + 5, 14, y + 5), fill=WOOD)
    return t
def fallen_books():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for k, (x, y, w, h) in enumerate(((1, 9, 6, 3), (6, 11, 7, 3), (3, 5, 5, 3), (9, 6, 5, 3), (5, 2, 6, 3))):
        d.rectangle((x - 1, y - 1, x + w, y + h), fill=INK)
        d.rectangle((x, y, x + w - 1, y + h - 1), fill=BOOKS[k % len(BOOKS)])
        d.line((x, y, x + w - 1, y), fill=(236, 226, 196, 255))
    return t
def lectern():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((6, 8, 9, 15), fill=INK)
    d.rectangle((7, 8, 8, 14), fill=WOOD)
    d.polygon(((1, 7), (14, 3), (15, 8), (2, 11)), fill=INK)
    d.polygon(((2, 7), (13, 4), (14, 7), (3, 10)), fill=(236, 226, 196, 255))   # an open book
    d.line((8, 5, 9, 9), fill=(160, 150, 130, 255))
    return t
def pages():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for x, y in ((2, 3), (9, 6), (4, 10)):
        d.polygon(((x, y), (x + 5, y - 1), (x + 6, y + 3), (x + 1, y + 4)), fill=(236, 226, 196, 255))
        d.line((x + 1, y + 1, x + 4, y + 1), fill=(150, 140, 120, 255))
    return t
def sluice(turned):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((6, 9, 9, 15), fill=INK)                               # the post
    d.rectangle((7, 10, 8, 15), fill=SLATE_HI)
    d.ellipse((1, 1, 14, 14), outline=INK, width=2)                    # the wheel
    d.ellipse((2, 2, 13, 13), outline=(176, 96, 52, 255))
    a0 = math.pi / 8 if turned else 0
    for k in range(4):
        a = a0 + k * math.pi / 4
        dx, dy = round(6 * math.cos(a)), round(6 * math.sin(a))
        d.line((7.5 - dx, 7.5 - dy, 7.5 + dx, 7.5 + dy), fill=(176, 96, 52, 255))
    d.ellipse((6, 6, 9, 9), fill=INK)
    return t
def ward(lit):
    """The sea-ward: a ring of carved stone, 32x32, cracked and dark, or
    whole and glowing with the tide-pearl at its heart."""
    t = Image.new("RGBA", (32, 32), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.ellipse((1, 3, 30, 31), fill=INK)
    d.ellipse((2, 4, 29, 30), fill=SLATE)
    d.ellipse((7, 9, 24, 25), fill=INK)
    glow = (150, 230, 220, 255) if lit else (28, 30, 40, 255)
    d.ellipse((8, 10, 23, 24), fill=glow)
    for k in range(8):                                                  # carved marks
        a = k * math.pi / 4
        x, y = 15.5 + 11.5 * math.cos(a), 17 + 11 * math.sin(a)
        d.point((round(x), round(y)), fill=(150, 230, 220, 255) if lit else SLATE_HI)
    if lit:
        d.ellipse((13, 14, 18, 19), fill=(240, 236, 220, 255))          # the pearl
    else:
        d.line((16, 4, 13, 12), fill=INK, width=2)                      # the crack
        d.line((13, 12, 17, 18), fill=INK, width=1)
        d.line((24, 22, 29, 26), fill=INK, width=2)
    return t
def silt_crab():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for x in (2, 4, 11, 13):
        d.line((x, 10, x + (1 if x > 8 else -1), 14), fill=INK, width=2)
    d.ellipse((2, 6, 13, 13), fill=INK)
    d.ellipse((3, 7, 12, 12), fill=(176, 120, 96, 255))
    d.ellipse((0, 2, 5, 7), fill=INK)                                   # claws
    d.ellipse((10, 2, 15, 7), fill=INK)
    d.ellipse((1, 3, 4, 6), fill=(196, 140, 110, 255))
    d.ellipse((11, 3, 14, 6), fill=(196, 140, 110, 255))
    d.point((6, 8), fill=INK)
    d.point((9, 8), fill=INK)
    return t
def brine_eel():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    pts = [(2, 14), (4, 10), (8, 11), (11, 7), (9, 3), (5, 3)]
    d.line(pts, fill=INK, width=5)
    d.line(pts, fill=(70, 130, 110, 255), width=3)
    d.ellipse((2, 1, 8, 6), fill=INK)
    d.ellipse((3, 2, 7, 5), fill=(90, 160, 130, 255))
    d.point((4, 3), fill=(255, 230, 120, 255))
    return t
def drowned_clerk():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.polygon(((4, 15), (3, 7), (8, 4), (13, 7), (12, 15), (10, 13), (8, 15), (6, 13)), fill=INK)
    d.polygon(((5, 14), (4, 8), (8, 5), (12, 8), (11, 14), (10, 12), (8, 14), (6, 12)), fill=(120, 170, 170, 200))
    d.ellipse((5, 1, 11, 7), fill=INK)
    d.ellipse((6, 2, 10, 6), fill=(170, 210, 200, 255))
    d.point((7, 4), fill=INK)
    d.point((9, 4), fill=INK)
    d.rectangle((9, 9, 13, 12), fill=(236, 226, 196, 255))              # a sodden ledger
    return t
def warden():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    for x0 in (1, 4, 11, 14):                                           # tentacles
        d.line((x0, 15, 8, 9), fill=INK, width=2)
    d.ellipse((2, 1, 14, 12), fill=INK)
    d.ellipse((3, 2, 13, 11), fill=(40, 96, 112, 255))
    d.ellipse((5, 4, 11, 9), fill=(150, 230, 220, 255))                 # one great eye
    d.ellipse((7, 5, 9, 8), fill=INK)
    for x in (3, 13):
        d.point((x, 6), fill=(150, 230, 220, 255))
    return t
def ward_part(lit, k):
    """Quarter k of the sea-ward (0, 1 the top row, 2, 3 the bottom)."""
    r, c = divmod(k, 2)
    return ward(lit).crop((16 * c, 16 * r, 16 * c + 16, 16 * r + 16))

# --- signs over a city's inn, shop and archive doors ---------------------------------
def plaque(icon):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.line((4, 0, 4, 3), fill=INK)                                      # the chains
    d.line((11, 0, 11, 3), fill=INK)
    d.rectangle((1, 3, 14, 14), fill=INK)
    d.rectangle((2, 4, 13, 13), fill=WOOD)
    d.line((2, 4, 13, 4), fill=WOOD_HI)
    if icon == "inn":                                                   # a bed
        d.rectangle((4, 9, 11, 11), fill=(236, 226, 196, 255))
        d.rectangle((4, 7, 6, 9), fill=(236, 226, 196, 255))
        d.rectangle((7, 8, 11, 9), fill=(170, 60, 56, 255))
        d.line((3, 7, 3, 12), fill=INK)
        d.line((12, 10, 12, 12), fill=INK)
    elif icon == "shop":                                                # a coin
        d.ellipse((4, 5, 11, 12), fill=INK)
        d.ellipse((5, 6, 10, 11), fill=(232, 196, 72, 255))
        d.line((7, 7, 7, 10), fill=(176, 132, 40, 255))
    else:                                                               # an open book
        d.polygon(((3, 6), (7, 7), (7, 12), (3, 11)), fill=(236, 226, 196, 255))
        d.polygon(((8, 7), (12, 6), (12, 11), (8, 12)), fill=(236, 226, 196, 255))
        d.line((7, 7, 7, 12), fill=INK)
        d.line((4, 8, 6, 8), fill=(150, 140, 120, 255))
        d.line((9, 8, 11, 8), fill=(150, 140, 120, 255))
    return t

# --- the coast: sand, the tidal flats, the sea; the Tidecallers ------------------------
SAND, SAND_HI, SAND_SH = (230, 206, 150, 255), (244, 226, 180, 255), (204, 178, 122, 255)
WET, WET_SH = (176, 156, 116, 255), (150, 132, 96, 255)
SEA_LIGHT, SEA_LIGHT_HI, SEA_DARK, SEA_DARK_HI = (84, 168, 196, 255), (150, 210, 228, 255), (36, 92, 140, 255), (72, 132, 176, 255)
def sand(shells=False):
    t = Image.new("RGBA", (16, 16), SAND)
    d = ImageDraw.Draw(t)
    for x, y in ((2, 3), (9, 6), (13, 12), (5, 11), (11, 1)):
        d.point((x, y), fill=SAND_SH)
        d.point((x + 1, y), fill=SAND_HI)
    if shells:
        d.ellipse((4, 4, 7, 6), fill=(244, 236, 226, 255))
        d.ellipse((10, 9, 12, 11), fill=(236, 170, 150, 255))
    return t
def wet_sand():
    t = Image.new("RGBA", (16, 16), WET)
    d = ImageDraw.Draw(t)
    for y in (3, 8, 13):                                               # ripples
        d.line((1, y, 6, y - 1), fill=WET_SH)
        d.line((9, y + 1, 14, y), fill=WET_SH)
    d.ellipse((10, 4, 13, 6), fill=SEA_LIGHT)                         # a puddle
    return t
def rock_pool():
    t = Image.new("RGBA", (16, 16), WET)
    d = ImageDraw.Draw(t)
    for x0, y0, x1, y1 in ((0, 0, 7, 6), (8, 1, 15, 7), (1, 8, 8, 15), (9, 9, 15, 15)):
        d.rounded_rectangle((x0, y0, x1, y1), radius=2, fill=INK)
        d.rounded_rectangle((x0 + 1, y0 + 1, x1 - 1, y1 - 1), radius=2, fill=ROCK)
        d.line((x0 + 2, y0 + 2, x1 - 2, y0 + 2), fill=ROCK_HI)
    d.line((3, 6, 5, 9), fill=(70, 130, 60, 255), width=2)            # weed
    d.line((12, 6, 11, 10), fill=(70, 130, 60, 255), width=2)
    return t
def sea(deep, frame):
    t = Image.new("RGBA", (16, 16), SEA_DARK if deep else SEA_LIGHT)
    d = ImageDraw.Draw(t)
    hi = SEA_DARK_HI if deep else SEA_LIGHT_HI
    for x, y in ((1, 2), (8, 6), (12, 11), (3, 12)):
        x = (x + 3 * frame) % 13
        d.line((x, y, x + 3, y), fill=hi)
    return t
def tide_stone():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((4, 1, 11, 15), radius=3, fill=INK)
    d.rounded_rectangle((5, 2, 10, 14), radius=2, fill=STONE)
    for y in (5, 9, 12):                                               # the tide marks
        d.line((5, y, 10, y), fill=(52, 82, 118, 255))
    d.line((6, 3, 9, 3), fill=STONE_HI)
    return t
def boat():
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.polygon(((0, 6), (15, 6), (13, 12), (2, 12)), fill=INK)
    d.polygon(((1, 7), (14, 7), (12, 11), (3, 11)), fill=WOOD)
    d.line((1, 7, 14, 7), fill=WOOD_HI)
    d.line((5, 7, 5, 11), fill=WOOD_SH)
    d.line((10, 7, 10, 11), fill=WOOD_SH)
    d.line((7, 2, 13, 8), fill=INK, width=1)                           # an oar
    return t
def cultist(robe, trim, staff=False, crown=False):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.polygon(((3, 15), (5, 6), (11, 6), (13, 15)), fill=INK)           # robe
    d.polygon(((4, 14), (6, 7), (10, 7), (12, 14)), fill=robe)
    d.line((8, 8, 8, 14), fill=trim)
    d.ellipse((4, 0, 11, 7), fill=INK)                                  # hood
    d.ellipse((5, 1, 10, 6), fill=robe)
    d.ellipse((6, 3, 9, 6), fill=(30, 26, 32, 255))                     # the face in shadow
    d.point((7, 4), fill=(150, 230, 220, 255))
    d.point((8, 4), fill=(150, 230, 220, 255))
    if staff:
        d.line((13, 1, 13, 15), fill=INK, width=2)
        d.ellipse((11, 0, 15, 3), fill=(150, 230, 220, 255))
    if crown:
        d.polygon(((5, 1), (6, -1), (7, 1), (8, -1), (9, 1), (10, -1), (10, 2), (5, 2)), fill=(232, 196, 72, 255))
    return t

# --- fog and lights (Kelmouth) --------------------------------------------------------
FOG, FOG_HI, FOG_SH = (186, 198, 208, 255), (204, 214, 222, 255), (168, 181, 193, 255)
BRASS, BRASS_HI, GLOW = (176, 132, 52, 255), (232, 196, 88, 255), (255, 240, 176, 255)
def fog(k):
    """Thick fog: wraps round at its edges, so tiles join."""
    t = Image.new("RGBA", (16, 16), FOG)
    d = ImageDraw.Draw(t)
    for x, y, w, c in ((1, 3, 6, FOG_HI), (9, 6, 5, FOG_SH), (4, 10, 7, FOG_HI), (12, 13, 6, FOG_SH), (0, 14, 4, FOG_HI), (10, 1, 4, FOG_HI)):
        x += 2 * k * (1 if y % 2 else -1)
        for i in range(w):
            d.point(((x + i) % 16, y), fill=c)
            if 0 < i < w - 1:
                d.point(((x + i) % 16, (y + 1) % 16), fill=c)
    return t
def fog_wisps(k):
    """The fog's thin edge: a dither that leaves the ground visible."""
    t = blank()
    for y in range(16):
        for x in range(16):
            if (x + 2 * y + 2 * k) % 5 == 0 or (3 * x + y + k) % 7 == 0:
                t.putpixel((x, y), FOG[:3] + (150,))
    return t
def fog_lamp(lit, k=0):
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((6, 9, 9, 15), fill=INK)                                # the post
    d.rectangle((7, 10, 8, 14), fill=BRASS)
    d.rectangle((4, 14, 11, 15), fill=INK)
    d.polygon(((4, 2), (11, 2), (12, 9), (3, 9)), fill=INK)             # the glass
    d.polygon(((5, 3), (10, 3), (11, 8), (4, 8)), fill=GLOW if lit else (74, 82, 96, 255))
    if lit:
        d.polygon(((7 + k, 3), (9, 8), (6, 8)), fill=(244, 150, 54, 255))
        d.line((7, 7, 8, 7), fill=(255, 255, 255, 255))
    else:
        d.line((6, 4, 5, 7), fill=(120, 130, 146, 255))
    d.line((5, 1, 10, 1), fill=BRASS_HI)
    return t
def beacon(way):
    """A lighthouse's lamp on its turntable, its lens to one side."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.ellipse((1, 4, 14, 15), fill=INK)
    d.ellipse((2, 5, 13, 14), fill=BRASS)
    d.rectangle((4, 2, 11, 11), fill=INK)
    d.rectangle((5, 3, 10, 10), fill=GLOW if way == "down" else (92, 74, 52, 255))
    if way == "left":
        d.rectangle((3, 3, 6, 10), fill=GLOW)
    elif way == "right":
        d.rectangle((9, 3, 12, 10), fill=GLOW)
    elif way == "up":
        d.rectangle((4, 1, 11, 3), fill=GLOW)
    d.line((5, 12, 10, 12), fill=BRASS_HI)
    return t
def mirror(slash):
    """A tall mirror seen from above and a little in front: "/" or "\\"."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.ellipse((4, 5, 11, 12), fill=INK)
    d.ellipse((5, 6, 10, 11), fill=BRASS)
    a, b = ((1, 14), (14, 1)) if slash else ((1, 1), (14, 14))
    d.line((a, b), fill=INK, width=5)
    d.line((a, b), fill=(150, 200, 224, 255), width=3)
    d.line((a, b), fill=(232, 248, 255, 255), width=1)
    return t
def eye(lit):
    t = blank()
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((1, 1, 14, 15), radius=3, fill=INK)
    d.rounded_rectangle((2, 2, 13, 14), radius=2, fill=STONE)
    d.ellipse((3, 4, 12, 12), fill=INK)
    d.ellipse((4, 5, 11, 11), fill=GLOW if lit else (70, 80, 104, 255))
    d.ellipse((6, 6, 9, 10), fill=(255, 255, 255, 255) if lit else (40, 46, 64, 255))
    return t
def hearth():
    t = blank()
    d = ImageDraw.Draw(t)
    d.ellipse((1, 6, 14, 15), fill=INK)
    d.ellipse((2, 7, 13, 14), fill=STONE)
    d.ellipse((4, 7, 11, 11), fill=(236, 236, 230, 255))                # white ash
    for x, y in ((6, 4), (9, 3), (7, 1)):
        d.line((x, y, x, y + 2), fill=GLOW)
    return t
def fog_hound():
    t = blank()
    d = ImageDraw.Draw(t)
    d.ellipse((1, 6, 11, 12), fill=INK)
    d.ellipse((2, 7, 10, 11), fill=FOG_SH)
    d.ellipse((8, 3, 15, 10), fill=INK)
    d.ellipse((9, 4, 14, 9), fill=FOG)
    d.line((10, 1, 10, 4), fill=INK, width=2)
    for x in (3, 6, 9):
        d.line((x, 11, x, 15), fill=INK, width=2)
    d.point(((12, 6), (13, 6)), fill=(232, 72, 60, 255))
    d.line((11, 8, 14, 8), fill=(250, 250, 250, 255))
    d.line((0, 5, 2, 8), fill=FOG_SH)
    return t
def drowned_sailor():
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((4, 7, 11, 14), fill=INK)
    d.rectangle((5, 8, 10, 13), fill=(52, 72, 116, 255))
    d.line((5, 10, 10, 10), fill=(196, 206, 214, 255))
    d.rectangle((4, 1, 11, 7), fill=INK)
    d.rectangle((5, 3, 10, 6), fill=(142, 176, 156, 255))
    d.rectangle((4, 1, 11, 2), fill=(196, 206, 214, 255))               # a cap
    d.point(((6, 4), (9, 4)), fill=INK)
    d.line((12, 5, 14, 12), fill=INK, width=2)                          # a boathook
    d.point((13, 4), fill=BRASS_HI)
    d.line((6, 14, 6, 15), fill=INK)
    d.line((9, 14, 9, 15), fill=INK)
    return t
def fogmaw():
    t = blank()
    d = ImageDraw.Draw(t)
    d.ellipse((0, 1, 15, 15), fill=INK)
    d.ellipse((1, 2, 14, 14), fill=FOG_SH)
    d.ellipse((2, 2, 11, 8), fill=FOG)
    d.ellipse((3, 7, 12, 14), fill=(56, 30, 52, 255))                   # the maw
    for x in (4, 7, 10):
        d.line((x, 8, x, 9), fill=(250, 250, 250, 255))
        d.line((x + 1, 12, x + 1, 13), fill=(250, 250, 250, 255))
    for x, y in ((3, 4), (7, 3), (11, 4)):                              # three pale eyes
        d.rectangle((x, y, x + 1, y + 1), fill=(150, 230, 220, 255))
    return t

# --- drowned Hallow (the Hollow Isle) -------------------------------------------------
BELL_TONES = {"night": ((58, 74, 140, 255), (110, 132, 208, 255)), "salt": ((196, 206, 214, 255), (250, 250, 250, 255)),
              "hearth": ((198, 70, 52, 255), (244, 132, 92, 255)), "tide": ((40, 146, 138, 255), (120, 220, 204, 255)),
              "dawn": ((226, 170, 48, 255), (255, 232, 128, 255))}
def bell(tone):
    """A bell on its frame, in its tone's colour."""
    body, hi = BELL_TONES[tone]
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((1, 1, 14, 2), fill=INK)                                # the beam and its posts
    d.line((1, 1, 1, 15), fill=INK, width=2)
    d.line((13, 1, 13, 15), fill=INK, width=2)
    d.line((2, 1, 13, 1), fill=(150, 98, 60, 255))
    d.polygon(((7, 2), (8, 2), (11, 6), (12, 12), (3, 12), (4, 6)), fill=INK)
    d.polygon(((7, 4), (8, 4), (10, 7), (10, 10), (5, 10), (5, 7)), fill=body)
    d.line((4, 11, 11, 11), fill=body)
    d.line((6, 6, 6, 10), fill=hi)
    d.rectangle((7, 12, 8, 13), fill=BRASS_HI)
    return t
def echo():
    """A great shell set in stone."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((0, 1, 15, 15), radius=3, fill=INK)
    d.rounded_rectangle((1, 2, 14, 14), radius=2, fill=STONE)
    d.ellipse((2, 3, 13, 13), fill=INK)
    d.ellipse((3, 4, 12, 12), fill=(236, 200, 176, 255))
    d.arc((4, 5, 11, 11), 200, 120, fill=(196, 128, 116, 255))
    d.arc((6, 6, 10, 10), 160, 60, fill=(196, 128, 116, 255))
    d.point(((5, 5), (6, 5)), fill=(255, 240, 224, 255))
    return t
def peal(awake):
    """Small bells carved in a stone, dark or glowing."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.rounded_rectangle((0, 1, 15, 15), radius=2, fill=INK)
    d.rounded_rectangle((1, 2, 14, 14), radius=1, fill=STONE)
    for x in (2, 6, 10):
        c = GLOW if awake else (70, 80, 104, 255)
        d.line((x + 1, 4, x + 1, 9), fill=c)
        d.rectangle((x, 7, x + 2, 9), fill=c)
        d.point((x + 1, 11), fill=c)
    return t
def drowned_knight():
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((3, 6, 12, 14), fill=INK)
    d.rectangle((4, 7, 11, 13), fill=(92, 128, 132, 255))
    d.line((7, 7, 7, 13), fill=(140, 176, 172, 255))
    d.rectangle((4, 0, 11, 7), fill=INK)
    d.rectangle((5, 1, 10, 6), fill=(140, 176, 172, 255))
    d.line((5, 4, 10, 4), fill=INK)
    d.point(((6, 4), (9, 4)), fill=(150, 230, 220, 255))
    d.rectangle((0, 7, 5, 13), fill=INK)                                # a shield with a bell on it
    d.rectangle((1, 8, 4, 12), fill=(58, 74, 140, 255))
    d.rectangle((2, 9, 3, 11), fill=BRASS_HI)
    d.line((14, 2, 14, 12), fill=INK, width=2)
    d.line((14, 2, 14, 9), fill=(220, 236, 236, 255))
    d.line((5, 14, 5, 15), fill=INK, width=2)
    d.line((10, 14, 10, 15), fill=INK, width=2)
    return t
def bell_wraith():
    """What is left of a ringer: a hood, a bell, no feet."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.polygon(((3, 13), (4, 4), (7, 0), (8, 0), (11, 4), (12, 13), (10, 15), (8, 12), (6, 15), (5, 12)), fill=INK)
    d.polygon(((4, 12), (5, 5), (7, 1), (8, 1), (10, 5), (11, 12), (8, 10)), fill=(168, 196, 220, 255))
    d.rectangle((6, 4, 9, 7), fill=(40, 46, 74, 255))
    d.point(((6, 5), (9, 5)), fill=GLOW)
    d.rectangle((11, 7, 15, 12), fill=INK)
    d.rectangle((12, 8, 14, 11), fill=BRASS_HI)
    return t
def drowned_king():
    """Aurren of Hallow, in sea-green mail under a golden crown."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((2, 7, 13, 15), fill=INK)
    d.rectangle((3, 8, 12, 14), fill=(54, 60, 112, 255))                # his mantle
    d.rectangle((6, 8, 9, 14), fill=(92, 148, 144, 255))
    d.line((3, 14, 12, 14), fill=(220, 236, 236, 255))
    d.rectangle((3, 1, 12, 9), fill=INK)
    d.rectangle((4, 4, 11, 8), fill=(150, 190, 180, 255))
    d.rectangle((4, 7, 11, 8), fill=(228, 236, 236, 255))               # beard
    d.rectangle((6, 9, 9, 11), fill=(228, 236, 236, 255))
    d.rectangle((4, 2, 11, 3), fill=BRASS_HI)
    for x in (4, 7, 8, 11):
        d.point((x, 1), fill=BRASS_HI)
        d.point((x, 0), fill=INK)
    d.point(((5, 5), (6, 5), (9, 5), (10, 5)), fill=(150, 250, 236, 255))
    d.line((14, 1, 14, 15), fill=INK, width=2)
    d.line((14, 1, 14, 11), fill=(220, 236, 236, 255))
    return t

# --- after the story: great beasts, and the counting house ----------------------------
def hill_giant():
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((2, 6, 13, 13), fill=INK)
    d.rectangle((3, 7, 12, 12), fill=(150, 118, 92, 255))
    d.rectangle((3, 10, 12, 12), fill=(96, 122, 62, 255))               # a kilt of turf
    d.point(((4, 9), (7, 9), (11, 9)), fill=(136, 166, 84, 255))
    d.rectangle((4, 0, 11, 7), fill=INK)
    d.rectangle((5, 2, 10, 6), fill=(184, 148, 116, 255))
    d.rectangle((5, 1, 10, 2), fill=(96, 122, 62, 255))                 # grass for hair
    d.line((6, 6, 9, 6), fill=(236, 226, 206, 255))
    d.point(((6, 4), (9, 4)), fill=INK)
    d.rectangle((0, 7, 3, 11), fill=INK)
    d.rectangle((1, 8, 2, 10), fill=(184, 148, 116, 255))
    d.ellipse((10, 5, 15, 11), fill=INK)                                # a boulder
    d.ellipse((11, 6, 14, 10), fill=STONE)
    d.rectangle((3, 13, 6, 15), fill=INK)
    d.rectangle((9, 13, 12, 15), fill=INK)
    d.line((4, 14, 5, 14), fill=(184, 148, 116, 255))
    d.line((10, 14, 11, 14), fill=(184, 148, 116, 255))
    return t
def moon_hart():
    t = blank()
    d = ImageDraw.Draw(t)
    coat, shade = (226, 232, 246, 255), (166, 178, 212, 255)
    d.rectangle((5, 7, 14, 12), fill=INK)
    d.rectangle((6, 8, 13, 11), fill=coat)
    d.line((6, 11, 13, 11), fill=shade)
    d.point((14, 7), fill=coat)
    for x in (6, 9, 12):
        d.line((x, 12, x, 15), fill=INK, width=2)
        d.line((x, 12, x, 14), fill=shade)
    d.polygon(((3, 5), (7, 5), (8, 10), (5, 10)), fill=INK)
    d.rectangle((5, 6, 6, 9), fill=coat)
    d.rectangle((1, 4, 6, 8), fill=INK)
    d.rectangle((2, 5, 5, 7), fill=coat)
    d.point((4, 5), fill=(80, 150, 236, 255))
    d.point((2, 7), fill=INK)
    for pts in (((2, 4), (1, 2), (1, 0)), ((1, 2), (3, 1)), ((5, 4), (7, 2), (7, 0)), ((7, 2), (9, 1))):   # antlers of light
        d.line(pts, fill=GLOW)
    return t
def marsh_wyrm():
    t = blank()
    d = ImageDraw.Draw(t)
    skin, belly, dark = (92, 124, 66, 255), (196, 196, 118, 255), (62, 86, 52, 255)
    d.ellipse((4, 8, 15, 15), fill=INK)                                 # a coil
    d.ellipse((5, 9, 14, 14), fill=skin)
    d.ellipse((8, 10, 12, 13), fill=INK)
    d.line((6, 13, 13, 13), fill=dark)
    d.rectangle((3, 4, 8, 12), fill=INK)
    d.rectangle((4, 5, 7, 11), fill=skin)
    d.line((4, 6, 4, 11), fill=belly)
    d.rectangle((0, 0, 9, 6), fill=INK)
    d.rectangle((1, 1, 8, 4), fill=skin)
    d.line((1, 5, 6, 5), fill=belly)
    d.point(((2, 6), (4, 6)), fill=(250, 250, 250, 255))
    d.point((4, 2), fill=(255, 214, 72, 255))
    d.point(((7, 1), (8, 3), (6, 8), (10, 10), (13, 11)), fill=dark)
    d.point(((9, 7), (9, 5)), fill=(196, 92, 72, 255))
    return t
def tallyman():
    """A clerk of the counting house: a long black coat, a white face, an abacus."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.polygon(((5, 6), (10, 6), (13, 15), (2, 15)), fill=INK)
    d.polygon(((6, 7), (9, 7), (11, 14), (4, 14)), fill=(66, 58, 84, 255))
    d.line((7, 7, 7, 14), fill=(104, 92, 126, 255))
    d.rectangle((4, 0, 11, 7), fill=INK)
    d.rectangle((5, 2, 10, 6), fill=(232, 228, 214, 255))
    d.rectangle((4, 1, 11, 2), fill=(66, 58, 84, 255))
    d.rectangle((6, 4, 6, 5), fill=INK)
    d.rectangle((9, 4, 9, 5), fill=INK)
    d.rectangle((9, 8, 15, 13), fill=INK)
    d.rectangle((10, 9, 14, 12), fill=(196, 150, 96, 255))
    d.point(((10, 9), (12, 9), (13, 9), (11, 11), (14, 11)), fill=(198, 60, 52, 255))
    return t
def bailiff():
    """Iron all over, and a chain."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((2, 6, 13, 13), fill=INK)
    d.rectangle((3, 7, 12, 12), fill=(86, 84, 104, 255))
    d.line((3, 7, 12, 7), fill=(136, 134, 156, 255))
    d.rectangle((6, 8, 9, 11), fill=(198, 60, 52, 255))                 # a seal
    d.point(((7, 9), (8, 10)), fill=(250, 206, 176, 255))
    d.rectangle((4, 0, 11, 7), fill=INK)
    d.rectangle((5, 1, 10, 6), fill=(136, 134, 156, 255))
    d.rectangle((5, 3, 10, 4), fill=INK)
    d.point(((6, 3), (9, 3)), fill=(255, 150, 90, 255))
    for y in (6, 8, 10, 12):
        d.point(((14, y), (15, y + 1)), fill=(196, 206, 214, 255))
    d.rectangle((0, 8, 2, 12), fill=INK)
    d.line((1, 9, 1, 11), fill=(136, 134, 156, 255))
    d.rectangle((3, 13, 6, 15), fill=INK)
    d.rectangle((9, 13, 12, 15), fill=INK)
    return t
def reckoner():
    """The keeper of the count: a tall thing of ink and paper with too many hands."""
    t = blank()
    d = ImageDraw.Draw(t)
    paper, ink = (236, 230, 208, 255), (44, 36, 66, 255)
    d.polygon(((4, 5), (11, 5), (15, 15), (0, 15)), fill=INK)
    d.polygon(((5, 6), (10, 6), (13, 14), (2, 14)), fill=ink)
    for x, y in ((0, 5), (13, 5), (0, 9), (13, 9)):                     # its pages, a hand to each
        d.rectangle((x, y, x + 2, y + 3), fill=INK)
        d.rectangle((x, y, x + 2, y + 2), fill=paper)
        d.point((x + 1, y + 1), fill=(198, 60, 52, 255))
    d.rectangle((4, 0, 11, 7), fill=INK)
    d.rectangle((5, 1, 10, 6), fill=paper)
    d.line((5, 3, 10, 3), fill=(120, 110, 130, 255))
    d.rectangle((7, 2, 8, 4), fill=INK)                                 # one eye
    d.point((8, 2), fill=GLOW)
    d.line((6, 5, 9, 5), fill=(198, 60, 52, 255))
    d.line((7, 8, 7, 13), fill=BRASS_HI)
    d.point(((6, 10), (8, 12)), fill=BRASS_HI)
    return t
def old_stair():
    """A stair down among flagstones."""
    t = blank()
    d = ImageDraw.Draw(t)
    d.rectangle((0, 0, 15, 15), fill=INK)
    d.rectangle((1, 1, 14, 14), fill=STONE)
    d.rectangle((2, 2, 13, 14), fill=INK)
    for k, y in enumerate((11, 8, 5)):                                  # darker as it goes down
        c = 130 - 34 * k
        d.rectangle((3 + k, y, 12 - k, y + 1), fill=(c, c, c + 14, 255))
    return t

# --- the registry ---------------------------------------------------------------------
SOLID = tmj.prop("solid", True)
NAME = object()   # where the name goes among a tile's properties, when not first
def above(n): return tmj.prop("above", n)
def light(r): return tmj.prop("light", r)
def terrain(t): return tmj.prop("terrain", t)
def blank(): return Image.new("RGBA", (16, 16), (0, 0, 0, 0))

class Slot:
    """One tile of the sheet: drawn by draw() into slot n; named name (the
    "name" property, first unless NAME marks its place among props); anim
    animates it with the next slot, anim ms per frame."""
    def __init__(self, n, name, draw, *props, anim=None):
        self.n, self.name, self.draw, self.props, self.anim = n, name, draw, props, anim

    def __str__(self):
        return repr(self.name) if self.name is not None else f"an unnamed {getattr(self.draw, 'func', self.draw).__name__}()"

    def tsj(self):
        """The tile's entry in worlds.tsj, or None if it has nothing to say."""
        props = list(self.props)
        if self.name is not None:
            if NAME not in props:
                props.insert(0, NAME)
            props[props.index(NAME)] = tmj.prop("name", self.name)
        if not props and self.anim is None:
            return None
        t = {"id": self.n, "properties": props}
        if self.anim is not None:
            t["animation"] = [{"tileid": self.n + f, "duration": self.anim} for f in (0, 1)]
        return t

def vehicle(first, name, draw, ends=("front", "back")):
    """The six tiles of a vehicle two tiles long (see two_long)."""
    return [Slot(first + k, f"{name} {ends[k % 2]} {HEADINGS[k // 2]}", functools.partial(two_long, draw, k))
            for k in range(6)]

def masks(first, name, draw, ms=range(16), *props):
    """A tile per side mask: "<name> <mask>", drawn by draw(mask)."""
    return [Slot(first + k, f"{name} {m}", functools.partial(draw, m), *props) for k, m in enumerate(ms)]

P = functools.partial
# The sheet, slot by slot. The tileset lists the tiles in this order (kept
# as it grew, so that worlds.tsj does not change): a new tile can go
# anywhere, best at the end.
TILES = [
    Slot(0, None, P(bike, (200, 90, 60, 255))),                     # bicycle (placeholder)
    Slot(1, None, P(bike, (70, 140, 200, 255), deck=True)),         # scooter (placeholder)
    Slot(2, "lamp_post", lamp, SOLID, above(3), NAME),
    Slot(3, None, lantern, light(3.5)),
    Slot(4, "bus stop", stop_post, SOLID, above(5), NAME),
    Slot(5, None, stop_sign),
    *vehicle(81, "taxi", taxi_e),
    *vehicle(6, "bus", bus_e),
    *masks(16, "rail", rail_tile),
    *masks(32, "pier", pier_tile),
    Slot(48, "train car h", car_h),
    Slot(49, "train car v", lambda: car_h().rotate(90)),
    Slot(50, "train loco e", P(car_h, True)),
    Slot(51, "train loco s", lambda: car_h(True).rotate(-90)),
    Slot(52, "train loco n", lambda: car_h(True).rotate(90)),
    Slot(53, "train floor", floor),
    Slot(54, "train wall", wall, SOLID),
    Slot(55, "train window", window, SOLID),     # the glass is transparent: the world passes behind it
    Slot(56, "train seat", seat, SOLID),
    Slot(57, "train door", train_door, SOLID),
    *vehicle(58, "ferry", ferry_e, ends=("bow", "stern")),
    Slot(96, "ferry deck", deck),
    Slot(97, "ferry sea", blank, SOLID),        # transparent: the game shows the sea round the deck
    Slot(98, "ferry bench", bench, SOLID),
    Slot(99, "ferry gangway", gangway, SOLID),
    *masks(100, "ferry rail", rail, RAIL_MASKS, SOLID),
    *(Slot(112 + k, f"ferry hull {h}", P(masked_deck, HULLS[h]), SOLID) for k, h in enumerate(HULLS)),
    *masks(117, "ferry roof", roof, ROOF_MASKS, SOLID),
    Slot(126, "ferry funnel", funnel, SOLID),
    *(Slot(128 + 9 * k + i, f"plane {h} {i}", P(plane, k, i)) for k, h in enumerate(HEADINGS) for i in range(9)),
    Slot(155, "departures", departures_post, SOLID, above(156)),
    Slot(156, None, departures_board),
    Slot(157, "runway", asphalt),
    Slot(158, "runway mark", runway_mark),
    Slot(159, "runway edge n", P(runway_edge, False)),
    Slot(160, "runway edge s", P(runway_edge, True)),
    Slot(161, "apron", apron),
    *vehicle(170, "cart", cart_e),               # the horse in front
    Slot(162, "lever off", P(lever, False)),
    Slot(163, "lever on", P(lever, True)),
    Slot(164, "plate", P(plate, False)),
    Slot(165, "plate down", P(plate, True)),
    Slot(166, "block", block),
    Slot(167, "door closed", P(door, False)),
    Slot(168, "door open", P(door, True)),
    Slot(169, "hatch", hatch),
    *masks(64, "fence", fence, range(16), SOLID),
    Slot(80, "ballast", ballast, SOLID),         # no walking on the line in towns
    Slot(176, "campfire", P(campfire, 0), SOLID, light(2.5), anim=160),
    Slot(177, None, P(campfire, 1), SOLID),
    Slot(178, "rubble", rubble, SOLID),
    Slot(179, "column", column, SOLID),
    Slot(180, "cave water", P(cave_water, 0), terrain("deep"), anim=700),
    Slot(181, None, P(cave_water, 1), terrain("deep")),
    Slot(182, "tent", tent, SOLID),
    Slot(183, "dread bat", dread_bat),
    Slot(184, "broodmother", broodmother),
    Slot(185, "ogre", ogre),
    Slot(186, "crag", crag, SOLID),
    Slot(187, "cave_mouth", cave_mouth, SOLID),
    Slot(188, "archive wall", a_wall, SOLID),
    Slot(189, "archive face", a_face, SOLID),
    Slot(190, "archive floor", a_floor),
    Slot(191, "archive floor cracked", P(a_floor, True)),
    Slot(192, "wet floor", wet_floor),
    Slot(193, "dry pit", dry_pit, SOLID),
    Slot(198, "bookshelf", shelf, SOLID),
    Slot(199, "fallen books", fallen_books, SOLID),
    Slot(200, "lectern", lectern, SOLID),
    Slot(201, "pages", pages),
    Slot(202, "sluice", P(sluice, False), SOLID),
    Slot(203, "sluice turned", P(sluice, True), SOLID),
    Slot(208, "silt crab", silt_crab),
    Slot(209, "brine eel", brine_eel),
    Slot(210, "drowned clerk", drowned_clerk),
    Slot(211, "warden", warden),
    Slot(194, "archive shallows", P(a_water, False, 0), terrain("shallow"), anim=600),
    Slot(195, None, P(a_water, False, 1), terrain("shallow")),
    Slot(196, "archive deep", P(a_water, True, 0), terrain("deep"), anim=800),
    Slot(197, None, P(a_water, True, 1), terrain("deep")),
    Slot(224, "sand", sand),
    Slot(225, "sand shells", P(sand, True)),
    Slot(226, "wet sand", wet_sand),
    Slot(227, "rock pool", rock_pool, SOLID),
    Slot(232, "tide stone", tide_stone, SOLID),
    Slot(233, "boat", boat, SOLID),
    Slot(234, "tidecaller", P(cultist, (44, 86, 110, 255), (150, 230, 220, 255))),
    Slot(235, "tide adept", P(cultist, (30, 60, 80, 255), (232, 196, 72, 255), staff=True)),
    Slot(236, "high caller", P(cultist, (90, 40, 60, 255), (150, 230, 220, 255), staff=True, crown=True)),
    Slot(228, "sea shallow", P(sea, False, 0), terrain("shallow"), anim=650),
    Slot(229, None, P(sea, False, 1), terrain("shallow")),
    Slot(230, "sea deep", P(sea, True, 0), terrain("deep"), anim=800),
    Slot(231, None, P(sea, True, 1), terrain("deep")),
    Slot(212, "inn sign", P(plaque, "inn")),
    Slot(213, "shop sign", P(plaque, "shop")),
    Slot(214, "archive sign", P(plaque, "archive")),
    # The sea-ward, 2x2, named by its top-left tile.
    Slot(204, "ward broken", P(ward_part, False, 0), SOLID, NAME),
    Slot(205, None, P(ward_part, False, 1), SOLID),
    Slot(220, None, P(ward_part, False, 2), SOLID),
    Slot(221, None, P(ward_part, False, 3), SOLID),
    Slot(206, "ward mended", P(ward_part, True, 0), SOLID, NAME, light(2.0)),
    Slot(207, None, P(ward_part, True, 1), SOLID, light(2.0)),
    Slot(222, None, P(ward_part, True, 2), SOLID, light(2.0)),
    Slot(223, None, P(ward_part, True, 3), SOLID, light(2.0)),
    # Fog and what clears it (internal/scene/fog.go).
    Slot(240, "fog", P(fog, 0), anim=900),
    Slot(241, None, P(fog, 1)),
    Slot(242, "fog wisps", P(fog_wisps, 0), anim=900),
    Slot(243, None, P(fog_wisps, 1)),
    Slot(244, "fog lamp", P(fog_lamp, False), SOLID),
    Slot(245, "fog lamp lit", P(fog_lamp, True, 0), SOLID, light(5.0), anim=220),
    Slot(246, None, P(fog_lamp, True, 1), SOLID),
    *(Slot(247 + k, f"beacon {w}", P(beacon, w), SOLID) for k, w in enumerate(("up", "right", "down", "left"))),
    Slot(251, "mirror \\", P(mirror, False), SOLID),
    Slot(252, "mirror /", P(mirror, True), SOLID),
    Slot(253, "eye", P(eye, False), SOLID),
    Slot(254, "eye lit", P(eye, True), SOLID),
    Slot(255, "flame hearth", hearth, SOLID, light(3.0)),
    Slot(215, "fog hound", fog_hound),
    Slot(216, "drowned sailor", drowned_sailor),
    Slot(217, "fogmaw", fogmaw),
    Slot(218, "fog caller", P(cultist, (150, 160, 172, 255), (255, 240, 176, 255), staff=True, crown=True)),
    # Drowned Hallow (internal/scene/bells.go).
    *(Slot(88 + k, f"bell {t}", P(bell, t), SOLID) for k, t in enumerate(BELL_TONES)),
    Slot(93, "echo", echo, SOLID),
    Slot(94, "peal", P(peal, False), SOLID),
    Slot(95, "peal awake", P(peal, True), SOLID, light(2.0)),
    Slot(12, "drowned king", drowned_king),
    Slot(14, "drowned knight", drowned_knight),
    Slot(15, "bell wraith", bell_wraith),
    Slot(87, "tide mother", P(cultist, (30, 74, 104, 255), (232, 196, 72, 255), staff=True, crown=True)),
    # After the story: the great beasts, and the counting house.
    Slot(108, "hill giant", hill_giant),
    Slot(109, "moon hart", moon_hart),
    Slot(110, "marsh wyrm", marsh_wyrm),
    Slot(111, "tallyman", tallyman),
    Slot(219, "bailiff", bailiff),
    Slot(237, "reckoner", reckoner),
    Slot(238, "cart stop", cart_post, SOLID, above(239)),
    Slot(239, None, cart_wheel),
    Slot(127, "old_stair", old_stair, SOLID),
]

def check(tiles):
    """Fails on a slot off the sheet, two tiles in one slot, two tiles with
    one name, or an animation whose second frame is not drawn."""
    slots, names, errors = {}, {}, []
    for t in tiles:
        if not 0 <= t.n < 256:
            errors.append(f"slot {t.n} ({t}) is off the sheet")
        elif t.n in slots:
            errors.append(f"slot {t.n} claimed twice: by {slots[t.n]} and by {t}")
        slots.setdefault(t.n, t)
        if t.name is not None:
            if t.name in names:
                errors.append(f"name {t.name!r} used twice: slots {names[t.name].n} and {t.n}")
            names.setdefault(t.name, t)
    for t in tiles:
        if t.anim is not None and t.n + 1 not in slots:
            errors.append(f"slot {t.n} ({t}): its animation's second frame, {t.n + 1}, is not drawn")
    if errors:
        sys.exit("worlds_sheet.py: " + "\n    ".join(errors))
    return slots

def ranges(ns):
    """"12-15, 87-95, 127" for [12, 13, 14, 15, 87, ..., 127]."""
    out = []
    for n in ns:
        if out and out[-1][1] == n - 1:
            out[-1][1] = n
        else:
            out.append([n, n])
    return ", ".join(str(a) if a == b else f"{a}-{b}" for a, b in out)

def at_tile(n): return (16 * (n % 16), 16 * (n // 16))

slots = check(TILES)
if sys.argv[1:] == ["--free"]:
    free = [n for n in range(256) if n not in slots]
    print(f"{len(free)} free slots: {ranges(free)}")
    sys.exit()
if len(sys.argv) != 4:
    sys.exit(__doc__)
battle, out, tsj = sys.argv[1], sys.argv[2], sys.argv[3]   # battle: not drawn from (any more)
sheet = Image.new("RGBA", (16*16, 16*16), (0, 0, 0, 0))
for t in TILES:
    img = t.draw()
    assert img.size == (16, 16), (str(t), img.size)
    sheet.alpha_composite(img, at_tile(t.n))
sheet.save(out)

tiles = [e for e in (t.tsj() for t in TILES) if e is not None]
ts = {"type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "worlds",
      "tilewidth": 16, "tileheight": 16, "tilecount": 256, "columns": 16,
      "image": "../tiles/worlds.png", "imagewidth": 256, "imageheight": 256,
      "margin": 0, "spacing": 0, "tiles": tiles}
with open(tsj, "w") as f:
    f.write(json.dumps(ts, indent=1) + "\n")
