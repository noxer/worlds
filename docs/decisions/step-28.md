# Step 28: finding the way with the map and the quest log

There are no markers, and there will be none: no goal on the map, no arrow.
The quest log says where a place is, and the map is comfortable enough to
find it with that.

- **One language:** the map says what the spot under its cross is in the
  quest log's words, "800 m north of Marbridge", "46 km south-east of you".
  A tap picks a spot or a place. A test compares every distance and
  direction in the quest log with the world.
- **Every quest text names its place**, and where in it, if it is a town.
  Village jobs do too: "2.8 km east of Brookhaven".
- **The quest log over the map:** Enter (or a button) lays the quests' texts
  over the map one after another, and picking a quest in the menu opens the
  map with its text.
- **M opens the map** (it opened the menu before; Tab still does), as does a
  button beside the menu's.
- **Moving about:** arrows held or dragging; nine zooms in steps of two
  (keys, wheel, two fingers) instead of four in steps of eight. The widest
  view doesn't show the world twice any more. The map opens at the zoom it
  had last.
- **Paths, roads and railways** are drawn, those that are really there. They
  are found in the background (`infra.Chart`), so they turn up a moment
  after the land the first time.
- **Names** find room under, over or beside their dot, places visited first
  (in red). Villages show from further out than before.
- **Off the map:** Saltmere, Kelmouth, the Wolf Rocks and the Hollow Isle are
  places only Fenn's boat finds; the map says so (`offmap` on their maps).
- **The journal** scrolls when it is long (late in the game it ran off the
  screen), and the completed quests have a page of their own.
- `TestWalkThePaths` walks the paths to Marbridge and Greyfell tile by tile,
  and `TestEveryPlaceHasAWayIn` follows doors, stairs and boats to every
  hand-made place, so that nothing like Draymoor (step 26) comes back.
