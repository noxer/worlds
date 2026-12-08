# Step 10: decisions

Your choices: a new spot, a carrier's cart, an old mine breaking into a
natural cave, and enemies in the wild now. Below are the calls I made
within those, with the reason for each.

## 10.1: Greyfell, the village

- **Where:** village cell (0,48) of the world grid, about 2.9 km south of
  Brookhaven in a straight line.
  - The generated world had no village in that cell, so nothing
    disappears or gets renamed.
  - Brookhaven has no station or bus stop. The nearest towns are 6–14 km
    away and the nearest railway farther still, so "a train ride away"
    wasn't possible.
  - The footpath network joins Greyfell up by itself. It runs from
    Brookhaven round the east side of the lake and south, about 3.5 km on
    foot, and continues to the next village south-west.
- **The name:** Greyfell. The mine is the Greyfell Deep.
- **The village** (`tools/art/greyfell.py`, 36×28 tiles):
  - houses round a square with a well;
  - the inn, the Copper Kettle (Odo, 6 coins a night);
  - Greyfell Supplies (Frida: healing items and the leather vest);
  - in the south, a quarried stone face with the mine's mouth, and woods
    on the hill above.
  - The mouth is boarded up until 10.2 builds the mine.
- **The art:**
  - The hill is a stone wall from Tiny Town's castle set with woods above
    it. There are no real cliff tiles; this reads well enough.
  - The mine mouth reuses the "door open" tile, a dark doorway between
    stone posts.
- **The people,** each with a daily routine:
  - Hale, the foreman;
  - Tobin, an old miner who knows the old tunnels;
  - the widow Brannock;
  - Pip, a child.

  Their lines set up the story: three weeks ago the miners broke into a
  natural cave, bats and "things that click in the dark" came up, and Hale
  boarded the mine. Without the mine the village dies by winter.
- **Inns in general:** resting wakes the party at the inn where it slept,
  and **a defeat now ends at the inn the party last slept at**
  (Brookhaven's until it has slept anywhere else). A defeat in the mine
  shouldn't mean a 3.5 km walk back. The last inn is saved, and each inn
  map names itself and gives its own morning line.
- **The tests:** the reachability test checks Greyfell's interiors from
  Greyfell's square, and checks Greyfell from Brookhaven with more legs of
  path planning. It's too far for the usual 10.

## 10.0: the carrier's cart

- **A new vehicle kind,** `transit.Cart`, on the footpath network. The cart
  runs only on a path whose two villages both have a cart stop: an object
  of type `cart_stop` in a hand-made village. For now those are Brookhaven
  (by the south gate) and Greyfell (by the north gate). So carts don't
  appear on every footpath in the world, and a third village can get one
  by placing a stop.
- **The cart waits at the gates,** where the footpath meets each village.
  The stops are signposts next to them, and pressing one shows the
  timetable, like a bus stop.
- **Speed:** about 12 km/h, a horse's trot. The 3.5 km take about
  20 game minutes (2 real minutes), and the cart waits a quarter of an hour
  at each end. Sitting on a bench skips to the arrival, as on the bus.
- **The ride** is on an open wagon, like the ferry's deck: the country
  rolls past all round. Jory the carrier sits up front and talks about the
  copper he used to bring to Hilde. That hooks into the quest chain (10.4).
- **No fare.** "The post pays my keep." Tickets are still open from step 6,
  so the cart doesn't start them.
- **The art:** horse and wagon from above, in the six free tiles of the
  worlds sheet (170–175). Growing the sheet would have meant regenerating
  all five vehicle interiors, because their second tileset starts right
  after it. The horse is a placeholder, like the bicycle.
