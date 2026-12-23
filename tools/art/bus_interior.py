"""Writes the inside of a bus, assets/maps/detail/bus.tmj:
    python3 tools/art/bus_interior.py assets/maps/detail/bus.tmj
An ordinary Tiled map afterwards. Conventions as on the train: map property
"vehicle"; a spawn "aboard"; objects of type "vehicle_exit" on the doors
(bump: bus_exit); seats are signs with dialog "train_seat"; the "train
window" tiles (the top row: the bus's left side, the way it drives to the
right) show the road passing by."""
import sys
import tmj
out = sys.argv[1]
W, H = 12, 5
G = tmj.firstgids("worlds", "dungeon", "people")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
FLOOR, WALL, WINDOW, SEAT, DOOR = tmj.names("worlds", "train floor", "train wall", "train window", "train seat", "train door")
assert (FLOOR, WALL, WINDOW, SEAT, DOOR) == (53, 54, 55, 56, 57)
ground = [FLOOR] * (W * H)
def put(x, y, t): ground[y * W + x] = t
for x in range(W):
    put(x, 0, WALL if x in (0, W - 1) else WINDOW)
    put(x, H - 1, DOOR if x in (3, 9) else WALL)
for y in range(1, H - 1):
    put(0, y, WALL)
    put(W - 1, y, WINDOW)  # the windscreen
seats = [(x, y) for y in (1, 3) for x in range(1, 9) if not (y == 3 and x == 3)]
for x, y in seats:
    put(x, y, SEAT)
objs = tmj.Objects()
objs.spawn("aboard", 9, 2, "left")
for x in (3, 9):
    objs.vehicle_exit(f"exit_{x}", x, H - 1, "bus_exit")
for x, y in seats:
    objs.sign(f"seat_{x}_{y}", x, y, "train_seat")
objs.npc("driver", 10, 1, tmj.person(G, "bus_driver"), dialog="bus_driver", facing="right")
objs.npc("passenger_1", 5, 2, DUNGEON + 99, dialog="bus_passenger_1", facing="up")
tmj.write(out, W, H, G, [t + WORLDS for t in ground], objects=objs, properties=[("vehicle", "bus")])
