package scene

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// Jobs: small errands on the notice boards of generated villages. Each
// board offers up to two a day, made from the seed, the village and the
// day: clearing a wild group in the country round it (claimed back at the
// board once the group is beaten), and carrying a parcel to a neighbouring
// place on the footpaths (paid on arrival). The party takes up to
// maxJobs at once; they show in the journal and are saved.

const (
	maxJobs       = 3
	jobClear      = "clear"
	jobDeliver    = "deliver"
	jobNear       = 100 // tiles: the nearest a group to clear is
	jobFar        = 600 // and the farthest
	parcelItem    = "parcel"
	arrivedMargin = 16 // tiles beyond a place's radius that count as being there
)

// job is an errand taken from a notice board.
type job struct {
	ID         string // "<village>:<day>:<k>", unique
	Kind       string // jobClear or jobDeliver
	From       string // the village's name
	FromX      int64  // where its board is (to claim a clearing)
	FromY      int64
	Target     string // clear: the group's cell; deliver: the place's name
	TX, TY     int64  // the group's spot or the place's centre
	Radius     int64  // deliver: the place's radius
	Text       string // what it says on the board
	Coins, XP  int
	Done       bool // clear: the group is beaten, the pay waits at the board
	TakenTicks int64
}

// jobsOffered are the jobs a village's board offers today.
func (e *Explore) jobsOffered(s *place) []job {
	day := e.clock.Day()
	vk := fmt.Sprintf("%d,%d", s.S.ID.CX, s.S.ID.CY)
	name := e.infra.Name(s.S)
	board := s.Board
	var out []job
	// A wild group in the country round the village.
	h := wildHash(e.w.Seed, 0x6a6f62, s.S.ID.CX, s.S.ID.CY, day) // "job"
	for k := int64(0); k < 24 && len(out) == 0; k++ {
		hk := wildHash(h, k)
		ang := float64(hk%3600) / 3600 * 2 * math.Pi
		d := jobNear + float64((hk>>16)%(jobFar-jobNear))
		x := s.S.X + int64(d*math.Cos(ang))
		y := s.S.Y + int64(d*math.Sin(ang))
		cx, cy := geom.FloorDiv(geom.Mod(x, e.w.W), wildCell), geom.FloorDiv(geom.Mod(y, e.w.H), wildCell)
		g, ok := e.wildAt(cx, cy)
		if !ok {
			continue
		}
		if _, beaten := e.wildBeaten[g.key]; beaten {
			continue
		}
		xp, coins := 0, 0
		for _, kind := range g.kinds {
			st := e.combat.Combatants[kind]
			xp, coins = xp+st.XP, coins+st.Coins
		}
		sp := g.spots[0]
		out = append(out, job{ID: fmt.Sprintf("%s:%d:0", vk, day), Kind: jobClear, From: name, FromX: board.X, FromY: board.Y,
			Target: g.key, TX: sp.X, TY: sp.Y,
			Text:  fmt.Sprintf("Wanted: someone to deal with the %s %s of %s.", groupWord(g.kinds), e.compass(s.S.X, s.S.Y, sp.X, sp.Y), name),
			Coins: 2*coins + 6, XP: xp + 4})
	}
	// A parcel for a neighbour: on the footpaths from a village; by bus
	// from a town, by train from a city, further and for more.
	net, how := infra.Path, ""
	if s.Town {
		net, how = infra.Road, " by bus"
		if len(e.infra.Edges(infra.Rail, s.S)) > 0 {
			net, how = infra.Rail, " by train"
		}
	}
	var dests []infra.Settlement
	for _, edge := range e.infra.Edges(net, s.S) {
		o := edge.B
		if o.ID == s.S.ID {
			o = edge.A
		}
		dests = append(dests, o)
	}
	sort.Slice(dests, func(a, b int) bool { return e.infra.Name(dests[a]) < e.infra.Name(dests[b]) })
	if len(dests) > 0 {
		o := dests[wildHash(h, 99)%uint64(len(dests))]
		dx, dy := geom.WrapDelta(s.S.X, o.X, e.w.W), geom.WrapDelta(s.S.Y, o.Y, e.w.H)
		dist := geom.Isqrt(dx*dx + dy*dy)
		out = append(out, job{ID: fmt.Sprintf("%s:%d:1", vk, day), Kind: jobDeliver, From: name, FromX: board.X, FromY: board.Y,
			Target: e.infra.Name(o), TX: o.X, TY: o.Y, Radius: o.Radius,
			Text:  fmt.Sprintf("A parcel to go to %s, %s%s. Pay on delivery.", e.infra.Name(o), e.compass(s.S.X, s.S.Y, o.X, o.Y), how),
			Coins: 5 + int(dist/150), XP: 4 + int(dist/300)})
	}
	return out
}

