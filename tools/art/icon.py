"""Draws the game's icon, Ari on the grass between two trees, from the
tile sheets:
    python3 tools/art/icon.py assets/tiles web
writes icon-180.png, icon-192.png and icon-512.png."""
import os, sys
from PIL import Image

if len(sys.argv) != 3:
    sys.exit(__doc__)
tiles, out = sys.argv[1:]
T = 16
town = Image.open(os.path.join(tiles, "tinytown.png")).convert("RGBA")
walk = Image.open(os.path.join(tiles, "walk.png")).convert("RGBA")
COLS = town.width // T


def tile(img, i, cols):
    return img.crop((i % cols * T, i // cols * T, i % cols * T + T, i // cols * T + T))


# Four tiles square; what matters is in the middle, as phones cut icons round.
pic = Image.new("RGBA", (4 * T, 4 * T))
for y in range(4):
    for x in range(4):
        pic.paste(tile(town, (0, 1, 0, 2)[(x + 2 * y) % 4], COLS), (x * T, y * T))
for x, y in ((0, 1), (3, 1), (0, 3), (3, 3)):    # bushes and trees round the edge
    pic.alpha_composite(tile(town, 16, COLS), (x * T, y * T))
    pic.alpha_composite(tile(town, 4, COLS), (x * T, (y - 1) * T))
ari = tile(walk, 0, walk.width // T).resize((2 * T, 2 * T), Image.NEAREST)
pic.alpha_composite(ari, (T, T))
for size in (180, 192, 512):
    big = pic.resize((512, 512), Image.NEAREST)
    big.resize((size, size), Image.LANCZOS if size != 512 else Image.NEAREST).convert("RGB").save(os.path.join(out, f"icon-{size}.png"), optimize=True)
