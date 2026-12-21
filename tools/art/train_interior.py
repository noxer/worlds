"""Writes the inside of a train carriage, assets/maps/detail/train.tmj:
    python3 tools/art/train_interior.py assets/maps/detail/train.tmj
An ordinary Tiled map afterwards. Conventions: map property "vehicle"; a
spawn "aboard" where passengers arrive; objects of type "vehicle_exit" on the
doors (bump: train_exit); seats are signs with dialog "train_seat"; the
"train window" tiles show the world passing outside."""
import sys
import tmj
out = sys.argv[1]
W, H = 14, 6
G = tmj.firstgids("worlds", "dungeon")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
FLOOR, WALL, WINDOW, SEAT, DOOR = tmj.names("worlds", "train floor", "train wall", "train window", "train seat", "train door")
assert (FLOOR, WALL, WINDOW, SEAT, DOOR) == (53, 54, 55, 56, 57)
ground = [FLOOR] * (W * H)
def put(x, y, t): ground[y * W + x] = t
for x in range(W):
    put(x, 0, WALL if x in (0, 3, 6, 9, 13) else WINDOW)
    put(x, H - 1, DOOR if x in (3, 10) else WALL)
for y in range(1, H - 1):
    put(0, y, WALL)
    put(W - 1, y, WALL)
seats = [(x, y) for y in (1, 4) for x in range(1, W - 1) if x not in (3, 10)]
for x, y in seats:
    put(x, y, SEAT)
objs = tmj.Objects()
objs.spawn("aboard", 6, 2, "down")
for x in (3, 10):
    objs.vehicle_exit(f"exit_{x}", x, H - 1, "train_exit")
for x, y in seats:
    objs.sign(f"seat_{x}_{y}", x, y, "train_seat")
objs.npc("passenger_1", 2, 3, DUNGEON + 86, dialog="train_passenger_1", facing="up")
objs.npc("passenger_2", 11, 2, DUNGEON + 98, dialog="train_passenger_2", facing="down")
tmj.write(out, W, H, G, [t + WORLDS for t in ground], objects=objs, properties=[("vehicle", "train")])