// groupWord names a wild group for a notice.
func groupWord(kinds []string) string {
	words := map[string]string{"slime": "slimes", "wisp": "wisps", "bandit": "bandits", "bandit_archer": "bandits",
		"cave_spider": "giant spiders", "tunnel_rat": "rats", "bat": "bats", "raider": "raiders", "raider_archer": "raiders"}
	if w, ok := words[kinds[0]]; ok {
		return w
	}
	return "creatures"
}

// compass says where (x1, y1) is from (x0, y0): "400 m north-east".
func (e *Explore) compass(x0, y0, x1, y1 int64) string {
	dx, dy := geom.WrapDelta(x0, x1, e.w.W), geom.WrapDelta(y0, y1, e.w.H)
	d := geom.Isqrt(dx*dx + dy*dy)
	dirs := []string{"east", "south-east", "south", "south-west", "west", "north-west", "north", "north-east"}
	k := int(math.Round(math.Atan2(float64(dy), float64(dx))/(math.Pi/4)+8)) % 8
	dist := fmt.Sprintf("%d m", (d+50)/100*100)
	if d >= 1000 {
		dist = fmt.Sprintf("%.1f km", float64(d)/1000)
	}
	return dist + " " + dirs[k]
}

// jobDone reports whether a job of that id is in hand or was finished.
func (e *Explore) jobHeld(id string) bool {
	for _, j := range e.jobs {
		if j.ID == id {
			return true
		}
	}
	return e.jobsDone[id]
}

// noticeBoard shows a village's notice board: the jobs on offer, and the
// pay for clearings done that were taken here.
func (e *Explore) noticeBoard(ctx *Context, p world.Pos) {
	s, ok := e.villageAt(p)
	if !ok || e.combat == nil {
		return
	}
	offered := e.jobsOffered(s)
	var lines []string
	var choices []dialog.Choice
	// Pay first.
	for k, j := range e.jobs {
		if j.Kind == jobClear && j.Done && j.FromX == s.Board.X && j.FromY == s.Board.Y {
			choices = append(choices, dialog.Choice{Text: fmt.Sprintf("Claim the pay: %d coins, %d XP", j.Coins, j.XP), Do: fmt.Sprintf("claim %d", k)})
		}
	}
	for k, j := range offered {
		lines = append(lines, j.Text)
		switch {
		case e.jobHeld(j.ID):
			lines[len(lines)-1] += " (Taken.)"
		case len(e.jobs) >= maxJobs:
		default:
			choices = append(choices, dialog.Choice{Text: fmt.Sprintf("Take job %d (%d coins, %d XP)", k+1, j.Coins, j.XP), Do: fmt.Sprintf("take %d", k)})
		}
	}
	if len(lines) == 0 {
		lines = []string{"Nothing is pinned up today."}
	}
	if len(e.jobs) >= maxJobs {
		lines = append(lines, fmt.Sprintf("(You have %d jobs already.)", maxJobs))
	}
	choices = append(choices, dialog.Choice{Text: "Leave it."})
	d := &dialog.Dialog{ID: "notice_board", Start: "main", Nodes: map[string]*dialog.Node{
		"main": {Speaker: e.infra.Name(s.S) + " notice board", Lines: []string{strings.Join(lines, " ")}, Choices: choices},
	}}
	run := dialog.NewRunner(d)
	ctx.Push(NewDialogBox(run, func() {
		for _, a := range run.Actions() {
			var verb string
			var k int
			if _, err := fmt.Sscanf(a, "%s %d", &verb, &k); err != nil {
				continue
			}
			switch {
			case verb == "take" && k < len(offered):
				e.takeJob(offered[k])
			case verb == "claim" && k < len(e.jobs):
				e.finishJob(k)
			}
		}
	}))
}

