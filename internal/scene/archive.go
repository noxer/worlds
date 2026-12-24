package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/world"
)

// The drowned archive under Draymoor (the pale pearl's chapter): every
// generated city has an old archive near its centre (infra's third role),
// shut; Draymoor's opens with Maren's key, and leads down three hand-made
// levels (archive_1..3) to the broken sea-ward, which the tide-pearl mends.

const archiveMap world.MapID = "archive_1"

const (
	archiveCity  = "Draymoor"
	archiveKey   = "archive_key"
	archiveOpen  = "archive_open"
	wardMended   = "ward_mended"
	tidePearl    = "pale_pearl"
	wardBossName = "archive_3_warden_1"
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
	e.enterFrom(door, sp, 0)
}

// ward is a sea-ward: a 2x2 ring of stone, cracked and dark until its
// heart, a tide-pearl, is put back. It is an object "ward" on its map; its
// properties say how it goes (the archive's has none: archiveWard).
type ward struct {
	pos   world.Pos
	flag  string // the story flag of its mending
	heart string // the item it takes
	boss  string // the enemy that has to be beaten first
	glow  bool   // only to look at (a sign speaks for it): whole until its flag is set
	seen  string // a flag set once the party has looked at it without its heart ("": none)

	// What touching it says: mended, guarded by its boss, without its heart,
	// and as it is mended.
	mended, guarded, broken, mending string
}

// archiveWard is the ward under Draymoor.
var archiveWard = ward{
	flag: wardMended, heart: tidePearl, boss: wardBossName,
	mended:  "The sea-ward hums softly, the pearl bright at its heart.",
	guarded: "The warden won't let you near.",
	broken:  "A ring of carved stone, cracked through. Its heart is an empty hollow, the size of a pearl.",
	mending: "You set the pale pearl into the hollow. The crack in the stone closes like a healing wound, and the ward begins to glow. Far above, the sea draws back.",
}

// addWard reads a ward object.
func (e *Explore) addWard(o world.Object) error {
	w := archiveWard
	if o.Props.String("flag") != "" {
		w = ward{}
		for name, to := range map[string]*string{"flag": &w.flag, "heart": &w.heart, "boss": &w.boss, "seen": &w.seen,
			"mended": &w.mended, "guarded": &w.guarded, "broken": &w.broken, "mending": &w.mending} {
			if *to = o.Props.String(name); *to == "" {
				return fmt.Errorf("%v: ward %q has no %q", o.Pos, o.Name, name)
			}
		}
		if _, ok := e.items[w.heart]; !ok && e.items != nil {
			return fmt.Errorf("%v: ward %q: unknown item %q", o.Pos, o.Name, w.heart)
		}
	}
	w.pos = o.Pos
	e.wards = append(e.wards, &w)
	return nil
}

// wardAt returns the sea-ward on tile p, if any.
func (e *Explore) wardAt(p world.Pos) *ward {
	for _, w := range e.wards {
		if !w.glow && p.Map == w.pos.Map && p.X >= w.pos.X && p.X < w.pos.X+2 && p.Y >= w.pos.Y && p.Y < w.pos.Y+2 {
			return w
		}
	}
	return nil
}

// lookWards sets the wards' tiles as the story has them: cracked and dark,
// or mended.
func (e *Explore) lookWards() {
	for _, w := range e.wards {
		look := e.tiles.ward[boolInt(e.story.Flag(w.flag) != w.glow)]
		for k, o := range [][2]int64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			e.w.SetTile(world.Pos{Map: w.pos.Map, X: w.pos.X + o[0], Y: w.pos.Y + o[1]}, world.LayerDeco, look[k])
		}
	}
}

// touchWard: the party at a sea-ward. With its boss beaten and its heart in
// hand, it is mended: water and fog that wait for that go.
func (e *Explore) touchWard(w *ward) {
	boss := e.npcByName(w.boss)
	switch {
	case e.story.Flag(w.flag):
		e.say(w.mended)
	case boss != nil && !boss.defeated:
		e.sfx("refuse")
		e.say(w.guarded)
	case e.story.Count(w.heart) == 0:
		if w.seen != "" {
			e.story.SetFlag(w.seen, true)
		}
		e.sfx("refuse")
		e.say(w.broken)
	default:
		e.story.Take(w.heart, 1)
		e.story.SetFlag(w.flag, true)
		e.lookWards()
		e.restoreWater()
		e.settleFog()
		e.sfx("unlock")
		e.say(w.mending)
	}
}
