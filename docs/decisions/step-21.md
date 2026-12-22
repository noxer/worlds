# Step 21: technical debt

Three surveys (the Go code, the Python map tools, the tests and CI) and
staticcheck found what to pay down. Most of it is done; what's left is
listed at the end.

## Faster

- **Loading the world** took 240 ms. A check that no warp starts or ends
  on a solid tile generated the chunks under every warp, Greyfell's 3 km
  off included, and so searched for roads. A hand-made patch's cell is now
  judged from the patch's own tiles: 12 ms.
- **Long roads' coarse searches are cached.** Deciding which blocks a road
  may cross ran one for every block. Infras of the same world share their
  route cache (only the generator's ask for it), so building the world
  again doesn't search again.
- **NPCs waiting for the party** replanned their way every half second,
  and each failed plan searched far. They now wait while the party stands
  where they are going, and wait longer after each failure.
- **Together,** the scene tests went from 45 s to 8 s, gen from 16 s to
  6 s and infra from 6 s to 3 s. The game streams chunks with fewer
  searches too.
- **Debug travel's cave-mouth stop** searches outwards instead of laying
  out every place in a 12 km square.

## Safer

- **CI now runs:**
  - `gofmt`, `go vet` and staticcheck (pinned);
  - the tests;
  - the race detector, only where there is concurrency (world, gen,
    infra). The scene suite no longer runs twice;
  - a check that tools/art still makes the committed maps and sheets;
  - both builds, with the published web flags.
- **CI settings:** CI runs on pull requests and on main, with a
  concurrency group, a timeout and read-only permissions.
- **Pages** deploys only after CI passed, and deploys the commit CI tested.
- **`make check`** runs what CI runs. Also new: `make lint`, `race`,
  `maps`, `check-maps` and `balance`.
- **The timing test** for chunk generation skips under the race detector.

## Tidier

- **The map tools:**
  - `tools/art/tmj.py` writes maps (skeleton, objects, tilesets) and looks
    worlds.tsj tiles up by name. Seventeen scripts use it.
  - `regen.py` runs every generator with its recorded arguments, and
    `--check` compares the results with the committed files.
  - Five maps are hand-made in Tiled, and listed as such.
  - Every output is byte-for-byte what it was.
- **The scene code:**
  - one way through a door;
  - one table for what generated doors and posts do;
  - one SplitMix64 hash, in geom, with the same values as before;
  - one helper for generated chests;
  - one way to find and to remove NPCs;
  - one off-screen check;
  - the debug keys in debug.go, with the chapter starts as data;
  - one table for each tier's content, so the tables can't drift apart;
  - the scene's tiles looked up once, with missing ones an error at load;
  - loading a game resets everything of the moment.
- **The scene tests:**
  - the shared helpers live in `harness_test.go`;
  - the battle harness has the quests, so tests no longer load the
    content twice;
  - places near the start are found from one constant (checked against
    the start spawn) and by name.
- **staticcheck's findings** are fixed: unused code, deprecated
  Ebitengine calls, a loop that only ever ran once, and a test comparing
  a value with itself.
- **ARCHITECTURE.md** lists the packages there are.

## The scene's parts

The `Explore` struct had about 75 fields in one list. They are now in
parts, embedded the way `vehicleState` already was, so code reads them as
before:

- **`kit`:** what the scene is made of (the world, sheets, dialogs, rules,
  items, shops, quests, sounds, tiles, and the wild's, villages' and
  debug starts' content), fixed once it is made;
- **`progress`:** what a save holds beside the party and the clock;
- **`walkState`**, **`camera`** and **`layers`:** walking, the view, and
  the images the world is drawn in;
- **`waterState`** and **`interiors`:** basins, sluices, tides and the
  ward; generated interiors' ways out and the cave last in;
- **`moment`:** banners, notices, a fight about to start. Loading a game
  clears it in one go.

## The tile sheet's registry

`worlds_sheet.py` placed its tiles by hand-picked numbers spread through
the script. Every slot is now one entry in `TILES`: its number, name,
drawing and properties. A slot or name used twice, a slot off the sheet
or a missing animation frame stops the script. `--free` lists the free
slots: 42, not the 21 the old notes said. The sheet is byte-for-byte what
it was.

## Content in assets

Content that was written in Go is in assets now, loaded and checked by
package content and handed to the scene in `ExploreConfig`:

- `wild.yaml`: the tier table (wild groups, the guards and chests of
  camps, ruins and caves, the named beasts), every kind's sprite (the
  beasts' too) and the beasts' names. Unknown kinds, sprites, sheets
  and items are load errors.
- `villages.yaml`: keeper and inn names, looks, the inn's price, shop
  names and stock, the visitors, the farmers' warnings, and the
  keepers' and farmers' dialogs. These are ordinary dialogs with
  `{placeholders}` the scene fills in (`dialog.Expand`); they are
  checked at load, filled in with sample values.
- `debug.yaml`: the chapter starts.

The picks from the seed are unchanged, and so is everything the game
makes from them. Left in Go: the wording of the inn and shop signs, the
chests' texts and the crowd's looks, which are short and tied to the
code that uses them, and the city keepers' urban looks (picked by
index from a function).

## Left for later

- **Test speed:** content is still loaded once per test, though that is
  now cheap. `TestDebugTravel` (under 3 s) spends its time generating the
  eight far places it jumps to, which is what it tests.
- **The debug starts' flags** are plain strings in `debug.yaml`, so
  renaming a flag's constant in Go doesn't rename them. The debug start
  tests would notice.
- **Fenn sits beside Maren** in Draymoor's inn, not "a seat further up" as
  the code says. It's cosmetic.
