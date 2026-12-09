# Step 17: generated caves

You were away, so these are my calls, each with its reason.

## Where caves are

- **A new kind of point of interest, the cave mouth**: a rounded crag of
  boulders with a dark arch in the middle of its bottom row, opening south
  onto a bit of bare earth.
  - **How often:** one point of interest in ten. They come out of the
    ruins' share (farms 40%, camps 30%, ruins 20%, caves 10%), so farms and
    camps are where they were.
  - **Placement:** a mouth needs room for the whole crag and the way to it
    (no water, no roads). Where there isn't room, there's simply nothing.
  - **New tiles:** the crag and the mouth, drawn like the other step 16
    tiles.
- **Farmers mention a cave nearby** when there's no camp or ruin to warn
  about: "Something lives in it, and there's talk of a chest at the back."
- **Debug travel:** T now stops at the nearest cave mouth after the
  airport, before going home.

## The cave itself

- **Generated on the spot from the mouth's place**, so a cave is the same
  every visit and in every game with the same seed. Nothing about it needs
  saving.
- **One template, `wild_cave`** (40×30, all rock, with an entrance and a
  way out). Each cave is its own instance of it, and the world gained
  `Carve`, which gives an instance tiles of its own. Up to 8 carved caves
  are kept in memory; an older one is simply carved again.
- **How it's grown** (`gen.Cave`): random rock, smoothed by the usual 4-5
  cave rule, a winding passage from the entrance into the middle, and
  everything unreachable filled back in. Then come pools (dark cave water),
  heaps of fallen rock against the walls and loose stones. A pool or heap
  that would cut a way off isn't placed; a test checks that over 200 seeds.
- **The look:** drawn like the Greyfell Deep (the same rock, faces and
  floors), and lit indoors like the Deep. A dark cave would want a lamp
  first.
- **What's inside:**
  - **3 groups of creatures**, spread out, none near the entrance. The
    deepest guards the chest. They're wild groups, so they wander, fight
    as usual and are back a day after being beaten.
  - **What they are depends on how far the mouth is from the start**, as
    for camps and ruins: bats and rats near home, then spiders, then
    raiders with spiders.
  - **A chest at the farthest point**, taken once for good: 25 to 90 coins
    and a tonic or armour, by distance. Slightly better than a ruin's,
    since a cave is three fights.
- **Leaving:** the way out below the entrance takes the party back to the
  mouth, as in the generated inns and shops.

## Not done

- **No boss or named beast in caves.** The bounty jobs already have
  those, and they could be sent into caves later.
- **No caves deeper than one level**, and no puzzles in them.