// takeJob takes a job from a board.
func (e *Explore) takeJob(j job) {
	if e.jobHeld(j.ID) || len(e.jobs) >= maxJobs {
		return
	}
	j.TakenTicks = e.clock.Ticks()
	e.jobs = append(e.jobs, j)
	text := "Job taken."
	if j.Kind == jobDeliver {
		e.story.Give(parcelItem, 1)
		text = "Job taken. Received: a parcel for " + j.Target + "."
	}
	e.sfx("ok")
	e.say(text)
}

// finishJob pays a job and drops it.
func (e *Explore) finishJob(k int) {
	j := e.jobs[k]
	e.jobs = append(e.jobs[:k], e.jobs[k+1:]...)
	if e.jobsDone == nil {
		e.jobsDone = map[string]bool{}
	}
	e.jobsDone[j.ID] = true
	if j.Kind == jobDeliver {
		e.story.Take(parcelItem, 1)
	}
	e.story.Give("coin", j.Coins)
	e.giveXP(j.XP)
	e.toasts = append(e.toasts, toast{"Job done", fmt.Sprintf("%d coins, %d XP.", j.Coins, j.XP)})
	e.sfx("fanfare")
}

// giveXP gives every member experience, with banners for levels gained.
func (e *Explore) giveXP(xp int) {
	if xp <= 0 || e.combat == nil {
		return
	}
	e.rewardXP(xp)
}

// wildJobs marks the clearings of a wild group beaten as done.
func (e *Explore) wildJobs(cell string) {
	for k := range e.jobs {
		if j := &e.jobs[k]; j.Kind == jobClear && j.Target == cell && !j.Done {
			j.Done = true
			e.toasts = append(e.toasts, toast{"Job: " + j.From, "The group is beaten. Claim the pay at " + j.From + "'s notice board."})
		}
	}
}

// updateJobs pays the deliveries when the party reaches the place.
func (e *Explore) updateJobs() {
	l := e.party.Leader()
	if !l.Pos.Map.IsMain() {
		return
	}
	for k := 0; k < len(e.jobs); k++ {
		j := e.jobs[k]
		if j.Kind != jobDeliver {
			continue
		}
		dx, dy := geom.WrapDelta(j.TX, l.Pos.X, e.w.W), geom.WrapDelta(j.TY, l.Pos.Y, e.w.H)
		if r := j.Radius + arrivedMargin; dx*dx+dy*dy <= r*r {
			e.finishJob(k)
			k--
		}
	}
	// Forget the jobs finished on days long gone (they can't be offered
	// again).
	day := e.clock.Day()
	for id := range e.jobsDone {
		var a, b, d int64
		if _, err := fmt.Sscanf(id, "%d,%d:%d:", &a, &b, &d); err == nil && d < day-1 {
			delete(e.jobsDone, id)
		}
	}
}

// jobEntries are the jobs in hand for the journal: name and what's left.
func (e *Explore) jobEntries() (names, texts []string) {
	for _, j := range e.jobs {
		switch {
		case j.Kind == jobDeliver:
			names = append(names, "Job: a parcel for "+j.Target)
			texts = append(texts, fmt.Sprintf("Carry the parcel from %s to %s. %d coins, %d XP on delivery.", j.From, j.Target, j.Coins, j.XP))
		case j.Done:
			names = append(names, "Job: "+j.From+" (done)")
			texts = append(texts, fmt.Sprintf("Claim the pay at %s's notice board: %d coins, %d XP.", j.From, j.Coins, j.XP))
		default:
			names = append(names, "Job: "+j.From)
			texts = append(texts, j.Text)
		}
	}
	return names, texts
}
