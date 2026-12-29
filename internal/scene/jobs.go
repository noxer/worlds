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
	jobFetch      = "fetch" // bring something back from a camp or a ruin
	jobBeast      = "beast" // hunt a named beast
	jobNear       = 100     // tiles: the nearest a group to clear is
	jobFar        = 600     // and the farthest
	parcelItem    = "parcel"
	arrivedMargin = 16 // tiles beyond a place's radius that count as being there
)

// job is an errand taken from a notice board.
type job struct {
	ID         string // "<village>:<day>:<k>", unique
	Kind       string // jobClear, jobDeliver, jobFetch or jobBeast
	From       string // the village's name
	FromX      int64  // where its board is (to claim a clearing)
	FromY      int64
	Target     string // clear: the group's cell; deliver: the place's name
	TX, TY     int64  // the group's spot or the place's centre
	Radius     int64  // deliver: the place's radius
	Text       string // what it says on the board
	Coins, XP  int
	Done       bool // the deed is done, the pay waits at the board (clear, fetch, beast)
	TakenTicks int64
	Item       string   // fetch: what to bring back
	Beast      string   // beast: its kind (combat rules)
	BeastName  string   // and its name
	With       []string `json:",omitempty"` // beast: the company it keeps
}

// jobsOffered are the jobs a village's board offers today.
func (e *Explore) jobsOffered(s *place) []job {
	day := e.clock.Day()
	vk := fmt.Sprintf("%d,%d", s.S.ID.CX, s.S.ID.CY)
	name := e.infra.Name(s.S)
	board := s.Board
	var out []job
	// A wild group in the country round the village.
	h := seedHash(e.w.Seed, 0x6a6f62, s.S.ID.CX, s.S.ID.CY, day) // "job"
	for k := int64(0); k < 24 && len(out) == 0; k++ {
		hk := seedHash(h, k)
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
		o := dests[seedHash(h, 99)%uint64(len(dests))]
		dx, dy := geom.WrapDelta(s.S.X, o.X, e.w.W), geom.WrapDelta(s.S.Y, o.Y, e.w.H)
		dist := geom.Isqrt(dx*dx + dy*dy)
		out = append(out, job{ID: fmt.Sprintf("%s:%d:1", vk, day), Kind: jobDeliver, From: name, FromX: board.X, FromY: board.Y,
			Target: e.infra.Name(o), TX: o.X, TY: o.Y, Radius: o.Radius,
			Text:  fmt.Sprintf("A parcel to go to %s, %s%s. Pay on delivery.", e.infra.Name(o), e.compass(s.S.X, s.S.Y, o.X, o.Y), how),
			Coins: 5 + int(dist/150), XP: 4 + int(dist/300)})
	}
	// A third job: a fetch from a camp or a ruin, or a beast to hunt.
	if (h>>40)%2 == 0 {
		if j, ok := e.fetchJob(s, h, vk, day); ok {
			out = append(out, j)
		}
	} else if j, ok := e.beastJob(s, h, vk, day); ok {
		out = append(out, j)
	}
	if e.story.Flag(storyOver) {
		if j, ok := e.greatJob(s, vk, day); ok {
			out = append(out, j)
		}
	}
	return out
}

// Once the story of the wards is over, every board has a great bounty as
// well: a beast for a strong party, with company, from the same few
// wherever the board is. There is a new one every greatDays days.
const (
	storyOver = "isle_end"
	greatDays = 3
)

// greatJob is a great beast to hunt, 500 m to 2 km from the board. Its id
// has the last day it is up, so that it is forgotten only after that.
func (e *Explore) greatJob(s *place, vk string, day int64) (job, bool) {
	if len(e.wild.Great) == 0 {
		return job{}, false
	}
	day += greatDays - 1 - day%greatDays
	h := seedHash(e.w.Seed, 0x677274, s.S.ID.CX, s.S.ID.CY, day) // "grt"
	b := e.wild.Great[h%uint64(len(e.wild.Great))]
	x, y, ok := e.beastSpot(s, h, 500, 1500, 1+len(b.With))
	if !ok {
		return job{}, false
	}
	id := fmt.Sprintf("%s:%d:3", vk, day)
	xp, coins := 0, 0
	for _, k := range append([]string{b.Kind}, b.With...) {
		xp, coins = xp+e.combat.Combatants[k].XP, coins+e.combat.Combatants[k].Coins
	}
	name := e.beastName(h >> 8)
	return job{ID: id, Kind: jobBeast, From: e.infra.Name(s.S), FromX: s.Board.X, FromY: s.Board.Y,
		Target: "beast:" + id, TX: x, TY: y, Beast: b.Kind, BeastName: name, With: b.With,
		Text:  fmt.Sprintf("Great bounty: %s, %s, seen %s of %s. Not alone. Not for beginners.", name, b.What, e.compass(s.S.X, s.S.Y, x, y), e.infra.Name(s.S)),
		Coins: 2*coins + 50, XP: xp / 2}, true
}

