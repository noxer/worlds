"""Draws assets/tiles/worlds.png, the project's own tiles (CC0), and writes
its tileset assets/tilesets/worlds.tsj:
    python3 tools/art/worlds_sheet.py assets/tiles/tinybattle.png assets/tiles/worlds.png assets/tilesets/worlds.tsj
Row 0: 0 bicycle, 1 scooter (placeholders), 2 lamp post, 3 its lantern (the
tile above), 4 "bus stop" (the post, solid) and 5 its sign (the tile
above), 6-11 the bus seen from above, two tiles long: "bus front e", "bus
back e" (west: mirrored), "bus front s", "bus back s", "bus front n", "bus
back n".
Row 1 (16-31): rails, by which sides they connect to: tile 16+mask with
N=1, E=2, S=4, W=8 (named "rail <mask>"). Straights, curves, junctions and
buffer stops; transparent around the track, so they go on the deco layer
over any ground (a rail over a path is a level crossing).
Row 2 (32-47): a wooden pier, by which sides continue the pier (named
"pier <mask>"), outlined on the open sides; it covers the water.
Row 3 (48-58): trains. Outside, seen from above: "train car h", "train car v",
"train loco e", "train loco s", "train loco n" (west: "loco e" mirrored).
Inside a carriage: "train floor", "train wall", "train window" (glass left
transparent: the game shows the world passing behind it), "train seat",
"train door".
Row 4 (64-79): a railway fence by which sides it connects to ("fence <mask>",
N=1, E=2, S=4, W=8): posts and two rails, transparent round it (deco layer).
Row 3 also (58-63): the ferry outside, seen from above, two tiles long:
"ferry bow e", "ferry stern e" (west: mirrored), "ferry bow s", "ferry stern
s", "ferry bow n", "ferry stern n".
Row 5 (80): "ballast", the gravel bed of tracks in towns; 81-86 the taxi
seen from above, two tiles long: "taxi front e", "taxi back e" (west:
mirrored), "taxi front s", "taxi back s", "taxi front n", "taxi back n".
Row 6 (96-107): on the ferry's deck: "ferry deck", "ferry sea" (transparent:
the game shows the sea passing round the deck), "ferry bench", "ferry
gangway", and the railing round the deck on its outer sides ("ferry rail
<mask>", N=1, E=2, S=4, W=8: masks 1, 2, 4, 8, 9, 3, 12, 6), 96-107.
Row 7 (112-126): the ferry's hull shape: "ferry hull ne" and "ferry hull
se" (the bow's sides, deck below or above the diagonal, sea beyond),
"ferry hull e" (the tip of the bow), "ferry hull nw" and "ferry hull sw"
(the rounded stern), then the wheelhouse roof by its outer sides ("ferry
roof <mask>", masks 9, 1, 3, 8, 0, 2, 12, 4, 6) and "ferry funnel".
Rows 8-10 (128-161): the airliner seen from above, 3x3 tiles each way
("plane e <k>", "plane s <k>", "plane n <k>", k = row*3 + column; west:
"plane e" mirrored, columns swapped), the "departures" board (post, solid,
and the board above it), "runway", "runway mark" (the centre line),
"runway edge n", "runway edge s" (with lights) and "apron".
Row 10 (162-169): puzzle pieces, drawn over a floor: "lever off", "lever
on", "plate" (a pressure plate), "plate down", "block" (a crate to push),
"door closed", "door open" (an empty doorway), and "hatch" (a cellar's
trapdoor in the grass); 170-175 the carrier's cart seen from above, two
tiles long (the horse in front): "cart front e", "cart back e" (west:
mirrored), "cart front s", "cart back s", "cart front n", "cart back n".
Row 11 (176-187): the wild: "campfire" (176, animated with 177), "rubble",
"column", "cave water" (180, animated with 181), "tent", the cave beasts
"dread bat", "broodmother", "ogre", "crag", and "cave_mouth".
Rows 12-14 (188-211, 220-223): the drowned archive under Draymoor:
"archive wall", "archive face", "archive floor", "archive floor cracked",
"wet floor" (a basin's walkway), "dry pit", "archive shallows" (194,
animated with 195), "archive deep" (196, with 197), "bookshelf", "fallen
books", "lectern", "pages", "sluice", "sluice turned"; the sea-ward, 2x2
tiles, named by its top-left: "ward broken" (204-205 over 220-221) and
"ward mended" (206-207 over 222-223, lit); the archive's creatures "silt
crab", "brine eel", "drowned clerk", "warden" (208-211).
Free: 12-15, 87-95, 108-111, 127, 212-219 and 224-255.
Deep water lives in water.png."""
import json, math, random, sys
from PIL import Image, ImageDraw
battle, out, tsj = sys.argv[1], sys.argv[2], sys.argv[3]
src = Image.open(battle).convert("RGBA")
def tile(i): return src.crop((i%18*16, i//18*16, i%18*16+16, i//18*16+16))
sheet = Image.new("RGBA", (16*16, 16*16), (0, 0, 0, 0))
INK = (43, 29, 35, 255)
def bike(ox, frame, accent, deck=False):
    d = ImageDraw.Draw(sheet)
    # wheels (outlined rings) at the bottom of the tile
    for cx in (ox+4, ox+12):
        d.ellipse((cx-3, 9, cx+3, 15), outline=INK, fill=(0,0,0,0), width=1)
        d.point((cx, 12), fill=INK)
    if deck:   # scooter: low deck and a tall stem
        d.line((ox+4, 12, ox+12, 12), fill=INK, width=2)
        d.line((ox+12, 12, ox+12, 4), fill=accent, width=2)
        d.line((ox+10, 4, ox+14, 4), fill=INK, width=1)
    else:      # bicycle: diamond frame, saddle and handlebar
        d.line((ox+4, 12, ox+8, 8), fill=accent, width=1)
        d.line((ox+8, 8, ox+12, 12), fill=accent, width=1)
        d.line((ox+8, 8, ox+11, 8), fill=accent, width=1)
        d.line((ox+11, 8, ox+12, 12), fill=accent, width=1)
        d.line((ox+8, 8, ox+7, 6), fill=INK, width=1)
        d.line((ox+6, 6, ox+9, 6), fill=INK, width=1)
        d.line((ox+11, 8, ox+12, 5), fill=INK, width=1)
        d.line((ox+12, 5, ox+14, 5), fill=INK, width=1)
bike(0, 0, (200, 90, 60, 255))
bike(16, 0, (70, 140, 200, 255), deck=True)

# Lamp post, two tiles high, in the Kenney style: dark outline, flat colours.
IRON, IRON_HI = (74, 72, 92, 255), (112, 110, 132, 255)
GLASS, GLASS_HI = (255, 206, 92, 255), (255, 244, 184, 255)
def rect(x0, y0, x1, y1, c):
    ImageDraw.Draw(sheet).rectangle((x0, y0, x1, y1), fill=c)
def lamp(ox):
    # post (bottom tile): pole with a wide foot
    rect(ox+6, 0, ox+9, 15, INK)
    rect(ox+7, 0, ox+8, 12, IRON)
    rect(ox+7, 0, ox+7, 12, IRON_HI)
    rect(ox+4, 11, ox+11, 15, INK)
    rect(ox+5, 12, ox+10, 14, IRON)
    rect(ox+5, 12, ox+10, 12, IRON_HI)
def lantern(ox):
    # lantern (top tile): roof, glass, and the pole below it
    rect(ox+6, 13, ox+9, 15, INK)
    rect(ox+7, 13, ox+8, 15, IRON)
    rect(ox+7, 0, ox+8, 1, INK)            # finial
    rect(ox+5, 2, ox+10, 2, INK)           # roof
    rect(ox+3, 3, ox+12, 5, INK)
    rect(ox+5, 3, ox+10, 4, IRON)
    rect(ox+4, 5, ox+11, 13, INK)          # body
    rect(ox+5, 6, ox+10, 11, GLASS)
    rect(ox+6, 7, ox+7, 9, GLASS_HI)
    rect(ox+5, 12, ox+10, 12, IRON)
lamp(32)
lantern(48)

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

for m in range(16):
    sheet.alpha_composite(rail_tile(m), (16 * m, 16))
    sheet.alpha_composite(pier_tile(m), (16 * m, 32))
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

ch, lh = car_h(), car_h(True)
sheet.alpha_composite(ch, (0, 48))
sheet.alpha_composite(ch.rotate(90), (16, 48))                 # vertical car
sheet.alpha_composite(lh, (32, 48))                            # loco facing east
sheet.alpha_composite(lh.rotate(-90), (48, 48))                # facing south
sheet.alpha_composite(lh.rotate(90), (64, 48))                 # facing north

FLOOR, FLOOR_HI = (164, 132, 100, 255), (184, 152, 116, 255)
WALL, WALL_HI = (112, 82, 76, 255), (140, 104, 94, 255)
SEAT, SEAT_HI = (64, 92, 150, 255), (96, 128, 186, 255)
def tile_at(x):
    return (x * 16, 48)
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
for k, img in enumerate((floor(), wall(), window(), seat(), train_door())):
    sheet.alpha_composite(img, (16 * (5 + k), 48))
# --- buses ------------------------------------------------------------------
def stop_post(ox):
    rect(ox+7, 0, ox+8, 15, INK)
    rect(ox+7, 0, ox+7, 13, IRON_HI)
    rect(ox+5, 13, ox+10, 15, INK)
    rect(ox+6, 14, ox+9, 14, IRON)
    # timetable panel on the post
    rect(ox+4, 4, ox+11, 10, INK)
    rect(ox+5, 5, ox+10, 9, (240, 240, 232, 255))
    for y in (6, 8):
        rect(ox+6, y, ox+9, y, (120, 120, 132, 255))
def stop_sign(ox):
    rect(ox+7, 9, ox+8, 15, INK)
    rect(ox+7, 9, ox+7, 15, IRON_HI)
    ImageDraw.Draw(sheet).ellipse((ox+2, 0, ox+13, 11), fill=INK)
    ImageDraw.Draw(sheet).ellipse((ox+3, 1, ox+12, 10), fill=(244, 196, 48, 255))
    ImageDraw.Draw(sheet).ellipse((ox+5, 3, ox+10, 8), fill=(46, 120, 74, 255))
    rect(ox+6, 5, ox+9, 6, (244, 196, 48, 255))  # a little "H"
    rect(ox+6, 4, ox+6, 7, (244, 196, 48, 255))
    rect(ox+9, 4, ox+9, 7, (244, 196, 48, 255))
stop_post(64)
stop_sign(80)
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
be = bus_e()
sheet.alpha_composite(be.crop((16, 0, 32, 16)), (16 * 6, 0))   # 6 front e
sheet.alpha_composite(be.crop((0, 0, 16, 16)), (16 * 7, 0))    # 7 back e
bs = be.rotate(-90, expand=True)  # heading south: back on top
sheet.alpha_composite(bs.crop((0, 16, 16, 32)), (16 * 8, 0))   # 8 front s
sheet.alpha_composite(bs.crop((0, 0, 16, 16)), (16 * 9, 0))    # 9 back s
bn = be.rotate(90, expand=True)   # heading north: front on top
sheet.alpha_composite(bn.crop((0, 0, 16, 16)), (16 * 10, 0))   # 10 front n
sheet.alpha_composite(bn.crop((0, 16, 16, 32)), (16 * 11, 0))  # 11 back n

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
te = taxi_e()
sheet.alpha_composite(te.crop((16, 0, 32, 16)), (16 * 1, 80))  # 81 front e
sheet.alpha_composite(te.crop((0, 0, 16, 16)), (16 * 2, 80))   # 82 back e
ts_ = te.rotate(-90, expand=True)
sheet.alpha_composite(ts_.crop((0, 16, 16, 32)), (16 * 3, 80))  # 83 front s
sheet.alpha_composite(ts_.crop((0, 0, 16, 16)), (16 * 4, 80))   # 84 back s
tn = te.rotate(90, expand=True)
sheet.alpha_composite(tn.crop((0, 0, 16, 16)), (16 * 5, 80))    # 85 front n
sheet.alpha_composite(tn.crop((0, 16, 16, 32)), (16 * 6, 80))   # 86 back n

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
fe = ferry_e()
sheet.alpha_composite(fe.crop((16, 0, 32, 16)), (16 * 10, 48))  # 58 bow e
sheet.alpha_composite(fe.crop((0, 0, 16, 16)), (16 * 11, 48))   # 59 stern e
fs = fe.rotate(-90, expand=True)  # 16x32, heading south: stern on top
sheet.alpha_composite(fs.crop((0, 16, 16, 32)), (16 * 12, 48))  # 60 bow s
sheet.alpha_composite(fs.crop((0, 0, 16, 16)), (16 * 13, 48))   # 61 stern s
fn = fe.rotate(90, expand=True)   # heading north: bow on top
sheet.alpha_composite(fn.crop((0, 0, 16, 16)), (16 * 14, 48))   # 62 bow n
sheet.alpha_composite(fn.crop((0, 16, 16, 32)), (16 * 15, 48))  # 63 stern n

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
for k, img in enumerate([deck(), Image.new("RGBA", (16, 16), (0, 0, 0, 0)), bench(), gangway()] + [rail(m) for m in RAIL_MASKS]):
    sheet.alpha_composite(img, (16 * k, 96))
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
hull = [
    masked_deck(lambda x, y: y >= x),                       # ne: below the falling diagonal
    masked_deck(lambda x, y: y <= 16 - x),                  # se: above the rising diagonal
    masked_deck(lambda x, y: y >= x and y <= 16 - x),       # e: the tip
    masked_deck(lambda x, y: (x - 16) ** 2 + (y - 16) ** 2 <= 256),  # nw: rounded corner
    masked_deck(lambda x, y: (x - 16) ** 2 + y ** 2 <= 256),         # sw
]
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
for k, img in enumerate(hull + [roof(m) for m in ROOF_MASKS] + [funnel()]):
    sheet.alpha_composite(img, (16 * k, 112))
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
pe = plane_e()
planes = (pe, pe.rotate(-90), pe.rotate(90))  # east, south, north
for k, img in enumerate(planes):
    for i in range(9):
        r, c = divmod(i, 3)
        n = 128 + 9 * k + i
        sheet.alpha_composite(img.crop((16 * c, 16 * r, 16 * c + 16, 16 * r + 16)), (16 * (n % 16), 16 * (n // 16)))
def at_tile(n): return (16 * (n % 16), 16 * (n // 16))
# The departures board: a post, and a dark board with amber lines above.
post = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
dp = ImageDraw.Draw(post)
dp.rectangle((6, 0, 9, 15), fill=INK); dp.rectangle((7, 0, 8, 13), fill=IRON); dp.rectangle((4, 13, 11, 15), fill=INK)
board = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
db = ImageDraw.Draw(board)
db.rectangle((0, 2, 15, 13), fill=INK); db.rectangle((1, 3, 14, 12), fill=(30, 34, 44, 255))
for y in (5, 8, 11):
    db.line((3, y, 12, y), fill=(255, 186, 60, 255))
db.rectangle((6, 14, 9, 15), fill=INK)
ASPH = (70, 72, 82, 255)
def asphalt():
    t = Image.new("RGBA", (16, 16), ASPH)
    rr = random.Random(11)
    for _ in range(24):
        t.putpixel((rr.randrange(16), rr.randrange(16)), (82, 84, 96, 255))
    return t
runway = asphalt()
mark = asphalt(); ImageDraw.Draw(mark).rectangle((0, 7, 15, 8), fill=(240, 240, 236, 255))
edge_n = asphalt(); de = ImageDraw.Draw(edge_n)
de.rectangle((0, 1, 15, 2), fill=(240, 240, 236, 255)); de.rectangle((7, 0, 8, 0), fill=(255, 220, 90, 255))
edge_s = edge_n.transpose(Image.FLIP_TOP_BOTTOM)
apron = Image.new("RGBA", (16, 16), (178, 178, 172, 255))
da = ImageDraw.Draw(apron)
da.line((0, 15, 15, 15), fill=(150, 150, 146, 255)); da.line((15, 0, 15, 15), fill=(150, 150, 146, 255))
for k, img in enumerate((post, board, runway, mark, edge_n, edge_s, apron)):
    sheet.alpha_composite(img, at_tile(155 + k))
# --- puzzle pieces -------------------------------------------------------------
WOOD, WOOD_HI, WOOD_SH = (150, 98, 56, 255), (186, 128, 76, 255), (108, 68, 40, 255)
STONE, STONE_HI, STONE_SH = (128, 128, 140, 255), (166, 166, 178, 255), (92, 92, 104, 255)
def lever(on):
    t = Image.new("RGBA", (16, 16), (0, 0, 0, 0))
    d = ImageDraw.Draw(t)
    d.rectangle((3, 9, 12, 14), fill=INK)           # the base
    d.rectangle((4, 10, 11, 13), fill=STONE)
    d.line((4, 10, 11, 10), fill=STONE_HI)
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
    d.rectangle((3, 4, 12, 12), fill=STONE_SH if down else STONE)
    if not down:
        d.line((3, 4, 12, 4), fill=STONE_HI)
        d.line((3, 12, 12, 12), fill=STONE_SH)
    d.rectangle((6, 7, 9, 9), fill=(80, 80, 92, 255) if down else STONE_HI)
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
        d.rectangle((0, 0, 1, 15), fill=STONE_SH)
        d.rectangle((14, 0, 15, 15), fill=STONE_SH)
        return t
    d.rectangle((1, 1, 14, 15), fill=WOOD)
    for x in (5, 10):
        d.line((x, 1, x, 15), fill=WOOD_SH)
    for y in (4, 11):                                 # iron bands
        d.rectangle((1, y, 14, y + 1), fill=STONE_SH)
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
    d.rectangle((6, 7, 9, 8), fill=STONE_SH)           # the handle
    return t
for k, img in enumerate((lever(False), lever(True), plate(False), plate(True), block(), door(False), door(True), hatch())):
    sheet.alpha_composite(img, at_tile(162 + k))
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
for m in range(16):
    sheet.alpha_composite(fence(m), (16 * m, 64))
rnd = random.Random(7)
ballast = Image.new("RGBA", (16, 16), (138, 128, 116, 255))
for _ in range(70):
    x, y = rnd.randrange(16), rnd.randrange(16)
    ballast.putpixel((x, y), rnd.choice([(110, 102, 94, 255), (164, 154, 140, 255), (124, 114, 104, 255)]))
sheet.alpha_composite(ballast, (0, 80))
# --- the carrier's cart --------------------------------------------------------
HORSE, HORSE_SH, HORSE_HI = (150, 96, 58, 255), (112, 70, 42, 255), (182, 124, 80, 255)
MANE = (60, 40, 30, 255)
PLANK, PLANK_SH, PLANK_HI = (176, 128, 80, 255), (136, 94, 56, 255), (206, 160, 106, 255)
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
    d.rectangle((1, 4, 14, 11), fill=PLANK)
    d.line((1, 4, 14, 4), fill=PLANK_HI)
    d.line((1, 11, 14, 11), fill=PLANK_SH)
    d.rounded_rectangle((2, 5, 10, 10), radius=2, fill=CANVAS)
    d.line((3, 10, 9, 10), fill=CANVAS_SH)
    for x in (5, 8):
        d.line((x, 5, x, 10), fill=CANVAS_SH)
    d.rectangle((12, 5, 14, 10), fill=PLANK_SH)            # the driver's bench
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
ce = cart_e()
sheet.alpha_composite(ce.crop((16, 0, 32, 16)), at_tile(170))   # 170 cart front e (the horse)
sheet.alpha_composite(ce.crop((0, 0, 16, 16)), at_tile(171))    # 171 cart back e (the wagon)
cs = ce.rotate(-90, expand=True)
sheet.alpha_composite(cs.crop((0, 16, 16, 32)), at_tile(172))   # 172 cart front s
sheet.alpha_composite(cs.crop((0, 0, 16, 16)), at_tile(173))    # 173 cart back s
cn = ce.rotate(90, expand=True)
sheet.alpha_composite(cn.crop((0, 0, 16, 16)), at_tile(174))    # 174 cart front n
sheet.alpha_composite(cn.crop((0, 16, 16, 32)), at_tile(175))   # 175 cart back n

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
for k, img in enumerate((campfire(0), campfire(1), rubble(), column(), cave_water(0), cave_water(1), tent(),
                         dread_bat(), broodmother(), ogre(), crag(), cave_mouth())):
    sheet.alpha_composite(img, at_tile(176 + k))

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
archive = [a_wall(), a_face(), a_floor(), a_floor(True), wet_floor(), dry_pit(),
           a_water(False, 0), a_water(False, 1), a_water(True, 0), a_water(True, 1),
           shelf(), fallen_books(), lectern(), pages(), sluice(False), sluice(True)]
for k, img in enumerate(archive):
    sheet.alpha_composite(img, at_tile(188 + k))                        # 188..203
for k, lit in enumerate((False, True)):                                 # 204-205/220-221, 206-207/222-223
    w = ward(lit)
    base = 204 + 2 * k
    sheet.alpha_composite(w.crop((0, 0, 16, 16)), at_tile(base))
    sheet.alpha_composite(w.crop((16, 0, 32, 16)), at_tile(base + 1))
    sheet.alpha_composite(w.crop((0, 16, 16, 32)), at_tile(base + 16))
    sheet.alpha_composite(w.crop((16, 16, 32, 32)), at_tile(base + 17))
for k, img in enumerate((silt_crab(), brine_eel(), drowned_clerk(), warden())):
    sheet.alpha_composite(img, at_tile(208 + k))                        # 208..211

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
for k, icon in enumerate(("inn", "shop", "archive")):
    sheet.alpha_composite(plaque(icon), at_tile(212 + k))               # 212..214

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
coast = [sand(), sand(True), wet_sand(), rock_pool(), sea(False, 0), sea(False, 1), sea(True, 0), sea(True, 1),
         tide_stone(), boat(),
         cultist((44, 86, 110, 255), (150, 230, 220, 255)),
         cultist((30, 60, 80, 255), (232, 196, 72, 255), staff=True),
         cultist((90, 40, 60, 255), (150, 230, 220, 255), staff=True, crown=True)]
for k, img in enumerate(coast):
    sheet.alpha_composite(img, at_tile(224 + k))                        # 224..236
sheet.save(out)

def prop(name, typ, value):
    return {"name": name, "type": typ, "value": value}
tiles = [
    {"id": 2, "properties": [prop("solid", "bool", True), prop("above", "int", 3), prop("name", "string", "lamp_post")]},
    {"id": 3, "properties": [prop("light", "float", 3.5)]},
    {"id": 4, "properties": [prop("solid", "bool", True), prop("above", "int", 5), prop("name", "string", "bus stop")]},
]
for k, name in enumerate(("taxi front e", "taxi back e", "taxi front s", "taxi back s", "taxi front n", "taxi back n")):
    tiles.append({"id": 81 + k, "properties": [prop("name", "string", name)]})
for k, name in enumerate(("bus front e", "bus back e", "bus front s", "bus back s", "bus front n", "bus back n")):
    tiles.append({"id": 6 + k, "properties": [prop("name", "string", name)]})
tiles += [{"id": 16 + m, "properties": [prop("name", "string", f"rail {m}")]} for m in range(16)]
tiles += [{"id": 32 + m, "properties": [prop("name", "string", f"pier {m}")]} for m in range(16)]
for k, name in enumerate(("train car h", "train car v", "train loco e", "train loco s", "train loco n",
                          "train floor", "train wall", "train window", "train seat", "train door")):
    ps = [prop("name", "string", name)]
    if name in ("train wall", "train window", "train seat", "train door"):
        ps.append(prop("solid", "bool", True))
    tiles.append({"id": 48 + k, "properties": ps})
for k, name in enumerate(("ferry bow e", "ferry stern e", "ferry bow s", "ferry stern s", "ferry bow n", "ferry stern n")):
    tiles.append({"id": 58 + k, "properties": [prop("name", "string", name)]})
for k, name in enumerate(["ferry deck", "ferry sea", "ferry bench", "ferry gangway"] + [f"ferry rail {m}" for m in RAIL_MASKS]):
    ps = [prop("name", "string", name)]
    if name != "ferry deck":
        ps.append(prop("solid", "bool", True))
    tiles.append({"id": 96 + k, "properties": ps})
for k, name in enumerate(["ferry hull ne", "ferry hull se", "ferry hull e", "ferry hull nw", "ferry hull sw"]
                         + [f"ferry roof {m}" for m in ROOF_MASKS] + ["ferry funnel"]):
    tiles.append({"id": 112 + k, "properties": [prop("name", "string", name), prop("solid", "bool", True)]})
for k, name in enumerate(["plane e", "plane s", "plane n"]):
    for i in range(9):
        tiles.append({"id": 128 + 9 * k + i, "properties": [prop("name", "string", f"{name} {i}")]})
tiles.append({"id": 155, "properties": [prop("name", "string", "departures"), prop("solid", "bool", True), prop("above", "int", 156)]})
for k, name in enumerate(["runway", "runway mark", "runway edge n", "runway edge s", "apron"]):
    tiles.append({"id": 157 + k, "properties": [prop("name", "string", name)]})
for k, name in enumerate(("cart front e", "cart back e", "cart front s", "cart back s", "cart front n", "cart back n")):
    tiles.append({"id": 170 + k, "properties": [prop("name", "string", name)]})
for k, name in enumerate(["lever off", "lever on", "plate", "plate down", "block", "door closed", "door open", "hatch"]):
    tiles.append({"id": 162 + k, "properties": [prop("name", "string", name)]})
tiles += [{"id": 64 + m, "properties": [prop("name", "string", f"fence {m}"), prop("solid", "bool", True)]} for m in range(16)]
tiles.append({"id": 80, "properties": [prop("name", "string", "ballast"), prop("solid", "bool", True)]})  # no walking on the line in towns
tiles.append({"id": 176, "properties": [prop("name", "string", "campfire"), prop("solid", "bool", True), prop("light", "float", 2.5)],
              "animation": [{"tileid": 176, "duration": 160}, {"tileid": 177, "duration": 160}]})
tiles.append({"id": 177, "properties": [prop("solid", "bool", True)]})
tiles.append({"id": 178, "properties": [prop("name", "string", "rubble"), prop("solid", "bool", True)]})
tiles.append({"id": 179, "properties": [prop("name", "string", "column"), prop("solid", "bool", True)]})
tiles.append({"id": 180, "properties": [prop("name", "string", "cave water"), prop("terrain", "string", "deep")],
              "animation": [{"tileid": 180, "duration": 700}, {"tileid": 181, "duration": 700}]})
tiles.append({"id": 181, "properties": [prop("terrain", "string", "deep")]})
tiles.append({"id": 182, "properties": [prop("name", "string", "tent"), prop("solid", "bool", True)]})
for k, name in enumerate(("dread bat", "broodmother", "ogre")):
    tiles.append({"id": 183 + k, "properties": [prop("name", "string", name)]})
tiles.append({"id": 186, "properties": [prop("name", "string", "crag"), prop("solid", "bool", True)]})
tiles.append({"id": 187, "properties": [prop("name", "string", "cave_mouth"), prop("solid", "bool", True)]})
for tid, name, extra in ((188, "archive wall", [prop("solid", "bool", True)]),
                         (189, "archive face", [prop("solid", "bool", True)]),
                         (190, "archive floor", []), (191, "archive floor cracked", []),
                         (192, "wet floor", []), (193, "dry pit", [prop("solid", "bool", True)]),
                         (198, "bookshelf", [prop("solid", "bool", True)]),
                         (199, "fallen books", [prop("solid", "bool", True)]),
                         (200, "lectern", [prop("solid", "bool", True)]), (201, "pages", []),
                         (202, "sluice", [prop("solid", "bool", True)]),
                         (203, "sluice turned", [prop("solid", "bool", True)]),
                         (208, "silt crab", []), (209, "brine eel", []), (210, "drowned clerk", []), (211, "warden", [])):
    tiles.append({"id": tid, "properties": [prop("name", "string", name)] + extra})
tiles.append({"id": 194, "properties": [prop("name", "string", "archive shallows"), prop("terrain", "string", "shallow")],
              "animation": [{"tileid": 194, "duration": 600}, {"tileid": 195, "duration": 600}]})
tiles.append({"id": 195, "properties": [prop("terrain", "string", "shallow")]})
tiles.append({"id": 196, "properties": [prop("name", "string", "archive deep"), prop("terrain", "string", "deep")],
              "animation": [{"tileid": 196, "duration": 800}, {"tileid": 197, "duration": 800}]})
tiles.append({"id": 197, "properties": [prop("terrain", "string", "deep")]})
for tid, name, extra in ((224, "sand", []), (225, "sand shells", []), (226, "wet sand", []),
                         (227, "rock pool", [prop("solid", "bool", True)]),
                         (232, "tide stone", [prop("solid", "bool", True)]), (233, "boat", [prop("solid", "bool", True)]),
                         (234, "tidecaller", []), (235, "tide adept", []), (236, "high caller", [])):
    tiles.append({"id": tid, "properties": [prop("name", "string", name)] + extra})
tiles.append({"id": 228, "properties": [prop("name", "string", "sea shallow"), prop("terrain", "string", "shallow")],
              "animation": [{"tileid": 228, "duration": 650}, {"tileid": 229, "duration": 650}]})
tiles.append({"id": 229, "properties": [prop("terrain", "string", "shallow")]})
tiles.append({"id": 230, "properties": [prop("name", "string", "sea deep"), prop("terrain", "string", "deep")],
              "animation": [{"tileid": 230, "duration": 800}, {"tileid": 231, "duration": 800}]})
tiles.append({"id": 231, "properties": [prop("terrain", "string", "deep")]})
for k, role in enumerate(("inn", "shop", "archive")):
    tiles.append({"id": 212 + k, "properties": [prop("name", "string", role + " sign")]})
for k, state in enumerate(("broken", "mended")):
    base = 204 + 2 * k
    for i, part in enumerate((base, base + 1, base + 16, base + 17)):
        props = [prop("solid", "bool", True)]
        if i == 0:
            props.append(prop("name", "string", "ward " + state))
        if state == "mended":
            props.append(prop("light", "float", 2.0))
        tiles.append({"id": part, "properties": props})
ids = [t["id"] for t in tiles]
assert len(ids) == len(set(ids)), sorted(i for i in set(ids) if ids.count(i) > 1)
ts = {"type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "worlds",
      "tilewidth": 16, "tileheight": 16, "tilecount": 256, "columns": 16,
      "image": "../tiles/worlds.png", "imagewidth": 256, "imageheight": 256,
      "margin": 0, "spacing": 0, "tiles": tiles}
with open(tsj, "w") as f:
    f.write(json.dumps(ts, indent=1) + "\n")
