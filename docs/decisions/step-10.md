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

## 10.2: the mine and the cave

- **Three maps** from one script (`tools/art/mine.py`), drawn from ASCII
  plans like the cellar:
  - **the upper level:** old workings with rails from the mouth down to an
    iron gate before the shaft;
  - **the lower level:** tunnels that end in a blast door the miners shut
    when they fled;
  - **the Drowned Hollow:** a natural cave round a black lake.
- **The way through:**
  1. Hale's key opens the mine door in Greyfell.
  2. Upper level: push the crate in the store onto the plate between the
     rooms. That opens the foreman's office, whose strongbox holds the key
     to the shaft gate.
  3. Lower level: pull a lever at the end of each of two branches. Only
     both together open the blast door, so you have to explore the level.
  4. Through the breach into the cave. The boss waits on the far shore by
     a miner's dropped pack.
- **A new puzzle piece, the lock:**
  - It opens for a key item, which is used up unless marked `keep`.
  - It stays open; the story flag `unlocked.<map>/<name>` is saved, so
    dialogs can ask about it too.
  - Hale's key opens the mine door and stays in the bag, since you go in
    and out. The gate key is used up.
  - I picked keys over more levers because they make exploring pay off:
    the key is somewhere else in the level.
- **The creatures are placed** but get their rules in 10.3:
  - bats and a tunnel rat on the upper level;
  - cave spiders below ("the things that click in the dark");
  - the boss, `lake_horror`, by the lake.

  Until then they fight with the default stats.
- **The art:**
  - brown rock with pebbled faces, sand floors, and the worlds sheet's
    rails;
  - tunnel mouths are the dark "door open" tile;
  - the lake is the outdoor deep-water tile and looks too bright for a
    cave. A darker variant would be a small art task.
- **New items** (no price, so they can't be sold): Hale's key, the shaft
  gate key, and the miner's lamp (a quest item for 10.4).

## 10.3: tougher enemies

- **Three new tricks in the combat rules,** as ability properties in
  `combat.yaml`:
  - **Poison:** a hit poisons for some turns, and the target loses
    2 HP as each of its turns begins. Poison ends with the fight. Keeping
    it afterwards would have needed a cure system outside fights for
    little gain.
  - **Stun:** the target loses its next turn, and **can't be stunned again
    until it has had a turn**. Without that rule, two spiders could keep
    someone stunned for the whole fight.
  - **Area:** the hit also lands on everyone on the target's side within
    that many steps, each rolling its own damage.
- **Enemies can have guard** (like armour) and **drop items** when
  beaten.
- **The new antidote** (6 coins at Greyfell Supplies) ends poison. Like
  the smelling salts, it can only be used in a fight.
- **The creatures:**
  - **bats:** quick and weak;
  - **tunnel rats:** a poisonous bite;
  - **cave spiders:** poison fangs, and webs that stun from 2–3 steps
    away;
  - **the lake horror:** 75 HP and guard 2. Each turn it uses one of a
    heavy claw (6–8), a tail sweep that hits everyone next to its target
    (4–6), or a stunning spit from a distance. It drops **Lakeshell mail**
    (guard 2, +6 HP, fits anyone) and a pale pearl to sell (60).
- **The numbers came from simulation:** each mine fight played 30 times
  with the AI on both sides, at levels 2–5, with and without gear
  (`BALANCE=1 go test ./internal/scene -run TestBalance`).
  - **Upper level:** a warm-up. The party loses around 10 HP of 60.
  - **The four spiders on the lower level:** the test at level 3. It is
    won, but with about a third of the party's HP left and someone down,
    if the party has no armour.
  - **The boss:** at level 3 without gear the AI loses it 84% of the time.
    At level 4, or with gear, the party wins with 40–55% of its HP left.
    By XP the party arrives at level 4–5.
  - The AI doesn't use items and you will, so real fights should go a bit
    easier than these numbers.
- **Two bugs fixed on the way:**
  - **A fight gathered every enemy within 10 tiles, even behind solid
    rock.** On the lower level that meant fights against spiders nobody
    could reach, which never ended. Now only enemies that can walk to the
    one that started the fight join.
  - **Fighters closing in took the straight line,** so an enemy behind a
    wall stood still forever. They now follow the way round, using a
    walking-distance search over the board.

## 10.4: the quest chain

- **"The Greyfell Deep,"** three stages:
  1. Go to Greyfell and find Hale.
  2. Go down through the mine and find what came up from the cave (done
     when the lake horror is beaten).
  3. Tell Hale. He pays 80 coins.
- **Two ways in:**
  - **Hilde**, once her own quest is done, asks for "any other work" and
    sends you after her missing copper. This ties the two quests together,
    and Jory's line on the cart sets it up.
  - **Or just talk to Hale** in Greyfell. Offering help starts the quest
    and gives his key at once. Nobody should have to go back to Brookhaven
    first.
- **Hale's briefing** gives hints for the mine's puzzles: the office door
  "sticks, there's a trick to it with the crates", and the blast door
  needs two levers. He also tells you to buy antidotes.
- **A side errand:** the miner's lamp from the cave belongs to Tobin's
  nephew Wil, who dropped it running. Tobin pays three herb tonics.
- **Afterwards** Hale, Tobin and Pip have new lines, and Hale says Hilde
  will get her copper.
- **Not done:** Hilde has no new line about the copper arriving, and the
  forge's stock doesn't change. Both are easy to add.

## 10.5: enemies in the wild

- **Placed by the world's seed,** like everything generated:
  - The main map is cut into cells of 64×64 tiles, and about one cell in
    four holds a group.
  - Its spot is in open country: off roads and paths, at least 40 tiles
    from any settlement (farms and camps included), and 20 tiles from any
    hand-made place.
  - Every player meets the same groups in the same places.
- **Tougher with distance from Brookhaven:**

  | Distance from Brookhaven | Groups |
  |---|---|
  | under 300 m | none (a safe zone round home) |
  | 300 m – 1.5 km | slimes and wisps |
  | 1.5 – 4 km | bandits, wisps (Greyfell is in this band) |
  | 4 – 9 km | cave spiders, tunnel rats and bats, bandit bands |
  | beyond 9 km | raiders, new (18 HP, guard 1) with archers |

  The raiders use the little soldiers from Tiny Battle.
- **Groups of 1–3.** They stand their ground and fight anyone who comes in
  sight, like the hand-placed enemies. They don't walk around yet.
  Wandering would need a small walking routine; I left that for later.
- **They exist only near the party.** A group is placed when the party
  comes within 40 tiles and taken away beyond 72. The game only ever
  holds a handful.
- **A beaten group comes back after one game day** (2.4 real hours). Until
  then its cell is remembered, and saved. Hand-placed enemies stay gone
  for good; wild ones keep the world dangerous and allow some grinding.
  Their XP and coins are those of the same kinds in the mine.
- **Encounter rate:** walking cross-country you meet a group about every
  250 tiles, roughly a minute of walking. On paths and roads you meet
  none, so travelling between places stays calm.
