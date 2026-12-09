# Step 16: polish

You were away, so these are my calls, each with its reason.

## Run, sound remembered, giving up jobs

- **Run in fights:** a new "Run" button before "End" on the action bar.
  - **It always works, except against a boss** ("There's no getting away
    from this one!"). The lake horror and the bounty beasts have to be
    faced; anything else can be left.
  - **The costs:** wounds stay, and the fallen get up with 1 HP, as after
    a win. Enemies already beaten stay beaten; the others stay where they
    are.
  - **Getting clear:** for 4 seconds afterwards nothing picks a fight, so
    the party can walk off.
  - **No failure chance:** a failed escape would just be frustrating.
- **The sound setting is remembered** between sessions, in a settings
  record of its own: `settings.json` next to the saves on desktop, the
  `worlds.settings` key in the browser. It doesn't show as a save slot.
- **Giving up a job:** jobs in the journal (menu, Quests) can be given up
  with a second press. A parcel or a fetched bundle goes with the job,
  and it isn't offered again that day.

## New art

- **The worlds sheet grew from 11 rows to 16** (256 tiles), so there's room
  for later art without shuffling again. Maps that list the worlds sheet
  before the dungeon sheet (the six vehicle interiors and the mine) were
  regenerated with the dungeon sheet at firstgid 257; their scripts
  reproduce the maps, so only tile numbers changed. Maps that list worlds
  last were untouched.
- **Drawn in the sheet's style** (dark outline, flat colours):
  - **a campfire**, two frames that flicker and give light at night,
    replacing the plain log pile in the middle of a bandit camp (the logs
    now lie beside it);
  - **a tent** of its own for camps, in place of Tiny Battle's hut, which
    didn't match the grass;
  - **rubble and a broken column** for ruins: columns at the corners, and
    rubble where some wall stones fell. The ways in stay open;
  - **the cave's water**: dark and slow, in place of the bright lake
    water in the Drowned Hollow. Still deep water, so not walkable;
  - **the three bounty beasts**: the dread bat (purple, red eyes), the
    broodmother (a big spider with a red mark) and the ogre (green, tusks,
    a club). They used to borrow the bat and spider sprites.
- **Not done:** fight backgrounds and portraits. The tiles are what the
  player sees most, so they came first.
