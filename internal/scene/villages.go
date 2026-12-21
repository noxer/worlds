package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

// Generated villages: each has an inn and a shop (the two houses nearest
// its square, with a signpost; see infra's site layout), whose doors lead
// in, and a notice board with jobs (see jobs.go). All the inns share one
// interior map, and all the shops another, each village its own instance
// of it; the keeper is made when the party comes in: a name, the inn's
// name, its price and the shop's stock follow from the village, so they
// are the same every visit. The interior's "way_back" object leads out of
// the door the party came in by.

const (
	villageInnMap  world.MapID = "village_inn"
	villageShopMap world.MapID = "village_shop"
	cityInnMap     world.MapID = "city_inn" // towns' and cities'
	cityShopMap    world.MapID = "city_shop"
	villageInnCost             = 5 // coins a night
)

var (
	keeperNames = []string{"Alda", "Bertram", "Cora", "Dunstan", "Edda", "Fenwick", "Gilda", "Hob", "Ilse", "Jasper",
		"Kerra", "Lorn", "Mabel", "Ned", "Orla", "Piet", "Quill", "Rosa", "Sten", "Tilda", "Ulf", "Vera", "Wynn", "Yorick"}
	innFirst   = []string{"Golden", "Sleepy", "Crooked", "Merry", "Red", "Old", "Laughing", "Silver", "Wandering", "Drowsy", "Painted", "Lucky"}
	innSecond  = []string{"Goose", "Lantern", "Badger", "Kettle", "Plough", "Stag", "Barrel", "Hare", "Anchor", "Fiddle", "Owl", "Pony"}
	keeperLook = []int{84, 85, 86, 88, 98, 99, 100, 110, 112}
)

// place is a generated village, town or city with an inn, a shop and a
// notice board.
type place struct {
	S        infra.Settlement
	Board    infra.Point // the notice board, if HasBoard
	HasBoard bool
	Town     bool // a town or city (a city plan), not a village
}

// visitor is a story character who sits in a generated place's inn: the
// place by its name, and the NPC.
type visitor struct {
	place, name, dialog string
	sprite              int // a Tiny Dungeon character
}

// visitors are the story's people in generated places.
var visitors = []visitor{
	{place: "Marbridge", name: "ysolde", dialog: "ysolde", sprite: 84},
	{place: "Draymoor", name: "maren", dialog: "maren", sprite: 100},
	{place: "Draymoor", name: "fenn", dialog: "fenn", sprite: 98},
}

// villageAt returns the generated village, town or city tile p is in.
func (e *Explore) villageAt(p world.Pos) (*place, bool) {
	if e.infra == nil || !p.Map.IsMain() {
		return nil, false
	}
	for _, s := range e.infra.SitesIn(p.X, p.Y, 1, 1) {
		return &place{S: s.S, Board: s.Board, HasBoard: s.HasBoard}, true
	}
	for _, c := range e.infra.CitiesIn(p.X, p.Y, 1, 1) {
		if c.Covers(p.X, p.Y) {
			b, ok := c.Board()
			return &place{S: c.S, Board: b, HasBoard: ok, Town: true}, true
		}
	}
	return nil, false
}

// villageInstance is the instance of the interiors that belongs to a
// village (never 0, the default instance).
func (e *Explore) villageInstance(s *place) uint64 {
	return seedHash(e.w.Seed, 0x766c67, int64(s.S.ID.Tier), s.S.ID.CX, s.S.ID.CY) | 1 // "vlg"
}

// villagePick picks one of n for a village and a purpose, the same every
// time.
func (e *Explore) villagePick(s *place, what int64, n int) int {
	return int(seedHash(e.w.Seed, what, int64(s.S.ID.Tier), s.S.ID.CX, s.S.ID.CY) % uint64(n))
}

func (e *Explore) villageInnName(s *place) string {
	return "the " + innFirst[e.villagePick(s, 1, len(innFirst))] + " " + innSecond[e.villagePick(s, 2, len(innSecond))]
}

