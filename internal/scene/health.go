package scene

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Health between fights. Hit points carry over from one fight to the next;
// the party doesn't heal by walking. It heals:
//
//   - at an inn: a night's rest (it costs coins, said in the innkeeper's
//     dialog, which asks for the action "rest") heals everyone fully and
//     lasts until the next morning;
//   - by camping (the menu's Camp, in the open or in a dungeon, with no enemy
//     about): eight hours, after which everyone has at least campHeals of
//     their hit points;
//   - after a won fight, members who went down get up with 1 hit point.
//
// A lost fight isn't the end: the party wakes up at the inn nearest to it
// the next morning, healed, but a quarter of its coins is gone, and the
// enemies of that fight are back.
//
// What is kept is the hit points each member is missing (zero, and left
// out, at full health), so that a change of the maximum, by a level gained
// or a new rule, needs nothing done to old saves.

const (
	innMorning   = 7     // o'clock, when the night at the inn is over
	campHeals    = 0.75  // the share of the hit points a camp gives back at least
	campHours    = 8     // how long camping takes
	defeatCoinsQ = 4     // a defeat costs 1/defeatCoinsQ of the coins
	innMap       = "inn" // Brookhaven's
	innBed       = "bed" // the spawn on an inn's map where the party wakes
)

// maxHP is a member's maximum hit points (by the combat rules).
func (e *Explore) maxHP(name string) int {
	if e.combat == nil {
		return 0
	}
	return e.member(name).MaxHP
}

// hp returns a member's hit points and maximum.
func (e *Explore) hp(name string) (cur, max int) {
	max = e.maxHP(name)
	return max - min(e.wounds[name], max-1), max
}

// setHP sets a member's hit points (at least 1: nobody stays down).
func (e *Explore) setHP(name string, hp int) {
	m := e.maxHP(name)
	hp = min(max(hp, 1), m)
	if hp == m {
		delete(e.wounds, name)
		return
	}
	if e.wounds == nil {
		e.wounds = map[string]int{}
	}
	e.wounds[name] = m - hp
}

// healAll restores everyone's hit points.
func (e *Explore) healAll() { e.wounds = nil }

// hurt reports whether anyone in the party is missing hit points.
func (e *Explore) hurt() bool { return len(e.wounds) > 0 }

// ticksTo returns the ticks until the next time the clock shows hour
// o'clock (a full day if it shows it now).
func ticksTo(c sim.Clock, hour int) int64 {
	now := c.Minutes() % sim.MinutesPerDay
	wait := (int64(hour*60) - now + sim.MinutesPerDay) % sim.MinutesPerDay
	if wait == 0 {
		wait = sim.MinutesPerDay
	}
	return wait*sim.TicksPerMinute - c.Ticks()%sim.TicksPerMinute
}

// lastInn is the inn (its detail map, and instance for a generated
// village's) the party last slept at; Brookhaven's
// before any other.
func (e *Explore) lastInn() world.MapRef {
	if e.inn != "" {
		if _, ok := e.w.Spawn(e.inn, innBed); ok && (e.innInst == 0 || e.hasInnBack) {
			return world.MapRef{Template: e.inn, Instance: e.innInst}
		}
	}
	return world.Detail(innMap)
}

// innOf is the inn (or the fire to sleep by) of each hand-made map one can
// lose a fight on, or near.
var innOf = map[world.MapID]world.MapID{
	"cellar": innMap, "mill_1": innMap, "mill_2": innMap,
	"mine_1": "kettle", "mine_2": "kettle", "cave": "kettle",
	"saltmere": "saltmere_inn", "gullet_1": "saltmere_inn", "gullet_2": "saltmere_inn",
	"kelmouth": "kelmouth_inn", "kelmouth_1": "kelmouth_inn", "kelmouth_2": "kelmouth_inn",
	"wolf_rocks": "kelmouth_inn", "wolf_cave": "kelmouth_inn",
	"hollow_isle": "hollow_isle", "hollow_1": "hollow_isle", "hollow_2": "hollow_isle", "hollow_3": "hollow_isle",
}

// innReach is how far away an inn may be to be the nearest one: beyond, a
// defeat ends in the last one slept at.
const innReach = 5000

