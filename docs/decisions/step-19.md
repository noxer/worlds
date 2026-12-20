# Step 19: playing the archive

The archive chapter was built and tested in code (step 18), but nobody had
played it. Getting there takes the whole story, so this step adds a quick
way in, and then I played it in the browser from Maren's key to the
mended ward.

## The debug start: J, with the debug overlay on (I)

- **Outside the archive:** the party as it would be by Draymoor (level 6,
  ordinary gear for the time, the pale pearl, some tonics), in front of
  Draymoor's inn.
- **Once Maren has given the key:** straight in at the archive's door.
- **In the archive:** down a level, puzzles solved or not.
- **In a fight:** the game's own AI plays the party's turns (press again to
  stop). It is the same AI the enemies use, so it plays sensibly but
  plainly.

These are for trying things out, like T (travel) and N (an hour on).

## What playing it turned up, and what I did

1. **The fight's bar hid the bottom of the map** in small maps, so party
   members and enemies stood under it. During a fight the camera now keeps
   the fight between the log at the top and the bar at the bottom,
   looking past the map's edges if it must.
2. **Enemies could be off-screen** and hit you from there. The camera now
   re-centres on everyone standing at the start of each turn, on the
   middle of the box round them, so a crowd on one side doesn't push the
   other side out of view.
3. **Long fight-log lines ran off the screen.** They wrap now.
4. **Enemy names showed underscores** ("Brine_eel", and "Cave_spider" all
   along). Fixed.
5. **City inns, shops and the archive weren't marked.** Each now has a
   sign over its door: a bed, a coin, a book. Maren's "the old building by
   the market" now points somewhere you can see.
6. **Tapping a city door walked up to it but didn't go in** (the archive;
   cave mouths too). Fixed.
7. **A quest that starts with stages already done** showed its first stage
   in the "New quest" banner, then the real one in a second banner. It is
   now one banner at the stage you're on.
8. **Locked doors weren't drawn**: they blocked the way but looked like
   floor. This was true of the Greyfell Deep's gate too. They now look like
   doors, and open ones look open.
9. **Tapping a locked door did nothing.** It now walks up and tries it.
10. **Creatures sat right at the stairs** in the reading rooms and the
    vault, so arriving started a fight at once. I moved them a few tiles
    off.

## How it played

- **The puzzles work as meant.** Letting the water down and up, pushing
  crates onto plates, swimming the channels and moats, the east pool's
  key, the lock. Going by tap, the party's path swims where it must.
- **Fights:** ordinary groups are hard but fair at level 6–7. The warden
  took 20 rounds at level 7 with ordinary gear and was won with HP to
  spare, as the balance simulation said.
- **The warden is worth a lot** (150 XP): the party went from level 7 to 9
  in one fight. I left it, since it's the chapter's end, but it may want
  trimming if the next chapter starts too easy.
- **Not fixed:**
  - **Running doesn't help in a room:** the 4 seconds of calm pass before
    you're out of sight, so the same creatures attack again. It's fine for
    a dungeon, but noted.
  - **"You unlock it with Vault key."** The item name lacks "the"; small.
