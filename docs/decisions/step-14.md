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