// nearInn is the inn nearest to the party, where a defeat ends. For a
// generated village's or city's, the way out of it is set to its door.
func (e *Explore) nearInn() world.MapRef {
	at := e.party.Leader().Pos
	if id, ok := innOf[at.Map.Template]; ok {
		if _, ok := e.w.Spawn(id, innBed); ok {
			return world.Detail(id)
		}
	}
	if !at.Map.IsMain() {
		if !e.hasBack {
			return e.lastInn()
		}
		at = e.back // the way in to a cave, the archive, the counting house
	}
	inn, best := e.lastInn(), int64(innReach*innReach)
	for id, door := range map[world.MapID]string{innMap: "inn_door", "kettle": "kettle_door"} {
		if sp, ok := e.w.Spawn(world.Main.Template, door); ok {
			if d := e.dist2(at, sp.Pos); d < best {
				inn, best = world.Detail(id), d
			}
		}
	}
	if e.infra == nil {
		return inn
	}
	var step world.Pos
	for _, s := range e.infra.Near(at.X, at.Y, innReach, infra.Village) {
		b, city, ok := e.innBuilding(s)
		if !ok {
			continue
		}
		d := e.infra.Door(b)
		p := mainPos(d.X, d.Y+1)
		if q := e.dist2(at, p); q < best {
			m := world.MapID(villageInnMap)
			if city {
				m = cityInnMap
			}
			best, step = q, p
			inn = world.MapRef{Template: m, Instance: e.villageInstance(&place{S: s})}
		}
	}
	if inn.Instance != 0 && best < innReach*innReach {
		e.back, e.hasBack = step, true
		e.innBack, e.hasInnBack = step, true
	}
	return inn
}

// innBuilding is the inn of a generated village, or town or city (city).
func (e *Explore) innBuilding(s infra.Settlement) (b infra.Building, city, ok bool) {
	for _, site := range e.infra.SitesIn(s.X, s.Y, 1, 1) {
		for _, b := range site.Buildings {
			if b.Role == infra.RoleInn {
				return b, false, true
			}
		}
	}
	for _, c := range e.infra.CitiesIn(s.X, s.Y, 1, 1) {
		for _, b := range c.Buildings(s.X-300, s.Y-300, 600, 600) {
			if b.Role == infra.RoleInn {
				return b, true, true
			}
		}
	}
	return infra.Building{}, false, false
}

// innName is an inn's name (its map property "inn"; a generated village's
// own).
func (e *Explore) innName(inn world.MapRef) string {
	if inn.Instance != 0 && e.hasInnBack {
		if s, ok := e.villageAt(e.innBack); ok {
			return e.villageInnName(s)
		}
	}
	if n := e.w.TemplateProps(inn.Template).String("inn"); n != "" {
		return n
	}
	return "the inn"
}

// slept: a night has passed. Maren uses the one after Kelmouth to find the
// Hollow Isle.
func (e *Explore) slept() {
	if e.story.Flag("hollow_lead") {
		e.story.SetFlag("hollow_rested", true)
	}
}

// sleepAtInn passes the night at an inn: the party wakes in its bed in the
// morning, healed. note is shown when it wakes ("" for the inn's own
// morning line).
func (e *Explore) sleepAtInn(inn world.MapRef, note string) {
	e.healAll()
	if inn.Instance != 0 && inn != (world.MapRef{Template: e.inn, Instance: e.innInst}) {
		// A generated village's inn: its way out is the door the party
		// came in by.
		e.innBack, e.hasInnBack = e.back, e.hasBack
	}
	if inn.Instance != 0 {
		e.back, e.hasBack = e.innBack, e.hasInnBack // waking there after a defeat
	}
	e.inn, e.innInst = inn.Template, inn.Instance
	e.clock.AdvanceTicks(ticksTo(e.clock, innMorning))
	e.slept()
	if note == "" {
		note = e.w.TemplateProps(inn.Template).String("morning")
	}
	to, facing := e.home, world.Down
	if s, ok := e.w.Spawn(inn.Template, innBed); ok {
		to = s.Pos
		to.Map = inn
		if s.HasFacing {
			facing = s.Facing
		}
	}
	e.warpTo(to, facing, true)
	e.pendingNotice = note
}

