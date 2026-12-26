# Step 30: life after the ending

The story ends at about level 16, and there was little left to do after it.

## People

- Some twenty people of the story say something about the ending that was
  chosen (the king sleeps, or is freed), and one in three passers-by does.
  What someone still has to do with the party comes first.

## Great bounties

- After the ending a notice board may have a fourth job: a hill giant, a
  moon hart or a marsh wyrm (`great:` in `assets/wild.yaml`), with company.
  Each pays well, and has a weapon that is found nowhere else.
- The board says where the beast was seen, as for any job. No marker.
- A board's choices give only the pay in coins, so that they fit on the
  smallest screen; the text above them gives the XP, too.

## The counting house

- A dungeon of three levels for a party that has ended the story: fog and
  lamps, then a bell that calls the tide off, then the Reckoner, who still
  keeps the Tidecallers' books. It takes the ideas of the three dungeons
  before it together, and adds no new one.
- Maren tells of it ("The Last Page"). The way in is a stair in a ruin
  1.1 km south of Glenminster, which the map names. Before the ending the
  stair is shut.
- A stair behind the Reckoner leads back to the front office. The door
  there opens with the Reckoner's key only.
- What the Reckoner says depends on the ending, and so does Maren's thanks.

## Balance

Played by the computer without items, 15 times each: a party of five won
every fight and had 35% of its health left at the end of the house; a party
of four lost 4 fights in 15 against the Reckoner. The great beasts leave
53-70%. The party ends at level 21. That is hard enough for something
nobody has to do.

## Found by playing it

- An enemy stood on a lamp: the map builder now refuses two things on one
  tile (`tools/art/coast.py`).
- The choices of notice boards ran off the screen: now tested
  (`TestChoicesFit`).
- "1000 m" is now "1.0 km".
