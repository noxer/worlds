"""Writes an inn's room; by default Brookhaven's, the Sleeping Bee:
    python3 tools/art/inn.py OUT [KEEPER DOOR [TITLE MORNING [SPRITE]]]
    python3 tools/art/inn.py assets/maps/detail/inn.tmj
KEEPER is the keeper's name and dialog, DOOR the spawn outside the inn's
door (on the main map) the exit leads to, TITLE the inn's name, MORNING
the line when the party wakes there, SPRITE the keeper's name in people.py.
KEEPER and DOOR "-" make a generated place's inn: a "keeper" spawn (the
game puts the keeper there), a "guest" spawn and a way_back exit.
tools/art/regen.py has the arguments of each inn (inn, kettle,
village_inn).

An ordinary Tiled map afterwards. One room: the innkeeper at the end of her
counter, beds along the back wall. The spawn "bed" is where the party wakes
after a night here, or after a lost fight (if it was the last inn the
party slept at). Map properties: "inn", its name; "morning", the line when
the party wakes there."""
import sys
import tmj
out = sys.argv[1]
KEEPER = sys.argv[2] if len(sys.argv) > 2 else "innkeeper"
DOOR = sys.argv[3] if len(sys.argv) > 3 else "inn_door"
TITLE = sys.argv[4] if len(sys.argv) > 4 else "the Sleeping Bee"
MORNING = sys.argv[5] if len(sys.argv) > 5 else "Morning. Marta's knock wakes you; the room smells of bread."
SPRITE = sys.argv[6] if len(sys.argv) > 6 else "marta"
# The map the door leads out to (a detail map's name; "main" by default).
EXIT_MAP = sys.argv[7] if len(sys.argv) > 7 else "main"
W, H = 10, 9
G = tmj.firstgids("dungeon", "people")
DUNGEON = G["dungeon"]
WALL, FACE, TORCH, FLOOR, STEP, TABLE, STOOL, BED, BARREL = 0, 40, 29, 48, 49, 72, 73, 54, 66
plan = [
    "##########",
    "#==t==t==#",
    "#bfbfbfbf#",
    "#ffffffff#",
    "#ffffffrr#",
    "#cccfffff#",
    "#fffftsff#",
    "#ffffffff#",
    "####E#####",
]
assert all(len(r) == W for r in plan) and len(plan) == H
ground, deco, objs = [], [], tmj.Objects()
for y, row in enumerate(plan):
    for x, c in enumerate(row):
        if c == "#":
            ground.append(DUNGEON + WALL)
        elif c == "=":
            ground.append(DUNGEON + FACE)
        elif c == "t" and y == 1:
            ground.append(DUNGEON + TORCH)
        elif c == "E":
            ground.append(DUNGEON + STEP)
        else:
            ground.append(DUNGEON + FLOOR)
        deco.append({"b": DUNGEON + BED, "c": DUNGEON + TABLE, "r": DUNGEON + BARREL, "s": DUNGEON + STOOL}.get(c, 0) if y > 1 else 0)
        if y > 1 and c == "t":
            deco[-1] = DUNGEON + TABLE
if KEEPER == "-":  # a generated place's: a guest may sit here (see scene/villages.go)
    objs.spawn("guest", 7, 6, "left")
    objs.spawn("keeper", 4, 5, "down")  # the game puts a keeper here
else:
    objs.npc(KEEPER, 4, 5, tmj.person(G, SPRITE), dialog=KEEPER)
objs.spawn("entrance", 4, 7, "up")
objs.spawn("bed", 4, 3, "down")
if DOOR == "-":  # a generated place's: back out of the door the party came in by
    objs.way_back(4, 8)
else:
    objs.warp("exit", 4, 8, EXIT_MAP, DOOR)
props = [("inn", TITLE), ("morning", MORNING)] + ([("generated", True)] if DOOR == "-" else [("title", TITLE[0].upper() + TITLE[1:])])
if EXIT_MAP != "main":  # in a town that is not on the map of the world
    props.append(("offmap", True))
tmj.write(out, W, H, G, ground, deco, objects=objs, properties=props)
