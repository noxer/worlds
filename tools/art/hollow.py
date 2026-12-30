"""Writes the Hollow Isle and drowned Hallow under it (the chapter of bells
and echoes):
    python3 tools/art/hollow.py assets/maps/detail
writes hollow_isle.tmj (a ring of land round a drowned village),
hollow_1.tmj (Hallow's streets), hollow_2.tmj (the ringers' hall) and
hollow_3.tmj (the king's hall and the great ward). Ordinary Tiled maps
afterwards. The plans' characters are in coast.py; the creatures:
  k drowned knight   b bell wraith   t tidecaller   a tide adept
  S Sabeth, mother of the Tidecallers               A Aurren, the drowned king
Bells, peals (the carved stones that listen) and echoes are listed per map
(see internal/scene/bells.go); scene's TestBellsSolvable checks that every
tune can be learned and rung before its door."""
from coast import BLUE, RED, Level, build

KEY = "hollow_key"
SABETH, KING = "defeated.hollow_2_tide_mother_1", "defeated.hollow_3_drowned_king_1"

# --- The Hollow Isle ----------------------------------------------------------------
# A ring of land, and in its hollow the highest roofs of Hallow, under water
# (dry if the king is let go). North, the ringers' door in the crag, which
# listens for the three bells of the isle.
W, H, CX, CY = 48, 36, 24, 17
lv = Level(W, H, "~")
for y in range(H):
    for x in range(W):
        far = ((x - CX) / 20) ** 2 + ((y - CY) / 14) ** 2
        hollow = ((x - CX) / 10.5) ** 2 + ((y - CY) / 6.4) ** 2
        if far < 0.99:
            lv.put(x, y, "s" if far > 0.8 else ".")
        if hollow <= 1:
            street = x in (23, 24) or y in (15, 16) and 14 < x < 34 or y == 21 and 17 < x < 31
            lv.put(x, y, "p" if street else "w")
lv.fill(15, 4, 33, 7, "C").fill(12, 5, 14, 7, "C").fill(34, 5, 35, 7, "C")
lv.put(24, 6, "M").put(24, 7, "d").put(30, 6, "M").put(30, 7, "s")
lv.fill(23, 31, 25, 33, "s").put(26, 32, "B")                       # the landing
for x, y in ((7, 17), (10, 23), (18, 28), (36, 25), (40, 19), (40, 13), (8, 12), (37, 10), (11, 9)):
    lv.put(x, y, "T")
lv.put(39, 22, "K").put(9, 20, "F").put(33, 27, "f")
lv.put(37, 13, "b").put(39, 16, "b").put(19, 9, "t").put(29, 9, "a").put(27, 9, "t").put(11, 13, "k")
build("hollow_isle", lv, "The Hollow Isle", "hollow", style="rocks", outdoor=True,
      warps={(24, 6): ("hollow_1", "arrival"), (30, 6): ("hollow_3", "stair")},
      locks=[(30, 7, KEY)],
      chests=[("herb_tonic", "A ringer's satchel, hung on a stump and forgotten. One bottle in it is whole.")],
      houses=[(18, 12, BLUE, ("hollow_door_drowned",)), (26, 12, RED, ("hollow_door_drowned",)),
              (18, 18, RED, ("hollow_door_drowned",)), (26, 18, BLUE, ("hollow_door_drowned",)),
              (31, 22, RED, ("hollow_door_hedda",))],
      npcs=[("fenn_isle", 24, 32, "fenn_isle", "fenn", "up", ""),
            ("hedda", 32, 26, "hedda", "hedda", "down", ""),
            ("perrin", 14, 28, "perrin", "perrin", "right", ""),
            ("colm_home", 15, 28, "colm_home", "colm", "left", "!colm_found"),
            ("maren_isle", 22, 26, "maren_isle", "maren", "down", "!isle_end,isle_left"),
            ("odalys_isle", 20, 26, "odalys_isle", "odalys", "up", "!isle_end,isle_left"),
            ("ilse_isle", 27, 26, "ilse_isle", "ilse", "up", "!isle_end,isle_left")],
      stones=[("name_stone", 35, 23, "hallow_names_1")],
      basins=[(12, 9, 36, 25, "hollow_freed")],
      bells=[(7, 15, "night"), (38, 20, "hearth"), (36, 12, "dawn")],
      peals=[(25, 7, "hearth,dawn,night,hearth", "door_1")],
      echoes=[(11, 25, 1, "straight")],
      spawns={"landing": (24, 31, "up"), "door": (24, 8, "down"), "stair_door": (30, 8, "down"),
              "bed": (31, 26, "down"), "dawn": (24, 26, "up")},
      more=[("inn", "Hedda's fire"), ("morning", "Morning, by Hedda's fire. The sea breathes in and out round the isle.")])

