# Step 15: the party and the story

You were away for this step, so these are my calls, each with its reason.

## 15.0: abilities learned with levels

- **New kind of ability:** ones used on your own side (`ally: true`, with
  `heal`), with a range that can start at 0, meaning oneself.
  - The AI uses them on friends who are hurt, and not for a scratch (at
    least 3 HP of healing).
  - Healing targets show in green, and a green "+N" rises over each
    friend healed.
- **Learned by level** (`learn:` in `combat.yaml`), automatically, like
  everything else that comes with levels:

  | Member | Level 3 | Level 6 |
  |---|---|---|
  | Ari, the front line | Cleave: a hit that also lands on the enemies next to the target | Rally: heals everyone within 2 tiles, 2–3 HP each |
  | Bryn, the archer | Volley: an area shot | Pinning shot: stuns |
  | Cato, the spear | Mend: heals himself or a friend next to him, 3–5 HP, a whole turn's action points | Lunge: reaches 3 tiles |
  | Dagny, the shield | Shield bash: stuns a neighbour | Cleave |

- **Shown:** the level banner says "learns Cleave", and the Gear page
  lists each member's abilities.
- **Tuning from the playthrough and the simulation:**
  - The first draft (heals stronger, the second abilities at level 5)
    made the late game trivial: the party finished the lake horror with
    89 of 92 HP.
  - So Mend now takes a whole turn and heals less, and Rally heals less.
  - The second abilities moved to level 6, so they come *after* the lake
    horror, as its reward.
  - The lake horror's HP went to 110.
  - Now the playthrough reaches the boss at level 5 and finishes it with
    about 60% HP. The four-spider fight costs about a quarter.
