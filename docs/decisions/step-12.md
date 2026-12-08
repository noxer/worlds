# Step 12: decisions

This step was scheduled to run on its own, so these are the calls I made,
with the reason for each.

## 12.0: inns and shops in generated villages

- **Villages only, not towns and cities.** Generated towns and cities use
  a different layout (city plans with streets and blocks), and villages
  are the places the party actually walks through between hand-made ones.
  Towns are the natural next step.
- **The inn and the shop are existing houses:** the two whose doors are
  nearest the village square. A village needs at least three houses so
  someone still lives there.
  - Village layouts stay exactly as they were. Only those two doors
    change, and each gets a signpost beside its front step.
  - New prefabs would have reshuffled every village in the world.
- **One shared interior each** (`village_inn` and `village_shop`). Every
  village gets its own copy (an *instance*) of the same map.
  - The keeper is made when the party comes in. Its name, the inn's name
    ("the Crooked Badger") and the shop's stock come from the world seed
    and the village, so they are the same on every visit.
  - The way out leads back through the door the party came in by.
- **Prices:** a bed costs 5 coins everywhere. Every shop sells honey cakes
  and herb tonics; each village also sells some of antidotes, smelling
  salts and leather vests, chosen by the seed.
- **Inns remember their village.** Sleeping in a generated inn makes it
  the place a defeat ends. The save keeps which village, and the way out,
  so loading inside one works too.
- **The world's fingerprint** (the test that guards the generated world)
  is re-pinned. I checked that the only change is the new signposts,
  board and door ids: with the generator part taken out again, the old
  value comes back.

## 12.1–12.2: notice boards and jobs

- **A notice board on every generated village's square,** on the square
  itself, off its middle cross where the paths come in. Its art is the
  airport's departures board, which reads as a board on a post.
- **Two jobs a day per board,** made from the seed, the village and the
  day, so everyone sees the same board on the same day and it changes
  each morning:
  - **Clearing:** a wild group (from 10.5) 100–600 m from the village,
    named by kind and direction ("the bandits 400 m north-east of
    Marbridge"). Beating the group marks the job done, and the pay is
    claimed back at that village's board. Returning to the village is
    part of an errand, and it shows the board again.
  - **Delivery:** a parcel to a neighbouring place on the footpath
    network. The pay comes on arrival (within the place's radius plus
    16 tiles); no one to talk to was needed.
- **Pay:**
  - **clearing:** twice the group's coins plus 6, and its XP plus 4, on
    top of what the fight itself pays;
  - **delivery:** 5 coins + 1 per 150 m, 4 XP + 1 per 300 m.

  The amounts are modest so jobs add to fighting and exploring rather
  than replace them.
- **At most three jobs at a time.** A job taken or finished isn't offered
  again that day.
- **In the journal:** the menu's Quests page lists jobs in hand with
  what's left to do.
- **Saved,** with the ids of jobs finished lately (the last two days).
- **Not done:**
  - jobs from towns and cities, which have no boards yet;
  - a time limit on jobs;
  - other kinds (fetching an item, escorting someone);
  - the parcel's recipient as a person to talk to.
- **Not checked in the browser:** the boards, inns and shops of generated
  villages. The nearest such village is 2.8 km from the start, too far for
  my scripted browser run. The scene tests go through all of it with the
  game's own controls: going in at the door, sleeping, going out, trading,
  taking jobs, claiming and delivering.
