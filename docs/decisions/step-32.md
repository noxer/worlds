# Step 32: comfortable on a phone

## Touch

- **A finger's size** is 38 CSS pixels. `game.go` works out how many game
  pixels that is on this screen, and rows, buttons and choices are at least
  that high (`scene/touch.go`). With a mouse or keys nothing changes. The
  last thing used decides; a phone starts with fingers.
- **Lists that don't fit** get two buttons to page with. The shop had no way
  to show more than a screenful before.
- **The first tap on something to buy, sell, wear or use only says what it
  is**; a second does it. With keys the cursor does that.
- **A finger held down leads the party on**; near misses of a person, a
  thing or a foe count as hits.
- Upright, the text box has five lines, long answers wrap, and quest
  banners go under the buttons.
- How to play is a banner now, not a notice: a notice goes with the first
  step, and tapping through the opening took one.

## The page

- `make web` stamps `index.html` and `sw.js` with a version, a hash of the
  build. `sw.js` keeps that version for playing without a connection. A new
  version is fetched in the background and played **from the next start on**.
- The game is compiled while it downloads.
- It saves when the player goes to another app, since a phone may close a
  page in the background.
- No `viewport-fit=cover`: the browser then keeps the page clear of notches.

## Not checked

Real phones. The browser here imitates their screens and touches (390x750,
750x390), but not their graphics, sound or home screens.
