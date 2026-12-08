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
