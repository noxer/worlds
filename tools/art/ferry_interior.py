"""Writes the ferry's deck, assets/maps/detail/ferry.tmj:
    python3 tools/art/ferry_interior.py assets/maps/detail/ferry.tmj
An ordinary Tiled map afterwards. Conventions as on the train: map property
"vehicle"; a spawn "aboard"; objects of type "vehicle_exit" on the gangways
(bump: ferry_exit); benches are signs with dialog "ferry_bench". The
"ferry sea" tiles round the deck, and the sea side of the hull tiles, show
the sea passing by (the game draws the world under them, and all round the
map)."""
import sys
import tmj
out = sys.argv[1]
W, H = 21, 9
G = tmj.firstgids("worlds", "dungeon", "people")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
DECK, SEA, BENCH, GANGWAY = tmj.names("worlds", "ferry deck", "ferry sea", "ferry bench", "ferry gangway")
N, E, S, Wd = 1, 2, 4, 8
RAIL = {m: tmj.named("worlds", f"ferry rail {m}") for m in (N, E, S, Wd, N | Wd, N | E, S | Wd, S | E)}
HULL_NE, HULL_SE, HULL_E, HULL_NW, HULL_SW = tmj.names(
    "worlds", "ferry hull ne", "ferry hull se", "ferry hull e", "ferry hull nw", "ferry hull sw")
ROOF = {m: tmj.named("worlds", f"ferry roof {m}") for m in (N | Wd, N, N | E, Wd, 0, E, S | Wd, S, S | E)}
FUNNEL = tmj.named("worlds", "ferry funnel")
assert (DECK, SEA, BENCH, GANGWAY, HULL_NE, HULL_SE, HULL_E, HULL_NW, HULL_SW, FUNNEL) == (
    96, 97, 98, 99, 112, 113, 114, 115, 116, 126)
assert list(RAIL.values()) == list(range(100, 108)) and list(ROOF.values()) == list(range(117, 126))
ground = [SEA] * (W * H)
def put(x, y, t): ground[y * W + x] = t
# The hull: a rounded stern at the left (column 1), straight sides along
# rows 1 and 7, and a pointed bow at the right (columns 16-19), sailing
# right along the middle row.
for y in range(1, 8):
    for x in range(1, 16):
        m = (N if y == 1 else 0) | (S if y == 7 else 0) | (Wd if x == 1 else 0)
        put(x, y, RAIL[m] if m else DECK)
put(1, 1, HULL_NW)
put(1, 7, HULL_SW)
for k, x in enumerate((16, 17, 18)):
    put(x, 1 + k, HULL_NE)
    put(x, 7 - k, HULL_SE)
    for y in range(2 + k, 7 - k):
        put(x, y, DECK)
put(19, 4, HULL_E)
gangways = (4, 12)
for x in gangways:
    put(x, 7, GANGWAY)
# The wheelhouse amidships.
cx0, cy0, cx1, cy1 = 7, 3, 10, 5
for y in range(cy0, cy1 + 1):
    for x in range(cx0, cx1 + 1):
        m = (N if y == cy0 else 0) | (S if y == cy1 else 0) | (Wd if x == cx0 else 0) | (E if x == cx1 else 0)
        put(x, y, ROOF[m])
put(8, 4, FUNNEL)
benches = [(x, y) for y in (3, 5) for x in (3, 4, 5, 12, 13, 14)]
for x, y in benches:
    put(x, y, BENCH)
objs = tmj.Objects()
objs.spawn("aboard", 6, 4, "down")
for x in gangways:
    objs.vehicle_exit(f"exit_{x}", x, 7, "ferry_exit")
for x, y in benches:
    objs.sign(f"bench_{x}_{y}", x, y, "ferry_bench")
objs.npc("passenger_1", 9, 2, DUNGEON + 87, dialog="ferry_passenger_1", facing="up")
objs.npc("passenger_2", 17, 4, tmj.person(G, "deckhand"), dialog="ferry_passenger_2", facing="right")
tmj.write(out, W, H, G, [t + WORLDS for t in ground], objects=objs, properties=[("vehicle", "ferry")])