func (e *Explore) villageShopName(s *place) string {
	if s.Town {
		return e.infra.Name(s.S) + " Market"
	}
	return e.infra.Name(s.S) + " Stores"
}

// villageObject is what walking into (bump) and pressing confirm at (talk,
// on the main map only) a generated object does, by its bump id; nil:
// nothing (talk then falls through to the object's dialog, if any).
type villageObject struct {
	bump func(e *Explore, p world.Pos, id string)
	talk func(e *Explore, ctx *Context, p world.Pos, id string)
}

var villageObjects = func() map[string]villageObject {
	door := villageObject{
		bump: func(e *Explore, p world.Pos, id string) { e.enterVillage(p, id) },
		talk: func(e *Explore, _ *Context, p world.Pos, id string) { e.enterVillage(p, id) },
	}
	return map[string]villageObject{
		"village_inn": door, "village_shop": door, "town_inn": door, "town_shop": door,
		"village_inn_sign": {bump: func(e *Explore, p world.Pos, _ string) {
			if s, ok := e.villageAt(p); ok {
				e.say(capitalize(e.villageInnName(s)) + ". Beds for the night.")
			}
		}},
		"village_shop_sign": {bump: func(e *Explore, p world.Pos, _ string) {
			if s, ok := e.villageAt(p); ok {
				e.say(e.villageShopName(s) + ". Supplies for the road.")
			}
		}},
		"notice_board": {
			bump: func(e *Explore, _ world.Pos, _ string) { e.say("A notice board. Press to read it.") },
			talk: func(e *Explore, ctx *Context, p world.Pos, _ string) { e.noticeBoard(ctx, p) },
		},
		"cave_mouth":   {bump: func(e *Explore, p world.Pos, _ string) { e.enterCave(p) }},
		"town_archive": {bump: func(e *Explore, p world.Pos, _ string) { e.enterArchive(p) }},
	}
}()

// villageBump handles walking into a generated object (see
// villageObjects); it reports whether it did.
func (e *Explore) villageBump(p world.Pos) bool {
	id, ok := e.w.Bump(p)
	if !ok || villageObjects[id].bump == nil {
		return false
	}
	villageObjects[id].bump(e, p, id)
	return true
}

// enterVillage goes in at a village inn's or shop's door.
func (e *Explore) enterVillage(door world.Pos, id string) {
	s, ok := e.villageAt(door)
	if !ok {
		return
	}
	m := map[string]world.MapID{"village_inn": villageInnMap, "village_shop": villageShopMap,
		"town_inn": cityInnMap, "town_shop": cityShopMap}[id]
	sp, ok := e.w.Spawn(m, "entrance")
	if !ok {
		return
	}
	e.enterFrom(door, sp, e.villageInstance(s))
}

// leaveVillage goes back out of the door the party came in by.
func (e *Explore) leaveVillage() {
	to := e.home
	if e.hasBack {
		to = e.back
	}
	e.goThrough(to, world.Down, true)
}

// isWayBack reports whether p is the way out of a generated interior.
func (e *Explore) isWayBack(p world.Pos) bool {
	return e.waysBack[world.Pos{Map: world.Detail(p.Map.Template), X: p.X, Y: p.Y}]
}