// beastName is a beast's name, picked by h.
func (e *Explore) beastName(h uint64) string {
	first, title := e.wild.BeastNames.First, e.wild.BeastNames.Title
	return first[h%uint64(len(first))] + " " + title[(h>>8)%uint64(len(title))]
}

// beastSpot finds room for n beasts in open country, from "from" to
// from+span tiles from a place.
func (e *Explore) beastSpot(s *place, h uint64, from, span uint64, n int) (x, y int64, ok bool) {
	for k := int64(0); k < 16; k++ {
		hk := seedHash(h, 50+k)
		ang := float64(hk%3600) / 3600 * 2 * math.Pi
		d := float64(from + (hk>>16)%span)
		x := geom.Mod(s.S.X+int64(d*math.Cos(ang)), e.w.W)
		y := geom.Mod(s.S.Y+int64(d*math.Sin(ang)), e.w.H)
		if spots, ok := e.wildSpots(x, y, n); ok {
			return spots[0].X, spots[0].Y, true
		}
	}
	return 0, 0, false
}

// fetchJob is a camp's stolen goods or a ruin's relic to bring back, from
// one 300 m to 1.5 km away.
func (e *Explore) fetchJob(s *place, h uint64, vk string, day int64) (job, bool) {
	var cands []*infra.POILayout
	for _, p := range e.infra.POIsIn(s.S.X-1500, s.S.Y-1500, 3000, 3000) {
		dx, dy := geom.WrapDelta(s.S.X, p.S.X, e.w.W), geom.WrapDelta(s.S.Y, p.S.Y, e.w.H)
		if d := dx*dx + dy*dy; d >= 300*300 && d <= 1500*1500 && (p.Kind == infra.POICamp || p.Kind == infra.POIRuin) && len(p.Spots) > 0 {
			cands = append(cands, p)
		}
	}
	if len(cands) == 0 {
		return job{}, false
	}
	sort.Slice(cands, func(a, b int) bool { return poiKey(cands[a]) < poiKey(cands[b]) })
	p := cands[seedHash(h, 7)%uint64(len(cands))]
	where := e.compass(s.S.X, s.S.Y, p.S.X, p.S.Y) + " of " + e.infra.Name(s.S)
	item, text := "stolen_goods", fmt.Sprintf("Bandits robbed a cart and took the goods to their camp, %s. Bring them back.", where)
	if p.Kind == infra.POIRuin {
		item, text = "old_relic", fmt.Sprintf("A relic lies in the old ruin %s. Fetch it for the village archive. Mind what lives there.", where)
	}
	t := e.poiTier(p.S.X, p.S.Y)
	return job{ID: fmt.Sprintf("%s:%d:2", vk, day), Kind: jobFetch, From: e.infra.Name(s.S), FromX: s.Board.X, FromY: s.Board.Y,
		Target: poiKey(p), TX: p.S.X, TY: p.S.Y, Item: item, Text: text,
		Coins: 15 + 10*t, XP: 12 + 10*t}, true
}

