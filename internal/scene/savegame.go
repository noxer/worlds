package scene

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"time"

	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Saving and loading the game (see package save). A save holds the clock,
// the party and where it stands, and the places visited; everything else
// follows from the world's seed and the clock (NPCs, trains, the crowd).

// ErrCantSave is returned by Snapshot when the game can't be saved now.
var ErrCantSave = errors.New("you can't save while travelling")

// Snapshot returns the game as a save.
func (e *Explore) Snapshot() (save.State, error) {
	if e.ride != nil || e.fade != 0 || e.warp != nil {
		return save.State{}, ErrCantSave
	}
	l := e.party.Leader()
	st := save.State{
		Seed: e.w.Seed, Saved: time.Now().UTC().Truncate(time.Second), Place: e.placeName(),
		Ticks: e.clock.Ticks(),
		Map:   string(l.Pos.Map.Template), Instance: l.Pos.Map.Instance, X: l.Pos.X, Y: l.Pos.Y,
		Facing: int(l.Facing), Riding: e.riding,
	}
	for _, m := range e.party.Members {
		st.Party = append(st.Party, m.Name)
	}
	st.Flags, st.Items = e.story.Flags(), e.story.Items()
	st.Blocks = e.puzzleBlocks()
	st.Wounds = maps.Clone(e.wounds)
	st.XP = maps.Clone(e.xp)
	st.Gear = cloneGear(e.gear)
	st.Inn = string(e.inn)
	st.InnInstance = e.innInst
	if len(e.jobs) > 0 {
		if data, err := json.Marshal(e.jobs); err == nil {
			st.Jobs = data
		}
	}
	for id := range e.jobsDone {
		st.JobsDone = append(st.JobsDone, id)
	}
	sort.Strings(st.JobsDone)
	if e.hasInnBack {
		st.InnBack = &[2]int64{e.innBack.X, e.innBack.Y}
	}
	if e.hasBack {
		st.Back = &[2]int64{e.back.X, e.back.Y}
	}
	st.Wild = e.wildSave()
	st.Roads = maps.Clone(e.roadDone)
	ids := make([]infra.ID, 0, len(e.visited))
	for id := range e.visited {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b infra.ID) int { return cmpID(a, b) })
	for _, id := range ids {
		st.Visited = append(st.Visited, [3]int64{int64(id.Tier), id.CX, id.CY})
	}
	return st, nil
}

func cmpID(a, b infra.ID) int {
	switch {
	case a.Tier != b.Tier:
		return int(a.Tier) - int(b.Tier)
	case a.CX != b.CX:
		if a.CX < b.CX {
			return -1
		}
		return 1
	case a.CY < b.CY:
		return -1
	case a.CY > b.CY:
		return 1
	}
	return 0
}

// Restore puts the game into the state of a save: the clock is set at
// once, the party fades over to where it was saved.
func (e *Explore) Restore(st save.State) error {
	if st.Seed != e.w.Seed {
		return fmt.Errorf("that save belongs to another world (seed %d)", st.Seed)
	}
	pos := world.Pos{Map: world.MapRef{Template: world.MapID(st.Map), Instance: st.Instance}, X: st.X, Y: st.Y}
	if st.Map == "" {
		pos.Map = world.Main
	}
	p, ok := e.w.Normalize(pos)
	if !ok {
		return fmt.Errorf("the save's place %v is not in this world", pos)
	}
	if st.Facing < 0 || st.Facing > 3 {
		return fmt.Errorf("bad facing %d", st.Facing)
	}
	e.restoreRecruits(st.Party)
	// The party in the saved order (members not in the save keep their
	// place behind).
	order := map[string]int{}
	for k, n := range st.Party {
		order[n] = k
	}
	slices.SortStableFunc(e.party.Members, func(a, b *entity.Actor) int { return rank(order, a.Name) - rank(order, b.Name) })
	e.clock = sim.ClockAt(st.Ticks)
	clear(e.visited)
	if e.infra != nil {
		for _, v := range st.Visited {
			if s, ok := e.infra.Get(infra.ID{Tier: infra.Tier(v[0]), CX: v[1], CY: v[2]}); ok {
				e.visited[s.ID] = s
			}
		}
	}
	e.story.Restore(st.Flags, st.Items)
	e.applyDefeated()
	e.restoreWater()
	e.lookWards()
	e.restoreFog()
	e.restorePuzzles(st.Blocks)
	e.wounds = maps.Clone(st.Wounds)
	e.xp = maps.Clone(st.XP)
	e.gear = cloneGear(st.Gear)
	e.inn = world.MapID(st.Inn)
	e.innInst = st.InnInstance
	e.jobs, e.jobsDone = nil, nil
	if len(st.Jobs) > 0 {
		if err := json.Unmarshal(st.Jobs, &e.jobs); err != nil {
			return fmt.Errorf("the save's jobs: %w", err)
		}
	}
	for _, id := range st.JobsDone {
		if e.jobsDone == nil {
			e.jobsDone = map[string]bool{}
		}
		e.jobsDone[id] = true
	}
	e.hasInnBack, e.hasBack = st.InnBack != nil, st.Back != nil
	if st.InnBack != nil {
		e.innBack = world.Pos{Map: world.Main, X: st.InnBack[0], Y: st.InnBack[1]}
	}
	if st.Back != nil {
		e.back = world.Pos{Map: world.Main, X: st.Back[0], Y: st.Back[1]}
	}
	e.wildBeaten = maps.Clone(st.Wild)
	e.roadDone = maps.Clone(st.Roads)
	// The wild groups, keepers and locals are placed afresh.
	e.removeNPCs(func(n *NPC) bool { return n.wild != "" || n.keeper || n.local })
	e.restorePickups()
	e.resetTransient()
	e.restoreRiding = st.Riding
	e.warpTo(p, world.Dir(st.Facing), true)
	return nil
}

// resetTransient forgets what belongs to the moment rather than to the
// game (a ride, a walk, a fight about to start, banners, the fight's
// camera), before loading a game.
func (e *Explore) resetTransient() {
	e.moment = moment{}
	e.ride, e.lastTaxi, e.nearLines, e.ranks = nil, nil, nil, nil
	e.path = nil
	e.camLock, e.camTop, e.camBottom = nil, 0, 0
	e.cave, e.caveRef = nil, world.MapRef{}
}

func rank(order map[string]int, name string) int {
	if k, ok := order[name]; ok {
		return k
	}
	return len(order)
}

// placeName says where the party is, for the list of saves.
func (e *Explore) placeName() string {
	l := e.party.Leader()
	if !l.Pos.Map.IsMain() {
		if t := e.w.TemplateProps(l.Pos.Map.Template).String("title"); t != "" {
			return t
		}
		l = &entity.Actor{Pos: e.partyOnMain()} // a house or a vehicle: where it is
	}
	if e.infra != nil {
		best := int64(-1)
		name := ""
		for _, s := range e.infra.Near(l.Pos.X, l.Pos.Y, 3000, infra.Village) {
			if d := e.dist2(l.Pos, mainPos(s.X, s.Y)); best < 0 || d < best {
				best, name = d, e.infra.Name(s)
			}
		}
		switch {
		case best < 0:
			return "the wilds"
		case best <= 600*600:
			return name
		default:
			return "near " + name
		}
	}
	return "the world"
}

func cloneGear(g map[string]map[string]string) map[string]map[string]string {
	if g == nil {
		return nil
	}
	out := make(map[string]map[string]string, len(g))
	for k, v := range g {
		out[k] = maps.Clone(v)
	}
	return out
}
