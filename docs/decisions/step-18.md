# Step 18: Draymoor, the drowned archive

You chose the story's answer (a broken sea-ward), the size (three levels),
the puzzle (water levels) and the way in (the archivist's key). These are
the calls I made within that.

## The story

- **What's going on:** under Draymoor's archive is the sea-ward, a ring of
  old stone whose heart was a tide-pearl. When the archive flooded forty
  years ago, the ward cracked and the pearl was lost. Since then the deep
  things have crept inland; the lake horror was one of them.
- **Maren, the last archivist**, sits in Draymoor's inn (a visitor, like
  Ysolde in Marbridge). Once you've spoken to Ysolde, she gives you the
  archive's key. Without that, she only talks about the old days.
- **The ending:** beat the warden on the ward, set the pale pearl into its
  heart, and the ward glows again. Maren closes the quest (100 coins). The
  pearl is used up.
- **The pale pearl can't be sold any more.** It used to be worth 60 coins
  at a shop, which would have left the story stuck. A pearl already sold
  in an old save is gone; there is no second one.
- **The quest "The pale pearl"** gets three more stages: Draymoor, the
  archive, back to Maren.

## The way in

- **Every generated city now has an archive**: a third role, the building
  nearest the centre after the inn and the shop. In other cities it's
  shut ("Shut, and has been for years"). Draymoor's opens once with
  Maren's key, and stays open.
- **Leaving:** the stairs at the bottom of the stacks lead back out of the
  same door, as in the inns.

## Water levels (the new puzzle piece)

- **A basin** is a rectangle of a map; **a sluice wheel** lets its water
  down or up. Basins start at high water.
- **The rule:** at low water the walkways are dry, and crates can be
  pushed and plates pressed; the pits are dry and too deep to climb. At
  high water the walkways are under deep water (not even swimmable) and
  the pits fill so they can be swum across.
- **So each level is the same idea in a new layout:** let the water down
  to push a crate onto a plate, which opens a door; let it up again to
  swim to that door. A crate on a plate keeps it pressed under water.
- **Turning a wheel never strands anyone:** party members who would be
  left in deep water, or in a pit as it drains, join whoever turned it. A
  wheel won't turn while the leader stands in the basin.
- **Saved** as story flags (`drained.<map>/<basin>`), like levers.
- **The world gained `SetTile`** to change a detail map's tiles while the
  game runs.

## The three levels

1. **The stacks:** one wheel, one crate, one door over a channel. It
   teaches the idea.
2. **The reading rooms:** two basins. The west one opens the door to the
   east room as above. The east wheel lets down the pool round a clerk's
   strongbox, which holds the vault key for the lock on the stairs down.
3. **The vault:** a short crate puzzle, a moat swum from the walkways, and
   the warden before the ward.

Lecterns hold four notes that tell the story and hint at the puzzles.

## Enemies and balance

- **The deep things:** silt crabs (hard shells), brine eels (quick,
  reaching two tiles), drowned clerks (a poisoning touch, and ink that
  stuns). The warden is a boss (no running), with 380 HP, a crushing
  blow, a tide that hits round its target, and an undertow that pushes.
- **Tuned with the balance simulation** (`BALANCE=archive`, new) for a
  party of about level 6, which is where it should be by Draymoor:
  - ordinary groups leave the party with 15 to 85 HP out of about 100;
  - the warden (with two creatures from the antechamber) is won 83% of
    the time at level 6 with ordinary gear, and every time at level 7.
- **Loot:** a tidesteel blade (weapon, power 3, anyone) in the ward's
  room, and the warden's scale mail (guard 2, +10 HP) from the warden.

## Art and sound

- **New tiles:** slate walls, flagstones, wet floor, dry pits, clear sea
  water (shallow and deep, animated), shelves, fallen books, a lectern,
  loose pages, sluice wheels (two states), the sea-ward (2×2, cracked or
  glowing), and the four deep things.
- **A tune of its own, "archive":** slow and watery, in D dorian.

## Not checked in the browser

Getting there takes the whole story, so I checked the maps by rendering
them and the play by `TestArchive`, which goes from Maren's key through
all three levels to the end, saving and loading on the way.
