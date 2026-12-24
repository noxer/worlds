# Step 25: the last of the old art

Two things in the open world were still in the old style.

- **The sea's depths:** the map knows only shallow tiles and deep ones, and
  a slanting line between them was a staircase. What is drawn now follows
  all nine tiles round each one, so the line runs on smoothly, with a band
  of sloping ground between the two blues (`tools/art/depths.py`). Where one
  can wade and where one has to swim hasn't changed.
- **Ruins:** worn flagstones with cracks, moss, and grass where a slab is
  gone, instead of a blue castle floor; low broken walls that join up and
  crumble at their ends; pillars and heaps of stone to match. Their layout,
  guards and chests are as before.
- Both are only looks (`internal/world/looks.go`), so saved games are fine.
