"""Writes the cabin of an airliner, assets/maps/detail/plane.tmj:
    python3 tools/art/plane_interior.py assets/maps/detail/plane.tmj
An ordinary Tiled map afterwards. Conventions as on the train: map property
"vehicle"; a spawn "aboard"; an object of type "vehicle_exit" on the door at
the back (bump: plane_exit); seats are signs with dialog "plane_seat" (rest
until landing); the "train window" tiles along both sides show the view
(the ground near the airports, the clouds at cruise)."""
import sys
import tmj
out = sys.argv[1]
W, H = 18, 6
G = tmj.firstgids("worlds", "dungeon", "people")
WORLDS, DUNGEON = G["worlds"], G["dungeon"]
assert (WORLDS, DUNGEON) == (1, 257)
FLOOR, WALL, WINDOW, SEAT, DOOR = tmj.names("worlds", "train floor", "train wall", "train window", "train seat", "train door")
assert (FLOOR, WALL, WINDOW, SEAT, DOOR) == (53, 54, 55, 56, 57)
ground = [FLOOR] * (W * H)
def put(x, y, t): ground[y * W + x] = t
for x in range(W):
    edge = x in (0, 1, W - 3, W - 2, W - 1)
    put(x, 0, WALL if edge else WINDOW)
    put(x, H - 1, WALL if edge else WINDOW)
for y in range(1, H - 1):
    put(0, y, WALL)
    put(W - 1, y, WALL)
put(0, 2, DOOR)  # the door at the back, on the left
# Rows of seats either side of the aisle (row 3), the galley at the back
# and the cockpit door at the front.
seats = [(x, y) for y in (1, 2, 4) for x in range(3, W - 3)]
for x, y in seats:
    put(x, y, SEAT)
put(W - 2, 3, DOOR)  # the cockpit (locked: a wall to walk into)
objs = tmj.Objects()
objs.spawn("aboard", 2, 3, "right")
objs.vehicle_exit("exit", 0, 2, "plane_exit")
objs.sign("cockpit", W - 2, 3, "plane_cockpit")
for x, y in seats:
    objs.sign(f"seat_{x}_{y}", x, y, "plane_seat")
objs.npc("attendant", 9, 3, tmj.person(G, "attendant"), dialog="plane_attendant", facing="left")
objs.npc("passenger_1", 14, 3, DUNGEON + 87, dialog="plane_passenger_1", facing="up")
tmj.write(out, W, H, G, [t + WORLDS for t in ground], objects=objs, properties=[("vehicle", "plane")])
