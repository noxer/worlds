"""Writes the inside of a taxi, assets/maps/detail/taxi.tmj:
    python3 tools/art/taxi_interior.py assets/maps/detail/taxi.tmj
An ordinary Tiled map afterwards. Conventions as on the train: map property
"vehicle"; a spawn "aboard"; objects of type "vehicle_exit" on the doors
(bump: taxi_exit); the back seat is a sign with dialog "train_seat" (rest
until there); the "train window" tiles show the way passing by."""
import sys
import tmj
out = sys.argv[1]
W, H = 8, 4
G = tmj.firstgids("worlds", "dungeon", "people")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
FLOOR, WALL, WINDOW, SEAT, DOOR = tmj.names("worlds", "train floor", "train wall", "train window", "train seat", "train door")
assert (FLOOR, WALL, WINDOW, SEAT, DOOR) == (53, 54, 55, 56, 57)
ground = [FLOOR] * (W * H)
def put(x, y, t): ground[y * W + x] = t
for x in range(W):
    put(x, 0, WALL if x in (0, W - 1) else WINDOW)
    put(x, H - 1, DOOR if x in (2, 5) else WALL)
for y in range(1, H - 1):
    put(0, y, WALL)
    put(W - 1, y, WINDOW)  # the windscreen
seats = [(1, 1), (2, 1), (3, 1)]  # the back seat
for x, y in seats:
    put(x, y, SEAT)
objs = tmj.Objects()
objs.spawn("aboard", 2, 2, "up")
for x in (2, 5):
    objs.vehicle_exit(f"exit_{x}", x, H - 1, "taxi_exit")
for x, y in seats:
    objs.sign(f"seat_{x}_{y}", x, y, "train_seat")
objs.npc("driver", 6, 1, tmj.person(G, "taxi_driver"), dialog="taxi_driver", facing="right")
tmj.write(out, W, H, G, [t + WORLDS for t in ground], objects=objs, properties=[("vehicle", "taxi")])
