package scene

import (
	"math/rand/v2"
	"strconv"

	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/world"
)

// The crowd: ambient pedestrians in towns, cities and villages. They are
// not simulated away from the party: they turn up out of sight around it,
// as many as the place is busy (infra.Footfall), stroll along sidewalks,
// plazas and lanes, crossing roads at crosswalks, and are gone once the
// party has left them behind. They are NPCs like any other (they block the
// way and can be talked to), with a random line to say.

const (
	crowdEvery  = 20 // ticks between attempts to bring someone in
	crowdNear   = 13 // they turn up at least this far away (off screen)
	crowdFar    = 22 // and at most this far
	crowdGone   = 30 // beyond this, they are gone
	crowdMax    = 16
	crowdSample = 24 // tiles sampled to see how busy it is around the party
	strollTicks = 20 // a stroll is a little slower than walking
)

type crowd struct {
	rng  *rand.Rand
	tick int
	busy int // footfall summed over the sampled tiles
}

func newCrowd() crowd { return crowd{rng: rand.New(rand.NewPCG(0x63726f77, 0x64))} } // "crowd"

// Sprites of city people: RPG Urban characters, 4 directions, standing and
// two walking frames, side frames facing left.
func urbanPerson(k int) entity.Sprite {
	const cols = 27
	at := func(row, col int) int { return row*cols + col }
	r := 3 * (k % 6)
	walk := func(col int) []int { return []int{at(r, col), at(r+1, col), at(r+2, col)} }
	frames := [4][]int{}
	frames[world.Down], frames[world.Left], frames[world.Right], frames[world.Up] = walk(24), walk(23), walk(23), walk(25)
	return entity.Sprite{Sheet: "rpgurban", Index: frames[world.Down][0], Walk: &frames, FacesLeft: true}
}

// Villagers are Tiny Dungeon people, like Brookhaven's.
var villagers = []int{86, 88, 98, 111, 87}

const (
	cityLines    = 8 // dialogs crowd_city_1 ...
	villageLines = 5 // dialogs crowd_village_1 ...
	endingLines  = 5 // dialogs crowd_slept_1 ... and crowd_freed_1 ...
)

// updateCrowd brings people in, moves them, and lets them go.
func (e *Explore) updateCrowd() {
	if e.infra == nil {
		return
	}
	l := e.party.Leader()
	c := &e.crowd
	c.tick++
	// Gone: left behind, or the party is indoors.
	count := 0
	e.removeNPCs(func(n *NPC) bool {
		if !n.ambient {
			return false
		}
		dx, dy, _ := e.w.Delta(l.Pos, n.Pos)
		if !l.Pos.Map.IsMain() || !n.Pos.Map.IsMain() || max(geom.Abs(dx), geom.Abs(dy)) > crowdGone {
			return true
		}
		count++
		return false
	})
	if !l.Pos.Map.IsMain() {
		return
	}
	if c.tick%60 == 1 {
		c.busy = 0
		for range crowdSample {
			x, y := l.Pos.X+int64(c.rng.IntN(41))-20, l.Pos.Y+int64(c.rng.IntN(41))-20
			b, _, _ := e.infra.Footfall(geom.Mod(x, e.w.W), geom.Mod(y, e.w.H))
			c.busy += b
		}
	}
	if c.tick%crowdEvery == 0 && count < min(crowdMax, c.busy/3) {
		e.bringSomeone()
	}
	for _, n := range e.npcs {
		if n.ambient {
			e.stroll(n)
		}
	}
}

// bringSomeone tries a few places out of sight round the party.
func (e *Explore) bringSomeone() {
	l := e.party.Leader()
	c := &e.crowd
	for range 10 {
		d := int64(crowdNear + c.rng.IntN(crowdFar-crowdNear+1))
		var dx, dy int64
		switch c.rng.IntN(4) { // on a square ring at distance d
		case 0:
			dx, dy = d, int64(c.rng.IntN(int(2*d+1)))-d
		case 1:
			dx, dy = -d, int64(c.rng.IntN(int(2*d+1)))-d
		case 2:
			dx, dy = int64(c.rng.IntN(int(2*d+1)))-d, d
		default:
			dx, dy = int64(c.rng.IntN(int(2*d+1)))-d, -d
		}
		p, ok := e.w.Offset(l.Pos, dx, dy)
		if !ok {
			continue
		}
		busy, _, urban := e.infra.Footfall(p.X, p.Y)
		if busy == 0 || c.rng.IntN(4) >= busy || !e.strollable(p) {
			continue
		}
		n := &NPC{active: true, ambient: true}
		if urban {
			n.Sprite = urbanPerson(c.rng.IntN(6))
			n.Dialog = "crowd_city_" + strconv.Itoa(1+c.rng.IntN(cityLines))
		} else {
			n.Sprite = spriteOf(villagers[c.rng.IntN(len(villagers))])
			n.Dialog = "crowd_village_" + strconv.Itoa(1+c.rng.IntN(villageLines))
		}
		// Once the story is over, some have heard how it ended.
		if ending := e.ending(); ending != "" && c.rng.IntN(3) == 0 {
			n.Dialog = "crowd_" + ending + "_" + strconv.Itoa(1+c.rng.IntN(endingLines))
		}
		if e.dialogs[n.Dialog] == nil {
			n.Dialog = ""
		}
		n.Place(p, world.Dirs[c.rng.IntN(4)])
		e.npcs = append(e.npcs, n)
		return
	}
}

// strollable reports whether a pedestrian may step onto p now.
func (e *Explore) strollable(p world.Pos) bool {
	if e.w.Solid(p) || e.w.Terrain(p) != world.Land || e.npcAt(p) != nil || e.party.Reserves(p) {
		return false
	}
	_, walk, _ := e.infra.Footfall(p.X, p.Y)
	return walk
}

// stroll moves a pedestrian: mostly straight on, sometimes turning or
// stopping for a while, never back the way it came unless it must.
func (e *Explore) stroll(n *NPC) {
	n.Update()
	if n.Moving() {
		return
	}
	c := &e.crowd
	if n.wait > 0 {
		n.wait--
		return
	}
	if c.rng.IntN(40) == 0 {
		n.wait = 60 + c.rng.IntN(180) // a pause
		return
	}
	back := map[world.Dir]world.Dir{world.Up: world.Down, world.Down: world.Up, world.Left: world.Right, world.Right: world.Left}[n.Facing]
	try := []world.Dir{n.Facing}
	if c.rng.IntN(5) == 0 {
		try = nil // turn here
	}
	for _, k := range c.rng.Perm(4) {
		if d := world.Dirs[k]; d != n.Facing && d != back {
			try = append(try, d)
		}
	}
	try = append(try, n.Facing, back)
	for _, d := range try {
		if q, ok := e.w.Neighbor(n.Pos, d); ok && e.strollable(q) {
			n.BeginStep(d, q, strollTicks)
			return
		}
	}
	n.wait = 30 // hemmed in: wait
}
