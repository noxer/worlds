# Step 34: the story played by hand, and a player's report

Played by hand from the start as far as the fog of Kelmouth, and the king's bed
with both endings. What lies between was read through in order, texts and
directions; its dungeons were played by hand in steps 24 and 26.

## Reported from a phone

- **The cart at Brookhaven's south gate couldn't be found.** Its stop looked
  like every shop's sign and stood between the trees, and the cart itself is
  away 49 minutes of every 64. The stop has a board of its own now, with a
  wheel on it (Greyfell's too), Kit stands there and says how it works, and
  whoever first comes by is told when the cart is back. Hilde and the quest log
  name the board and Kit.
- **The map zoomed in steps of two.** Two fingers now zoom it freely, and what
  is under them stays under them. Buttons, keys, the wheel and a double tap
  glide. The terrain is still drawn at nine levels of detail and scaled to
  what the view needs; names are laid out again now and then on the way,
  not on every frame.
- **The world outside a moving vehicle looked chopped up.** It was laid out
  column by column along the route, as if that were straight, so nothing
  wider than a tile stayed whole in a bend. Now it is one picture of the real
  map that turns smoothly under the vehicle's inside, which stays still
  (`viewAt`, `drawTurned`). Turned trees would lie on their side, so trees,
  lamps and signs stay upright. Houses do turn: their fronts are part of
  them. It shows all round trains, buses and taxis as well, not only in their
  windows, and it is dark at night.

## After a lost fight

- **The party woke at the inn it last slept in**, which can be two villages
  away. It wakes at the nearest one (`nearInn`).
- **Losing twice to the same enemy** was only a longer way to lose again. Who
  won is still hurt the next time: 12% fewer hit points for each fight won, up
  to three. The first three defeats each come with a tip.

## The party had no voice

Apart from Wil's own scene, Ari's friends didn't say a word in the whole story.

- **After a rest** (a camp or an inn) they talk, once in each part of the story
  (`assets/dialog/party.yaml`, `partytalk.go`): seven short scenes, and the
  last one depends on the ending. A part that is over isn't talked about any
  more.
- **At the king's bed**, "Let us think" only closed the conversation. Now each
  of them says what they would do. They don't agree, and then he asks again.
- He can be told "No. Wait." without the talk being over.
- Two turns of phrase came twice at big moments; one of each is new.

## Smaller

- Something new to wear is put on by whoever it helps most, and the message
  says who. Before, it lay in the bag, and nobody said so.
- A tap on a waiting cart, train, bus or ferry gets in.
- The bicycles are told of on the open road, not in a village.
- Tam is ten at every point of the story.
- A waiting vehicle leaves soon after the party is aboard, a tap on its door
  gets off, and whoever rests in a seat is woken and set down on arrival.
- A crate on its plate can no longer be pushed one step too far, where it would
  be stuck.
- An enemy behind a wall no longer keeps the party from camping.
- Nobody is said to sit by a fire in an inn that has none.
- The tide stone says what waiting there leads to, high water or low.
- Wil can wear mail and hide; the texts only ever said Bryn couldn't.
- Fenn offers the place the story leads to first, not the one just finished.
- The press that puts away the camp's message does nothing else any more (it
  turned the sluice wheel the party was standing at).
