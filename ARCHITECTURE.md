# Architecture

A single-player 2D open-world RPG focused on exploration, puzzles, dialog
and quests, with turn-based tactical combat (movement and action points).
The world is planet-sized: a wrapping main map of millions of tiles, mixing
hand-made and procedurally generated content. It is built with Go and
[Ebitengine](https://ebitengine.org), with pixel art from
[Kenney](https://kenney.nl) (CC0). It targets desktop and browser (WASM);
mobile comes later.

> **Status.** Migration steps 1–4 are done: chunked wrapping world, terrain
> and movement modes, procedural generation with oceans, coastlines and
> islands, background streaming, the world clock with NPC schedules, and day
> and night. This document describes the target design; [Migration](#migration)
> lists what is left.

## Ground rules

- **Tile grid, 4 directions, everywhere.** 16×16 tiles. Exploration and
  combat use only up/down/left/right movement.
- **Logic is separate from rendering.** World, generation, navigation,
  entities, dialog, quests and combat don't import Ebitengine, so they are
  unit-tested headless. Scenes are tested by driving `Update` tick by tick
  with injected input (`input.Frame`).
- **Fixed timestep.** 60 ticks per second; 1 px per tick when walking.
- **Content is data.** Maps and patches are authored in
  [Tiled](https://www.mapeditor.org), and dialogs and quests in YAML.
  Everything is embedded with `go:embed`.
- **One world for everybody.** The world seed is fixed. The same game version
  generates the same world on every platform (see
  [Determinism](#determinism)).
- **Big coordinates.** Tile and pixel coordinates in the world are `int64`.
  Rendering is always relative to the camera, so values sent to the GPU stay
  small (float32 is only exact up to about 16.7 million).

## Maps

There are two kinds of maps. Both are built from **chunks** of 32×32 tiles.

**The main map** is the open world.
- It has a fixed size `W×H` tiles (multiples of the chunk size) and **wraps on
  both axes** (a torus). Walking off the east edge arrives in the west, and
  likewise north/south.
- All coordinate maths goes through one wrap helper:
  - positions are normalised to `[0,W)×[0,H)`;
  - distances and deltas use the shortest wrapped difference;
  - chunk coordinates wrap too.

**Detail maps** are the small places reached through warps: building
interiors, caves, dungeons, and vehicle interiors.
- They are bounded and don't wrap.
- They use the same chunk storage and code paths, but are fully loaded while
  in use.
- A detail map is a **template**. It can have several **instances** (every
  ship of one class shares an interior layout; procedural dungeons are
  instances of a generator). Each instance has its own state.

```go
type MapRef struct { Template MapID; Instance uint64 } // Instance 0 for singletons
type Pos    struct { Map MapRef; X, Y int64 }          // main map: Map.Template == "main"
```

**Anchor.** Every detail-map instance is anchored at a main-map position: a
building's entrance, a cave's mouth, or a vehicle's current position (which
moves). The anchor of wherever the party is decides what part of the main
map is streamed and simulated, and where the party appears on the world map.

### Chunk resolution

Each main-map chunk is produced by the same pipeline, which runs lazily and
is cached:

```
chunk(cx, cy) = generate(worldSeed, cx, cy)  // procedural base
              ← patches                      // hand-made tiles win, cell by cell
              ← save deltas                  // opened chests, cut trees, moved blocks
```

- A chunk fully covered by patches skips generation.
- A chunk with no patch is purely procedural.
- Most interesting chunks are mixed, for example a hand-drawn coastline with
  generated ocean around it.

The result of resolving a chunk:
- **Tile layers:** ground, decoration, and overhead (drawn above characters,
  no collision).
- **Terrain grid:** one terrain type per cell (deep water, shallow water,
  sand, grass, rock, rail, …), used for movement rules.
- **Objects:** spawns, warps, NPCs, signs, puzzle objects.
- **Portals:** the chunk's border entry/exit points for long-distance
  navigation.

### Hand-made content: patches

- **What a patch is:** a Tiled map covering part of the main map (a town, an
  island, an oasis, a coastline). Patches are placed through `.world` files at
  any tile offset. They don't need to align to chunks and may straddle the
  wrap seam.
- **Painted cells override generated ones.** An empty cell in a patch means
  "generated". A special *void* tile means "explicitly nothing generated
  here".
- **Patches declare their terrain**, via per-tile terrain properties in the
  tileset. The generator treats that terrain as a fixed constraint and blends
  into it over a strip a few tiles wide, so coastlines and roads continue
  across the seam.
- **Patch objects:**

  | Object type | Meaning |
  |---|---|
  | `spawn`, `warp`, `npc`, `sign` | as in detail maps |
  | any object with `bump: <dialog>` | walking into it shows that dialog's first line as a passive notice: no confirmation, it disappears when the party moves or turns away (e.g. a locked door) |
  | `reserve` | the generator places no features here |
  | `pool` | an area where pool patches (below) may be placed |
  | `road_end` | a gate on the patch border where generated paths and roads arrive (see Infrastructure) |

  Patch properties: `surround` and `margin` (below), `settlement` (a
  tier: the patch is a hand-made settlement, see Infrastructure), and
  `wayside` (it was put beside a path, so ways don't go round it).

- **Surroundings:** a patch can set `surround: land` or `surround: ocean`
  with a `margin` (tiles, default 8). Within the margin the generator puts
  land or water, so a coastline never runs into a hand-made town and an
  island always sits in water. The depth of that water still comes from the
  elevation: an island in the shallows can be reached by swimming.
- **Pool patches** (`maps/pool`, `pool:` in `world.yaml`): generic hand-made
  pieces (small islands now; ruins, oases later) that the world places by
  itself. Each 512×512 area gets at most one, chosen by `weight` from the
  seed and the area's coordinates, at a random spot where the generator
  reports open deep sea for the piece plus its margin, and never near a
  hand-placed patch. Pool patches can't contain objects yet (they would need
  one instance per placement).

### Procedural content: generation levels

Each level is a pure function of the world seed and coordinates, so nothing
is computed for the whole planet up front.

1. **World level** (one cell spans many chunks): elevation, temperature,
   moisture, and from those the biome.
   - It uses **tileable noise**, periodic in `W` and `H`, so the wrap is
     seamless.
   - It can be evaluated for any location in O(1).
   - The world map is rendered from this level.
2. **Area level** (blocks of 64×64 chunks, generated on demand and cached):
   anything that needs a view wider than one chunk.
   - Rivers, and the routes of roads, rail lines and sea lanes (see
     Infrastructure).
   - Placing pool patches.
   - Reserving space around fixed patches, so a generated continent never runs
     into a hand-made island.
   - Checking that every entrance and island can be reached; the generator
     clears obstacles where a check fails.
3. **Chunk level:** tile detail.
   - Terrain from levels 1 and 2 plus the patch constraints.
   - Coastline and other edge tiles chosen by an *autotiler* from the terrain
     sets defined on the tileset (Tiled "Wang sets"), so swapping the art
     doesn't touch the generator.
   - Decorations scattered with an even-spacing algorithm (Poisson disk).
   - A chunk reads only levels 1–2 and the patches, so chunks can be
     generated in any order, in the background.

**Multi-tile features.** Some art spans several tiles: tall trees and the
well have a top half that belongs on the overhead layer one tile above the
bottom half. The tileset declares this, not code: the bottom tile gets the
integer tile property `above` naming its top tile (set in Tiled's tileset
editor, next to `solid`).
- Patches and detail maps are checked when they load. A lower part without
  its upper part above, a lower part in the top row, or a floating upper part
  is a load error naming the file and cell.
- Generators look up tops with `Tilesets.Above`. They decide a feature from
  the coordinates of its root cell, wrap every neighbouring coordinate they
  look at (`ChunkBuilder.Wrap`), and check `ChunkBuilder.Painted` so that a
  feature never gets cut in half by a patch. Where there isn't room, they use
  a one-tile variant instead.
- The content test scans generated land, including the world's seams, for
  incomplete objects, using the same tileset data.

**Tile animations.** Animations are defined in Tiled's tileset editor
(frames of the same tileset, each with a duration) and stored in the `.tsj`.
Maps and generators place the animated tile; only rendering picks the
current frame, from a clock that counts game ticks. Collision, terrain and
`above` always come from the placed tile, and a content test checks that
all frames agree with it. Animations run in sync (water) unless the tile
property `phase: random` gives every cell its own offset (flowers, torches).
If chunks are ever pre-rendered to images for speed, animated tiles get a
separate pass on top.

**Day and night.** One global time for the whole world (`sim.LightAt`);
local time by longitude can come later, as an offset, when airplanes make
it noticeable.
- **Ambient light:** daylight from 07:30 to 17:30, night (about 40%
  brightness, blue) from 20:30 to 04:30, with violet and warm tones at dawn
  and dusk, blended per game minute.
- **Maps:** the main map follows the time. Detail maps have the map property
  `lighting`: `indoor` (the default, always lit), `outdoor` (follows the
  time) or `dark` (caves, always night).
- **Light sources:** the tile property `light` (radius in tiles, a float) and
  optionally `light_color` (a Tiled color; warm lamp light by default). Lamp
  posts in our own sheet and the Tiny Town house windows have it. They glow
  as strongly as it is dark.
- **Rendering:** after the world, a light map at game resolution is
  multiplied over it: filled with the ambient colour, each glow blended in
  towards its light colour in four hard bands, so it suits the pixel art. In
  full daylight the pass is skipped. The UI is drawn afterwards, unlit.
- F3 (or I, as browsers take F3) shows the brightness; with the overlay on,
  N skips an hour, and T
  jumps to the nearest generated village, town and city in turn, then home.

**Art tools.** Derived art is generated by scripts in `tools/art/` and
committed: `water.py` builds the animated water tileset (`water.png`/`.tsj`)
from Kenney's Tiny Battle water tiles, moving the wave highlights and
keeping shore foam still, in the colours of `edges.py`'s sea, and adds deep water with a full set of
deep-to-shallow transitions (4 edges, 4 rounded outer corners, 4 inner
corners, named after where the shallow water is: `deep n`, `deep nw`,
`deep inner nw`, ...). The script prints the tile index of each name; the
coastline autotiler of the generator will use these sets. `worlds_sheet.py`
draws the project's own tiles and writes `worlds.tsj`: bicycle, scooter,
lamp post, and the rail and pier sets, generated for all 16 combinations of
connected sides (named `rail <mask>`, `pier <mask>`, N=1, E=2, S=4,
W=8), the train and ferry outsides and insides, the railway fence and
ballast. `edges.py` draws the edge sets (`edges.png`): water, shores, quays, rocks,
walls, sunken floors, cobbles and the fog's edge in all 47 ways the
neighbours can lie, named `<set> <mask>`, and variants of plain floors. The
scripts of the towns, dungeons and caves pick tiles with its `Edges`; the
game picks from the same sets where the ground changes (`scene/edges.go`):
high water in basins and tides, the fog's edge, and generated caves.
`people.py` draws the party and everyone with a name (`people.png`), a line
each: parts (face, hair, clothes, hat, things held) and colours; maps take
them by name (`tmj.person`), the game by `entity.Walker`, and nameless people
stay Tiny Dungeon's. New people go at the end of its list. `walk.py` draws
the same people facing down, up and to the side, standing and in two steps
(`walk.png`); its `VIEWS` say how each part looks from behind and the side. An
NPC placed with a tile of the people sheet walks with them
(`entity.SpriteOf`); everyone else has only a front, and hops.
The main map holds plain tiles instead (a cobble, bare earth, a crag, grass),
as the generator, prefabs and patches put them down without knowing of each
other; `world.Looks` joins them up as they are drawn, and lays darker meadows
over the grass by a noise. It changes looks only, never what is solid or wet.
`prefabs.py` writes the
starting set of village prefabs (`assets/maps/prefabs`), which are ordinary
Tiled maps from then on. The map generators share `tmj.py` (the map skeleton,
firstgids from the tilesets' tile counts, objects, and `tmj.named`, which
looks a tile up by its `name` property as `Tilesets.Named` does).
`regen.py` runs every generator with the arguments its maps were made with
(`make maps`), and `regen.py --check` (`make check-maps`) checks that the
committed maps and sheets are exactly what they make; it lists the maps
drawn by hand in Tiled, which it leaves alone. The sheets need Pillow
(`tools/art/requirements.txt`); `--maps-only` skips them.

**The `earth` generator (implemented).**
- **World level:** elevation from tileable value noise in integer
  arithmetic (`gen.Field`), with octaves from 131,072 tiles (continents) down
  to 8 tiles (coastline detail). Below `SeaLevel` is water, below
  `DeepLevel` deep water. `Preview` gives this level cheaply for any
  position (overview and world maps).
- **Chunk level:** per-cell classes for the chunk plus a 6-tile margin.
  Painted patch cells are fixed constraints, and surroundings force land or
  water. Cleanup passes then make sure the art always fits:
  - water and land cells come in 2×2 blocks (no one-tile channels, spits or
    islets);
  - deep water only where all eight neighbours are water;
  - deep water also comes in 2×2 blocks.
- **Autotiling:** water cells get Kenney's shore tiles chosen from the land
  around them, including single and double inner corners; deep cells get
  the deep-to-shallow transitions. Tiles are looked up by their `name`
  property in the water tileset. Neighbourhoods without exact art fall back
  to the closest tile (about 1 in 16,000 cells).
- **Land:** grass, flowers and trees from the grassland generator. Tall trees
  only where there is land above them.
- **Speed:** about 1.2 ms per chunk.

`cmd/worldmap` renders any part of the world to a PNG: terrain colours,
real tile art (`-tiles`), or a whole-planet preview (`-step 1024`). It is the
tool for choosing where hand-made content goes.

Generators are registered by name (`earth`, `grassland`). Later biomes
(desert, forest, mountains) become land generators chosen from further
noise fields (temperature, moisture).

### Infrastructure: settlements and networks

Settlements, roads, rail lines, power lines and cities are generated in
layers. Implemented (package `infra`, drawn by `cmd/worldmap -infra`):
settlements, the network graphs with their routes, and paths and roads as
tiles, villages, rail lines, harbours, and towns and cities. Planned:
highways as tiles, districts with their own block grids, city transit,
power lines. Each layer is a pure function of the seed, the terrain preview and
the layers above it, so any place can still be computed on its own and
chunks stay independent.

**1. Settlements (world level).** A hierarchy of grids, one per tier:

| Tier | One candidate per | Apart on foot | On the planet | Across | Gets |
|---|---|---|---|---|---|
| Metropolis | 131072² tiles | 10 h | 28 | up to 2,000 tiles (63 chunks) | airport, harbour, rail hub, a metro line |
| City | 65536² tiles | 5 h | 87 | 800–1,200 tiles | rail station, harbour on the coast, trams |
| Town | 16384² tiles | 75 min | 1,229 | 300–600 tiles | bus stop, maybe a ferry |
| Village | 4096² tiles | 20 min | 16,405 | 100–200 tiles | dirt road |
| Point of interest | 1024² tiles | 5 min | about 150,000 | a few chunks at most | farm, camp, ruin, cave entrance, shrine |

A tile is taken as about a metre (a person fills one), so a megacity is
about 2 km across: 9 minutes to cross on foot. Settlements are dense
islands in wide countryside.

Walking covers 3.75 tiles per second, so villages are about 20 minutes
apart on foot (10 by bike); beyond that, public transport is the way to
travel. The counts are those of the shipped seed (52% of the planet is
land). Points of
interest keep the walk between villages from being empty: small prefabs
(and later quest hooks) on a dirt path or none, not part of the transport
networks. Pool patches (ponds, islets) stay at their finer grid.

- **Choosing a site:** each grid cell derives six candidate spots from the
  seed hash, kept 15% away from the cell border (so a tier's settlements
  are at least 30% of a cell apart), and scores them from the elevation:
  dry centre, at least 13 of 16 samples around the footprint on land, flat,
  a bonus by the coast. The best one wins, or none; small tiers also leave
  some cells empty by chance (points of interest 30%, villages 10%).
  Later: rivers, valleys, climate.
- **Cost:** "which settlements are near (x, y)" is O(1) anywhere.
- **Footprints:** a settlement has a centre, a size from its tier and seed,
  and an outline distorted by noise and clipped by coast and steep terrain.
  A bigger settlement wins over smaller candidates closer than both radii
  plus a quarter of the smaller tier's cell (bigger tiers are looked up
  first, recursively, and cached). Later, villages inside a city's
  footprint become old-town districts instead.
- **Hand-made towns** register as fixed settlements of a tier with the
  patch property `settlement` (Brookhaven: `village`), centred on the patch,
  and suppress generated candidates of their tier and smaller nearby.

**2. Networks (area level).** One graph per network, each a *relative
neighbourhood graph* over its tiers: two settlements connect unless a third
lies closer to both. It looks natural (no criss-cross shortcuts), contains
the minimum spanning tree (so it is connected), and with a maximum edge
length per network every edge can be computed from nearby settlements only.
- **Highways** between cities; **roads** from towns; **dirt roads** to
  villages.
- **Rail** between cities and metropolises.
- **Sea lanes** between harbours, routed over water. They connect islands
  and continents where the edge length cap ends the road graph.
- **Flight paths** between airports: straight lines on the torus.

Maximum edge lengths: paths 10,240 tiles, roads 40,960, highways
163,840, rail 131,072, sea lanes 40,960; flights any. An edge also needs a
route, so land networks end at deep sea. A sea lane is only kept where at
least 60% of the straight line is water (along a coast, roads do the job).

**Route shape:** A* on a grid of 32 tiles (paths), 64 (roads) or 128
(highways, rail, sea lanes), 8 directions. The result is a polyline per
edge, keyed by its two settlements, computed on demand and cached.
- **Costs:** flat land 100 per unit of length; shallow water 6–12 times
  that (bridges); deep water impassable for land networks except at the
  ends (a town on the shore). Slopes are measured on the relief's smooth
  height (only the octaves of 2,048 tiles and up, without the coastline
  detail) and cost extra percent per unit climbed per tile: paths 18, roads
  26, highways 35, rail 70. Sea lanes prefer deep water and may cross land
  only near their harbours.
- **Rail** is searched in 4 directions only (with the Manhattan
  heuristic) and not smoothed: lines run straight and turn at right angles,
  which the track art can draw. A step off the grid to an end turns a
  corner instead of running diagonally.
- **Meandering:** a random extra cost from the seed by absolute position,
  mostly per block of 16 grid cells, a little per cell (paths up to 60%,
  rail 5%), so routes bend instead of running in straight grid lines, and
  every edge crossing a place sees the same costs.
- **Speed:** routes longer than 64 grid cells are first searched on a grid
  8 times coarser, then on their own grid only within 3 coarse cells of the
  coarse route. The heuristic is weighted by 1.2 (weighted A*, no
  reopening): routes are at most 20% costlier than the best, the searches
  far smaller. A path takes about 1–100 ms, a highway up to about 0.2 s;
  the planet's long-distance networks take about 8 s on 4 cores.
- **Patches:** routes go round hand-made patches (grid cells within half a
  cell of one, and steps whose middle is close to one, are impassable),
  except where they end at a patch's gate.
- **Ways by block:** the routes that cross a block of 1024×1024 tiles are
  found from the graph edges with an end within the maximum edge length
  of it, filtered cheaply first (the search box, or for long routes the
  corridor of the coarse route) so only routes that can come near the block
  are computed. Routes are smoothed into *ways* and cached per edge, the
  ways per block.
- **Background:** computing a new block takes up to about 0.2 s (desktop).
  When the party enters another chunk, `World.Prefetch` asks the generator
  (`world.Prefetcher`) to prepare the 3×3 blocks around it on a background
  goroutine, so chunks find their ways cached. In the browser, where Go
  has one thread and only hands control back to the browser when every
  goroutine waits, that goroutine sleeps for a millisecond every 2 ms of
  work. A block that isn't ready is computed when a chunk needs it.
- **Layering is allowed, cycles are not:** roads may be computed after
  highways and treat them as cheap (so they merge into them), but a network
  never depends on itself, or the result would depend on which chunk asked
  first.
- A fingerprint test covers settlements and route polylines, like the
  terrain one.

**3. Tiles (chunk level).**
- **Paths and roads (implemented):** ways are smoothed with two rounds of
  Chaikin's corner cutting in integer arithmetic (1/16 tile fixed point),
  so every CPU gets the same tiles. A cell is on the way if its centre is
  within the half width of the line: 1.1 tiles for paths (2 wide), 1.6 for
  roads (3 wide). The earth generator paints them before its cleanup:
  - shallow water under a way becomes land, a causeway (bridges need art);
    deep water and painted patch cells are never painted;
  - way cells must come in 2×2 blocks, which the dirt art needs;
  - paths are Tiny Town dirt, autotiled from which neighbours are ways
    (edges, outer corners 12–38, inner corners 39–42); roads are cobbles
    (tile 43, as in Brookhaven); roads paint over paths;
  - no trees on ways.
- **Rail (implemented):** a chain of single cells along the line, track
  tiles on the deco layer chosen by which neighbours are track (straights,
  curves, buffer stops; where three sides meet, a junction: the straight
  line with curves branching both ways; where lines cross, a diamond
  crossing on a plate, the rails broken by flangeways).
  The tiles are transparent round the track, so a line over a path or road
  is a level crossing without extra art. Shallow water under the track
  becomes an embankment; no trees on it; village layouts keep houses,
  lanes and footpaths off it. Track is walkable.
- **Harbours (implemented):** a coastal town or bigger with sea lanes gets
  a wooden pier where the shore is nearest its centre along one of the four
  axes: from the last land cell out over the water for up to 10 tiles (at
  least 3), with open water beyond: water that opens out to sea (a search
  over the water, always going on from the cell farthest out, gets 384
  tiles away), so a pier never goes into a lake; shore after shore along
  the axis is tried. Sea lanes start off its tip, right off the end of the
  pier, where the ferry moors. Pier tiles
  replace the water on the ground layer (walkable), chosen by which sides
  continue the pier or the shore; the cells stay water for the shore art
  around them.
- Highways (with RPG Urban art): bands of fixed width, with curves,
  junctions, bridges and level crossings from the autotiler.
- Power lines: pylons at fixed distances along a line's length (so they
  line up across chunk borders), wires on the overhead layer. They follow
  highways or run straight between cities. Decoration only.
- Painted patch cells win over generated tiles.

**4. Cities: procedural, at every size.** A megacity covers about 4,000
chunks (4 million tiles). Rather than computing a whole city at once, the
layout is a hierarchy where every level can be evaluated locally, from the
seed and the level above, so a chunk only pays for what it overlaps:
1. **City** (O(1)): footprint, centre, and a density that falls from the
   centre outwards (towers downtown, houses in the suburbs, farms at the
   edge).
2. **Districts:** cells of a jittered grid inside the footprint (about
   250–500 tiles), each a Voronoi region with a type chosen from its
   position, terrain and density: downtown, residential, industrial, port
   (on the coast), parks, old town (an absorbed village), the station
   quarter.
3. **Arterial roads:** a relative neighbourhood graph over the district
   centres, plus ring roads at fixed distances from the centre, routed like
   the world networks and cached per edge. Highways and rail lines entering
   the footprint join them.
4. **Streets and blocks:** each district has its own block size (small in
   the old town, large in industrial areas) and offset. Streets are
   axis-aligned (4-directional movement), between arterials; the blocks
   between them are computed per district cell, so a chunk only looks at
   the few blocks it overlaps.
5. **Plots:** a block is split recursively along its longer side down to
   the plot sizes of its district type.
6. **Buildings:** plots are filled from pools of hand-made building
   prefabs per district type and density: towers with tall façades (tops on
   the overhead layer), shops, houses, warehouses, parks and plazas.
7. **Interiors:** buildings are detail-map instances numbered by position.
   Most doors are just locked; enterable buildings (shops, stations, homes
   with quests, apartment blocks with a generated floor) are chosen by rule
   and density, so the content stays manageable.
8. **Landmarks** by rule: the central station where the main rail line
   enters, the harbour on the shore, the airport at the edge, a town hall
   and market per district.

The chunk level draws streets, sidewalks and buildings from the plots and
blocks overlapping the chunk, with the autotiler for junctions and kerbs.
- **Getting around:** a megacity takes 9 minutes to cross on foot (4 by
  bike), so walking works. Transit adds variety more than necessity, and
  is generated from the same graph: trams or buses along arterials, and in
  a metropolis a metro line with underground stations (detail maps reached
  by stairs). Taxis everywhere.
- **Life (pedestrians implemented, `scene/crowd.go`):** pedestrians are
  ambient, not scheduled (only named NPCs have schedules). `infra.Footfall`
  says how busy a public tile is: 4 on plazas, downtown and in old
  quarters, 2 in residential streets and parks, 1 in suburbs, industrial
  estates and village lanes (the square 2); pedestrians walk sidewalks,
  plazas, park paths, minor streets, crosswalks (not arterials elsewhere),
  and the square, lanes and footpaths of villages.
  - Every 60 ticks the scene samples 24 tiles round the party; up to a
    third of their footfall (at most 16) people are about.
  - They turn up every 20 ticks, 13–22 tiles away (out of sight), on a busy
    tile (more likely the busier), and are gone beyond 30 tiles or when the
    party goes indoors.
  - They stroll a little slower than walking, mostly straight on, turning
    now and then, pausing, never back unless they must; they keep off the
    party and each other.
  - City people are the six RPG Urban characters, with four-direction walk
    frames (`entity.Sprite.Walk`; animated sprites don't hop); villagers
    are Tiny Dungeon people. Each has a random line (`assets/dialog/crowd.yaml`).
  Traffic comes with public transport.
- **Navigation:** the long-range planner's corridor search must know about
  cities: the preview for city cells comes from the block level (street or
  building), which is cheap to evaluate.
- **Villages and towns** use the same pipeline with one or a few districts
  and organic streets, so there is one generator, not one per size.

**Towns and cities (implemented, `infra/city.go`).** Towns, cities and
metropolises are laid out on a grid of superblocks every A tiles (36, 40,
44 by tier) around their centre, evaluated tile by tile, so a chunk only
looks at the superblocks it overlaps (each worked out once and cached).
Arterials form one grid per city; districts vary what is inside it.
1. **Arterials:** 3 lanes between superblocks: edge lines on the outer
   lanes, a dashed centre line (RPG Urban 406/433/460 east–west,
   461/462/463 north–south), crosswalks next to the junctions, where at
   least one neighbouring superblock belongs to the city. Junctions, minor
   streets and yards are plain asphalt (441).
2. **Superblocks** belong to the city if their centre is within the radius
   in that direction (78–100% of it, varying smoothly over 16 sectors, so
   the outline is irregular) and their centre and corners are dry and away
   from hand-made patches. The centre one is the plaza: with the station on
   its north side for cities, a square for towns; rows of trees, benches
   and lamps.
3. **Districts:** superblocks belong to the nearest seed of a jittered grid
   of 3×3 superblocks; the seed's density (100% at the centre, 0% at the
   radius) and a roll give the district's character:
   - *core* (cities, dense): downtown towers, paved yards, lamps, one
     material favoured;
   - *old quarter*: small blocks (8 tall) in 3 columns, terraces without
     gaps, four times the shops, red brick, paved yards;
   - *residential grid*: blocks 9 tall in 2 columns, gardens, sidewalk
     trees;
   - *garden suburb*: suburban houses with wide gaps, trees in the yards,
     1 or 2 columns;
   - *industrial* (cities): warehouses with loading bays, paved yards with a
     parking strip at the back;
   - *green belt*: one in three superblocks a park (elsewhere one in 9, in
     the core one in 14).
   Within the character, density still picks downtown, residential or
   suburb, and block heights vary by a row.
4. **Blocks:** minor streets (2 wide) cut a superblock into 1–3 columns
   (at least 12 tiles wide) and as many rows as fit. Each block has a
   kerbed sidewalk round it (the RPG Urban 3×3 set by kerb sides) and a row
   of buildings along its bottom, centred, facing the sidewalk below.
5. **Buildings** are prefabs of kind `building` with a `style`, `material`
   and `shop` flag, picked by weight to fit (the district's material three
   times as likely, shops by its factor); none on a rail line.
6. **The station** (prefab `city_station`, by `tools/art/urban.py`): a
   platform hall behind the station building, fenced round: three tracks
   on ballast (map property `bays`: their columns; `bay_y`: the buffer
   stops' row), with rails and buffer stops drawn in, and kerbed platforms
   between them with lamps and benches; a concourse across the ends of the
   tracks with a timetable board (bump `station`) at each end; and an open
   passage through the building (`entrance_x`) to the plaza. Each line
   has its own track, by its place among the station's lines; it comes
   straight down from the arterial north of the plaza and ends at the
   buffer stop, so a waiting train stands at the platform. The search
   treats the plaza as impassable and the last legs go round it at right
   angles. Passengers walk onto the platform and into the train, or board
   from the timetable; they get off onto the platform beside it.
   **Railways are fenced off** from the city (`CityPlan.At` lays them over
   the layout): track tiles become ballast and the tiles beside them a
   railway fence (16 connection tiles of our own), wherever the line runs,
   even along a street, which then gives way to the railway. Roads that
   cross the line at right angles keep their asphalt (level crossings), and
   so do the sidewalks along them (a sidewalk runs the way its kerb says);
   the fence stops at the block's inner edge; it runs on across the plaza up to the
   station's walls. The ballast is solid: in towns and villages the line
   can't be walked onto, only crossed where a road or path crosses it (out
   in the country it stays walkable).
   Buildings keep a tile from the line, and their front step
   another, so no door opens onto the fence; street lamps stand only on
   blocks' top corners, so a fence below can't shut a row of doors in.
7. In chunks, city tiles replace the terrain, paths and roads (rail stays,
   over the asphalt); wild trees give way to the city's own.

**Villages (implemented, `infra/site.go`).** A generated village's layout
is planned once on a grid around its centre (radius plus 8 tiles) and
cached; hand-made settlements keep their own.
1. Footprint: the cells of the circle that are dry (elevation at least 48
   above sea level) and not within 2 tiles of a hand-made patch.
2. Streets: the ways crossing it (paths and roads end at the centre).
3. The square: 7×7 cobbles at the centre, the `well` prefab in the middle,
   a lamp post on each corner.
   Rail lines through a village are fenced off the same way (open ground
   beside the track becomes fence, the track ballast; paths, lanes and
   footpaths cross it).
4. Lanes: 2-wide dirt lanes from the square, 30–45% of the radius long, in
   directions no way leaves it, until at least two directions have a
   street (and sometimes more).
5. Houses and gardens: 10–16 prefabs by weight, each tried a few tiles from
   a random street cell within 55% of the radius; the prefab and a ring
   round it must be open ground, and a house's front step must reach a
   street, lane, the square or another footpath within 14 steps
   (breadth-first, 4 directions). The footpath is cobbles.
6. In chunks: cobbles for the square and footpaths (no 2×2 rule, unlike
   dirt), dirt for lanes, land under buildings and yards, prefab tiles on
   top, a quarter of the trees elsewhere in the footprint and none next to
   buildings. Prefab objects become generated objects: `solid` blocks the
   cell (`ChunkBuilder.Block`), `bump` gives it a bump dialog
   (`ChunkBuilder.Bump`, `World.Bump`), which Explore shows like those of
   patch objects, and confirm opens.

**Prefabs** are hand-made Tiled maps in `assets/maps/prefabs`
(`prefabs:` in `world.yaml`). Map properties: `kind` (`house`, `garden`,
`well`, or `building` for cities, with `style`: `downtown`, `residential`,
`suburb` or `station`) and `weight`. A city building's door is in its
bottom row, opening onto the sidewalk. A house has one object of type `door` (with
`solid` and `bump: house_locked`) in the row above the bottom row; the
cell below it is the front step. Empty cells keep the generated ground.
The starting set: red and grey houses 3–5 wide in Brookhaven's style, a
garden with beehives, the well. Doors are locked until interiors become
instances (step 6).

**5. Hand-made content.** Patches mark their gates with `road_end`
objects on the patch border (implemented; later also `rail_end`). A route
to a hand-made settlement ends at the gate nearest the other end, arriving
head on: the search starts 4 tiles outside the gate, in the direction the
border faces. Brookhaven's north and south gaps are its gates. Later:
station and harbour objects in a patch register stops.

**6. Public transport** runs on these networks: buses on road edges, trains
on rail edges, ferries on sea lanes, planes on flight paths. Stops are the
settlements' landmarks; timetables follow from edge lengths.

`cmd/worldmap` draws settlements and networks over the planet preview, so
spacing and tiers can be tuned before any tile exists.

### Determinism

Changing a generator changes the world. So each release ships fingerprints
(hashes) of a set of generated chunks, and CI fails when they change
unintentionally.

The same seed must also give the same world on every platform. Rules:
- **Random numbers:** only use seeded generators derived from (world seed,
  level, coordinates) via a hash. Never use the global random source or any
  iteration order that isn't stable.
- **Noise:** use integer or fixed-point arithmetic, or force float rounding
  with explicit conversions. On ARM (Apple Silicon, phones), Go may fuse
  `x*y+z` into one FMA instruction, which rounds differently than x86.
  Fingerprint tests run on both amd64 and arm64.

### Saving

- Main-map changes are stored sparsely per chunk.
- Detail-map instance state is stored per instance.
- Flags, quests, party, inventory and vehicle states are stored globally.

Untouched chunks cost nothing, because they are regenerated from the seed.

## Terrain and movement

**Terrain.** Each tile in a tileset can declare `terrain: shallow` or
`terrain: deep` (anything else is land). The ground layer's tile gives a
cell its terrain; solid tiles still block independently.

**Movement modes.** Passability depends on the terrain of a cell and the
movement mode of the mover (implemented in `nav`, where step durations
double as path costs, so routes are the fastest ones, not the shortest):

| Mode | Can enter | Notes |
|---|---|---|
| walk | land terrain | 16 ticks per tile |
| swim | shallow water only | 24 ticks; entered by walking into shallow water; deep water shows "too deep" |
| ride | land terrain, main map only | 8 ticks; bicycle or scooter, the player's only own vehicles; toggled with R or by clicking the leader; the whole party rides; everyone dismounts at doors; clicking a target that needs walking or swimming dismounts first |
| passenger | none | travelling in public transport (see Vehicles) |

**Blockers.** Static collision comes from tiles. Dynamic blockers (doors,
pushed blocks, NPCs) come on top. Passability changes bump a version counter
for the affected chunk, which clears navigation caches for that chunk only.

## Vehicles

**Personal vehicles** (bicycle, scooter) are not separate entities. They are
a movement mode of the party: faster steps, ridden sprites, outdoors only.
They have no interior.

**Public transport** (taxi, bus, train, boat, airplane, the carrier's cart)
is never steered by the player. Each has a **route** with **stops**
(stations, harbours, airports, bus stops, cart stops) and a timetable. The
cart runs on the footpath between two hand-made villages that both have a
"cart_stop" object (Brookhaven and Greyfell), from gate to gate. A taxi instead takes the party to a chosen known
destination nearby. Each vehicle has two representations:

- **Exterior:** a small entity on the main map, for example a 2×1-tile boat, a
  few train cars, a bus, or a plane sprite. It moves along its route (roads,
  train lines, sea lanes, flight paths), occupies tiles and blocks other
  movers.
- **Interior:** a detail-map instance, much larger than the exterior (like a
  TARDIS). The party walks around inside, talks to passengers, fights on deck,
  and solves puzzles while the vehicle travels. The interior's anchor is the
  exterior position, so it moves.

**Boarding and leaving** use dynamic warps: warps attached to an entity rather
than a fixed tile.
- **Boarding:** stepping onto the exterior's door or gangway while the vehicle
  is stopped at a stop warps the party into the interior (with a ticket, where
  needed).
- **Leaving:** at a stop, the interior's exit warps to the exterior's current
  door position.
- **In transit:** the doors are closed. A taxi ride, or a long trip the player
  skips, can play as a short scene with the window view instead of
  real-time travel.

**The world outside.** While inside, the main map turns and passes round the
vehicle, whose inside stands still (see "The world outside" under the trains).

**In the code.** Package `transit` knows where a line's vehicle is at any
time (`transit/line.go`: a `Line` with a `Kind`). In the scene, what
differs between the kinds is one table (`vehicles` in
`scene/vehicles.go`): the interior map, the doors and seats, how a line is
made from a network edge, where the party is put off, how the vehicle is
drawn and what the view is; a new kind is a row there, its art and its
interior. Stations, harbours, bus stops and airports are `stop`s
(`scene/stops.go`) with one timetable; `scene/vehicledraw.go` draws the
vehicles, `scene/vehicleview.go` the world passing outside, and the
scene's vehicle state is the embedded `vehicleState`.

**Trains (implemented: `transit`, `scene/vehicles.go`).**
- **Lines:** every rail edge between two cities is a line with one train of
  4 cars shuttling between the buffer stops behind the two stations. Where
  it is comes from the clock alone (like NPC schedules): it waits 10 game
  minutes at a platform, leaves gently (up to half a tile per tick over the
  first 60 tiles), speeds up to about 2,000 tiles a game minute (120 km/h),
  and arrives the same way; each line's cycle starts at an offset from the
  seed. A 100,000-tile line takes under an hour of game time.
- **Exterior:** the lines near the party are drawn on the main map, the
  locomotive (heading where the train goes next) and its cars at exact
  positions between ticks; their tiles block the way. Walking into, or
  confirming at, a waiting train boards it.
- **Stations:** the station door (bump `station`) names the city (cities
  get names from the seed, `infra.Name`; hand-made places take the patch
  property `title`). Confirm opens the timetable, built by the game: for
  each line "boarding now", or the time of the next train with the offer to
  wait for it (the clock moves on). Dialog choices can carry an action
  (`do`) for this.
- **Interior:** the `train` detail map (map property `vehicle`, written by
  `tools/art/train_interior.py`): seats, two passengers, sliding doors
  (`train_exit`). The doors open at the destination ("Now arriving at
  …"), or before departure back at the start; when the train sets off
  back, everyone is put off. Confirming at a seat offers to rest until the
  next station. Leaving puts the party at the station's front door.
- **The world outside** (`vehicleview.go`, all vehicles): all round the
  vehicle and through its windows (transparent glass) shows the main map
  round the vehicle's place, in one piece. The inside never moves and always
  heads to the right; the picture of the world is turned under it
  (`drawTurned`). `viewAt` evens out the line: the place is the mean of the
  track 4 tiles either way, the angle that from the 12 tiles behind to the 12
  ahead, less close to the stops, so bends are taken in an arc. Trees, lamps
  and signs stay upright and are drawn on the turned ground (`standsUp`: a
  tall tile with its top, a bush, or anything with nothing built beside it);
  houses and fences turn with it. At night it has its own light map; the
  vehicle is lit. Near stations (150 tiles) the place is the real one; at
  speed, that would be a blur, so the track passes at 0.6 tiles per tick
  instead, fading over to the real place as the train slows into the
  station. Chunk streaming follows the view.
- Not yet: tickets, several trains per line.

**Ferries (implemented: `transit`, `infra/ferry.go`, `scene/vehicles.go`).**
- **Routes:** a sea lane between two harbours with piers is a ferry line.
  The lane's coarse route (128-tile grid, allowed through town near its
  ends) would cross land, so the ferry has its own route
  (`infra.FerryRoute`): from pier tip to pier tip, 4 tiles straight out
  from each pier first; grid points on land dropped; any leg touching land
  (or a pier, or a hand-made patch) searched again over the water on a
  4-tile grid (an 8-tile grid with a wider box to round an island); then
  straightened where a straight leg stays on the water; then made
  axis-aligned like rail (each diagonal leg a corner either way round over
  the water, or split, or searched in four directions) and squared up
  (staircases replaced by one corner where it stays on the water), so the
  ferry always heads along an axis and the view on deck is exact. Islands
  the world places at sea from its pool of patches are kept clear of
  through `SetObstacles` (the world's `Painted`). Routes are computed in
  the background with the ways
  (`Prefetch`), and the scene only draws ferries whose route is ready.
- **Timetable:** the same machinery as trains (`transit.Line` with a
  `Kind`): 10 minutes at each pier, casting off slowly (0.3 tiles per tick
  over the first 45 tiles) up to about 600 tiles a game minute (36 km/h).
- **Exterior:** two tiles, bow and stern (`ferry bow e` …), the bow where
  the route puts it and the stern right behind it in line (a boat doesn't
  bend round corners); moored, it lies off the end of the pier, heading out.
- **Boarding:** confirm at the end of the pier facing the water for the
  harbour's timetable (board, or wait for the next ferry), or walk into the
  moored ferry.
- **Deck:** the `ferry` detail map (`tools/art/ferry_interior.py`): a hull
  with a rounded stern and a pointed bow (sea beyond the railing), a
  wheelhouse with a funnel amidships, benches (rest until the other harbour), a passenger and a
  deckhand, two gangways (`ferry_exit`: up at sea; at a pier, down onto the
  pier beside the ferry). The sea round the deck is the real world: at a
  pier the harbour, at sea the passing water at a calm pace; past the
  route's ends it goes straight on.

**Buses (implemented: `transit`, `infra/bus.go`, `scene/vehicles.go`).**
- **Lines:** every road edge between two towns (or bigger, or hand-made
  places) is a bus line. Inside a town the road gives way to the town's
  streets, so the line ends at a stop where the road leaves the town:
  going out along the road's smoothed line, the first tile from which it
  stays outside the town's superblocks (`CityPlan.Covers`, which builds
  nothing), plus 2 tiles; at a hand-made place, just outside its gate. A
  town without streets (all its blocks excluded) gets no buses. The bus
  follows the road's line between the two stops (`infra.BusRoute`).
- **Stops:** a post with a timetable panel and a round sign above it (bus
  stop tiles 4-5 of `worlds.png`), 3 tiles to the right of the arriving
  bus, on dry land outside the town; the generator paints it and its bump
  `bus_stop`. Confirm at the post for the timetable of the buses that stop
  there.
- **Timetable:** the same machinery (`transit.Line`, kind `Bus`): 5 minutes
  at each stop, up to about 833 tiles a game minute (50 km/h).
- **Exterior and interior:** two tiles, front and back, in line like the
  ferry; the `bus` detail map (`tools/art/bus_interior.py`) reuses the
  carriage tiles: seats (rest until the next stop), a driver, a passenger,
  windows along the top and a windscreen at the front, and two
  doors (`bus_exit`).

**Taxis (implemented: `scene/taxis.go`, `transit.NewTaxi`).**
- **Ranks:** a taxi always waits on the road's shoulder beside every bus
  stop, on the post's side, facing into town (`BusStop.Rank`, where it
  fits). It blocks the way; bump it to hear about it, confirm to talk to
  the driver.
- **Where to:** the places the party has been to (noted when it comes
  within a settlement's radius) and the nearest village, town and city,
  all within 30 km, nearest first, six at most, with their distance.
  No fares yet (there is no money).
- **The trip:** a one-off line from the rank to the drop-off, ahead along
  the road's axis and then across (one corner), leaving after 2 real seconds at about 1,000 tiles a game minute
  (60 km/h). It is ridden like the others, in the `taxi` detail map
  (`tools/art/taxi_interior.py`): a back seat (rest until there), the
  driver, windows and a windscreen with the way passing, doors
  (`taxi_exit`). The drop-off is a city's station door, a village's
  well, a town's plaza or, for a hand-made place, the start; the taxi
  stands there until it drives back.

**Aircraft (implemented: `infra/airport.go`, `transit.NewPlane`, `scene/vehicles.go`).**
- **Airports:** a metropolis with flights gets an airport just outside it
  (round the city, nearest first: the first 60x22 spot that is dry and
  clear of the city and hand-made places): a fence with a way in on the
  south side, a runway along the north side (edges with lights, a dashed
  centre line), an apron with a gate per flight (up to six), the terminal
  (a downtown prefab, locked) and a departures board (bump `airport`).
  Paths, roads and railways ending at the metropolis route round it. An
  access road leaves the way in straight south for 10 tiles, then is
  routed like any road to the city's centre (round the airport; inside
  the city its streets take over), drawn with the roads of its blocks.
- **Flights:** every flight edge is a line with one airliner: from its gate
  at A (facing west) along the apron to the runway's west end, the take-off
  run eastwards, across to B along the axes (one corner, then in to B's
  runway from the west), the landing roll, and back to its gate. A quarter
  of an hour at the gate; it taxis at a tile per tick, then speeds up to
  about 13,000 tiles a game minute (800 km/h): a 150 km flight takes about
  20 minutes.
- **Exterior:** 3x3 tiles round its middle (`plane e/s/n <k>`, west
  mirrored); the nose, body and tail block the way and board it while it
  stands at the gate. Planes are drawn at the airports near the party.
- **Cabin:** the `plane` detail map (`tools/art/plane_interior.py`): rows
  of seats either side of the aisle (rest until landing), an attendant, a
  passenger, the locked cockpit, windows along both sides and the door at
  the back (`plane_exit`; it opens at the gate). The world shows only through
  the windows: near the airports the real place (the apron, the runway); at cruise, the sky
  with clouds drifting past.

**Simulation.**
- Vehicles move in the world simulation, independent of the current scene.
- Time passes while the party walks around inside.
- Arrival raises events (doors open, announcements).
- Streaming follows the anchor, so the landscape outside is always loaded.

## Streaming and simulation

- **Loaded chunks (implemented):** each tick the exploration scene asks for
  the chunks within 2 chunks of the party leader, plus 3 more ahead in the
  direction of travel, nearest first (`World.Prefetch`). Workers build them
  in the background; the game thread moves finished chunks into the cache
  once per tick (`World.Pump`, called by the game even while dialogs are
  open). The cache belongs to the game thread alone; building a chunk is a
  pure function, and the only shared mutable state (pool placements) is
  locked.
  - **Desktop:** one worker goroutine.
  - **Browser:** WebAssembly is single-threaded, so `Pump` builds queued
    chunks itself within 3 ms per tick.
  - **Fallback:** a chunk that is needed before it arrives is built on
    demand. The debug overlay (F3) shows both counts: `bg` for prefetched,
    `sync` for on demand.
  - **Eviction:** distant chunks are evicted (least recently used). Detail
    maps in use are fully loaded.
- **World clock (implemented):** `sim.Clock` counts ticks; a game minute
  lasts 6 real seconds (`sim.TicksPerMinute` = 360), so game time runs 10
  times as fast as real time and a day takes 2 hours 24 minutes. The party
  moves in real time (3.75 tiles a second, 1.35 km an hour of game time);
  vehicles' speeds are per game minute, so they keep their proportion to
  it: a train at 120 km/h does about 330 tiles a real second, a ferry 100,
  a bus 140. A 100 km train ride takes 50 game minutes, 5 real ones
  (resting on a seat skips it); waiting for a vehicle at a stop skips to 5
  seconds before it leaves. (The clock ran six times faster at first: a
  train crossed the screen in a blink and a walk between villages took 18
  hours on the clock; saves from then are converted.) A new game starts on
  day 1 at 08:00. The clock runs with the exploration scene and stands still
  while a dialog or menu is open and during door fades.
- **Schedules (implemented):** an NPC object with a `schedule` property
  follows a daily routine, e.g. `06:00 lina_home; 08:30 square;
  11:00 smithy/counter`. Places are spawn points: plain names on the main
  map, `template/name` in detail maps. An NPC leaves for the next place at
  the given time and walks there on foot, through doors if need be.
- **Two lives (implemented):** an NPC is *active* while it is on the party's
  map and, on the main map, within 64 tiles (Chebyshev; 72 before an active
  one is dropped, so it doesn't flicker at the border). Active NPCs walk
  their routine tile by tile, block the way and keep off the party's tiles.
  Out of reach they aren't simulated at all: `sim.Where` computes from the
  clock where the routine puts them (the route from the previous place,
  as far as the time since leaving allows). Inactive NPCs are checked every
  half second and placed there when they come into reach. That's far
  outside the screen while walking or riding; after a door the check runs
  at once, while the screen is black. Both directions are therefore
  invisible to the player.
- **Still to come:** vehicles on routes use the same idea. `Where` plans
  the route each time it is asked; with many NPCs it should cache the route
  per schedule leg.

## Navigation

Every mover uses the same rules: the keyboard, click/tap-to-move, followers,
NPC schedules, vehicles, and combat.

1. **Local:** A* on tiles in a window around start and goal, with a
   wrap-aware heuristic and the mover's movement mode. Warp tiles count as
   walls unless they are the target.
   - **Wider windows:** if no path fits, the window grows step by step
     (margins 24, 96, 160 tiles), for detours such as walking around a
     fenced village.
   - **Enclosure check:** before any search, a small flood fill from the goal
     (up to 4,096 cells) detects goals in a closed-off area (walled in, an
     island, a pond) and gives up at once.
   - **Feedback:** a click on a free spot that can't be reached shows "There's
     no way there."
2. **Main map, long range (implemented):** for goals beyond the local
   range (up to `MaxFarRange`, 4,096 tiles), and as a fallback when a near
   goal needs a detour wider than the local window:
   - **Corridor:** A* over whole chunks. A chunk's cost comes from 3×3 terrain
     samples: the real tiles for generated chunks, otherwise the generator's
     elevation preview, so planning far ahead never generates chunks. Deep
     water blocks walkers, any water blocks riders.
   - **Stretch:** tile-level A* covers the next 4 corridor chunks, ending on
     the border to the following chunk. The mover plans again when the
     stretch is done, as after a warp.
   - **Learning:** a stretch that can't reach its border (tree lines, inlets
     the preview doesn't see) marks that chunk step as a dead end, and the
     corridor is planned again. Dead ends and cached chunk costs are cleared
     when passability changes.

   This replaces the portal graph first planned here: the preview already
   knows the large obstacles without generating chunks, and the local search
   handles the small ones. Typical cost: about 10 ms per stretch, including
   generating chunks not yet loaded. Unreachable goals give up within tens
   of milliseconds.
3. **Across maps:** a graph of warp entries and exits, including dynamic
   vehicle warps while a vehicle is at a stop. Later, routes can include
   public transport lines as edges.
4. **Only the current leg becomes concrete moves.** After a warp, a chunk
   change or a blocker, the mover plans again.

Earth-scale trips use vehicles, fast travel or the world map; click-to-move
is meant for what's on screen.

## Party

The leader plus up to 5 companions, queued up behind the leader like a snake.
Each follower steps onto the tile the member in front of it just left; this
works across chunk borders and the wrap seam. After a warp everyone stands on
the arrival tile and the queue unfolds again. Followers don't block the leader.
When riding, the whole party rides.

## Saving (implemented: `save`, `scene/savegame.go`, `scene/menu.go`)

The world comes from the seed, and nothing in it can be changed yet, so a
save is small: the clock, the party (members by name, leader first; where
the leader stands, facing, riding) and the places visited; and the story
(flags, items), crates moved, and each member's missing hit points,
experience and gear. NPCs, trains,
the crowd and the light follow from the clock. A save names the world's
seed; one from another world is refused. Saves are versioned JSON
(`save.Version`); a save of another version is refused rather than
guessed at.
- **Where:** `save.DefaultStore`: `save1.json` to `save3.json` in the
  user's config directory (`~/.config/worlds` on Linux), written to a
  temporary file and renamed; in the browser, `localStorage` keys
  `worlds.save1` to `worlds.save3` (per site). Without storage the menu's
  Save and Load are greyed out.
- **When:** any time on foot or riding, not on a journey (in a vehicle or
  in the middle of a fade). Loading sets the clock at once and fades the
  party over to where it was saved.
- **By itself:** in a fourth slot (`save.AutoSlot`; `scene/autosave.go`), on
  coming to another map, after a quest's news or a fight won, and every
  minute on foot. The title screen's Continue (`scene/title.go`) takes the
  newest save of all four.
- **The menu** lists each slot with the game time and the place (the
  nearest settlement's name, "near …" beyond 600 tiles, or the detail
  map's name); Load starts on the newest save.

## Scenes

A stack: only the top scene updates, but all scenes draw. Exploration (real
time) and combat (turn based) share one scene on the same map; a fight swaps
the real-time controller for a turn controller. Overlays: dialog, menu,
inventory, quest journal, world map, save/load.

### Combat (first version implemented: `combat`, `scene/battle.go`)

- **The rules** are package `combat`, without drawing or input: a `Fight`
  on a `Board` (walkable, opaque, offsets), `Combatant`s with health,
  movement points, action points and initiative. The same seed and the
  same actions give the same fight, so fights are tested and can be
  replayed.
- **Turns:** initiative order (higher first; ties: the party, then as
  listed), round after round. A turn has movement points (a tile each, 4
  directions, never through anyone) and action points for abilities; it
  ends when the player ends it or nothing more can be done.
- **Abilities are data** (`assets/combat.yaml`): action points, range in
  steps, whether a line of sight is needed (a straight line on the grid,
  blocked by solid tiles), damage, push. So far: Strike (next to the
  target), Thrust (1 to 2 steps, in sight: a spear over a friend's
  shoulder), Throw (2 to 4, in sight), Shot (2 to 6, in sight), Shove
  (moves the target a tile straight away; it only hurts if there is no
  room). Each party member has a role: Ari strikes and throws, Bryn
  shoots, Cato thrusts, Dagny is the sturdiest and throws. Stats per kind in the
  same file: the party's members by name, enemies by kind.
- **AI:** the best ability it can use from where it stands (a kill first),
  else the nearest tile it can use one from, else closer to the nearest
  opponent.
- **In the game:** enemies are NPCs with an `enemy` property, in plain
  sight on the map; a fight starts when one sees the party (5 steps, with
  a line of sight) or the party walks into one, with the enemies within 10
  tiles and every party member, who gather round the leader (the free tiles
  nearest it, those towards the enemy first). The `Battle` scene goes on top of the
  exploration scene, on the same map: the camera holds on the middle of
  the fight, other NPCs are bystanders nobody can stand on. Arrows move a
  tile cursor, Menu cycles the action (Move, the member's abilities, End),
  Confirm does it on the cursor's tile; a tap on a tile does the same
  there, a tap on the action bar picks. With Move picked, confirming on an
  enemy uses the first attack that reaches it. Reachable tiles and
  targets are tinted, everyone has a health bar, damage floats up, the
  last action is written at the top.
- **After:** a victory removes the enemies for good (a story flag each,
  saved) and the party gathers on the leader; a defeat puts the party back at the start with the enemies
  back. Everyone starts each fight at full health.
- **To come:** fights inside vehicle interiors and locked warps, push and
  pull on puzzle objects, status effects, area shapes, fleeing, items,
  levelling.
- **The first fight** is a placeholder: two slimes and a wisp in the
  meadow east of Brookhaven.

## Dialog, quests, scripting, puzzles

- **Dialog trees (implemented):** nodes have a speaker, lines, and choices or
  `next`, and are validated at load.
- **Story state (implemented, package `story`):** named flags (things that
  have happened) and the party's items. Content reads and changes it with
  short strings: conditions `flag met_elder`, `!flag met_elder`, `item
  crate`, `item coin 3`; effects `set`, `clear`, `give`, `take`. In
  dialogs: `starts` (the first whose conditions hold is where the dialog
  begins), `if` on a choice (offered only while it holds), `effects` on a
  node (when it is reached) and on a choice (when it is chosen). The
  wording, and that the items exist (`assets/items.yaml`: name and a line
  of text), is checked when the content loads. After a dialog the party is
  told what it received or handed over; the menu's Items page lists what
  it carries. An enemy beaten sets the flag `defeated.<its name>` and stays
  gone. Flags and items are in the save. Planned: quest stages, party
  members and skill checks with dice as conditions.
- **Scripting:** a command runner (`Say`, `Move`, `Face`, `Wait`, `SetFlag`,
  `GiveItem`, `Warp`, `StartQuest`, …) that runs over several ticks. Story
  state is a set of named flags. Game events go through an event bus.
- **Quests (implemented, package `quest`):** `assets/quests.yaml` lists
  them: a name, start conditions, stages (an objective's text and the
  conditions that complete it, with optional effects) and effects at the
  end, all in the story's wording. The book is moved on whenever the story
  may have changed (after a dialog, after a fight, twice a second while
  exploring). Progress is story flags: `quest.<id>` once started,
  `quest.<id>.<stage>` per stage done, `quest.<id>.done`; so it is saved,
  dialogs can ask about it, and a stage done stays done even if its
  condition stops holding (an item handed over). News (started, a new
  objective, completed, with what was received) shows as a banner at the
  top for 4 seconds, whatever the party does; the menu's Quests page is
  the journal: quests under way with their objective, then those done.
  Things that happen become flags (an enemy beaten already does), so there
  is no separate event bus. Planned: quest markers with directions.
- **Puzzles (first pieces implemented, `scene/puzzle.go`):** objects in
  Tiled, by type: `lever` (confirm while facing it to pull it, on or off),
  `plate` (pressed while a crate or a party member stands on it), `block`
  (a crate, pushed a tile by walking into it if the tile beyond is free
  floor) and `door` (shut until every lever and plate wired to it is on,
  or any one with `mode: any`; it doesn't shut on anyone standing in it).
  A lever or plate names its doors in `target` (comma-separated, same
  map). Levers, crates and shut doors are dynamic blockers
  (`World.SetBlocked`), so walking, navigation and fights respect them.
  A lever's position is the story flag `lever.<map>/<name>`; crates moved
  are in the save (`Blocks`). A crate pushed into a corner can't come out,
  so when the party leaves a map, its crates not resting on a plate go
  back to where they started. Planned: keys, shoving crates in a fight.

## Packages

```
cmd/worlds/          entry point
cmd/worldmap/        renders the generated world to images (a debugging aid)
assets/              embedded content: tiles, tilesets, patches, detail maps,
                     prefabs, dialogs, quests, items, shops, combat rules,
                     what the scene generates (wild.yaml: the wild's
                     tiers, sprites and beasts; villages.yaml: keepers,
                     inns, stock, visitors and generated dialogs;
                     roads.yaml: what is met beside the roads;
                     debug.yaml: the debug chapter starts); content
                     validation test
internal/
  geom/              int64 wrap maths, the SplitMix64 hash
  content/           loads world.yaml, the world, dialogs and the rest of
                     the content (no Ebitengine)
  world/             main map, detail maps, chunk storage, cache and
                     streaming, terrain, warps, carved and changed tiles
    worldtest/       small worlds for tests
  gen/               the Earth generator, autotiler, noise, generated caves
  infra/             settlements, roads and paths, village and city
                     layouts, points of interest, ports, airports
  transit/           train, bus, ferry and flight timetables and runs
  nav/               local A*, coarse far planning, step costs
  entity/            actors, party
  sim/               world clock, schedules, abstract positions
  story/             flags, items and their wording (conditions, effects)
  dialog/ quest/     dialogs and the quest book
  combat/            the rules of fights, and the AI
  save/              save slots and settings (desktop and browser)
  synth/ sound/      the synthesiser (effects and songs) and the player
  input/ gfx/        input actions, taps; sprite sheets and text
  scene/             the scenes: exploring, fights, dialogs, menus, shops
  game/              wires it all together for Ebitengine
tools/art/           Python generators for tile sheets and hand-designed
                     maps (regen.py runs them all; tmj.py is shared)
```

## Platforms and screen

**Rendering:** the game renders at the screen's physical resolution and
follows real time between its 60 ticks per second, so scrolling stays smooth
when display frames don't line up with updates (frames with two updates or
none, 120/144 Hz screens) and at speeds that aren't a whole number of
pixels per tick (swimming: 16 px in 24 ticks).
- **Exact positions:** an actor's exact position between two ticks is known
  (`Actor.OffsetAt`).
- **Camera:** follows the leader's exact position, so the leader stays still
  on screen.
- **Tiles:** drawn pixel-perfect at game resolution into two layers (ground
  and decoration; overhead), each scaled up by the integer scale and shifted
  by the camera's fraction of a game pixel.
- **Actors:** drawn between those layers at their exact positions, at
  screen resolution.
- **Light:** the light map of the time of day, multiplied over the world.
- **UI** (dialogs, notices, the debug overlay): a separate layer at game
  resolution.

F3 shows the worst chunk, update and draw times of the last second; ticks
over 8 ms are logged to the console while the overlay is on.

**Screen size:** the logical screen is at least 240×180 pixels. It is scaled
by the largest whole-number factor that fits, and leftover space shows more of
the world (320×180 at 1280×720 and 1920×1080).

**Input:** keyboard, standard-layout gamepads, mouse and touch all map to
actions plus a tap position.

**Web:** `make web` builds the browser version into `build/web`.

**Mobile (later):** `ebitenmobile`, plus on-screen controls if tap-to-move
isn't enough. 32-bit ARM is one reason coordinates are explicitly `int64`.

## Migration

1. **Done.** `geom` with `int64` wrap maths. Chunked storage (32×32 tiles,
   compact 4-byte tiles, a bounded cache of 1024 chunks) for main and detail
   maps. The main map is assembled from patches (town, meadow) plus a
   placeholder generator (`grassland`). The smithy is a detail map.
   Navigation searches a window around start and goal, so it works across the
   seam. Rendering is camera-relative. Fingerprint test for the generator.
   Still to come in this area: `tiled/` split from `world/`, and
   resolving chunks in the background (step 4).
2. **Done.** Terrain types (tileset property) and movement modes: swimming
   in shallow water, riding (bicycle, scooter) with faster steps. Followers
   scale their follow delay to the step speed. Art: Kenney Tiny Battle for
   water and shores, animated by `tools/art/water.py` (`water.tsj`, with a
   deep-water variant); the project's own sheet `worlds.png` (placeholder
   bicycle and scooter). Tile animations from Tiled tilesets.
3. **Done.** The `earth` generator: tileable integer noise, continents and
   oceans, cleanup rules, shore and deep-water autotiling, patch
   surroundings, pool islands placed per area, `cmd/worldmap`. The start
   (town and meadow) moved to a coast. Gull Isle is a hand-made island in
   the shallows, reachable by swimming; `islet` is the first pool island.
   Tests cover the coast rules, autotiler fallbacks, determinism, pool
   placement, speed, and a fingerprint of land, coast and sea chunks.
4. Streaming in the background (**done**: workers on desktop, a per-tick
   budget in the browser, tests for identical results and for no on-demand
   builds at riding speed, race detector in CI), long-distance planning
   (**done**: chunk corridors from the preview, stretches, learned dead
   ends), abstract simulation (**done**: world clock, NPC schedules,
   activation in reach, `sim.Where` out of reach; Lina in Brookhaven walks
   her routine between home, the square, the smithy and the pond). Day and
   night (**done**: ambient light by time, light sources, lamp posts).
5. Infrastructure (see Infrastructure: settlements and networks):
   1. **done:** settlements and network graphs, shown by `cmd/worldmap`
      only (`-infra`, `-nets`); Brookhaven is a fixed village on the path
      network; tests for spacing, determinism, graph symmetry and
      connectivity, routes across the seam and around deep sea, and a
      fingerprint;
   2. **done:** paths (dirt) and roads (cobbles) as tiles, with causeways
      through shallow water; Brookhaven's gates connected to its two
      neighbour villages; routes round patches; ways cached per block and
      prepared in the background; tests for the paths from the gates and a
      chunk fingerprint with a path;
   3. **done:** generated villages: square with well and lamps, lanes,
      houses and gardens from prefabs with footpaths, locked doors with a
      message; tests for the layouts, reachability of every door in the
      real world, the door notice, and a chunk fingerprint with a village;
   4. **done:** rail lines (4-direction routes, track art of our own for
      every combination of sides, level crossings, embankments) and
      harbours (piers where sea lanes start); tests for straight rail, the
      track tiles along a real line, a walkable pier, and chunk
      fingerprints with track and a pier;
   5. **done:** towns and cities: superblock grid with arterials, minor
      streets, blocks with sidewalks, buildings from RPG Urban prefabs in
      four styles, parks, the station plaza where rail lines end; tests for
      the layout (buildings match their tiles, doors open onto sidewalks)
      and the doors of a real city reachable from its plaza. Then districts
      (core, old quarter, grid, garden suburb, industrial, green belt) and
      a noisy outline. Still open: city transit (with step 6).
6. Public transport on the networks: routes, stops and timetables; dynamic
   warps; interiors as instances; window view; taxis. **Trains done:**
   timetables from the clock, trains on the map, station timetables,
   boarding, the carriage with its window view, arrival and getting off;
   tests for the timetable and motion along a real line and a whole
   journey. **Ferries done:** piers that open to the sea, water-only ferry
   routes, the ferry on the map and moored at the pier, harbour
   timetables, the deck with the sea all round, benches and gangways;
   tests for a ferry's run and a whole crossing; then routes clear of
   pool islands and along the axes, and a boat-shaped deck. **Buses
   done:** lines on the roads between towns, stops at the town edges with
   posts and timetables, the bus on the road, its inside with the window
   view; a test of a whole journey. **Taxis done:** ranks at the bus
   stops, the driver's choice of places visited and nearby, the ride in
   the cab, drop-off; a test of a whole ride. **Aircraft done:** airports
   outside the metropolises, flights between them, planes at their gates,
   departures boards, the cabin with the view and the clouds; a test of a
   whole flight. Step 6 is complete for now; still open: tickets and
   fares, several vehicles per line, city transit (trams, metro).
7. Saving and menus:
   1. **done:** the pause menu (Menu or Cancel: Resume, Save, Load, Quit
      on desktop) and saved games in three slots (package `save`): files
      in the user's config directory on desktop, `localStorage` in the
      browser; tests for the format, both file and memory stores, a save
      and load through the menu, and no saving on a journey;
   2. **done:** the world map (M, or Menu, Map; `scene/worldmap.go`; as it
      is since step 28): squares of the generator's terrain preview, a few
      a frame (6 ms), at 2048 down to 8 tiles a pixel in steps of two;
      metropolises, then cities, towns and villages as the zoom allows,
      with their names, the places visited in red; paths, roads and
      railways from the background; a cross and what it is on;
   3. **done:** the party screen (Menu, Party; `scene/partyscreen.go`):
      each member with their portrait, the first leading; pick two (keys
      or taps) to swap them; a new leader takes the leader's tile and the
      party unfolds behind it, as after a door; the order is saved; a test
      of swapping by keys and taps.

   On touch screens (and with a mouse): a half-transparent menu button
   is always in the top-right corner while exploring; the world map has
   its own buttons there; a tap beside the menu goes back
   or closes it (`scene/buttons.go`; a test drives it all with taps).
8. A first playable quest: one short quest in Brookhaven that uses every
   pillar once (talk, explore, a puzzle, a fight, a reward), each system
   built only as far as it needs.
   1. **done:** combat first (the riskiest for "is this fun"): the rules
      (package `combat`), the battle on the map, a placeholder fight in the
      meadow; tests of the rules and of the whole fight played through the
      battle's controls and by taps;
   2. **done:** story state (package `story`): flags and items; dialogs
      choose their start by condition, offer choices by condition, and
      carry out effects (set, clear, give, take); `items.yaml`; the party
      is told what it received; an Items page in the menu; flags, items
      and the enemies beaten are saved; the elder remembers the party, the
      wanderer gives a honey cake once; tests of the story, the dialogs,
      and of talking, the menu and saving in the game;
   3. **done:** quests (package `quest`, `assets/quests.yaml`): stages
      with conditions, progress as story flags (so saved, and dialogs can
      ask), effects at stages and at the end; banners for quest news; the
      journal as the menu's Quests page; a first quest from the elder
      (clear the slimes, report, 10 coins); tests of the rules and of the
      whole quest in the game, with saving;
   4. **done:** puzzle pieces (`scene/puzzle.go`): levers, pressure
      plates, crates to push and doors, wired by name in Tiled; levers are
      story flags, crates moved are in the save, crates not on a plate go
      back when the party leaves the map; the old cellar (a hatch in the
      meadow; `tools/art/cellar.py`) with a lever door and a crate-on-plate
      door; tests that solve it with the controls, save and load;
   5. **done:** Hilde's delivery: Hilde (in her smithy) asks after her
      stolen crate; the cellar's two puzzles lead to the back room, where
      three bandits (two with blades, an archer) fight the party; their
      chest holds the crate (a pickup: `scene/pickup.go`, gone for good
      once taken, saved as the flag `taken.<map>/<name>`); Hilde pays 20
      coins. A test plays it all, the fight through the battle's controls,
      and loads a save from halfway.

   Step 8 is done: a first quest uses talk, exploring, puzzles, a fight
   and a reward. Next is to judge how it plays and widen what is thin.
9. Rewards that matter: what the party earns is worth something, and it
   grows.
   0. **done:** the fight's feel, after playing the first quest (hard to
      reach the enemies): a role each in the party (Cato's spear reaches 2
      tiles, Ari and Dagny can throw), a step more movement, a three-tile
      opening into the cellar's back room, and the party gathering round
      its leader when a fight starts instead of staying strung out in its
      marching line. The cellar fight now takes about 3 rounds instead of
      6, with more health left;
   1. **done:** health carries over between fights (`scene/health.go`;
      the save keeps what each member is missing); the fallen get up with
      1 HP after a win; the Sleeping Bee, an inn in Brookhaven (5 coins a
      night, healed by 07:00, the dialog action `rest`); Camp in the menu
      (8 hours, at least three quarters health, in the open or a dungeon, with
      no enemy near); a
      defeat wakes the party at the inn, a quarter of its coins gone; HP
      on the party screen. Decisions: `docs/decisions/step-9.md`;
   2. **done:** usable items: `use: {heal, revive}` in `items.yaml` (honey
      cake, herb tonic, smelling salts); the menu's Items page uses one on
      a member; in a fight the bar's Items (1 AP, oneself or a friend
      next to one; `combat.Treatment`); the bar wraps on narrow screens;
   3. **done:** shops (`assets/shops.yaml`, `scene/shop.go`, opened by the
      dialog action `shop <id>`): buy at an item's `price`, sell anything
      priced for half; Brookhaven Stores (Oskar; `tools/art/store.py`).
      Hilde's forge comes with equipment (5);
   4. **done:** experience and levels (`scene/levels.go`,
      `combat.LevelAt`, `Rules.AtLevel`): enemies are worth `xp` and
      `coins`; every member gets the whole XP of a fight won; levels at
      10, 30, 60, 100, ... XP; a level adds the member's `growth` in HP,
      and power (+1 damage per hit) every second level; only XP is saved;
      banners for levels gained, levels on the party screen;
   5. **done:** equipment (`scene/equipment.go`; `equip` in `items.yaml`):
      a weapon (power) and an armour (guard: damage off every hit taken,
      at least 1 still lands; some add HP) per member, some fitting only
      some members; worn items leave the bag; the menu's Gear page;
      Hilde's Forge (a shop) after her quest; saved.

   Step 9 is done: fights pay XP and coins, which buy healing and gear,
   and the party grows. Decisions made along the way are in
   `docs/decisions/step-9.md`.
10. A second place: a hand-made village about 3 km south of Brookhaven
   (village cell 0,48, empty in the generated world), an old mine above it
   that breaks into a natural cave, and danger in the wild.
   0. **done:** the carrier's cart (`transit.Cart`, about 12 km/h, a
      quarter of an hour at each end): on the footpath between two
      villages with a "cart_stop" object, from gate to gate; ridden like
      the ferry, on an open wagon with the country all round
      (`tools/art/cart_interior.py`), Jory the carrier at the front; its
      tiles drawn in the worlds sheet (170-175);
   1. **done:** Greyfell (`tools/art/greyfell.py`; patch `greyfell.tmj`
      at village cell 0,48): houses round a square, the Copper Kettle (an
      inn) and Greyfell Supplies (a shop), Hale the foreman and three
      more people with schedules, the boarded mine mouth in a quarried
      hillside; a defeat now ends at the inn last slept at (saved);
   2. **done:** the mine and the cave (`tools/art/mine.py`): the upper
      level (a crate puzzle opens the office with the gate key), the lower
      level (two levers open the blast door), the Drowned Hollow round its
      lake; a new puzzle piece, the lock (opens for a key item, saved as
      `unlocked.<map>/<name>`); the mine's door in Greyfell is one;
   3. **done:** tougher enemies: poison, stun (not twice in a row) and area
      hits in the combat rules, enemy guard and drops, the antidote; bats,
      tunnel rats, cave spiders and the lake horror (drops Lakeshell
      mail), tuned by simulation (`TestBalance`); fights only gather the
      enemies that can walk to the one that started them, and the AI
      closes in along the way round walls;
   4. **done:** "The Greyfell Deep": Hilde (after her quest) or Hale
      starts it; Hale's key and hints; the lake horror; Hale pays 80
      coins; Tobin's lamp as a side errand;
   5. **done:** enemies in the wild (`scene/wild.go`): groups placed by the
      seed in 64-tile cells of open country (off roads and paths, away
      from settlements and patches), tougher with the distance from
      Brookhaven (slimes, bandits, the deep's creatures, raiders), placed
      only near the party; a beaten group is back after a day (saved).

   Step 10 is done: a second place a cart ride away, a dungeon of three
   floors with a boss, new combat tricks, a quest that joins the two
   villages, and danger in the open country. Decisions:
   `docs/decisions/step-10.md`.
11. Sound and music, all made by code (no recorded assets):
   0. **done:** a synthesizer (package `synth`): oscillators, envelopes,
      noise, pitch slides; sound effects as data; songs as patterns of
      notes, played as an endless stream computed as it plays; tested
      without an audio device;
   1. **done:** sound effects (package `sound` wraps Ebitengine's audio;
      the scene calls a `Sounds` interface, silent in tests): steps,
      doors, levers, crates, locks, chests, coins, menus and dialogs, the
      cart's hooves; in fights hits, shoves, poison, stuns, healing,
      falls; jingles for victory, defeat, levels and quest news;
   2. **done:** music: village, country, mine, fight and boss, chosen by
      where the party is (detail maps: property "music"; bosses:
      `boss: true`), faded over a second; Sound in the menu. Decisions:
      `docs/decisions/step-11.md`.
12. Life in the generated world: the generated villages and towns get
   something to do.
   0. **done:** an inn and a shop in each generated village (the two
      houses nearest the square, with signposts; infra's `Building.Role`):
      their doors lead into interiors shared by all villages
      (`village_inn`, `village_shop`), each village its own instance;
      keepers, inn names and stock made from the seed (`scene/villages.go`,
      from `assets/villages.yaml`);
      a defeat ends at the village inn last slept at (saved);
   1. **done:** a notice board on each generated village's square with two
      jobs a day from the seed: clear a wild group 100–600 m away (claimed
      at the board), or carry a parcel to a neighbouring place (paid on
      arrival); coins and XP (`scene/jobs.go`);
   2. **done:** at most three jobs at once, listed in the journal, saved.

   Steps 11 and 12 are done. Decisions: `docs/decisions/step-11.md`,
   `docs/decisions/step-12.md`.
13. The rest of the generated world.
   0. **done:** towns and cities: the buildings nearest the square or the
      station plaza are an inn and a shop (`CityPlan.centre`), with
      interiors in the RPG Urban style (`tools/art/city_interiors.py`) and
      keepers like the city crowd; a notice board on the square or plaza
      (or near the centre, where that fell on water), whose deliveries go
      by bus or train;
   1. **done:** points of interest drawn (`infra/poi.go`, painted by the
      generator): farms (a farmhouse, fenced fields, a farmer who warns of
      danger and spares food once), bandit camps (tents, logs, bandits, a
      strongbox) and ruins (flagstones in broken walls, guards, a chest);
      the guards come back after a day like wild groups, the chests are
      taken once; both tougher farther out (`scene/pois.go`);
   2. **done:** wild groups and the guards of camps and ruins wander, a
      step every one to three seconds, within 3 tiles of their spots;
   3. **done:** more jobs: fetch stolen goods from a camp or a relic from a
      ruin, and bounties on named beasts (a dread bat, a broodmother, an
      ogre, by distance; each with its own armour), made when taken;
      three jobs a board a day.

   Step 13 is done. Decisions: `docs/decisions/step-13.md`.
14. **Done.** A playthrough: the game played in the browser as a player
   would, and `TestPlaythrough`, the whole story played by the rules; fixes
   for what turned up (`docs/decisions/step-14.md`).
15. The party and the story.
   0. **done:** abilities learned at levels 3 and 6 (`learn:`), and
      abilities used on one's own side (`ally`, `heal`): Cleave, Rally,
      Volley, Pinning shot, Mend, Lunge, Shield bash;
   1. **done:** a recruit: Wil, Tobin's nephew, joins once the Deep is safe
      (the dialog action `join <name>`, `scene/recruits.go`), at the
      party's level; his quest: his father's pick by the cave's lake;
   2. **done:** a story thread: Tobin points to Ysolde (a "visitor" in
      Marbridge's inn), who names the pearl a tide-pearl and points to the
      drowned archive under Draymoor, a city 48 km south-east (the next
      chapter); Hilde gets her copper.

   Step 15 is done. Decisions: `docs/decisions/step-15.md`.
16. **Done.** Polish: Run in fights (not from a boss), the sound setting
   kept (`save.SettingsSlot`), jobs given up from the journal, abilities on
   the Gear page; the worlds sheet grown to 256 tiles (the dungeon sheet's
   firstgid in the interiors and the mine is now 257) with a campfire
   (animated, a light), a tent, rubble, a broken column, the cave's dark
   water (animated, deep) and the three bounty beasts. POI marks name
   worlds tiles (`deco: -3`). Decisions: `docs/decisions/step-16.md`.
17. **Done.** Generated caves: a fourth kind of point of interest, a cave
   mouth in a crag (one in ten); behind it a cave grown for it
   (`gen.Cave`: cellular automaton, joined to the entrance, pools and
   fallen rock that never cut a way off), carved into its own instance of
   the template `wild_cave` (`World.Carve`); three wild groups and a chest
   at the far end, by distance from the start (`scene/caves.go`).
   Decisions: `docs/decisions/step-17.md`.
18. **Done.** Draymoor: the drowned archive (the pale pearl's chapter).
   Decisions: `docs/decisions/step-18.md`.
   0. water levels: "basin" (a rectangle) and "sluice" (a wheel) puzzle
      pieces; at high water a basin's walkways are deep and its pits
      shallow (swum across), at low water the walkways are dry (crates,
      plates) and the pits solid; `World.SetTile` for the change;
   1. Draymoor: every city has an archive (a third role, after the inn and
      the shop); Draymoor's opens with the key of Maren, the last
      archivist, a visitor in its inn;
   2. the archive's art (walls, flagstones, shelves, water, wheels, the
      sea-ward, the deep things) and three hand-made levels: the stacks,
      the reading rooms, the vault (`tools/art/archive.py`);
   3. the deep things (new enemies), the warden (the boss) on the broken
      sea-ward, mended with the tide-pearl; the quest's end with Maren;
      a tune of its own.
19. **Done.** The archive played in the browser: a debug start (J with the
   overlay: the chapter's start, the archive's door, down a level, or the
   AI fighting for the party), and fixes for what turned up (the camera in
   fights, signs on city doors, locks drawn and tappable, and more).
   Decisions: `docs/decisions/step-19.md`.
20. **Done.** The Tidecallers (the next chapter): the ward was cracked by
   hand. Decisions: `docs/decisions/step-20.md`.
   0. tides: "tide" rectangles whose water follows the clock (low tide
      02:00–06:00 and 14:00–18:00), tidal sand dry at low tide and deep at
      high, rock pools the other way round; the party caught by the
      rising tide is washed back to the shore; waiting for the tide to
      turn (the dialog action "wait_tide", and tide stones);
   1. Saltmere, a fishing town on the cliffs (a hand-made outdoor detail
      map, with its inn), reached by Fenn's boat from Draymoor (the
      dialog action "go <map> <spawn>"); its people and an errand;
   2. the Gullet: sea caves under Saltmere, open at low tide, two levels
      with tidal puzzles; the Tidecallers (new enemies), High Caller
      Morwen (the boss) at a second ward they are breaking; the quest
      "The Tidecallers", from Maren once the first ward is mended.
21. **Done.** Technical debt: faster loading, road searches and tests;
   CI checks formatting, staticcheck, the map tools' output and races; one
   shared map writer for the Python tools; the scene's duplicates merged.
   Notes and what's left: `docs/decisions/step-21.md`.
22. **Done.** Kelmouth and the Wolf Rocks (the next chapter): a ward robbed
   of its pearl. Decisions: `docs/decisions/step-22.md`.
   0. fog and lights (`internal/scene/fog.go`): "fog" rectangles that can't
      be walked or seen into; "lamp" (takes a flame, clears a radius),
      "beacon" (turned by hand, a beam three wide), "mirror" (flipped by
      hand, turns the beam), "eye" (a puzzle switch, on in the beam) and
      "hearth" (calls all flames home, the dialog action "flames_home");
      `until` names the flag that lifts a fog or drains a basin for good;
   1. wards as map objects with their own flags, heart, boss and texts;
   2. Kelmouth, its undercroft and ward, the Wolf Rocks and the
      fog-caller's cave (`tools/art/kelmouth.py`), with new enemies, two
      side quests, an inn and a shop;
   3. a solver test that works every light on every map (what can be
      reached with how many flames, and that nothing is ever stuck).
23. **Done.** The Hollow Isle (the last chapter of the wards): the drowned
   king, and what becomes of him. Decisions: `docs/decisions/step-23.md`.
   0. bells and echoes (`internal/scene/bells.go`): "bell" (one of five
      tones, each with a sound, a colour and a name), "peal" (a puzzle
      piece that wakes for good to its tune, whatever was rung before) and
      "echo" (plays a peal's tune: straight, backwards, or half of it);
   1. the isle, the streets of Hallow, the ringers' hall and the king's hall
      (`tools/art/hollow.py`; what it shares with Kelmouth's is
      `tools/art/coast.py`), new enemies, three side quests;
   2. a choice with two endings: the dialog actions "fight" and "epilogue"
      (`internal/scene/epilogue.go`, the last pages), several flags in an
      NPC's `hide_if`, and a last scene that differs;
   3. a solver test that every tune can be learned and rung before its door.
24. **Done.** The game played from the start as a new player, and what came
   of it. Decisions: `docs/decisions/step-24.md`.
   0. a title screen, opening pages, hints and a save of its own;
   1. `TestPlaythrough` fights the whole story in order and checks the level
      the party comes to each chapter with (`STORY_RUNS=20` for the odds);
      `TestUnasked`: jobs done before they were asked for;
   2. camping in dungeons, less experience late, more to buy.
25. **Done.** The last of the old art: the open sea's slope from shallow to
   deep (`tools/art/depths.py`) and the ruins, both joined up when drawn
   (`internal/world/looks.go`). Decisions: `docs/decisions/step-25.md`.
26. **Done.** The middle of the game played by hand: a mail coach to
   Draymoor (`coach`, a dialog's `do:`), which couldn't be reached before,
   and smaller things. Decisions: `docs/decisions/step-26.md`.
27. **Done.** Abilities learned at levels 9 and 13, with new effects
   (`expose`, `shield`, `quicken`, `pull`, `cure`) and abilities that take
   an older one's place (`replaces`). Decisions: `docs/decisions/step-27.md`.
28. **Done.** Finding the way with the map and the quest log, without
   markers: the map of the world anew (`scene/worldmap.go`,
   `scene/maptiles.go`, `infra/chart.go`), quest texts that say where, and
   tests that every place can be reached. Decisions:
   `docs/decisions/step-28.md`.
29. **Done.** Every place has its own name (`infra/names.go`). Decisions:
   `docs/decisions/step-29.md`.
30. **Done.** Life after the ending: people speak of the ending chosen, great
   bounties (`scene/jobs.go`), and the counting house, a dungeon that nobody
   has to do (`scene/counting.go`, `tools/art/counting.py`). Decisions:
   `docs/decisions/step-30.md`.
31. **Done.** Small stories off the path, each with a decision: a mill, a
   walking stone, a travelling show (`tools/art/countryside.py`,
   `dialog/country.yaml`), and night as a story flag (`scene/night.go`).
   Decisions: `docs/decisions/step-31.md`.
32. **Done.** Comfortable on a phone: everything to tap as big as a finger
   (`scene/touch.go`), and a page that can be installed and played offline
   (`web/`). Decisions: `docs/decisions/step-32.md`.
33. **Done.** Played as a new player: the bicycles told of, carts for the
   small stories, a fight made easier. Decisions: `docs/decisions/step-33.md`.
34. **Done.** The story played by hand: a cart stop one can find, a map that
   zooms freely, a smooth view out of the vehicles, a softer landing after a
   lost fight, and a party that talks (`scene/partytalk.go`). Decisions:
   `docs/decisions/step-34.md`.
35. **Done.** Life on the long roads: people, carts, camps, parcels and
   milestones beside the ways (`scene/roadside.go`), and storms
   (`scene/weather.go`). Decisions: `docs/decisions/step-35.md`.

## Asset delivery

The world itself costs almost nothing to ship: generated chunks come from the
seed, and only patches, detail maps and art are data. Today all content is
embedded with `go:embed`, about 100 KB. The executable is the big part: about
13.6 MB of WebAssembly is Ebitengine and the Go runtime, and the game adds
under 1 MB. (Ebitengine's `text/v2` was replaced by a bitmap glyph atlas,
because its shaping engine alone added 1.5 MB.)

As content grows (art packs, audio, hundreds of patches and detail maps), it
moves out of the binary:
- **One loading abstraction:** all content is read through an `fs.FS`. A
  content pack is a directory (desktop) or a set of files fetched over HTTP
  (browser, mobile).
- **Base pack:** UI, the start area and core tilesets, embedded or fetched at
  start.
- **Regional packs:** patches, detail maps and NPC data for an area of the
  main map, keyed by area coordinates. They are fetched in the background
  when the party's anchor approaches, alongside chunk streaming. Generation
  never waits on the network; a patch that hasn't arrived yet is applied when
  it does, before its chunks are shown.
- **Shared assets** (tilesets, sprites, audio) are fetched on first use and
  cached by the browser. A manifest lists every pack with a content hash, so
  updates only download what changed.
- **Compression** is left to the transport (gzip or brotli over HTTP); the
  WebAssembly binary compresses to about 4 MB.

## World size

2²⁰ × 2¹⁹ tiles (about 1 million × 500,000), set in `assets/world.yaml`
together with the world seed.

## Open questions

- Settlement spacing is set by villages about 20 minutes apart on foot;
  the other tiers are derived from that and may need tuning once
  `cmd/worldmap` draws them.
- Urban art: Kenney's RPG Urban Pack (`rpgurban`, 486 tiles) is chosen
  for towns and cities: streets with markings and crossings, sidewalks,
  building façades and roofs, street furniture, taxis, buses and cars (for
  public transport), and characters with four-direction walk animations.
  Its style is softer than Tiny Town (no dark outlines); villages and
  hand-made places keep Tiny Town. `tools/art/urban.py` adds its tile
  properties (solid walls, roofs and furniture, two-tile street lamps that
  light up at night, lit shop windows) and writes the city building
  prefabs: red or orange brick, tan or grey roofs, downtown (5–8 wide, 6–7
  tall), shops with awnings, residential, suburban, and the station.

- Art: proper deep water with transitions to shallow water, rails, public
  transport vehicles, and riding sprites (the bicycle and scooter are
  placeholders drawn for this project). Owning bikes (inventory) is not
  modelled yet: the party can always ride.
