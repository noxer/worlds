package scene

import (
	"github.com/noxer/worlds/internal/world"
)

// The drowned archive under Draymoor (the pale pearl's chapter): every
// generated city has an old archive near its centre (infra's third role),
// shut; Draymoor's opens with Maren's key, and leads down three hand-made
// levels (archive_1..3) to the broken sea-ward, which the tide-pearl mends.

const (
	archiveMap   world.MapID = "archive_1"
	archiveCity              = "Draymoor"
	archiveKey               = "archive_key"
	archiveOpen              = "archive_open"
	wardMended               = "ward_mended"
	tidePearl                = "pale_pearl"
	wardBossName             = "archive_3_warden_1"
)

// enterArchive goes in at a city archive's door: Draymoor's, once opened
// with its key; the others are shut.
func (e *Explore) enterArchive(door world.Pos) {
	s, ok := e.villageAt(door)
	if !ok || e.infra.Name(s.S) != archiveCity {
		e.say("The city archive. Shut, and has been for years.")
		return
	}
	if !e.story.Flag(archiveOpen) {
		if e.story.Count(archiveKey) == 0 {
			e.sfx("refuse")
			e.say("Draymoor's old archive. The door is locked, the lock old and heavy. Someone in the city must have the key.")
			return
		}
		e.story.SetFlag(archiveOpen, true)
		e.sfx("unlock")
	}
	sp, ok := e.w.Spawn(archiveMap, "entrance")
	if !ok {
		return
	}
	step, _ := e.w.Neighbor(door, world.Down)
	e.back, e.hasBack = step, true
	e.warp = &world.Warp{To: sp.Pos, Facing: sp.Facing, HasFacing: sp.HasFacing}
	e.sfx("door")
	e.fade = fadeTicks
}

// isWard reports whether p is a tile of the sea-ward.
func (e *Explore) isWard(p world.Pos) bool {
	w := e.ward
	return e.hasWard && p.Map == w.Pos.Map && p.X >= w.Pos.X && p.X < w.Pos.X+max(1, w.W) &&
		p.Y >= w.Pos.Y && p.Y < w.Pos.Y+max(1, w.H)
}

// wardLook sets the ward's tiles: cracked and dark, or mended.
func (e *Explore) wardLook(mended bool) {
	if !e.hasWard {
		return
	}
	ts := e.w.Tilesets()
	name := map[bool]string{false: "ward broken", true: "ward mended"}[mended]
	top, err := ts.Named("worlds", name)
	if err != nil {
		return
	}
	for k, o := range [][2]int64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		t, err := ts.Tile("worlds", top.Index()+[]int{0, 1, 16, 17}[k])
		if err != nil {
			return
		}
		e.w.SetTile(world.Pos{Map: e.ward.Pos.Map, X: e.ward.Pos.X + o[0], Y: e.ward.Pos.Y + o[1]}, world.LayerDeco, t)
	}
}

// touchWard: the party at the sea-ward. With the warden beaten and the
// tide-pearl, it is mended.
func (e *Explore) touchWard() {
	switch {
	case e.story.Flag(wardMended):
		e.say("The sea-ward hums softly, the pearl bright at its heart.")
	case e.npcByName(wardBossName) != nil && !e.npcByName(wardBossName).defeated:
		e.sfx("refuse")
		e.say("The warden won't let you near.")
	case e.story.Count(tidePearl) == 0:
		e.sfx("refuse")
		e.say("A ring of carved stone, cracked through. Its heart is an empty hollow, the size of a pearl.")
	default:
		e.story.Take(tidePearl, 1)
		e.story.SetFlag(wardMended, true)
		e.wardLook(true)
		e.sfx("unlock")
		e.say("You set the pale pearl into the hollow. The crack in the stone closes like a healing wound, and the ward begins to glow. Far above, the sea draws back.")
	}
}

// npcByName returns the NPC called name, if any.
func (e *Explore) npcByName(name string) *NPC {
	for _, n := range e.npcs {
		if n.Name == name {
			return n
		}
	}
	return nil
}