// beastJob is a named beast to hunt, 300 m to 1.2 km from the board.
func (e *Explore) beastJob(s *place, h uint64, vk string, day int64) (job, bool) {
	x, y, ok := e.beastSpot(s, h, 300, 900, 1)
	if !ok {
		return job{}, false
	}
	b := e.wild.Tiers[e.poiTier(x, y)].Beast
	name := e.beastName(seedHash(h, 50))
	st := e.combat.Combatants[b.Kind]
	return job{ID: fmt.Sprintf("%s:%d:2", vk, day), Kind: jobBeast, From: e.infra.Name(s.S), FromX: s.Board.X, FromY: s.Board.Y,
		Target: "beast:" + fmt.Sprintf("%s:%d", vk, day), TX: x, TY: y, Beast: b.Kind, BeastName: name,
		Text:  fmt.Sprintf("Bounty: %s, %s, seen %s of %s.", name, b.What, e.compass(s.S.X, s.S.Y, x, y), e.infra.Name(s.S)),
		Coins: 2*st.Coins + 20, XP: st.XP/2 + 10}, true
}

// jobShort says what a job is in a few words, for the board's choices.
func (e *Explore) jobShort(j job) string {
	switch j.Kind {
	case jobClear:
		if g, ok := e.wildByKey(j.Target); ok {
			return "Fight the " + groupWord(g.kinds)
		}
		return "Fight the creatures"
	case jobDeliver:
		return "Parcel to " + j.Target
	case jobFetch:
		if j.Item == "old_relic" {
			return "Fetch the relic"
		}
		return "Fetch the stolen goods"
	case jobBeast:
		return "Hunt " + j.BeastName
	}
	return "A job"
}

// boardChoice is a job among a board's choices, with its pay, as short as
// it has to be for the smallest screen: a beast by its first name.
func boardChoice(short string, coins int) string {
	pay := fmt.Sprintf(": %d coins", coins)
	if len(short+pay) > boardWidth && strings.HasPrefix(short, "Hunt ") {
		short, _, _ = strings.Cut(short, " the ")
	}
	return short + pay
}

const boardWidth = 36 // letters that fit beside each other among the choices

