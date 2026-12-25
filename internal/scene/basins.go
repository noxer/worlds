package scene

import (
	"fmt"
	"sort"
	"strings"

	"github.com/noxer/worlds/internal/world"
)

// Water levels, for flooded places (the drowned archive):
//
//   - "basin": a rectangle of a map whose water rises and falls. The map
//     draws it at low water, with tiles of the sets in floodSets (edges.go):
//     walkways, and pits (solid). At high water, the walkways are under deep
//     water (not even swum across) and the pits fill to shallow water (swum
//     across). Everything else in it, above the waterline, stays as it is.
//     Basins start at high water. One with "until" drains for good once that
//     story flag is set.
//   - "sluice": a wheel; confirm while facing it to turn it, letting its
//     basin (the property "basin") down or up again.
//
// Crates can't be pushed into water, and stay where they are when the
// water comes; a plate under a crate stays pressed under water. Members of
// the party who would be left in deep water, or in a pit as it drains,
// gather round whoever turned the wheel. A basin let down is the story
// flag "drained.<map>/<name>".

// basin is a rectangle whose water rises and falls.
type basin struct {
	key     string
	walks   []world.Pos              // walkways: dry at low water, deep at high
	pits    []world.Pos              // pits: solid at low water, shallow at high
	low     map[world.Pos]world.Tile // its tiles at low water
	high    map[world.Pos]world.Tile // and at high water
	tidal   bool                     // the sea's: follows the tides (see tides.go)
	until   string                   // the story flag that lets it down for good ("": none)
	drained bool
}

// sluice is the wheel of a basin.
type sluice struct {
	key   string
	pos   world.Pos
	basin *basin
	name  string // the basin's key, until wired
}

// addWater reads a basin or a sluice object; false if o is neither.
func (e *Explore) addWater(o world.Object) (bool, error) {
	if o.Type != "basin" && o.Type != "sluice" && o.Type != "tide" {
		return false, nil
	}
	if o.Name == "" {
		return true, fmt.Errorf("%v: a %s has no name", o.Pos, o.Type)
	}
	prefix := string(o.Pos.Map.Template) + "/"
	if o.Type == "sluice" {
		b := strings.TrimSpace(o.Props.String("basin"))
		if b == "" {
			return true, fmt.Errorf("%v: sluice %q has no basin", o.Pos, o.Name)
		}
		e.sluices = append(e.sluices, &sluice{key: prefix + o.Name, pos: o.Pos, name: prefix + b})
		e.w.SetBlocked(o.Pos, true)
		return true, nil
	}
	floods, err := e.floodTiles()
	if err != nil {
		return true, fmt.Errorf("%v: basin %q: %w", o.Pos, o.Name, err)
	}
	b := &basin{key: prefix + o.Name, tidal: o.Type == "tide", until: o.Props.String("until"),
		low: map[world.Pos]world.Tile{}, high: map[world.Pos]world.Tile{}}
	for y := o.Pos.Y; y < o.Pos.Y+max(1, o.H); y++ {
		for x := o.Pos.X; x < o.Pos.X+max(1, o.W); x++ {
			p := world.Pos{Map: o.Pos.Map, X: x, Y: y}
			t := e.w.Tile(p, world.LayerGround)
			set, ok := floods.set[t]
			if !ok {
				continue
			}
			b.low[p] = t
			if e.w.Tilesets().Terrain(floods.high[set][0]) == world.Shallow {
				b.pits = append(b.pits, p)
			} else {
				b.walks = append(b.walks, p)
			}
		}
	}
	if len(b.walks)+len(b.pits) == 0 {
		return true, fmt.Errorf("%v: basin %q holds no ground that floods", o.Pos, o.Name)
	}
	if e.basins == nil {
		e.basins = map[string]*basin{}
	}
	if _, dup := e.basins[b.key]; dup {
		return true, fmt.Errorf("%v: two basins are called %q", o.Pos, o.Name)
	}
	e.basins[b.key] = b
	return true, nil
}

// wireWater connects the sluices to their basins and floods them all.
func (e *Explore) wireWater() error {
	for _, s := range e.sluices {
		b, ok := e.basins[s.name]
		if !ok {
			return fmt.Errorf("%s: no basin %q on its map", s.key, s.name)
		}
		s.basin = b
	}
	for _, b := range e.basins {
		for p, t := range b.low {
			b.high[p] = e.highWater(p, e.floods.set[t])
		}
	}
	for _, b := range e.basins {
		e.setBasin(b, b.tidal && e.lowTide())
	}
	return nil
}

func drainedFlag(b *basin) string { return "drained." + b.key }

// setBasin lets a basin's water down (drained) or up.
func (e *Explore) setBasin(b *basin, drained bool) {
	b.drained = drained
	tiles := b.high
	if drained {
		tiles = b.low
	}
	for p, t := range tiles {
		e.w.SetTile(p, world.LayerGround, t)
	}
}

// sluiceAt returns the sluice on tile p, if any.
func (e *Explore) sluiceAt(p world.Pos) *sluice {
	for _, s := range e.sluices {
		if s.pos == p {
			return s
		}
	}
	return nil
}

// turnSluice lets the water of a sluice's basin down, or up again.
func (e *Explore) turnSluice(s *sluice) {
	b := s.basin
	drained := !b.drained
	// Whoever would be stranded: in a walkway as it floods, or a pit as
	// it drains.
	stranded := b.walks
	if drained {
		stranded = b.pits
	}
	leader := e.party.Leader()
	gather := false
	for _, p := range stranded {
		if p == leader.Pos {
			e.sfx("refuse")
			e.say("Not from down there: the water would have you.")
			return
		}
		if e.party.Occupies(p) {
			gather = true
		}
		if n := e.npcAt(p); n != nil && n.wild == "" && n.enemy == "" {
			e.sfx("refuse")
			e.say("Someone's down in the basin. Better not.")
			return
		}
	}
	if gather {
		e.party.PlaceAll(leader.Pos, leader.Facing)
	}
	e.setBasin(b, drained)
	e.story.SetFlag(drainedFlag(b), drained)
	e.sfx("lever")
	if drained {
		e.tell("The wheel groans round. Somewhere below, the water drains away.")
	} else {
		e.tell("The wheel turns back. The water comes rushing in.")
	}
}

// restoreWater sets the basins as the story has them (after loading).
func (e *Explore) restoreWater() {
	keys := make([]string, 0, len(e.basins))
	for k := range e.basins {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b := e.basins[k]
		if b.tidal {
			e.setBasin(b, e.lowTide())
			continue
		}
		e.setBasin(b, e.story.Flag(drainedFlag(b)) || b.until != "" && e.story.Flag(b.until))
	}
}

// isWalkway reports whether p is a basin's walkway (dry when let down).
func (e *Explore) isWalkway(p world.Pos) bool {
	for _, b := range e.basins {
		for _, q := range b.walks {
			if q == p {
				return true
			}
		}
	}
	return false
}
