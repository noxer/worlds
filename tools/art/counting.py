"""Writes the counting house, the dungeon after the story's end:
    python3 tools/art/counting.py assets/maps/detail
writes counting_1.tmj (the front office), counting_2.tmj (the tide books) and
counting_3.tmj (the strongroom). Ordinary Tiled maps afterwards. The plans'
characters are in coast.py; the creatures:
  y tallyman   g bailiff   Q the Reckoner
It has every kind of puzzle of the coast at once: fog and lamps (two flames
are enough, and everyone has two since Kelmouth), a lighthouse's beam, bells
and their echoes, and water that goes when the right tune is rung. scene's
TestFogSolvable and TestBellsSolvable check them."""
from coast import Level, build

CLOSED = "count_closed"   # the flag that ends it: the fog goes for good

# --- The front office ---------------------------------------------------------------
# The way in, with a hearth. A hall in the fog; the tune of the door in its
# north wall is kept by a shell in the waiting room, east. The west door
# has no shell, only a rule on the wall: the riddle.
lv = Level(40, 26)
lv.fill(2, 17, 8, 22).put(5, 23, "O").put(7, 15, "X").put(7, 16, "_").put(2, 18, "H").fill(9, 19, 10, 20)
lv.fill(11, 12, 24, 22)
lv.put(17, 11, "d").fill(13, 4, 22, 10).put(21, 5, ">")
lv.fill(25, 17, 26, 18).fill(27, 13, 35, 21)
lv.put(12, 11, "d").fill(6, 5, 11, 10).put(12, 10, "_")
lv.put(7, 6, "K").put(34, 20, "K").put(34, 14, "N").put(3, 21, "N")
for x, y in ((13, 20), (23, 13), (23, 21), (28, 20), (21, 9)):
    lv.put(x, y, "F")
lv.fill(13, 4, 16, 4, "L").fill(13, 8, 15, 8, "L").fill(28, 13, 30, 13, "L").fill(8, 5, 11, 5, "L")
lv.put(15, 20, "y").put(17, 19, "g").put(30, 16, "y").put(31, 18, "g").put(16, 6, "g").put(18, 5, "y").put(8, 8, "g")
build("counting_1", lv, "The counting house", "archive",
      warps={(21, 5): ("counting_2", "arrival"), (7, 15): ("counting_3", "back")},
      locks=[(7, 16, "back_key")],
      chests=[("bailiffs_plate", "A suit of iron on a stand, sealed and never served. You break the seal. Nothing happens. You had half expected something."),
              ("cordial", "The waiting room's cupboard: one bottle, put by for a visitor who was expected in the spring, four hundred years ago.")],
      notes=["counting_note_riddle", "counting_note_rules"],
      fogs=[(11, 12, 24, 22, CLOSED), (25, 17, 26, 18, CLOSED), (27, 13, 35, 21, CLOSED)],
      lamps=[(10, 19, 5), (14, 16, 5), (19, 16, 5), (24, 19, 5), (29, 17, 6.2)],
      bells=[(18, 20, "dawn"), (12, 14, "tide"), (21, 13, "night"), (27, 16, "hearth")],
      peals=[(18, 11, "tide,dawn,night,dawn", "door_1"), (13, 11, "dawn,tide,hearth,night", "door_2")],
      echoes=[(31, 12, 1, "back")],
      spawns={"entrance": (5, 21, "up"), "back": (7, 17, "down"), "stairs_top": (20, 5, "left")})

# --- The tide books -----------------------------------------------------------------
# A lighthouse's light in the hall sends its beam to a mirror; down, a
# second mirror sends it to the light-stone of the door to the gallery. The
# gallery is flooded until the tune that calls the ebb is rung: half of it
# is told in the south room, half at the water's edge.
lv = Level(46, 28)
lv.fill(2, 11, 7, 16).put(2, 13, "<").put(2, 15, "H").fill(8, 13, 9, 14)
lv.fill(10, 6, 25, 20)
lv.fill(18, 21, 21, 22).fill(16, 23, 30, 25).put(31, 24, "E")
lv.fill(14, 2, 24, 4).fill(19, 5, 21, 5)
lv.put(26, 9, "d").fill(27, 6, 31, 15).fill(32, 6, 37, 15, "w").fill(38, 6, 42, 15).put(41, 8, ">")
lv.put(15, 3, "K").put(39, 14, "K").put(28, 7, "N")
for x, y in ((24, 19), (24, 7), (17, 25), (42, 15)):
    lv.put(x, y, "F")
