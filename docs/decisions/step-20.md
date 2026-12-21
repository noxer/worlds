# Step 20: the Tidecallers

You chose the threat (the Tidecallers), the new piece (tides) and the size
(a town and a dungeon). These are the calls I made within that.

## The story

- **The lead:** once the first ward is mended, Maren has been down to look
  at it. The crack has chisel marks: someone broke it on purpose forty
  years ago. The last ledger before the flood names the Tidecallers, who
  pray to the deep and kept boats at Saltmere. Fenn the boatman, by the
  fire in Draymoor's inn, rows you there.
- **Saltmere:** Ilse the harbourmaster has seen a boat with sea-green
  sails off the Gullet, the sea caves under the east cliff, reachable
  only across the flats at low tide.
- **The Gullet:** two levels. At the bottom, Morwen the high caller is
  chiselling at a second ward. Beat her and the ward holds, scarred but
  whole. Nothing to mend this time: it was saved before it broke.
- **The hook:** Morwen's ledger lists the next wards (Kelmouth, the Wolf
  Rocks) and "the great ward under the Hollow Isle". Maren writes to every
  harbour. The story can go on from there.
- **A side quest:** Bryony's son Tam went into the Gullet for crabs and was
  cut off by the tide. He's on a ledge you can only swim to at high tide.
  Found, he goes home and tells you what he saw.
- **Quests:** "The Tidecallers" (150 coins at the end) and "Tam in the
  Gullet" (40 coins and honey cakes).

## Tides

- **The times:** the tide is out from 02:00 to 06:00 and from 14:00 to
  18:00. Fixed times, two a day, so you can learn them; Ilse and the
  signs tell you.
- **A tide is a rectangle on a map**, like the archive's basins, but the
  clock turns it instead of a wheel:
  - when the tide is out, the tidal sand is dry and the rock pools are
    solid;
  - when it is in, the sand is under deep water and the pools can be swum
    over.
  The same code drives both (the basins learned a second set of tiles).
- **Caught by the tide:** out on the sand as it comes in, the party is
  washed back to the map's shore. Members in the wrong place catch up
  with the leader, as with the wheels.
- **Waiting:** game time is slow (an hour takes six real minutes), so
  waiting for the tide is built in:
  - tide stones on the beach and in every part of the caves the tide can
    cut off tell you when it turns and let you wait for it;
  - Ilse offers the same.
  You can't get stuck waiting in real time.
- **Ways out under the sea** are refused: leaving the Gullet at high tide
  says the mouth is under water until the tide goes out.

## Places

- **Saltmere** is a hand-made map of its own (outdoors, with day and
  night), not placed on the world map. It's reached only by Fenn's boat
  (the new dialog action `go`), which takes two hours each way. That kept
  the world's generation untouched. It has five houses on the cliff top,
  the Gull's Rest inn (8 coins a bed), Wenna's chandlery, the path down to
  the beach and quay, the flats, and the Gullet's mouth in a crag.
- **The Gullet:**
  - **Level 1:** the passage north (dry at low tide) leads to the steps
    down; the rock-pool lagoon (swum at high tide) leads to Tam; a side
    cave holds a chest.
  - **Level 2:** the Tidecallers' hall, then a channel of rock pools swum
    at high tide to the ward's cave.
  So each level needs both tides, and the stones let you switch.

## Enemies and balance

- **The Tidecallers:**
  - **tidecallers:** a gaff hook, and a surge from a few steps off;
  - **adepts:** a poisoning lash, and they sing their fellows' wounds
    shut;
  - **Morwen:** a boss with 320 HP, a riptide that hits round its target,
    and a maelstrom that stuns.
- **Tuned for the party after the archive** (level 8–9, the tidesteel
  blade and the warden's mail; `BALANCE=gullet`, new):
  - the caves' fights are a warm-up;
  - the grotto's hall is hard (won 96% at level 8 with a quarter of the
    HP left);
  - Morwen is won about 80% of the time at level 8–9, in about 16 rounds.
- **The simulation was fooling me:** it grouped creatures by distance, so
  the "boss fight" was really the hall's Tidecallers across the water. It
  now leads with the boss, so the party stands on the boss's side.
  - **"Surge" pushed its target back,** which by the combat rules means it
    did no damage. It no longer pushes.
- **Loot:** the riptide spear (Cato only, power 4) in Morwen's chest, and
  her circlet (+14 HP, guard 1).

## The debug start

J (with the overlay on) inside Draymoor's inn starts this chapter: the
archive done, level 9, its gear, and Fenn's boat to Saltmere. In Saltmere
or the Gullet, J goes down a level.

## Checked

- **`TestTides`:** the times, the flats at both tides, being washed back,
  and the tide stone.
- **`TestTidecallers`:** Maren's lead, Fenn's boat, Ilse, Bryony, the
  Gullet at both tides, Tam, the refused way out, the grotto, the boss,
  and back to Maren.
- **In the browser:** Saltmere, the tide stone and waiting, the flats at
  both tides, and the Gullet at both tides.
- **Not played through by hand:** the fights. Those are the simulation's.
