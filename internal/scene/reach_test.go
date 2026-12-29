package scene

import (
	"encoding/json"
	"io/fs"
	"maps"
	"path"
	"strings"
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// TestWalkThePaths: Marbridge and Greyfell can be walked to from
// Brookhaven, along the paths the map of the world shows: a way on foot is
// never more than a few steps from the line drawn.
func TestWalkThePaths(t *testing.T) {
	h, in := newCrowdHarness(t)
	e, p := h.e, h.leader().Pos
	at := map[string]infra.Settlement{}
	for _, s := range in.Near(p.X, p.Y, 4000, infra.Village) {
		at[in.Name(s)] = s
	}
	home := at["Brookhaven"]
	for _, name := range []string{"Marbridge", "Greyfell"} {
		var way *infra.Way
		for _, ed := range in.Edges(infra.Path, home) {
			if ed.A.ID == at[name].ID || ed.B.ID == at[name].ID {
				way = in.WayOf(ed)
			}
		}
		if way == nil {
			t.Errorf("no path from Brookhaven to %s", name)
			continue
		}
		// The tiles near the line, and round both ends.
		near := map[world.Pos]bool{}
		mark := func(x, y, r int64) {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					near[mainPos(geom.Mod(x+dx, h.w.W), geom.Mod(y+dy, h.w.H))] = true
				}
			}
		}
		for i := 1; i < len(way.Pts); i++ {
			a, b := way.Pts[i-1], way.Pts[i]
			n := max(geom.Abs(b[0]-a[0]), geom.Abs(b[1]-a[1]))/48 + 1
			for k := range n + 1 {
				mark(way.OX+geom.FloorDiv(a[0]+(b[0]-a[0])*k/n, 16), way.OY+geom.FloorDiv(a[1]+(b[1]-a[1])*k/n, 16), 6)
			}
		}
		mark(home.X, home.Y, home.Radius+8)
		mark(at[name].X, at[name].Y, 12)
		seen := map[world.Pos]bool{p: true}
		there := false
		for queue := []world.Pos{p}; len(queue) > 0 && !there; queue = queue[1:] {
			for d := range world.Dir(4) {
				q, ok := h.w.Neighbor(queue[0], d)
				if !ok || seen[q] || !near[q] || !e.walkable(q) {
					continue
				}
				seen[q] = true
				queue = append(queue, q)
				dx, dy := geom.WrapDelta(q.X, at[name].X, h.w.W), geom.WrapDelta(q.Y, at[name].Y, h.w.H)
				there = there || max(geom.Abs(dx), geom.Abs(dy)) <= 10
			}
		}
		if !there {
			t.Errorf("the path to %s can't be walked (%d tiles reached)", name, len(seen))
		}
	}
}

// TestEveryPlaceHasAWayIn: starting in the open world, doors, stairs and the
// people who take the party somewhere lead to every hand-made place.
func TestEveryPlaceHasAWayIn(t *testing.T) {
	h := newBattleHarness(t)
	type object struct {
		Type, Name string
		Properties []struct {
			Name  string
			Value any
		}
	}
	type layer struct {
		Objects []object
		Layers  []layer
	}
	leads := map[string][]string{} // map -> where one gets to from it
	talk := func(from, id string) {
		d := h.e.dialogs[id]
		if d == nil {
			return
		}
		for _, n := range d.Nodes {
			dos := []string{}
			for _, c := range n.Choices {
				dos = append(dos, c.Do)
			}
			for _, do := range dos {
				if f := strings.Fields(do); len(f) > 1 && f[0] == "go" {
					leads[from] = append(leads[from], f[1])
				}
			}
		}
	}
	read := func(from, file string) {
		var m layer
		data, err := fs.ReadFile(assets.FS, file)
		if err == nil {
			err = json.Unmarshal(data, &m)
		}
		if err != nil {
			t.Fatal(file, err)
		}
		var walk func(l layer)
		walk = func(l layer) {
			for _, o := range l.Objects {
				for _, p := range o.Properties {
					switch v, _ := p.Value.(string); p.Name {
					case "to_map":
						leads[from] = append(leads[from], v)
					case "dialog":
						talk(from, v)
					}
				}
			}
			for _, k := range l.Layers {
				walk(k)
			}
		}
		walk(m)
	}
	patches, _ := fs.Glob(assets.FS, "maps/patches/*.tmj")
	for _, f := range patches {
		read("main", f)
	}
	for _, v := range h.e.villages.Visitors {
		talk("main", v.Dialog)
	}
	all := map[string]bool{}
	details, _ := fs.Glob(assets.FS, "maps/detail/*.tmj")
	for _, f := range details {
		id := strings.TrimSuffix(path.Base(f), ".tmj")
		read(id, f)
		if h.w.TemplateProps(world.MapID(id)).String("title") != "" && !h.w.TemplateProps(world.MapID(id)).Bool("generated") {
			all[id] = true
		}
	}
	// Into the archive by its building in Draymoor (TestArchiveDirections).
	leads["main"] = append(leads["main"], "archive_1")
	// Down the old stair in the ruin south of Glenminster (TestCounting).
	leads["main"] = append(leads["main"], string(countingMap))
	reached := map[string]bool{"main": true}
	for queue := []string{"main"}; len(queue) > 0; queue = queue[1:] {
		for _, to := range leads[queue[0]] {
			if !reached[to] {
				reached[to] = true
				queue = append(queue, to)
			}
		}
	}
	for id := range maps.Keys(all) {
		if !reached[id] {
			t.Errorf("nothing leads to %s", id)
		}
	}
	if len(all) < 15 {
		t.Errorf("only %d places looked at", len(all))
	}
}