lv.fill(11, 6, 15, 6, "L").fill(11, 9, 14, 9, "L").fill(11, 19, 14, 19, "L").fill(23, 16, 25, 16, "L").fill(38, 6, 40, 6, "L")
lv.put(13, 14, "y").put(16, 17, "g").put(29, 25, "y").put(28, 24, "g").put(17, 2, "g").put(30, 12, "g").put(29, 14, "y").put(40, 11, "y")
build("counting_2", lv, "The tide books", "archive",
      warps={(2, 13): ("counting_1", "stairs_top"), (41, 8): ("counting_3", "arrival")},
      chests=[("last_word", "A long case, and in it the last thing the archivists meant to say. They never found the nerve to come down and say it."),
              ("herb_tonic", "A clerk's lunch box. The bread is stone. The tonic isn't.")],
      notes=["counting_note_ebb"],
      fogs=[(10, 0, 25, 20, CLOSED), (18, 21, 21, 22, CLOSED), (16, 23, 31, 25, CLOSED)],
      lamps=[(18, 4, 5), (21, 11, 5), (18, 24, 4.5)],
      beacons=[(10, 13, "up")],
      mirrors=[(20, 13, True), (20, 24, True)],
      basins=[(32, 6, 37, 15, "count_ebb")],
      bells=[(7, 11, "dawn"), (22, 2, "salt"), (28, 23, "tide"), (31, 14, "night")],
      peals=[(29, 5, "night,salt,tide,dawn,tide", "",
              {"flag": "count_ebb", "text": "Tide, once more. Somewhere below, a bolt is drawn. The water in the gallery turns round on itself, like a dog lying down, and goes."})],
      echoes=[(25, 22, 1, "first"), (30, 5, 1, "second")],
      eyes=["door_1"],
      spawns={"arrival": (3, 13, "right"), "stairs_top": (41, 9, "down")})

# --- The strongroom -----------------------------------------------------------------
# The Reckoner at the desk with the book. It talks first; then it is an
# enemy, with a clerk of its own. Behind it, the back stair.
lv = Level(32, 26)
lv.fill(12, 21, 19, 24).put(12, 23, "<").fill(15, 18, 16, 20)
lv.fill(4, 5, 27, 17).put(22, 3, "X").put(22, 4, "_")
for y in (7, 10, 13):   # the shelves, in rows on both sides of the desk
    lv.fill(6, y, 9, y, "L").fill(22, y, 25, y, "L")
lv.fill(11, 5, 13, 5, "L").fill(17, 5, 19, 5, "L").put(10, 15, "F").put(21, 16, "F")
lv.put(15, 6, "N").put(15, 8, "Q").put(18, 8, "y").put(12, 14, "g").put(20, 13, "y").put(26, 6, "K").put(5, 16, "N")
build("counting_3", lv, "The strongroom", "hollow",
      warps={(12, 23): ("counting_2", "stairs_top"), (22, 3): ("counting_1", "back")},
      locks=[(22, 4, "back_key")],
      chests=[("smelling_salts", "The petty cash. It has been counted so often that the coins are smooth. Beside them, a bottle of salts for the faint of heart.")],
      notes=["counting_book", "counting_note_clerk"],
      hides={(15, 8): "!count_called", (18, 8): "!count_called"},
      npcs=[("reckoner", 15, 8, "reckoner", "reckoner", "down", "count_called")],
      spawns={"arrival": (13, 23, "right"), "back": (22, 5, "down")})
