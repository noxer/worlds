package scene

import (
	"slices"
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// lightTheEye sends the tide books' beam to the light-stone.
func (h *harness) lightTheEye() {
	h.t.Helper()
	for _, b := range h.e.beacons {
		if b.pos.Map.Template == "counting_2" {
			b.dir = world.Right
		}
	}
	for _, m := range h.e.mirrors {
		if m.pos.Map.Template == "counting_2" {
			m.slash = false
		}
	}
	h.e.settleFog()
	h.e.updatePuzzles()
	if !h.e.pieceAt(onMap("counting_2", 26, 9), pzDoor).on {
		h.t.Fatal("the light doesn't open the gallery")
	}
}

// startOf is the node a dialog starts at now.
func (h *harness) startOf(d *dialog.Dialog) string {
	for _, s := range d.Starts {
		if h.e.story.All(s.If) {
			return s.Node
		}
	}
	return d.Start
}

// oldStair is the stair among the flagstones south of Glenminster.
func (h *harness) oldStair() world.Pos {
	h.t.Helper()
	at := h.e.home
	for _, p := range h.e.infra.POIsIn(at.X-9000, at.Y-9000, 18_000, 18_000) {
		if i := slices.IndexFunc(p.Marks, func(m infra.Mark) bool { return m.What == "old_stair" }); i >= 0 {
			return mainPos(p.Marks[i].X, p.Marks[i].Y)
		}
	}
	h.t.Fatal("no old stair")
	return world.Pos{}
}

// TestCounting plays what comes after the story, with either ending: Maren's
// tale, the ruin, the three levels, the Reckoner, the book, and Maren again.
func TestCounting(t *testing.T) {
	for ending, said := range map[string]string{"hollow_slept": "asleep", "hollow_freed": "wind"} {
		t.Run(ending, func(t *testing.T) {
			h := newBattleHarness(t)
			h.quiet()
			flag := func(f string) {
				t.Helper()
				h.e.updateQuests()
				if !h.e.story.Flag(f) {
					t.Fatalf("flag %q isn't set", f)
				}
			}
			// The stair is shut to those who haven't heard of it.
			stair := h.oldStair()
			step, _ := h.w.Neighbor(stair, world.Down)
			enter := func() {
				h.e.party.PlaceAll(step, world.Up)
				h.tick(input.Frame{})
				h.walk(input.Up)
			}
			enter()
			if h.e.fade != 0 || h.leader().Pos != step {
				t.Fatal("the old stair is open before its time")
			}
			for _, f := range append(slices.Clone(h.e.presets["hollow"].Flags), "hedda_met", "isle_end", "isle_told", ending) {
				h.e.story.SetFlag(f, true)
			}
			innStep, _ := h.w.Neighbor(h.draymoorDoor(infra.RoleInn), world.Down)
			h.e.party.PlaceAll(innStep, world.Up)
			h.tick(input.Frame{})
			h.walk(input.Up)
			h.runUntil("the inn", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
			h.tick(input.Frame{})
			h.speakWith("maren")
			flag("quest.count")

			enter()
			h.runUntil("the counting house", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "counting_1" })
			flag("quest.count.house")
			h.lightTheEye()
			clearFog(h.e) // see TestFogSolvable
			h.read(onMap("counting_1", 34, 15))
			h.ring("counting_1", "dawn", "tide", "hearth", "night")
			h.ring("counting_1", "tide", "dawn", "night", "dawn")
			h.step("counting_1", 20, 5, input.Right, "counting_2")
			gallery := onMap("counting_2", 34, 10)
			if h.w.Terrain(gallery) == world.Land {
				t.Fatal("the gallery is dry")
			}
			h.ring("counting_2", "night", "salt", "tide", "dawn", "tide")
			if h.w.Terrain(gallery) != world.Land || h.w.Solid(gallery) {
				t.Fatal("the tune doesn't call the ebb")
			}
			h.step("counting_2", 41, 9, input.Up, "counting_3")
			boss := h.npc("counting_3_reckoner_1")
			boss.defeated = false
			h.tick(input.Frame{})
			if boss.active || !h.npcByNameActive("reckoner") {
				t.Fatal("the Reckoner should talk first")
			}
			h.speakTo("reckoner", "Those are", "Close the book")
			if h.top() == Scene(h.e) {
				h.tick(input.Frame{})
			}
			b, ok := h.top().(*Battle)
			if !ok || !slices.Contains(h.enemiesIn(b), boss) {
				t.Fatalf("no fight with the Reckoner: %T", h.top())
			}
			h.stack.scenes = h.stack.scenes[:len(h.stack.scenes)-1]
			h.e.camLock = nil
			h.beat("counting_3_reckoner_1")
			h.e.story.Give("back_key", 1) // its drop
			flag("quest.count.reckoner")
			h.e.party.PlaceAll(onMap("counting_3", 15, 7), world.Up)
			h.speakAt(onMap("counting_3", 15, 6), "Write in it")
			flag("quest.count.book")
			for p := range h.e.fogged {
				if strings.HasPrefix(string(p.Map.Template), "counting") {
					t.Fatal("fog in the counting house after the book is closed")
				}
			}
			h.e.tryLock(h.e.pieceAt(onMap("counting_3", 22, 4), pzLock))
			h.step("counting_3", 22, 4, input.Up, "counting_1")
			h.step("counting_1", 5, 22, input.Down, world.MainMap)
			if dx, dy, _ := h.w.Delta(stair, h.leader().Pos); max(geom.Abs(dx), geom.Abs(dy)) > 1 {
				t.Fatalf("came out %d, %d from the stair", dx, dy)
			}
			coins := h.e.story.Count("coin")
			h.e.party.PlaceAll(innStep, world.Up)
			h.tick(input.Frame{})
			h.walk(input.Up)
			h.runUntil("the inn", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
			h.tick(input.Frame{})
			d := h.e.dialogs["maren"]
			if text := strings.Join(d.Nodes[h.startOf(d)].Lines, " "); !strings.Contains(text, said) {
				t.Errorf("Maren doesn't know the ending: %q", text)
			}
			h.speakWith("maren")
			flag("quest.count.done")
			if got := h.e.story.Count("coin") - coins; got != 500 {
				t.Errorf("%d coins", got)
			}
		})
	}
}

// TestEndingsHeard: people have something else to say after either ending,
// once or for good, and still do their work.
func TestEndingsHeard(t *testing.T) {
	h := newBattleHarness(t)
	n := 0
	for id, d := range h.e.dialogs {
		if d.Nodes["end_slept"] == nil {
			continue
		}
		n++
		start := func(flags ...string) string {
			for _, f := range []string{"hollow_slept", "hollow_freed", "told_" + id} {
				h.e.story.SetFlag(f, slices.Contains(flags, f))
			}
			return h.startOf(d)
		}
		before := start()
		if s, f := start("hollow_slept"), start("hollow_freed"); s != "end_slept" || f != "end_freed" {
			t.Errorf("%s says %s and %s", id, s, f)
		}
		if len(d.Nodes["end_slept"].Effects) > 0 {
			if again := start("hollow_slept", "told_"+id); again != before {
				t.Errorf("%s: %s afterwards, not %s", id, again, before)
			}
		}
	}
	if n < 18 {
		t.Errorf("only %d people have heard", n)
	}
	for _, e := range []string{"slept", "freed"} {
		for k := 1; k <= endingLines; k++ {
			if id := "crowd_" + e + "_" + string(rune('0'+k)); h.e.dialogs[id] == nil {
				t.Errorf("no %s", id)
			}
		}
	}
}

// TestGreatBounties: once the story is over, every board near the start has
// a great bounty, the same for three days; its beast stands there with its
// company, and it isn't offered again once it is done.
func TestGreatBounties(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	great := func(s *place) (job, bool) {
		for _, j := range h.e.jobsOffered(s) {
			if len(j.With) > 0 {
				return j, true
			}
		}
		return job{}, false
	}
	at := h.e.home
	var boards []*place
	for _, s := range h.e.infra.Near(at.X, at.Y, 12_000, infra.Village) {
		if p, ok := h.e.villageAt(mainPos(s.X, s.Y)); ok {
			boards = append(boards, p)
		}
	}
	if len(boards) < 5 {
		t.Fatalf("%d boards", len(boards))
	}
	if _, ok := great(boards[0]); ok {
		t.Fatal("a great bounty before the end")
	}
	h.e.story.SetFlag(storyOver, true)
	kinds, none := map[string]bool{}, 0
	for _, b := range boards {
		if j, ok := great(b); ok {
			kinds[j.Beast] = true
		} else {
			none++
		}
	}
	if none > len(boards)/5 || len(kinds) < 2 {
		t.Errorf("%d of %d boards without a great bounty; kinds %v", none, len(boards), kinds)
	}
	var b *place
	var j job
	for _, b = range boards {
		var ok bool
		if j, ok = great(b); ok {
			break
		}
	}
	h.e.takeJob(j)
	h.e.party.PlaceAll(mainPos(j.TX, geom.Mod(j.TY+14, h.w.H)), world.Up)
	h.e.jobThings()
	var there []string
	for _, n := range h.e.npcs {
		if n.wild == j.Target {
			there = append(there, n.enemy)
			if (n.title == j.BeastName) != (n.enemy == j.Beast) {
				t.Errorf("%s is called %q", n.enemy, n.title)
			}
		}
	}
	if !slices.Equal(there, append([]string{j.Beast}, j.With...)) {
		t.Fatalf("there: %v, want %s and %v", there, j.Beast, j.With)
	}
	h.e.wildJobs(j.Target)
	h.e.finishJob(0)
	for range greatDays { // while it is up, the board knows it is done
		h.e.updateJobs()
		if k, ok := great(b); ok && k.ID == j.ID && !h.e.jobHeld(k.ID) {
			t.Fatal("offered again")
		}
		h.e.clock.Advance(24 * 60)
	}
	if k, ok := great(b); ok && k.ID == j.ID {
		t.Fatal("no new one after three days")
	}
}
