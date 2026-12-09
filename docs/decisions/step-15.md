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

## 15.1: Wil joins

- **Who:** Wil, Tobin's nephew, the miner who was on the bottom level
  when they broke into the cave and ran. He was already in the story
  (Tobin's lamp errand), so he is the natural recruit.
  - Before the Deep is safe he stands by the Copper Kettle's door, ashamed.
  - After it, he asks to come along: "I'd like to stop being afraid of
    the dark."
- **Joining is generic:** a dialog action `join <name>`, with a roster of
  who can join (`scene/recruits.go`).
  - A recruit joins at the leader's level (the same XP), so they aren't
    a burden.
  - Their NPC leaves through the property `hide_if` (a story flag).
  - The party is now five; it can be six.
- **What Wil fights with:** strike, throw and shove. At level 3 he learns
  Lantern flash, a stun at 1–2 tiles; at level 6, Rockfall, an area hit
  at 2–4 tiles. He's a second support beside Cato.
- **His quest, "Brann's pick":** his father's pick lies by the lake in the
  Drowned Hollow, a second chest beside the lamp's.
  - It's a weapon only Wil can use (power 2).
  - The quest is done when the party has it. If you found it earlier, his
    quest completes as soon as he joins.
- **Saves:** they keep him; loading an older save without him takes him
  out of the party again.

## 15.2: the story thread

- **The question:** why was a sea creature in a hill lake? It starts from
  something you already have, the lake horror's pale pearl, and from
  Tobin's grandfather's tales.
  1. **Tobin:** after the Deep, he remembers that the lake things "don't
     belong to our hills" and points to Ysolde.
  2. **Ysolde,** a collector of old stories, sits in the inn at Marbridge,
     2.8 km east of Brookhaven. She names the pearl a *tide-pearl*: it
     grows only deep under the sea, so something drove the creature
     inland. The oldest record is in the drowned archive under Draymoor.
  3. **Draymoor** is the nearest generated city, a real place in this
     world, about 48 km south-east past the sea, with a station.
- **I put Ysolde in Marbridge** so she's reachable on foot. The far city
  is the hook for the next chapter: the trains, ferries and flights from
  step 6 finally get a purpose.
- **How she gets there:** a "visitor", a story NPC seated on a spot in a
  named generated place's inn (`visitors` in `scene/villages.go`). There
  is one so far; it is the way to put more story people into generated
  places.
- **The journal:** the quest "The pale pearl" ends on an open stage,
  "(The story goes on from here in a later chapter.)". I left the hook
  visible on purpose.
- **Hilde:** once the Deep is safe, she says the copper's coming in again
  (a loose end from step 10).
