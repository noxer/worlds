# Step 31: small stories off the path

Everything that was hand-made lay on the way of the story. Now there are
three small stories of their own in the country round Brookhaven, which
nobody has to follow. Each has its people, a decision that shows in the
world afterwards, and a reward.

- **The Fortieth Sack.** Harrow's mill, on the path to Redbridge, grinds at
  night with nobody in it. The old miller owes Redbridge a sack, and more.
  One can tell the truth about him, or keep it. Then the mill works by day.
- **The Stone That Walks.** Garwick and Redbridge quarrel over the Moot
  Stone, which each says the other moves. It is a troll on his way home. He
  goes, or stays; either way there is a market there afterwards.
- **The Dancing Bear.** A travelling show, on the path to Marbridge, has
  lost its bear. She comes back without a chain, or stays in the wood. The
  evening show is another one after each.

## Finding them

No marker. Marta tells of two of them when asked what people talk about,
Merrit in Redbridge tells of the stone, and the show's fortune-teller of
the mill and the stone. Each lies beside a path people take anyway. The
quest log gives distance and direction in the map's words.

## Decisions

- **Night is a story flag** (`internal/scene/night.go`), set from 20:00 to
  06:00, so that `hide_if`, dialogs and quests can ask for it. Where a story
  needs the dark, one can wait for it on the spot.
- **`wayside` patches**: paths go round hand-made patches, and moved by
  200 m when these were put beside them. A patch marked `wayside` leaves
  the paths where they were.
- **A sheet of its own** (`tools/art/country.py`) for the big things: the
  windmill and its sails, the tent, the wagons, the bear, the stone.
- The stories can be done out of order (the bear found before anybody asks
  for her), and still end.

## Balance

Meant for a party at the start. Played by the computer without items, 12
times each: at level 1 the party wins every fight, with 42% of its health
left after the trappers and 62-80% after the mill's floors.