// wildByKey returns the group of a cell key ("<cx>,<cy>").
func (e *Explore) wildByKey(key string) (wildGroup, bool) {
	var cx, cy int64
	if _, err := fmt.Sscanf(key, "%d,%d", &cx, &cy); err != nil {
		return wildGroup{}, false
	}
	return e.wildAt(cx, cy)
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
	switch {
	case d >= 10_000:
		dist = fmt.Sprintf("%d km", (d+500)/1000)
	case d >= 950: // (never "1000 m")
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
		if j.Kind != jobDeliver && j.Done && j.FromX == s.Board.X && j.FromY == s.Board.Y && (j.Kind != jobFetch || e.story.Count(j.Item) > 0) {
			choices = append(choices, dialog.Choice{Text: fmt.Sprintf("Claim the pay: %d coins, %d XP", j.Coins, j.XP), Do: fmt.Sprintf("claim %d", k)})
		}
	}
	for k, j := range offered {
		lines = append(lines, fmt.Sprintf("%s (%d coins, %d XP)", j.Text, j.Coins, j.XP))
		switch {
		case e.jobHeld(j.ID):
			lines[len(lines)-1] += " (Taken.)"
		case len(e.jobs) >= maxJobs:
		default:
			choices = append(choices, dialog.Choice{Text: boardChoice(e.jobShort(j), j.Coins), Do: fmt.Sprintf("take %d", k)})
		}
	}
	if len(lines) == 0 {
		lines = []string{"Nothing is pinned up today."}
	}
	if len(e.jobs) >= maxJobs {
		lines = append(lines, fmt.Sprintf("(You have %d jobs already.)", maxJobs))
	}
	choices = append(choices, dialog.Choice{Text: "Leave it."})
	pages := []string{strings.Join(lines, " ")}
	if n := len(lines); n > 3 { // a great bounty: a page of its own
		pages = []string{strings.Join(lines[:3], " "), strings.Join(lines[3:], " ")}
	}
	d := &dialog.Dialog{ID: "notice_board", Start: "main", Nodes: map[string]*dialog.Node{
		"main": {Speaker: e.infra.Name(s.S) + " notice board", Lines: pages, Choices: choices},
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
	text := "Job taken: " + e.jobShort(j) + "."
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
	switch j.Kind {
	case jobDeliver:
		e.story.Take(parcelItem, 1)
	case jobFetch:
		e.story.Take(j.Item, 1)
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

// wildJobs marks the clearings and hunts of a group beaten as done.
func (e *Explore) wildJobs(cell string) {
	for k := range e.jobs {
		j := &e.jobs[k]
		if j.Target != cell || j.Done || (j.Kind != jobClear && j.Kind != jobBeast) {
			continue
		}
		j.Done = true
		what := "The group is beaten."
		if j.Kind == jobBeast {
			what = j.BeastName + " is dead."
		}
		e.toasts = append(e.toasts, toast{"Job: " + j.From, what + " Claim the pay at " + j.From + "'s notice board."})
	}
}

// jobThings puts what the jobs in hand need into the world near the
// party: a fetch's bundle at its camp or ruin, a hunt's beast.
func (e *Explore) jobThings() {
	l := e.party.Leader()
	if !l.Pos.Map.IsMain() {
		return
	}
	for _, j := range e.jobs {
		if j.Done {
			continue
		}
		dx, dy := geom.WrapDelta(l.Pos.X, j.TX, e.w.W), geom.WrapDelta(l.Pos.Y, j.TY, e.w.H)
		if max(geom.Abs(dx), geom.Abs(dy)) > poiReach {
			continue
		}
		switch j.Kind {
		case jobFetch:
			key := "job/" + j.ID
			if e.pickupByKey(key) != nil {
				continue
			}
			for _, p := range e.nearPOIs(world.Pos{Map: world.Main, X: j.TX, Y: j.TY}, 2) {
				if poiKey(p) != j.Target || !p.HasChest {
					continue
				}
				// Beside the chest, on whichever side is free.
				for _, o := range [][2]int64{{1, 0}, {-1, 0}, {0, 1}, {1, 1}, {-1, 1}} {
					q := world.Pos{Map: world.Main, X: geom.Mod(p.Chest.X+o[0], e.w.W), Y: geom.Mod(p.Chest.Y+o[1], e.w.H)}
					if e.w.Solid(q) || e.w.Terrain(q) != world.Land || e.npcAt(q) != nil {
						continue
					}
					e.addLoot(&pickup{key: key, pos: q, item: j.Item, count: 1, text: "Here it is: what the notice asked for."}, e.tiles.bundle)
					break
				}
			}
		case jobBeast:
			if e.hasNPC("wild_"+j.Target+"_0") || e.wildBeaten[j.Target] != 0 {
				continue
			}
			spots := []world.Pos{{Map: world.Main, X: j.TX, Y: j.TY}}
			if len(j.With) > 0 {
				var ok bool
				if spots, ok = e.wildSpots(j.TX, j.TY, 1+len(j.With)); !ok {
					continue // somebody stands there; next time
				}
			}
			e.placeGroup(wildGroup{key: j.Target, spots: spots, kinds: append([]string{j.Beast}, j.With...)})
			for _, n := range e.npcs {
				if n.wild == j.Target && n.enemy == j.Beast {
					n.title = j.BeastName
				}
			}
		}
	}
}

// jobPicked marks a fetch done when its bundle is taken.
func (e *Explore) jobPicked(key string) {
	for k := range e.jobs {
		if j := &e.jobs[k]; j.Kind == jobFetch && "job/"+j.ID == key {
			j.Done = true
			e.toasts = append(e.toasts, toast{"Job: " + j.From, "Got it. Bring it back to " + j.From + "'s notice board."})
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
			texts = append(texts, fmt.Sprintf("Carry the parcel to %s, %s of %s. %d coins, %d XP on delivery.",
				j.Target, e.compass(j.FromX, j.FromY, j.TX, j.TY), j.From, j.Coins, j.XP))
		case j.Kind == jobBeast && !j.Done:
			names = append(names, "Bounty: "+j.BeastName)
			texts = append(texts, j.Text)
			continue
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

// giveUpJob drops a job in hand (its parcel or bundle goes with it); it
// isn't offered again that day.
func (e *Explore) giveUpJob(k int) {
	if k < 0 || k >= len(e.jobs) {
		return
	}
	j := e.jobs[k]
	e.jobs = append(e.jobs[:k], e.jobs[k+1:]...)
	if e.jobsDone == nil {
		e.jobsDone = map[string]bool{}
	}
	e.jobsDone[j.ID] = true
	switch j.Kind {
	case jobDeliver:
		e.story.Take(parcelItem, 1)
	case jobFetch:
		e.story.Take(j.Item, 1)
	}
}
