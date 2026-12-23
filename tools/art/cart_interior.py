"""Writes the carrier's cart, assets/maps/detail/cart.tmj:
    python3 tools/art/cart_interior.py assets/maps/detail/cart.tmj
An ordinary Tiled map afterwards. Conventions as on the ferry: map property
"vehicle"; a spawn "aboard"; an object of type "vehicle_exit" at the tail
board (bump: cart_exit); the benches are signs with dialog "cart_seat".
The "ferry sea" tiles round the wagon are transparent: the game draws the
country passing by under them, all round (the cart rides along the middle
row, to the right). The horse walks ahead, the carrier on his bench."""
import sys
import tmj
out = sys.argv[1]
W, H = 13, 7
G = tmj.firstgids("worlds", "dungeon", "people")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
DECK, OPEN, BENCH, TAILBOARD = tmj.names("worlds", "ferry deck", "ferry sea", "ferry bench", "ferry gangway")
N, E, S, Wd = 1, 2, 4, 8
RAIL = {m: tmj.named("worlds", f"ferry rail {m}") for m in (N, E, S, Wd, N | Wd, N | E, S | Wd, S | E)}
HORSE = tmj.named("worlds", "cart front e")
assert (DECK, OPEN, BENCH, TAILBOARD, HORSE) == (96, 97, 98, 99, 170)
assert list(RAIL.values()) == list(range(100, 108))
ground = [OPEN] * (W * H)
deco = [0] * (W * H)
def put(layer, x, y, t): layer[y * W + x] = t
x0, y0, x1, y1 = 2, 1, 9, 5   # the wagon's bed, its sides railed
for y in range(y0, y1 + 1):
    for x in range(x0, x1 + 1):
        m = (N if y == y0 else 0) | (S if y == y1 else 0) | (Wd if x == x0 else 0) | (E if x == x1 else 0)
        put(ground, x, y, RAIL[m] if m else DECK)
put(ground, x0, 3, TAILBOARD)
benches = [(x, y) for y in (2, 4) for x in (4, 5, 6)]
for x, y in benches:
    put(ground, x, y, BENCH)
put(deco, 10, 3, HORSE)
objs = tmj.Objects()
objs.spawn("aboard", 4, 3, "right")
objs.vehicle_exit("tailboard", x0, 3, "cart_exit")
for x, y in benches:
    objs.sign(f"bench_{x}_{y}", x, y, "cart_seat")
objs.npc("carrier", 8, 3, tmj.person(G, "jory"), dialog="carrier", facing="right")
def gid(t): return t + WORLDS if t else 0
tmj.write(out, W, H, G, [gid(t) for t in ground], [gid(t) for t in deco], objects=objs,
          properties=[("vehicle", "cart")])