// defeated wakes the party at the inn after a lost fight, a quarter of its
// coins poorer.
func (e *Explore) defeated() {
	lost := e.story.Count("coin") / defeatCoinsQ
	e.story.Take("coin", lost)
	inn := e.nearInn()
	note := "You wake up at " + e.innName(inn) + ". Someone carried you here."
	if lost > 0 {
		note += " Your purse is " + plural(lost, "coin") + " lighter."
	}
	e.sleepAtInn(inn, note)
	e.defeatHint()
}

// defeatHint says, after the first fights lost in a game begun at the title,
// what helps: a different thing each time.
func (e *Explore) defeatHint() {
	if !e.story.Flag(openingFlag) {
		return
	}
	for i, text := range []string{
		"They're hurt too, and will still be when you come back. Until then: the smaller fights nearby make everyone stronger.",
		"A smith's blade and a vest for everyone make a great difference. So does a camp before the hard ones.",
		"Tonics can be used in the middle of a fight, and a shove moves an enemy off your friends.",
	} {
		if f := fmt.Sprintf("hint.lost%d", i+1); !e.story.Flag(f) {
			e.story.SetFlag(f, true)
			e.toasts = append(e.toasts, toast{"Better luck next time", text})
			return
		}
	}
}

// canCamp reports whether the party can camp here, and if not, why.
func (e *Explore) canCamp() (bool, string) {
	l := e.party.Leader()
	switch {
	case !e.campable(l.Pos.Map):
		return false, "You can't camp here."
	case e.ride != nil:
		return false, "Not while travelling."
	case e.foeNear(l.Pos):
		return false, "Not with enemies this close. Step back a little."
	case !e.hurt():
		return false, "Everyone is fit; no need to rest."
	}
	return true, ""
}

// campable reports whether a map is a place to camp in: the open world, or a
// dungeon (a map with enemies on it, beaten or not); not someone's house.
func (e *Explore) campable(m world.MapRef) bool {
	return m.IsMain() || slices.ContainsFunc(e.npcs, func(n *NPC) bool { return n.enemy != "" && n.Pos.Map == m })
}

// campHint tells of camping, once, in a game begun at the title: after the
// first fight that leaves the party below half its hit points.
func (e *Explore) campHint() string {
	const shown = "hint.camp"
	hp, mx := 0, 0
	for _, m := range e.party.Members {
		a, b := e.hp(m.Name)
		hp, mx = hp+a, mx+b
	}
	if !e.story.Flag(openingFlag) || e.story.Flag(shown) || 2*hp >= mx {
		return ""
	}
	e.story.SetFlag(shown, true)
	return " You're badly hurt: Camp, in the menu, gives the party a rest."
}

// gearHint tells of the gear page, once, in a game begun at the title: when
// someone first puts something on.
func (e *Explore) gearHint() string {
	const shown = "hint.gear"
	if !e.story.Flag(openingFlag) || e.story.Flag(shown) {
		return ""
	}
	e.story.SetFlag(shown, true)
	return " Gear, in the menu, shows what everyone wears."
}

// rideHint tells of the bicycles, once, in a game begun at the title: when
// the party goes a long way from home on foot.
func (e *Explore) rideHint() {
	const shown = "hint.ride"
	l := e.party.Leader()
	if !e.story.Flag(openingFlag) || e.story.Flag(shown) {
		return
	}
	if e.riding {
		e.story.SetFlag(shown, true) // they know
		return
	}
	if !l.Pos.Map.IsMain() || e.dist2(l.Pos, e.home) < rideHintAt*rideHintAt || e.inVillage(l.Pos) {
		return
	}
	e.story.SetFlag(shown, true)
	text := "It's a long way on foot. Press R, and everyone gets on their bicycles: twice as fast."
	if touchSize > 0 {
		text = "It's a long way on foot. Tap yourself, and everyone gets on their bicycles: twice as fast."
	}
	e.toasts = append(e.toasts, toast{"The bicycles", text})
}

// inVillage reports whether p is in a village or town, or just outside.
func (e *Explore) inVillage(p world.Pos) bool {
	return e.infra != nil && len(e.infra.Near(p.X, p.Y, 60, infra.Village)) > 0
}

// rideHintAt is how many tiles from home the bicycles are told of: past
// Willow Meadow.
const rideHintAt = 90

