# Step 14: the playthrough

I played the browser build as a player would: tapping and walking, menus,
talking, fights. For the generated places I used debug travel (I, then T)
to jump to the nearest village and town. Below is each finding and what I
did about it.

## Fixed

- **Tapping a notice board didn't read it.** The board is drawn a tile
  above its post, so a tap on the picture landed on the empty tile above.
  The party walked there and nothing happened. Tapping the upper tile of
  a tall board (notice board, station or airport board, bus stop) now
  means its post: the party walks up and reads it. A test taps the board
  picture.
- **The board's choices said only "Take job 1", "Take job 2"**, with all
  the notices run together above them, so you had to count to know which
  was which. The choices now say what each job is ("Deal with the
  bandits", "Take the parcel to Brookhaven", "Fetch the stolen goods",
  "Hunt Grizzle the Gnawer"), and "Job taken" names it.
- **The lake horror was too easy as a finale.** Playing the story through
  (below), the party reached it at level 5 with forge weapons. It beat it
  together with a cave spider that had wandered close, and kept more than
  half its HP. Its HP goes from 75 to 90. In the balance simulation a
  level 5 party with gear now keeps about 45% and usually has someone
  down; at level 3 without gear the boss still wins.

## A playthrough in a test

Blind tapping in the browser gets slow once the camera moves. So besides
the browser checks I wrote `TestPlaythrough`, which plays the whole story
with the game's own rules:
- **What it does:** real fights, with the party's moves chosen by the AI
  and no items used; real wounds, levels and coins; the inns to heal; the
  forge for gear. Puzzles are solved by moving their pieces.
- **The route:** the elder's slimes, Hilde's cellar, the Sleeping Bee,
  the forge, Greyfell, every fight in the mine and the cave, and Hale.
- **What it logs:** after each fight, it logs where the party stands. It
  fails if the story can't be finished.

**The curve it shows:**

| After | Level | HP | Coins |
|---|---|---|---|
| the meadow | 2 | 46/60 | 4 |
| the cellar | 2 | 37/60 | 25 |
| the forge (weapons for three, a vest) | 2 | 60/60 | 16 |
| the four spiders on the lower level | 4 | 41/76 | 19 |
| the lake horror and a spider | 6 | 42/92 | 61 |

That's the curve I'd want: never a wall, but the lower level and the boss
each take about half the party's HP without items.

## Checked and fine

- **Tapping a person** walks up and talks.
- **Generated villages:**
  - the signposts mark the inn and the shop;
  - the board's dialog reads well;
  - taking a job says so.
- **Debug travel** reaches the generated places for testing.
