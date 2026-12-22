"""Writes the template of the generated caves:
    python3 tools/art/wild_cave.py assets/maps/detail/wild_cave.tmj
All rock: the game carves each cave into an instance of it when the party
goes in (internal/gen/cave.go, internal/scene/caves.go). What it keeps is
the size, the arrival spawn ("entrance", near the bottom) and the way out
below it (back out of the cave's mouth)."""
import sys
import edges, tmj

W, H = 40, 30
EX, EY = 20, 27          # gen.Cave's entrance: keep in step with scene/caves.go
G = tmj.firstgids("worlds", "dungeon", "edges")
ROCK = edges.Edges(G["edges"]).named("mine top 0")
objs = tmj.Objects()
objs.spawn("entrance", EX, EY, "up")
objs.way_back(EX, EY + 1)
tmj.write(sys.argv[1], W, H, G, [ROCK] * (W * H), objects=objs,
          properties=[("title", "A cave"), ("generated", True), ("music", "mine")])