# --- Hallow's streets ---------------------------------------------------------------
# The square and three streets, under a roof of rock. The shell by the well
# gives the tune back to front (the book says so). East of the door, the
# tune for the cooper's cellar, where Colm hides, takes bells of both sides.
lv = Level(44, 30)
lv.fill(2, 20, 9, 25, ",").put(2, 23, "<")
lv.fill(6, 14, 8, 19, ",").fill(3, 5, 17, 13, ",")
lv.fill(10, 23, 16, 24, ",").fill(14, 20, 18, 26, ",")
lv.put(18, 10, "d").fill(19, 5, 31, 15, ",")
lv.fill(24, 16, 25, 17, ",").put(24, 18, "d").put(25, 18, "#").fill(22, 19, 30, 24, ",")
lv.fill(32, 9, 40, 11, ",").fill(37, 12, 40, 20, ",").put(41, 18, ">")
lv.put(4, 5, "N").put(29, 5, "N").put(17, 25, "K").put(23, 23, "K").put(39, 9, "F").put(12, 13, "F")
lv.put(13, 11, "k").put(15, 22, "b").put(8, 11, "b").put(23, 9, "k").put(26, 12, "t").put(28, 9, "a").put(38, 13, "k").put(39, 15, "b")
for row in lv.g:
    row[:] = ["=" if c == "," else c for c in row]
build("hollow_1", lv, "The streets of Hallow", "hollow", style="cave",
      warps={(2, 23): ("hollow_isle", "door"), (41, 18): ("hollow_2", "arrival")},
      chests=[("ringers_mail", "The cooper's cellar was the ringers' store. A coat of fine rings hangs in it, each one stamped with a bell."),
              ("antidote", "A physician's box, its lid swollen shut. You work it open: an antidote, still sealed.")],
      notes=["hallow_note_echo", "hallow_note_lullaby"],
      houses=[(6, 6, RED, ("hollow_door_drowned",)), (20, 5, BLUE, ("hollow_door_drowned",))],
      npcs=[("colm", 28, 21, "colm", "colm", "left", "colm_found")],
      stones=[("name_stone", 34, 9, "hallow_names_2")],
      bells=[(3, 21, "night"), (16, 12, "salt"), (12, 5, "tide"), (16, 20, "dawn"), (31, 14, "hearth")],
      peals=[(18, 9, "tide,salt,dawn,night", "door_1"), (25, 18, "hearth,tide,dawn", "door_2")],
      echoes=[(17, 6, 1, "back"), (27, 15, 2, "straight")],
      spawns={"arrival": (3, 23, "right"), "stairs_top": (40, 18, "left")})

# --- The ringers' hall --------------------------------------------------------------
# A nave with all five bells; the tune's two halves are in the wings. A
# third stone listens in the north wall: its tune is only a riddle.
lv = Level(48, 28)
lv.fill(2, 11, 6, 16).put(2, 13, "<").fill(7, 13, 8, 14)
lv.fill(9, 8, 26, 19)
lv.fill(11, 6, 12, 7).fill(9, 2, 15, 5)
lv.fill(20, 20, 21, 21).fill(17, 22, 25, 25)
lv.put(23, 7, "d").fill(20, 3, 26, 6)
lv.put(27, 13, "d").fill(28, 6, 40, 20).put(41, 13, "_").fill(42, 11, 45, 15).put(45, 13, ">")
lv.put(10, 3, "N").put(24, 22, "N").put(18, 8, "N").put(25, 3, "K").put(39, 19, "K")
for x, y in ((12, 10), (12, 17), (23, 10), (23, 17), (31, 9), (31, 17), (37, 9), (37, 17)):
    lv.put(x, y, "F")
