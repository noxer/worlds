"""Draws assets/tiles/depths.png and assets/tilesets/depths.tsj: the open
sea where it goes from shallow to deep.

    python3 tools/art/depths.py assets/tiles/water.png assets/tiles/depths.png assets/tilesets/depths.tsj

The map only knows deep tiles and shallow ones, and a slanting line between
them is a staircase. So here a pixel's depth follows from all nine tiles
round it, smoothly (a quadratic B-spline, which reaches exactly that far, so
that neighbouring tiles always meet), and the line runs on across them. Both
kinds of tile change: "sea deep <mask>" and "sea shallow <mask>", the mask
saying which of the eight neighbours are of the other kind (its bits as in
edges.py, but every corner counts: 256 of each). The waves are water.py's,
frame by frame. The game picks the tiles (internal/world/looks.go)."""
import sys
import edges, tmj

FRAMES, DURATION, COLUMNS = 4, 350, 64            # water.py's
SHALLOW_AT, DEEP_AT, ROUGH = 0.36, 0.64, 0.14     # where the slope begins and ends


def weights(k):
    """How much the tile before, this one and the next count, at pixel k."""
    u = (k + 0.5) / 16
    return {-1: 0.5 * (1 - u) ** 2, 0: 0.5 + u * (1 - u), 1: 0.5 * u ** 2}


WEIGHTS = [weights(k) for k in range(16)]


def depth(deep, mask, x, y):
    """From 0, shallow all round, to 1."""
    other = sum(WEIGHTS[x][dx] * WEIGHTS[y][dy] for (dx, dy), b in edges.BITS.items() if mask & b)
    return 1 - other if deep else other


def main(water, png, tsj):
    from PIL import Image
    src = Image.open(water).convert("RGBA")
    names = {p["value"]: t["id"] for t in tmj.tileset("water")["tiles"] for p in t["properties"] if p["name"] == "name"}

    def frames(name):   # water.py has a kind of tile to a row, and a frame to a column
        y = names[name] // FRAMES * 16
        return [src.crop((16 * f, y, 16 * f + 16, y + 16)).load() for f in range(FRAMES)]

    shallow, deep = frames("battle 37"), frames("deep")
    calm = edges.SEA[2]
    rows = 512 * FRAMES // COLUMNS
    im, tiles = Image.new("RGBA", (16 * COLUMNS, 16 * rows)), []
    px = im.load()
    for k in range(512):
        is_deep, mask = k < 256, k % 256
        kind = "deep" if is_deep else "shallow"
        for f in range(FRAMES):
            i = k * FRAMES + f
            left, top = i % COLUMNS * 16, i // COLUMNS * 16
            for y in range(16):
                for x in range(16):
                    d = depth(is_deep, mask, x, y) + ROUGH * (edges.wobble(x, y, 21) - 0.5)
                    if d < SHALLOW_AT:
                        c = shallow[f][x, y]
                    elif d < DEEP_AT:
                        c = edges.SEA[1] if deep[f][x, y] == calm else edges.SEA_HI[1]
                    else:
                        c = deep[f][x, y]
                    px[left + x, top + y] = c
            e = {"id": i, "properties": tmj.props(([("name", f"sea {kind} {mask}")] if f == 0 else []) + [("terrain", kind)])}
            if f == 0:
                e["animation"] = [{"tileid": i + j, "duration": DURATION} for j in range(FRAMES)]
            tiles.append(e)
    im.save(png)
    tmj.dump(tsj, {"type": "tileset", "version": "1.10", "tiledversion": "1.11.0", "name": "depths",
                   "tilewidth": 16, "tileheight": 16, "tilecount": COLUMNS * rows, "columns": COLUMNS,
                   "image": "../tiles/depths.png", "imagewidth": 16 * COLUMNS, "imageheight": 16 * rows,
                   "margin": 0, "spacing": 0, "tiles": tiles})


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    main(*sys.argv[1:])