// foeNear reports whether an enemy that would fight is close to p, and can
// walk there: one behind a wall doesn't count.
func (e *Explore) foeNear(p world.Pos) bool {
	var open map[world.Pos]bool
	for _, n := range e.npcs {
		if n.enemy == "" || !n.active || n.Pos.Map != p.Map {
			continue
		}
		if dx, dy, ok := e.w.Delta(p, n.Pos); ok && max(geom.Abs(dx), geom.Abs(dy)) <= battleRadius {
			if open == nil {
				open = e.openGround(p, 2*battleRadius)
			}
			if open[n.Pos] {
				return true
			}
		}
	}
	return false
}

// camp rests for campHours: everyone gets back to at least campHeals of their
// hit points.
func (e *Explore) camp() {
	e.clock.Advance(campHours * 60)
	e.slept()
	for _, m := range e.party.Members {
		cur, mx := e.hp(m.Name)
		e.setHP(m.Name, max(cur, int(math.Ceil(float64(mx)*campHeals))))
	}
	e.tell(fmt.Sprintf("You make camp and rest for %d hours.", campHours))
	e.rested = true
}

// dialogActions carries out the actions a story dialog asked for (see
// converse): "rest" (a night at the inn), "shop <id>" (opens a shop),
// "join <name>" (someone joins the party, see recruits.go), "wait_tide"
// (until the tide turns, see tides.go), "wait_night" (until dark, see
// night.go), "flames_home" (the fog's lights back
// as they were, see fog.go), "fight <enemy>" (it attacks), "epilogue <ending>" (the last
// pages, see epilogue.go), "go <map> <spawn>" (a passage to a
// detail map's spawn; "go draymoor": to Draymoor's quay, see tidecallers.go), "coach
// <place>" (the mail coach to a place's inn, see there too), "lift <place>" (a
// cart, to a place nearer by), "road <what> <key>" (see roadside.go).
func (e *Explore) dialogActions(ctx *Context, run *dialog.Runner) {
	for _, a := range run.Actions() {
		switch {
		case a == "rest":
			// At the inn the party is in (a map with a bed).
			inn := e.party.Leader().Pos.Map
			if _, ok := e.w.Spawn(inn.Template, innBed); !ok {
				inn = world.Detail(innMap)
			}
			e.sleepAtInn(inn, "")
			e.rested = true
		case strings.HasPrefix(a, "join "):
			e.recruit(strings.TrimPrefix(a, "join "))
		case a == "timetable": // of the cart stop close by
			if st, ok := e.cartStopNear(6); ok {
				e.timetable(ctx, st)
			}
		case a == "wait_tide":
			e.waitForTide()
		case a == "wait_night":
			e.waitForNight()
		case a == "flames_home":
			e.flamesHome()
		case strings.HasPrefix(a, "fight "):
			e.updateHidden() // the talk may have brought it out
			e.pendingBattle = e.npcByName(strings.TrimPrefix(a, "fight "))
		case strings.HasPrefix(a, "epilogue "):
			e.epilogue(ctx, strings.TrimPrefix(a, "epilogue "))
		case strings.HasPrefix(a, "road "):
			e.roadAction(ctx, strings.Fields(a)[1:])
		case strings.HasPrefix(a, "go "):
			e.passage(strings.Fields(strings.TrimPrefix(a, "go ")))
		case strings.HasPrefix(a, "lift "):
			e.lift(strings.TrimPrefix(a, "lift "))
		case strings.HasPrefix(a, "coach "):
			e.coach(strings.TrimPrefix(a, "coach "))
		case strings.HasPrefix(a, "shop "):
			if sh, ok := e.shops[strings.TrimPrefix(a, "shop ")]; ok {
				ctx.Push(NewShop(e, sh))
			}
		}
	}
}

// useItem uses an item on a member of the party outside a fight; it
// returns what happened, and whether the item was used up.
func (e *Explore) useItem(id, member string) (string, bool) {
	it, ok := e.items[id]
	switch {
	case !ok || it.Use == nil || e.story.Count(id) == 0:
		return "That can't be used.", false
	case it.Use.Revive || it.Use.Heal == 0: // reviving and curing poison: fights only
		return "Only in a fight.", false
	}
	cur, mx := e.hp(member)
	if cur >= mx {
		return member + " is in full health already.", false
	}
	e.setHP(member, cur+it.Use.Heal)
	e.story.Take(id, 1)
	now, _ := e.hp(member)
	return fmt.Sprintf("%s: %s, %d HP back.", member, it.Name, now-cur), true
}