lv.put(15, 12, "k").put(16, 14, "b").put(13, 4, "b").put(19, 23, "k").put(22, 24, "b").put(22, 13, "t")
lv.put(35, 13, "S").put(33, 11, "a").put(33, 15, "t")
build("hollow_2", lv, "The ringers' hall", "hollow",
      warps={(2, 13): ("hollow_1", "stairs_top"), (45, 13): ("hollow_3", "arrival")},
      locks=[(41, 13, KEY)],
      chests=[("oathkeeper", "A long chest, and in it a long sword, wrapped in a ringer's robe. Not a spot of rust on it."),
              ("smelling_salts", "The Tidecallers' stores. Sabeth's people were ready for a long wait.")],
      notes=["hallow_note_halves", "hallow_note_riddle", "hallow_note_last"],
      stones=[("name_stone", 39, 7, "hallow_names_3")],
      bells=[(10, 9, "night"), (15, 18, "salt"), (18, 14, "hearth"), (20, 9, "tide"), (25, 18, "dawn")],
      peals=[(27, 12, "night,tide,hearth,salt,dawn,night", "door_2"), (22, 7, "salt,hearth,dawn,salt", "door_1")],
      echoes=[(14, 2, 1, "first"), (18, 25, 1, "second")],
      spawns={"arrival": (3, 13, "right"), "hall_door": (44, 13, "left")})

# --- The king's hall ----------------------------------------------------------------
# The great ward, and Aurren asleep on the stair before it. Rung the
# lullaby, his guard lies down: the knight before him, and another who
# would rise with him; Sabeth has seen to it that he won't.
lv = Level(32, 28)
lv.fill(13, 22, 18, 26).put(13, 25, "<").put(18, 23, "X").fill(15, 19, 16, 21)
lv.fill(4, 5, 27, 18).put(15, 5, "R")
for x, y in ((8, 7), (23, 7), (8, 12), (23, 12), (12, 16), (19, 16)):
    lv.put(x, y, "F")
lv.put(15, 8, "A").put(17, 6, "k").put(11, 9, "k").put(26, 17, "K").put(5, 17, "N")
GUARD = "king_lullaby"
build("hollow_3", lv, "The king's hall", "hollow",
      warps={(13, 25): ("hollow_2", "hall_door"), (18, 23): ("hollow_isle", "stair_door")},
      chests=[("herb_tonic", "Offerings, six hundred years of them. The Tidecallers' are on top: bread, salt, and a bottle of tonic.")],
      notes=["hallow_note_king"], ward="hallow_ward", glow="hollow_freed",
      hides={(15, 8): "!king_woken", (17, 6): GUARD, (11, 9): GUARD + ",!king_woken"},
      npcs=[("aurren", 15, 8, "aurren", "aurren", "down", "king_woken"),
            ("aurren_beaten", 15, 8, "aurren_beaten", "aurren", "down", f"!{KING},isle_end"),
            ("aurren_sleeping", 15, 8, "aurren_sleeping", "aurren", "down", "!hollow_slept")],
      bells=[(5, 8, "dawn"), (5, 13, "tide"), (12, 18, "hearth"), (26, 13, "salt"), (26, 8, "night")],
      peals=[(14, 19, "dawn,tide,hearth,salt,night", "",
              {"flag": GUARD, "text": "Night, last and lowest. It goes out over the black floor and doesn't come back. The knight by the ward sets his shield against the wall, and is gone. Under the floor, something else lies down again."})],
      spawns={"arrival": (14, 25, "right"), "stair": (17, 23, "left")})
