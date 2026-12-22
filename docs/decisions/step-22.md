# Step 22: Kelmouth and the Wolf Rocks

You chose the threat (the ward is already broken), the new piece (fog and
lights) and the size (a town and two dungeons). These are the calls I made
within that.

## The story

- **The lead:** Maren wrote to every harbour, and Kelmouth wrote back. The
  fog came down a month ago and the low quarter is under water. Fenn rows
  you there from Draymoor's inn.
- **Kelmouth:** Odalys, the last lamplighter, gives you two everburning
  flames. Under the low quarter is an undercroft, and under that the ward.
  It didn't fail: its pearl was cut out and carried off.
- **The Wolf Rocks:** the lighthouse's great lamp still burns out there, and
  its beam is the way across. In the cave, Corvane, the fog-caller, has the
  pearl and has begun on the Rocks' own ward. Beaten, he drops it.
- **The end:** the pearl goes back, the fog lifts, and the low quarter
  drains for good, which opens a chest that was under water.
- **The hook:** "Kelmouth and the Rocks are only the locks. The door is
  under the Hollow Isle." Maren is looking for a chart (`hollow_lead`).
- **Quests:** "The Lamps of Kelmouth" (200 coins), "The Keeper's Light"
  (Nessa's father Aldous, stuck on a rock in sight of his own lamp: 60
  coins and two tonics) and "Merrow's Strongbox" (60 coins and smelling
  salts).

## Fog and lights

- **Fog can't be walked into**, and hides whatever is in it, enemies too.
  A fogged enemy doesn't see the party or join a fight.
- **Lamps** take a flame and clear the fog round them, not through walls.
  Lamps differ in reach, so a flame sometimes has to stay behind: that is
  what makes the number of flames a budget. The undercroft hides a third
  flame, which its stairs need.
- **The beacon** turns a quarter at a time and throws a beam three tiles
  wide. **Mirrors** flip and send it on. **A light-stone** opens a door
  while the beam is on it.
- **Nothing gets stuck:** a light can't be changed if that would leave the
  party in fog, so every move can be undone. After a lost fight the flames
  may be out of reach, so a hearth by each way in calls them home.
- **The way back is short:** Odalys's key opens a stair from the quay
  straight to the ward, so the walk through the fog is done once.

## Checked by a solver

`TestFogSolvable` tries every order of lighting, dousing, turning and
flipping on all five maps, through the game's own code. It checks what can
be reached with how many flames (and what can't with fewer), and that
every state has a way back to the start. The one map it doesn't check for
the way back is the undercroft's run with the third flame, since taking
the chest can't be undone.

## Balance

`make balance BALANCE=kelmouth`, the AI on both sides and no items used:

- the ordinary fights are won every time from level 10;
- the fogmaw: 86% at level 11 in the last chapter's gear, 100% with what
  the chapter has to find;
- Corvane: 96% and 100%. His Smother stunned a whole group at first, which
  lost nearly every fight, so it only does damage now.

## Played in the browser

The whole chapter was then played with real input, from Kelmouth's quay to
Maren's last word. It turned up what the tests had missed:

- **Locked doors after loading a save** could never be walked through, in
  any chapter: loading blocked each a second time. (A test now loads and
  unlocks every lock.)
- **The undercroft's exits were swapped**, which skipped its puzzle. Exits
  are keyed by their place now, and a test checks that every way between
  hand-made maps arrives beside the way back.
- **A dead end in the fog:** the cave's hearth also turned the lighthouse
  back, so the cave's mouth lay in fog. A hearth now only turns its own
  map's beams. Should the party stand in fog all the same, it finds its
  way to the nearest clear ground.
- **Fights with an enemy still in the fog.** They don't notice the party
  any more.
- **People drawn as a crab:** Aldous, but also Wil (since step 15), the
  cart's carrier and some innkeepers. A test keeps people's tiles to
  people.
- Smaller: banners no longer lie over a conversation, saves name hand-made
  places, the villain is called Corvane (Greyfell has a Brannock), the
  drained streets are mud, less XP for the two bosses, and Fenn and the
  sign have something new to say once the fog is gone.

## Trying it

With the debug overlay on (I), J at the bottom of the Gullet starts the
chapter on Kelmouth's quay at level 11, and then goes on a map at a time.

## Left for later

- The Hollow Isle.
- Kelmouth's lamps are the same by night and day; the fog doesn't dim the
  light round it.
- Fenn is in Draymoor's inn and on the quay at the same time, as in
  Saltmere.