// updateKeepers puts the keeper into the generated interior the party is
// in, and takes those of others away.
func (e *Explore) updateKeepers() {
	here := e.party.Leader().Pos.Map
	kept := e.npcs[:0]
	have := false
	for _, n := range e.npcs {
		if n.keeper {
			if n.Pos.Map != here {
				continue
			}
			have = true
		}
		kept = append(kept, n)
	}
	clear(e.npcs[len(kept):])
	e.npcs = kept
	isInn := here.Template == villageInnMap || here.Template == cityInnMap
	isShop := here.Template == villageShopMap || here.Template == cityShopMap
	if have || here.Instance == 0 || !(isInn || isShop) || !e.hasBack {
		return
	}
	s, ok := e.villageAt(e.back)
	if !ok {
		return
	}
	sp, ok := e.w.Spawn(here.Template, "keeper")
	if !ok {
		return
	}
	name := keeperNames[e.villagePick(s, 3+boolInt(isShop), len(keeperNames))]
	id := fmt.Sprintf("keeper_%s_%d", here.Template, here.Instance)
	n := &NPC{Dialog: id, active: true, keeper: true}
	n.Name = id
	n.Sprite = entity.Sprite{Sheet: "tinydungeon", Index: keeperLook[e.villagePick(s, 5+boolInt(isShop), len(keeperLook))]}
	if s.Town {
		n.Sprite = urbanPerson(e.villagePick(s, 7+boolInt(isShop), 6))
	}
	at := sp.Pos
	at.Map = here
	n.Place(at, sp.Facing)
	e.npcs = append(e.npcs, n)
	if isInn {
		e.addVisitors(here, s)
		e.dialogs[id] = e.innDialog(s, name)
	} else {
		shop := fmt.Sprintf("village_%d", here.Instance)
		e.shops[shop] = e.villageShop(s)
		e.dialogs[id] = &dialog.Dialog{ID: id, Start: "main", Nodes: map[string]*dialog.Node{
			"main": {Speaker: name, Lines: []string{fmt.Sprintf("Welcome to %s. Have a look round.", e.villageShopName(s))},
				Choices: []dialog.Choice{{Text: "Let's trade.", Do: "shop " + shop}, {Text: "Just looking."}}},
		}}
	}
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// innDialog is a village inn keeper's: a bed for the night.
func (e *Explore) innDialog(s *place, name string) *dialog.Dialog {
	cost := fmt.Sprint(villageInnCost)
	return &dialog.Dialog{ID: "village_inn", Start: "main", Nodes: map[string]*dialog.Node{
		"main": {Speaker: name, Lines: []string{fmt.Sprintf("Welcome to %s. A bed's %s coins, and you'll not find a softer one this side of %s.",
			e.villageInnName(s), cost, e.infra.Name(s.S))},
			Choices: []dialog.Choice{
				{Text: "A bed for the night, please. (" + cost + " coins)", If: []string{"item coin " + cost}, Effects: []string{"take coin " + cost}, Do: "rest"},
				{Text: "We can't afford it.", If: []string{"!item coin " + cost}, Next: "broke"},
				{Text: "Not tonight."},
			}},
		"broke": {Speaker: name, Lines: []string{"Then I can't help you. Come back with coins."}},
	}}
}

// villageShop is what a village shop sells: the healing things, and in
// some villages an antidote, smelling salts or a vest.
func (e *Explore) villageShop(s *place) story.Shop {
	sells := []string{"honey_cake", "herb_tonic"}
	for k, it := range []string{"antidote", "smelling_salts", "leather_vest"} {
		if e.villagePick(s, 10+int64(k), 2) == 0 {
			sells = append(sells, it)
		}
	}
	var ok []string
	for _, it := range sells {
		if e.items[it].Price > 0 {
			ok = append(ok, it)
		}
	}
	return story.Shop{Name: e.villageShopName(s), Sells: ok}
}

// villageTalk handles confirm at a generated object (see villageObjects);
// it reports whether it did.
func (e *Explore) villageTalk(ctx *Context, p world.Pos) bool {
	id, ok := e.w.Bump(p)
	if !ok || !p.Map.IsMain() || villageObjects[id].talk == nil {
		return false
	}
	villageObjects[id].talk(e, ctx, p, id)
	return true
}

// addVisitors seats the story's people in the inn the party came into.
func (e *Explore) addVisitors(here world.MapRef, s *place) {
	sp, ok := e.w.Spawn(here.Template, "guest")
	if !ok {
		return
	}
	k := 0
	for _, v := range visitors {
		if v.place != e.infra.Name(s.S) {
			continue
		}
		k++
		n := &NPC{Dialog: v.dialog, active: true, keeper: true}
		n.Name = v.name
		n.Sprite = spriteOf(v.sprite)
		at := sp.Pos
		at.Map = here
		at.Y -= int64(k - 1) // a second visitor sits a seat further up
		n.Place(at, sp.Facing)
		e.npcs = append(e.npcs, n)
	}
}
