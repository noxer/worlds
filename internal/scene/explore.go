package scene

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/gen"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/nav"
	"github.com/noxer/worlds/internal/quest"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

const (
	tile = world.TileSize
	// turnDelay is how long a direction must be held after turning on the
	// spot before the leader starts walking. Tapping only turns.
	turnDelay = 6
	fadeTicks = 14
	// blockedWait is how long path following waits for a blocker to move
	// before replanning.
	blockedWait = 20
)

// NPC is a non-player character placed in a map.
type NPC struct {
	entity.Actor
	Dialog string

	schedule sim.Schedule // daily routine; empty: stays put
	active   bool         // in the party's reach (always true without schedule)
	ambient  bool         // part of the crowd (see crowd.go)
	enemy    string       // the kind of enemy it is (combat rules); "": no enemy
	defeated bool         // beaten in a fight: gone
	wild     string       // a group in the wild: its cell (see wild.go)
	keeper   bool         // a generated inn's or shop's keeper (see villages.go)
	local    bool         // a point of interest's person, there while the party is near (see pois.go)
	busy     bool         // an enemy with something else on its mind: it doesn't attack first
	thing    bool         // not a person: it doesn't turn to who talks to it (see roadside.go)
	home     world.Pos    // a wild group member's spot, which it wanders round
	title    string       // an enemy's own name in a fight (a named beast's)
	hideIf   string       // a story flag that sends it away (a recruit who joined)
	path     []nav.Move
	wait     int
	fails    int // plans that failed in a row (each waits longer before the next)
}

// Explore is the exploration scene: the party walks the world in real time.
// Fights run in this same scene with a turn-based controller instead of
// the real-time one, so they happen on the map itself.
//
// Its state comes in parts, embedded so their fields read as the scene's
// own: what it is made of (kit), what the game has come to (progress,
// which is saved), the party's walking, the camera and the drawing
// layers, the water, the generated interiors, what belongs to the moment,
// and the vehicles.
type Explore struct {
	kit

	party *entity.Party
	npcs  []*NPC
	signs map[world.Pos]string // interactable objects -> dialog id
	bumps map[world.Pos]string // walking into these shows a passive message (dialog id)

	clock sim.Clock
	// home is where the game started: the wild tiers are measured from it,
	// the party wakes there with no inn, taxis and debug travel go there,
	// and Draymoor is looked for round it.
	home   world.Pos
	travel int // the next debug travel destination
	crowd  crowd

	progress
	walkState
	camera
	layers
	waterState
	fogState  // fog, and the lights that clear it (see fog.go)
	bellState // bells, and the echoes of their tunes (see bells.go)
	interiors
	moment
	vehicleState // trains, ferries, buses, taxis, planes (see vehicles.go)

	puzzle   puzzles      // levers, plates, blocks, doors (see puzzle.go)
	pickups  []*pickup    // things to take (see pickup.go)
	musicMap world.MapRef // the map the music was chosen for
	fade     int          // >0 fading out, <0 fading in
	warp     *world.Warp
	debug    bool
}

// kit is what the scene is made of: fixed once it is made.
type kit struct {
	w       *world.World
	planner *nav.Planner
	sheets  *gfx.Sheets
	dialogs dialog.Library
	infra   *infra.Infra // for the crowd and vehicles; nil: neither
	saves   save.Store
	combat  *combat.Rules
	items   map[string]story.Item // the kinds of items, by id
	shops   map[string]story.Shop // the shops, by id
	quests  quest.Book            // the quests (see questlog.go)
	sounds  Sounds                // effects and music; nil: silence (see music.go)
	tiles   sceneTiles            // the scene's own tiles (see tiles.go)

	wild     content.Wild                   // the wild's tiers, sprites and beasts
	villages content.Villages               // generated villages' names, shops and dialogs
	roads    content.Roads                  // what there is beside the roads (see roadside.go)
	stormOff bool                           // no storms (tests)
	presets  map[string]content.DebugPreset // the debug chapter starts
}

// progress is what the game has come to: what a save holds, beside the
// party and the clock (see savegame.go).
type progress struct {
	story      *story.State                  // flags and items (see storystate.go)
	visited    map[infra.ID]infra.Settlement // places the party has been to
	mapZoom    float64                       // the world map's scale when last open, 0: never
	mapNote    string                        // the quest whose text lies over the map
	wounds     map[string]int                // hit points missing, by member (see health.go)
	xp         map[string]int                // experience, by member (see levels.go)
	gear       map[string]map[string]string  // member -> slot -> item worn (see equipment.go)
	inn        world.MapID                   // the inn last slept at (see health.go)
	innInst    uint64                        // its instance (a generated village's inn)
	innBack    world.Pos                     // the way out of that inn, for a generated one
	hasInnBack bool
	back       world.Pos // where the way out of a generated interior leads
	hasBack    bool
	wildBeaten map[string]int64 // wild groups beaten, by cell: when (see wild.go)
	roadDone   map[string]int64 // encounters on the roads done with: when (see roadside.go)
	jobs       []job            // jobs in hand (see jobs.go)
	jobsDone   map[string]bool  // jobs finished, by id, lately
}

// walkState is the party's walking: by keys, or to a tapped tile.
type walkState struct {
	path     []nav.Move
	goal     world.Pos
	hasGoal  bool
	interact *world.Pos // interact with this tile once the goal is reached
	waiting  int
	turnWait int

	riding        bool // the party rides bicycles and scooters
	restoreRiding bool // ride on after the fade (a loaded game)
}

// camera is the view onto the world.
type camera struct {
	// The top-left pixel of the view in the coordinates of the leader's
	// map. On the main map it is not wrapped; everything drawn is placed
	// relative to it with wrap-aware deltas.
	camX, camY   int64
	viewW, viewH int64 // logical screen size

	camLock   *world.Pos // the camera stays on this tile (a fight) instead of the leader
	camBottom int64      // pixels at the bottom of the screen a fight's bar covers
	camTop    int64      // and at the top, its log
}

// layers are the images the world is drawn in (see DrawWorld).
type layers struct {
	rainImg            *ebiten.Image // the rain's pattern (see weather.go)
	groundImg, overImg *ebiten.Image
	fogImg             *ebiten.Image             // see fog.go
	lightImg           *ebiten.Image             // light map, see light.go
	glows              map[float64]*ebiten.Image // glow images by radius
}

// waterState is the water that moves: basins, sluices, the tide and the
// sea-wards.
type waterState struct {
	basins     map[string]*basin // water levels (see basins.go)
	looks      *world.Looks      // how the main map's ground is drawn
	floods     *floodTiles       // their tiles, once there are any (see edges.go)
	sluices    []*sluice
	tideStones map[world.Pos]bool // where the tide can be read and waited for (see tides.go)
	holding    int                // ticks a finger has led the party (see touch.go)
	sails      []world.Pos        // the windmills' (see night.go)
	wards      []*ward            // the sea-wards (see archive.go)
}

// interiors are the generated places the party goes into.
type interiors struct {
	waysBack map[world.Pos]bool // generated interiors' ways out (see villages.go)
	cave     *gen.CavePlan      // the plan of the cave last in (see caves.go)
	caveRef  world.MapRef
	lastMain world.Pos // the party's last place outside (for the world map)
}

// moment is what belongs to the moment rather than to the game: it is
// forgotten when a game is loaded.
type moment struct {
	// notice is a passive message (e.g. "The door is locked."). It does not
	// block input and disappears when the leader moves or turns away.
	notice        *notice
	pendingNotice string                // shown when the fade is over
	rested        bool                  // the party has just rested, and may have something to say
	toasts        []toast               // banners waiting to be shown; the first is on show
	toastAge      int                   // ticks the first banner has been shown
	stack         *Stack                // the scenes this one is in, since its first update
	pendingBattle *NPC                  // an enemy that starts a fight on the next tick
	calm          int                   // ticks left in which no enemy picks a fight (after running away)
	atTitle       bool                  // the title screen is up
	sinceSave     int                   // ticks since the game last saved itself (see autosave.go)
	saveSoon      bool                  // it should, as soon as it can
	encounters    map[string]*encounter // on the roads near the party, by cell (see roadside.go)
}

// ExploreConfig holds everything the exploration scene needs.
type ExploreConfig struct {
	World   *world.World
	Sheets  *gfx.Sheets
	Dialogs dialog.Library
	Party   *entity.Party
	Start   world.Spawn
	Clock   sim.Clock             // game time at the start
	Infra   *infra.Infra          // settlements, for the crowd (nil: nobody about)
	Saves   save.Store            // where the menu saves and loads (nil: no saving)
	Combat  *combat.Rules         // the rules of fights (nil: enemies just stand there)
	Items   map[string]story.Item // the kinds of items, by id
	Shops   map[string]story.Shop // the shops, by id
	Sounds  Sounds                // effects and music; nil: silence
	Quests  quest.Book            // the quests

	Wild     content.Wild                   // the open country's enemies and loot (needed with Infra)
	Villages content.Villages               // the generated places' people and shops (needed with Infra)
	Roads    content.Roads                  // what there is beside the roads
	Presets  map[string]content.DebugPreset // the debug keys' chapter starts
}

// NewExplore creates the exploration scene and spawns NPCs from all maps.
func NewExplore(cfg ExploreConfig) (*Explore, error) {
	e := &Explore{
		kit: kit{
			w:       cfg.World,
			planner: nav.NewPlanner(cfg.World),
			sheets:  cfg.Sheets,
			dialogs: cfg.Dialogs,
			infra:   cfg.Infra,
			saves:   cfg.Saves,
			combat:  cfg.Combat,
			items:   cfg.Items,
			shops:   cfg.Shops,
			quests:  cfg.Quests,
			sounds:  cfg.Sounds,

			wild:     cfg.Wild,
			villages: cfg.Villages,
			roads:    cfg.Roads,
			presets:  cfg.Presets,
		},
		party: cfg.Party,
		clock: cfg.Clock,
		crowd: newCrowd(),
		signs: map[world.Pos]string{},
		bumps: map[world.Pos]string{},

		progress: progress{
			story:   story.New(),
			visited: map[infra.ID]infra.Settlement{},
		},
		vehicleState: newVehicleState(),
	}
	if e.infra != nil && (len(e.wild.Tiers) == 0 || len(e.villages.KeeperNames) == 0) {
		return nil, fmt.Errorf("generated places need the wild's and the villages' content")
	}
	var cartStops []world.Pos
	for _, o := range e.w.Objects() {
		if ok, err := e.addWater(o); ok {
			if err != nil {
				return nil, err
			}
			continue
		}
		if ok, err := e.addFog(o); ok {
			if err != nil {
				return nil, err
			}
			continue
		}
		if ok, err := e.addBell(o); ok {
			if err != nil {
				return nil, err
			}
			continue
		}
		if ok, err := e.addPiece(o); ok {
			if err != nil {
				return nil, err
			}
			continue
		}
		switch o.Type {
		case "npc":
			if o.Tile.Empty() {
				return nil, fmt.Errorf("%v: npc %q must be a tile object", o.Pos, o.Name)
			}
			facing := world.Down
			if f := o.Props.String("facing"); f != "" {
				var ok bool
				if facing, ok = world.ParseDir(f); !ok {
					return nil, fmt.Errorf("%v: npc %q: unknown facing %q", o.Pos, o.Name, f)
				}
			}
			n := &NPC{Dialog: o.Props.String("dialog"), enemy: o.Props.String("enemy"), active: true, hideIf: o.Props.String("hide_if")}
			n.Name = o.Name
			var err error
			if n.Sprite, err = entity.SpriteOf(e.w.Tilesets(), o.Tile); err != nil {
				return nil, fmt.Errorf("%v: npc %q: %w", o.Pos, o.Name, err)
			}
			n.Place(o.Pos, facing)
			if s := o.Props.String("schedule"); s != "" {
				sch, err := sim.ParseSchedule(e.w, s)
				if err != nil {
					return nil, fmt.Errorf("%v: npc %q: %w", o.Pos, o.Name, err)
				}
				n.schedule, n.active = sch, false // placed when in reach
			}
			if n.enemy != "" {
				// An enemy beaten is remembered by its name.
				for _, m := range e.npcs {
					if m.enemy != "" && m.Name == n.Name {
						return nil, fmt.Errorf("%v: two enemies are called %q", o.Pos, o.Name)
					}
				}
			}
			e.npcs = append(e.npcs, n)
		case "ward":
			if err := e.addWard(o); err != nil {
				return nil, err
			}
		case "ward_glow": // a whole ward that only glows, until its flag is set
			e.wards = append(e.wards, &ward{pos: o.Pos, flag: o.Props.String("until"), glow: true})
		case "sails":
			e.sails = append(e.sails, o.Pos)
		case "tide_stone":
			if e.tideStones == nil {
				e.tideStones = map[world.Pos]bool{}
			}
			e.tideStones[o.Pos] = true
			e.w.SetBlocked(o.Pos, true)
		case "sign":
			e.signs[o.Pos] = o.Props.String("dialog")
		case "cart_stop":
			cartStops = append(cartStops, o.Pos)
		case "way_back":
			if e.waysBack == nil {
				e.waysBack = map[world.Pos]bool{}
			}
			e.waysBack[o.Pos] = true
		case "pickup":
			if err := e.addPickup(o); err != nil {
				return nil, err
			}
		}
		if id := o.Props.String("bump"); id != "" {
			if e.dialogs[id] == nil {
				return nil, fmt.Errorf("%v: object %q: unknown bump dialog %q", o.Pos, o.Name, id)
			}
			for y := int64(0); y < o.H; y++ {
				for x := int64(0); x < o.W; x++ {
					if p, ok := e.w.Offset(o.Pos, x, y); ok {
						e.bumps[p] = id
					}
				}
			}
		}
	}
	if err := e.resolveTiles(); err != nil {
		return nil, err
	}
	if err := e.addCartStops(cartStops); err != nil {
		return nil, err
	}
	if err := e.wireFog(); err != nil {
		return nil, err
	}
	if err := e.wireWater(); err != nil {
		return nil, err
	}
	if err := e.wirePuzzles(); err != nil {
		return nil, err
	}
	if err := e.wireBells(); err != nil {
		return nil, err
	}
	for _, pf := range e.w.Prefabs() {
		for _, o := range pf.Objects {
			if id := o.Props.String("bump"); id != "" && e.dialogs[id] == nil {
				return nil, fmt.Errorf("prefab %s: object %q: unknown bump dialog %q", pf.Name, o.Name, id)
			}
		}
	}
	facing := world.Down
	if cfg.Start.HasFacing {
		facing = cfg.Start.Facing
	}
	e.party.PlaceAll(cfg.Start.Pos, facing)
	e.home = cfg.Start.Pos
	return e, nil
}

func (e *Explore) npcAt(p world.Pos) *NPC {
	for _, n := range e.npcs {
		if n.active && n.Pos == p {
			return n
		}
	}
	return nil
}

// mainPos is the tile (x, y) of the main map.
func mainPos(x, y int64) world.Pos { return world.Pos{Map: world.Main, X: x, Y: y} }

// dist2 is the square of the distance from a to b (the shortest way round
// on the main map), for finding the nearest of things; 0 if they are on
// different maps.
func (e *Explore) dist2(a, b world.Pos) int64 {
	dx, dy, _ := e.w.Delta(a, b)
	return dx*dx + dy*dy
}

// npcByName returns the NPC called name, if any.
func (e *Explore) npcByName(name string) *NPC {
	for _, n := range e.npcs {
		if n.Name == name {
			return n
		}
	}
	return nil
}

// removeNPCs takes away the NPCs drop says to, keeping the others in
// order.
func (e *Explore) removeNPCs(drop func(*NPC) bool) {
	kept := e.npcs[:0]
	for _, n := range e.npcs {
		if !drop(n) {
			kept = append(kept, n)
		}
	}
	clear(e.npcs[len(kept):]) // let the dropped go
	e.npcs = kept
}

func (e *Explore) blocked(p world.Pos) bool {
	if _, ok := e.vehicleAt(p); ok {
		return true
	}
	if _, ok := e.ranks[p]; ok {
		return true
	}
	return e.npcAt(p) != nil
}

// mode is how the party currently travels.
func (e *Explore) mode() nav.Mode {
	if e.riding {
		return nav.Ride
	}
	return nav.Foot
}

// enterable reports whether the party can step onto p in its current mode,
// ignoring NPCs.
func (e *Explore) enterable(p world.Pos) bool {
	_, ok := nav.StepTicks(e.w, p, e.mode())
	return ok
}

func (e *Explore) walkable(p world.Pos) bool { return e.enterable(p) && !e.blocked(p) }

// ticksFor returns the duration of a party member's step onto p. Members
// still in the water when the party mounts swim until they reach land.
func (e *Explore) ticksFor(p world.Pos) int {
	if t, ok := nav.StepTicks(e.w, p, e.mode()); ok {
		return t
	}
	if t, ok := nav.StepTicks(e.w, p, nav.Foot); ok {
		return t
	}
	return entity.StepTicks
}

// setRiding mounts or dismounts the party. Mounting is only possible on land
// on the main map; otherwise a notice explains why.
func (e *Explore) setRiding(on bool) {
	if !on {
		e.riding = false
		return
	}
	l := e.party.Leader()
	switch {
	case !l.Pos.Map.IsMain():
		e.say("You can't ride indoors.")
	case !nav.CanRide(e.w, l.Pos):
		e.say("You can't ride here.")
	default:
		e.riding = true
		e.notice = nil
	}
}

// say shows a passive notice that disappears when the party moves or turns.
func (e *Explore) say(text string) {
	l := e.party.Leader()
	e.notice = &notice{text: text, at: l.Pos, facing: l.Facing}
}

// tell is say for what a press just did, where the next press would undo it
// (a lamp, a lever): the next press only puts the message away.
func (e *Explore) tell(text string) {
	e.say(text)
	e.notice.read = true
}

// Update implements Scene.
func (e *Explore) Update(ctx *Context) {
	in := ctx.Input
	e.stack = ctx.stack
	if in.Pressed(input.Debug) {
		e.debug = !e.debug
		debugOverlay = e.debug
	}
	if e.debug && in.Pressed(input.DebugTravel) && e.fade == 0 {
		e.debugTravel()
	}
	if e.debug && in.Pressed(input.DebugChapter) && e.fade == 0 {
		e.debugChapter()
	}
	if e.debug && in.Pressed(input.DebugTime) {
		e.clock.Advance(60)
	}
	if e.fade != 0 {
		e.holding = 0
		e.updateFade()
		e.updateCamera(ctx)
		return
	}
	e.outOfFog()
	if n := e.pendingBattle; n != nil {
		e.pendingBattle = nil
		if b := newBattle(e, n); b != nil {
			e.cancelPath()
			ctx.Push(b)
			return
		}
	}
	if e.talkAfterRest(ctx) {
		return
	}
	if in.Pressed(input.Menu) || in.Pressed(input.Cancel) {
		e.cancelPath()
		ctx.Push(NewMenu(e, e.saves))
		return
	}
	if in.Pressed(input.Map) {
		e.cancelPath()
		ctx.Push(NewWorldMap(e))
		return
	}

	// Taps are accepted while walking; the new goal is picked up as soon as
	// the leader reaches the next tile.
	if p, ok := in.Tap(); ok {
		if p.In(cornerButton(ctx.W, 0)) { // the menu button
			e.cancelPath()
			ctx.Push(NewMenu(e, e.saves))
			return
		}
		if p.In(cornerButton(ctx.W, 1)) { // the map button
			e.cancelPath()
			ctx.Push(NewWorldMap(e))
			return
		}
		if !e.tapToast(p, ctx.W, ctx.H) {
			e.tapAt(p)
			e.holding = 1
		}
	}
	e.followFinger(in)

	if l := e.party.Leader(); l.Pos.Map.IsMain() {
		e.lastMain = l.Pos
	}
	arrived := e.party.Update()
	e.updatePuzzles()
	e.updateNPCs()
	e.updateBells()
	e.updateCrowd()
	e.updateVehicles()
	leader := e.party.Leader()
	if e.clock.Ticks()%60 == 0 {
		e.updateWild()
		e.updateTides()
		e.rideHint()
		e.cartHint()
		e.updatePOIs()
		e.updateRoads(false)
		e.jobThings()
		e.updateJobs()
	}
	if e.calm > 0 {
		e.calm--
	}
	e.updateKeepers()
	e.updateCave()
	e.updateHidden()
	e.updateWander()
	e.updateWalkers()
	e.updateWeather()
	e.updateMusic()
	if arrived || e.clock.Ticks()%20 == 0 {
		e.lookOut()
	}
	if e.clock.Ticks()%questsEvery == 0 {
		e.updateQuests()
	}
	e.tickToasts()
	e.tickAutosave()
	if arrived {
		if wp := e.w.WarpAt(leader.Pos); wp != nil && e.w.Terrain(wp.To) == world.Deep {
			// The way out is under the sea (the Gullet's mouth at high
			// tide): not until it turns.
			e.cancelPath()
			e.sfx("refuse")
			e.say("The way out is under the sea. " + e.tideTextAt())
			return
		}
		if wp := e.w.WarpAt(leader.Pos); wp != nil {
			if e.hasGoal && leader.Pos == e.goal {
				// The door was where the party was going: through it, the
				// walk is over (going on would lead back out to it).
				e.cancelPath()
			}
			e.goThrough(wp.To, wp.Facing, wp.HasFacing)
			return
		}
		if e.isWayBack(leader.Pos) {
			e.cancelPath()
			e.leaveVillage()
			return
		}
	}
	if !leader.Moving() {
		if in.Pressed(input.Ride) {
			e.cancelPath()
			e.setRiding(!e.riding)
		}
		e.control(ctx, arrived)
	}
	e.w.Prefetch(leader.Pos, leader.Facing, leader.Moving())
	if n := e.notice; n != nil && (leader.Moving() || leader.Pos != n.at || leader.Facing != n.facing) {
		e.notice = nil
	}
	e.updateCamera(ctx)
}

// drawHails draws what people by the road call out, over their heads.
func (e *Explore) drawHails(dst *ebiten.Image) {
	if e.camLock != nil || e.atTitle || e.notice != nil {
		return
	}
	for n, text := range e.hailsOut() {
		x, y := e.screen(n.Pos.Map, n.Pos.X*tile+tile/2, n.Pos.Y*tile)
		w := gfx.TextWidth(text) + 2*boxPad
		h := gfx.LineHeight + boxPad
		top, right := max(y-2-h, 2), dst.Bounds().Dx()-2
		if b := cornerButton(dst.Bounds().Dx(), 1); top < b.Max.Y+2 {
			right = b.Min.X - 2 // beside the buttons
		}
		x0 := max(min(x-w/2, right-w), 2)
		box := image.Rect(x0, top, x0+w, top+h)
		if y < -tile || y > dst.Bounds().Dy()+tile || x < -tile || x > dst.Bounds().Dx()+tile {
			continue
		}
		gfx.Box(dst, box)
		gfx.Text(dst, text, box.Min.X+boxPad, box.Min.Y+boxPad/2, gfx.ColorInk)
	}
}

// notice is a passive message shown while the leader stays put.
type notice struct {
	speaker, text string
	at            world.Pos
	facing        world.Dir
	read          bool // Confirm puts it away, and does nothing else
}

// bump shows the bump message of the object at p, if it has one.
func (e *Explore) bump(p world.Pos) {
	if e.fogBump(p) || e.bellBump(p) || e.puzzleBump(p) {
		return
	}
	if n := e.npcAt(p); n != nil && n.enemy != "" && e.combat != nil {
		e.pendingBattle = n // walking into an enemy attacks it
		return
	}
	if e.villageBump(p) {
		return
	}
	if e.vehicleBump(p) {
		return
	}
	id, ok := e.bumps[p]
	if !ok {
		if id, ok = e.w.Bump(p); !ok || e.dialogs[id] == nil {
			return
		}
	}
	l := e.party.Leader()
	if e.notice != nil && e.notice.at == l.Pos && e.notice.facing == l.Facing {
		return // already showing
	}
	start := e.dialogs[id].Nodes[e.dialogs[id].Start]
	e.notice = &notice{speaker: start.Speaker, text: start.Lines[0], at: l.Pos, facing: l.Facing}
}

// warpTo fades out and, once the screen is black, moves the party to to,
// facing facing if hasFacing (otherwise the way the leader faced).
func (e *Explore) warpTo(to world.Pos, facing world.Dir, hasFacing bool) {
	e.warp = &world.Warp{To: to, Facing: facing, HasFacing: hasFacing}
	e.fade = fadeTicks
}

// warpToSpawn warps to a spawn, in an instance of its map (0: the map
// itself).
func (e *Explore) warpToSpawn(sp world.Spawn, inst uint64) {
	to := sp.Pos
	if inst != 0 {
		to.Map.Instance = inst
	}
	e.warpTo(to, sp.Facing, sp.HasFacing)
}

// goThrough goes through a door: its sound, then the warp.
func (e *Explore) goThrough(to world.Pos, facing world.Dir, hasFacing bool) {
	e.sfx("door")
	e.warpTo(to, facing, hasFacing)
}

// enterFrom goes in at a door on the main map to a spawn, in an instance
// of its map (0: the map itself); the way back out leads to the step in
// front of the door. It reports whether it did.
func (e *Explore) enterFrom(door world.Pos, sp world.Spawn, inst uint64) bool {
	step, ok := e.w.Neighbor(door, world.Down)
	if !ok {
		return false
	}
	e.back, e.hasBack = step, true
	e.sfx("door")
	e.warpToSpawn(sp, inst)
	return true
}

func (e *Explore) updateFade() {
	if e.fade > 0 {
		e.fade--
		if e.fade == 0 {
			// Fully black: move the party, then fade back in.
			facing := e.party.Leader().Facing
			if e.warp.HasFacing {
				facing = e.warp.Facing
			}
			if from := e.party.Leader().Pos.Map; from != e.warp.To.Map {
				e.resetBlocks(from)
				e.saveSoon = true
				e.rung, e.playing = nil, nil
			}
			e.party.PlaceAll(e.warp.To, facing)
			e.refreshReach() // while the screen is black
			e.updateRoads(true)
			e.riding = e.restoreRiding // everyone gets off at a door (unless loading)
			e.restoreRiding = false
			e.warp = nil
			e.path = nil // the next leg is planned from the new position
			e.fade = -fadeTicks
		}
		return
	}
	e.fade++
	if e.fade == 0 && e.pendingNotice != "" {
		e.say(e.pendingNotice)
		e.pendingNotice = ""
	}
}

// control handles input and path following while the leader stands still.
func (e *Explore) control(ctx *Context, justArrived bool) {
	in := ctx.Input
	leader := e.party.Leader()

	if in.Pressed(input.Confirm) {
		e.cancelPath()
		if n := e.notice; n != nil && n.read && n.at == leader.Pos && n.facing == leader.Facing {
			e.notice = nil
			return
		}
		if front, ok := e.w.Neighbor(leader.Pos, leader.Facing); ok {
			e.talk(ctx, front)
		}
		return
	}
	if d, ok := in.Dir(); ok {
		e.cancelPath()
		switch {
		case d != leader.Facing && !justArrived && in.DirPressed():
			leader.Facing = d
			e.turnWait = turnDelay
		case e.turnWait > 0:
			e.turnWait--
		default:
			e.tryStep(d)
		}
		return
	}
	e.turnWait = 0
	e.followPath(ctx)
}

func (e *Explore) tryStep(d world.Dir) bool {
	leader := e.party.Leader()
	leader.Facing = d
	to, ok := e.w.Neighbor(leader.Pos, d)
	if b := e.pieceAt(to, pzBlock); ok && b != nil && !e.riding && e.pushBlock(b, d) {
		e.party.Step(e.w, d, to, e.ticksFor) // after the crate
		e.sfx("step")
		return true
	}
	if !ok || !e.walkable(to) {
		if ok && !e.w.Solid(to) && !e.blocked(to) {
			switch t := e.w.Terrain(to); {
			case e.riding && t.IsWater():
				e.say("You can't ride into the water.")
			case t == world.Deep:
				e.say("The water is too deep to swim.")
			}
		}
		if ok {
			e.bump(to)
		}
		return false
	}
	e.party.Step(e.w, d, to, e.ticksFor)
	e.sfx("step")
	return true
}

func (e *Explore) cancelPath() {
	e.path, e.hasGoal, e.interact = nil, false, nil
}

// tallBoards are the bump ids of objects two tiles tall, drawn above
// their post.
var tallBoards = map[string]bool{"notice_board": true, "station": true, "airport": true, "bus_stop": true}

// tapAt converts a tap to a tile on the current region and walks there.
func (e *Explore) tapAt(p image.Point) {
	m := e.party.Leader().Pos.Map
	tx, ty := geom.FloorDiv(e.camX+int64(p.X), tile), geom.FloorDiv(e.camY+int64(p.Y), tile)
	target, ok := e.w.Normalize(world.Pos{Map: m, X: tx, Y: ty})
	if !ok {
		return
	}
	// A tall board (a notice board, a timetable) is drawn a tile above its
	// post: tapping the board means the post.
	if below, ok := e.w.Neighbor(target, world.Down); ok {
		if _, here := e.w.Bump(target); !here {
			if id, ok := e.w.Bump(below); ok && tallBoards[id] {
				target = below
			}
		}
	}
	target = e.nearTap(p, target)
	if l := e.party.Leader(); target == l.Pos && !l.Moving() {
		// Tapping the leader gets on or off the bikes.
		e.cancelPath()
		e.setRiding(!e.riding)
		return
	}
	e.goTo(target)
}

// goTo walks the party to target, which may be anywhere in the world: the
// planner routes across map edges and through warps. If target holds an NPC
// or a sign, the party walks next to it and talks. When riding and the
// target can only be reached on foot (water, a swim on the way), the party
// gets off the bikes first.
func (e *Explore) goTo(target world.Pos) {
	e.cancelPath()
	if e.tryGoTo(target) {
		return
	}
	if e.riding {
		e.riding = false
		if e.tryGoTo(target) {
			return
		}
		e.riding = true
	}
	// Say why nothing happens; if the spot itself is plainly blocked (a
	// tree, a wall, deep water), walk up to it.
	if e.fogged[target] {
		e.say("Nothing to be seen there but fog.")
	} else if e.canArrive(target) || e.npcAt(target) != nil {
		e.say("There's no way there.")
	} else {
		e.goBeside(target)
	}
}

// goBeside walks to the free tile nearest to target, if there is one close
// by and the party isn't as near already.
func (e *Explore) goBeside(target world.Pos) {
	const within = 3
	type spot struct {
		p world.Pos
		d int64
	}
	var spots []spot
	l := e.party.Leader()
	here := e.dist2(l.Pos, target)
	for dy := int64(-within); dy <= within; dy++ {
		for dx := int64(-within); dx <= within; dx++ {
			p, ok := e.w.Offset(target, dx, dy)
			if d := dx*dx + dy*dy; ok && d < here && e.canArrive(p) && e.w.WarpAt(p) == nil {
				spots = append(spots, spot{p, d})
			}
		}
	}
	slices.SortStableFunc(spots, func(a, b spot) int {
		return cmp.Or(cmp.Compare(a.d, b.d), cmp.Compare(e.dist2(l.Pos, a.p), e.dist2(l.Pos, b.p)))
	})
	for _, s := range spots[:min(len(spots), 8)] {
		if e.tryGoTo(s.p) {
			return
		}
	}
}

// canArrive reports whether the party can end a trip on p: free of NPCs and
// enterable in the mode it will arrive in. On another map that is on foot,
// since the party dismounts at the door on the way.
func (e *Explore) canArrive(p world.Pos) bool {
	m := e.mode()
	if p.Map != e.party.Leader().Pos.Map {
		m = nav.Foot
	}
	_, ok := nav.StepTicks(e.w, p, m)
	return ok && !e.blocked(p)
}

// tryGoTo sets target as the goal if it is reachable in the current mode.
func (e *Explore) tryGoTo(target world.Pos) bool {
	leader := e.party.Leader()
	_, isSign := e.signs[target]
	if e.pieceAt(target, pzLever) != nil || e.pickupAt(target) != nil || e.sluiceAt(target) != nil || e.wardAt(target) != nil ||
		e.isLight(target) || e.bellAt(target) != nil || e.echoAt(target) != nil || e.pieceAt(target, pzPeal) != nil ||
		e.pieceAt(target, pzLock) != nil || e.tideStones[target] {
		isSign = true // tapping a lever or a pickup walks up to it and uses it
	}
	if e.fogged[target] && !e.isLight(target) {
		return false
	}
	if c, ok := e.vehicleAt(target); ok && !c.st.Moving {
		isSign = true // tapping a waiting cart, train, bus or ferry gets in
	}
	if isVehicleExit(e.bumps[target]) {
		isSign = true // and tapping its doors from inside gets off
	}
	if _, ok := e.w.Bump(target); ok {
		isSign = true // tapping a generated door walks up to it
	}
	if e.npcAt(target) != nil || isSign {
		// Walk to the closest free neighbour, then interact.
		best, bestLen := world.Pos{}, -1
		for _, d := range world.Dirs {
			n, ok := e.w.Neighbor(target, d)
			if !ok || !e.canArrive(n) || e.w.WarpAt(n) != nil {
				continue
			}
			if n == leader.Pos {
				best, bestLen = n, 0
				break
			}
			if moves, ok := e.planner.Plan(leader.Pos, n, e.mode(), e.blocked); ok && (bestLen < 0 || len(moves) < bestLen) {
				best, bestLen = n, len(moves)
			}
		}
		if bestLen < 0 {
			return false
		}
		e.goal, e.hasGoal, e.interact = best, true, &target
		return true
	}
	if !e.canArrive(target) {
		return false
	}
	if _, ok := e.planner.Plan(leader.Pos, target, e.mode(), e.blocked); !ok {
		return false
	}
	e.goal, e.hasGoal = target, true
	return true
}

func (e *Explore) followPath(ctx *Context) {
	if !e.hasGoal {
		return
	}
	leader := e.party.Leader()
	if leader.Pos == e.goal {
		if e.interact != nil {
			target := *e.interact
			if d, ok := e.w.DirBetween(leader.Pos, target); ok {
				leader.Facing = d
			}
			e.cancelPath()
			e.talk(ctx, target)
			return
		}
		e.cancelPath()
		return
	}
	if len(e.path) == 0 {
		moves, ok := e.planner.Plan(leader.Pos, e.goal, e.mode(), e.blocked)
		if !ok || len(moves) == 0 {
			e.cancelPath()
			return
		}
		e.path = moves
	}
	m := e.path[0]
	if next, ok := e.w.Neighbor(leader.Pos, m.Dir); !ok || next != m.To {
		e.path = nil // out of sync, replan next tick
		return
	}
	if !e.enterable(m.To) {
		e.path = nil // the mode changed; replan
		return
	}
	if !e.walkable(m.To) {
		leader.Facing = m.Dir
		e.waiting++
		if e.waiting >= blockedWait {
			e.waiting = 0
			e.path = nil
		}
		return
	}
	e.waiting = 0
	e.path = e.path[1:]
	e.party.Step(e.w, m.Dir, m.To, e.ticksFor)
	e.sfx("step")
}

// talk starts the conversation with whoever or whatever is at p.
func (e *Explore) talk(ctx *Context, p world.Pos) {
	if e.useLight(ctx, p) {
		return
	}
	if e.fogged[p] { // whatever is in it can't be seen, let alone reached
		e.fogBump(p)
		return
	}
	if e.useBell(p) {
		return
	}
	if e.pieceAt(p, pzPeal) != nil {
		e.puzzleBump(p)
		return
	}
	if l := e.pieceAt(p, pzLever); l != nil {
		e.pullLever(l)
		return
	}
	if l := e.pieceAt(p, pzLock); l != nil {
		e.tryLock(l)
		return
	}
	if s := e.sluiceAt(p); s != nil {
		e.turnSluice(s)
		return
	}
	if w := e.wardAt(p); w != nil {
		e.touchWard(w)
		return
	}
	if e.tideStones[p] {
		e.tideStoneTalk(ctx)
		return
	}
	if pk := e.pickupAt(p); pk != nil {
		e.take(pk)
		return
	}
	if e.vehicleTalk(ctx, p) {
		return
	}
	if e.villageTalk(ctx, p) {
		return
	}
	id := ""
	if n := e.npcAt(p); n != nil && n.enemy != "" && e.combat != nil {
		e.pendingBattle = n
		return
	} else if n != nil {
		id = n.Dialog
		if d, ok := e.w.DirBetween(p, e.party.Leader().Pos); ok {
			if !n.thing {
				n.Facing = d
			}
		}
	} else if s, ok := e.signs[p]; ok {
		id = s
	} else if s, ok := e.w.Bump(p); ok {
		id = s // a generated object, such as a locked door
	}
	d := e.dialogs[id]
	if d == nil {
		return
	}
	e.notice = nil
	e.converse(ctx, d)
}

// pixel returns the top-left pixel of an actor in its map's coordinates
// (unwrapped), following its step but without the walk hop.
func (e *Explore) pixel(a *entity.Actor) (x, y int64) {
	dx, dy := a.Offset()
	return a.Pos.X*tile + int64(dx), a.Pos.Y*tile + int64(dy)
}

// screen converts a pixel position on the leader's map to screen
// coordinates. On the main map the shortest way around the world is used, so
// things across the seam appear next to each other.
func (e *Explore) screen(m world.MapRef, px, py int64) (int, int) {
	w, h, wraps := e.w.Size(m)
	if wraps {
		return int(geom.WrapDelta(e.camX, px, w*tile)), int(geom.WrapDelta(e.camY, py, h*tile))
	}
	return int(px - e.camX), int(py - e.camY)
}

func (e *Explore) updateCamera(ctx *Context) {
	e.viewW, e.viewH = int64(ctx.W), int64(ctx.H)
	l := e.party.Leader()
	x, y := e.pixel(l)
	above, below := int64(0), int64(0) // a fight's log and bar: what is under them can't be seen
	if c := e.camLock; c != nil {
		x, y = c.X*tile, c.Y*tile
		above, below = e.camTop, e.camBottom
	}
	e.camX = x + tile/2 - int64(ctx.W)/2
	e.camY = y + tile/2 - (int64(ctx.H)-below-above)/2 - above
	if w, h, wraps := e.w.Size(l.Pos.Map); !wraps {
		// The camera may look past the edges, so nothing is left under
		// the log or the bar.
		e.camX = clampCam(e.camX, w*tile, int64(ctx.W))
		e.camY = clampCam(e.camY+above, h*tile+above+below, int64(ctx.H)) - above
	}
}

// clampCam keeps the view inside a detail map, or centres the map if it is
// smaller than the screen.
func clampCam(c, size, view int64) int64 {
	if size <= view {
		return -(view - size) / 2
	}
	return max(0, min(c, size-view))
}

// pixelAt is the exact top-left pixel of an actor at a fraction alpha
// (0..1) of the way to the next tick, in its map's coordinates (unwrapped),
// including the walk hop for walkers on land.
func (e *Explore) pixelAt(a *entity.Actor, alpha float64, riding bool) (x, y float64, swimming bool) {
	swimming = e.w.Terrain(a.Pos) == world.Shallow
	dx, dy := a.OffsetAt(alpha)
	x, y = float64(a.Pos.X*tile)+dx, float64(a.Pos.Y*tile)+dy
	if !swimming && !riding {
		y += float64(a.Hop()) // only walkers on land hop
	}
	return x, y, swimming
}

// cameraAt is the camera's exact top-left pixel at a fraction alpha of the
// way to the next tick: it follows the leader's exact position, so the
// leader stays still on screen and the world scrolls evenly at any speed.
func (e *Explore) cameraAt(alpha float64) (cx, cy float64) {
	l := e.party.Leader()
	x, y, _ := e.pixelAt(l, alpha, true) // the camera ignores the hop
	above, below := int64(0), int64(0)
	if c := e.camLock; c != nil {
		x, y = float64(c.X*tile), float64(c.Y*tile)
		above, below = e.camTop, e.camBottom
	}
	cx = x + tile/2 - float64(e.viewW)/2
	cy = y + tile/2 - float64(e.viewH-below-above)/2 - float64(above)
	if w, h, wraps := e.w.Size(l.Pos.Map); !wraps {
		cx = float64(clampCam(int64(math.Floor(cx)), w*tile, e.viewW)) + clampFrac(cx, w*tile, e.viewW)
		ch := h*tile + above + below
		cy += float64(above)
		cy = float64(clampCam(int64(math.Floor(cy)), ch, e.viewH)) + clampFrac(cy, ch, e.viewH) - float64(above)
	}
	return cx, cy
}

// clampFrac keeps the fractional part of a camera coordinate unless the
// camera is pinned at a detail map's edge (or the map is centred).
func clampFrac(c float64, size, view int64) float64 {
	f := c - math.Floor(c)
	i := int64(math.Floor(c))
	if size <= view || i <= 0 || i >= size-view {
		return 0
	}
	return f
}

// screenAt converts a map pixel to a position relative to the camera, the
// shortest way around the world on the main map.
func (e *Explore) screenAt(m world.MapRef, px, py, cx, cy float64) (float64, float64) {
	w, h, wraps := e.w.Size(m)
	if wraps {
		return geom.WrapF(px-cx, float64(w*tile)), geom.WrapF(py-cy, float64(h*tile))
	}
	return px - cx, py - cy
}

// placement returns where an actor is drawn relative to the exact camera at
// alpha, in game pixels, and whether it is swimming.
func (e *Explore) placement(a *entity.Actor, riding bool, alpha float64) (x, y float64, swimming bool) {
	px, py, swimming := e.pixelAt(a, alpha, riding)
	cx, cy := e.cameraAt(alpha)
	x, y = e.screenAt(a.Pos.Map, px, py, cx, cy)
	return x, y, swimming
}

// worldMargin is the extra border of the tile layers, in game pixels.
const worldMargin = 2

// DrawWorld draws the map and its actors onto the physical screen. scale is
// the integer size of a game pixel on screen, off the letterbox offset, and
// alpha the fraction of the way to the next tick (time since the last
// update), so motion follows real time between ticks.
//
// Tiles are drawn pixel-perfect at game resolution into two layers (ground
// and decoration; overhead), each scaled up and shifted by the camera's
// fraction of a pixel. Actors are drawn between them at their exact
// positions, at screen resolution. The fog goes over them (see fog.go).
// Last, the light map of the time of day
// is multiplied over everything (see light.go).
func (e *Explore) DrawWorld(screen *ebiten.Image, scale, offX, offY int, alpha float64) {
	m := int64(worldMargin)
	w, h := int(e.viewW+2*m), int(e.viewH+2*m)
	e.groundImg = ensureImage(e.groundImg, w, h)
	e.overImg = ensureImage(e.overImg, w, h)
	cx, cy := e.cameraAt(alpha)
	ix, iy := math.Floor(cx), math.Floor(cy)
	saveX, saveY := e.camX, e.camY
	e.camX, e.camY = int64(ix)-m, int64(iy)-m
	mp := e.party.Leader().Pos.Map
	e.groundImg.Fill(gfx.ColorVoid)
	e.clearWindows(e.groundImg, mp.Template, alpha)
	e.drawLayers(e.groundImg, mp, false)
	e.overImg.Clear()
	e.drawLayers(e.overImg, mp, true)
	e.fogImg = ensureImage(e.fogImg, w, h)
	e.fogImg.Clear()
	foggy := e.drawFog(e.fogImg, mp)
	lit := e.drawLight(mp, w, h)
	e.camX, e.camY = saveX, saveY

	s := float64(scale)
	layer := func(img *ebiten.Image, blend ebiten.Blend) {
		op := &ebiten.DrawImageOptions{Blend: blend}
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(float64(offX)+math.Round((ix-cx-float64(m))*s), float64(offY)+math.Round((iy-cy-float64(m))*s))
		screen.DrawImage(img, op)
	}
	e.drawOutside(screen, mp.Template, s, float64(offX), float64(offY), cx, cy, alpha)
	if !mp.IsMain() && !e.aboveClouds(alpha) {
		e.drawRain(screen, s, float64(offX), float64(offY), cx, cy, alpha) // the inside goes over it
	}
	layer(e.groundImg, ebiten.BlendSourceOver)
	e.drawActors(screen, mp, s, float64(offX), float64(offY), alpha)
	layer(e.overImg, ebiten.BlendSourceOver)
	if foggy {
		layer(e.fogImg, ebiten.BlendSourceOver)
	}
	if lit {
		layer(e.lightImg, multiply)
	}
	if mp.IsMain() {
		e.drawRain(screen, s, float64(offX), float64(offY), cx, cy, alpha)
	}
}

func ensureImage(img *ebiten.Image, w, h int) *ebiten.Image {
	if img != nil && img.Bounds().Dx() == w && img.Bounds().Dy() == h {
		return img
	}
	if img != nil {
		img.Deallocate()
	}
	return ebiten.NewImage(w, h)
}

// Draw implements Scene. It draws only the UI of exploring (notices, the
// debug overlay, fades); the game draws the world with DrawWorld.
func (e *Explore) Draw(dst *ebiten.Image) {
	if e.notice != nil {
		e.drawNotice(dst)
	}
	if e.debug {
		e.drawDebug(dst)
	}
	e.drawHails(dst)
	e.drawToast(dst)
	if e.camLock == nil && !e.atTitle { // not in a fight, where there is no menu
		drawButton(dst, cornerButton(dst.Bounds().Dx(), 0), iconMenu)
		drawButton(dst, cornerButton(dst.Bounds().Dx(), 1), iconMap)
	}
	if e.fade != 0 {
		a := float64(fadeTicks-geom.Abs(e.fade)) / fadeTicks
		if e.fade < 0 {
			a = float64(-e.fade) / fadeTicks
		}
		gfx.FillRect(dst, dst.Bounds(), color.RGBA{A: uint8(a * 255)})
	}
}

// animationClock is the time in milliseconds that tile animations follow. It
// counts game ticks, so animations keep running while a dialog is open and
// stay in step with the simulation (60 ticks per second).
func animationClock() int64 { return int64(ebiten.Tick()) * 1000 / 60 }

// drawLayers draws the visible tiles. Tile coordinates are iterated in
// camera space and normalised per tile, so the seam needs no special case.
func (e *Explore) drawLayers(dst *ebiten.Image, m world.MapRef, overhead bool) {
	sw, sh := int64(dst.Bounds().Dx()), int64(dst.Bounds().Dy())
	x0, y0 := geom.FloorDiv(e.camX, tile), geom.FloorDiv(e.camY, tile)
	x1, y1 := geom.FloorDiv(e.camX+sw-1, tile), geom.FloorDiv(e.camY+sh-1, tile)
	sets := e.w.Tilesets()
	ms := animationClock()
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			p, ok := e.w.Normalize(world.Pos{Map: m, X: tx, Y: ty})
			if !ok {
				continue
			}
			sx, sy := int(tx*tile-e.camX), int(ty*tile-e.camY)
			for l := 0; l < world.NumLayers; l++ {
				if (l == world.LayerOverhead) != overhead {
					continue
				}
				t, top := e.looks.At(e.w, p, l)
				for _, t := range [2]world.Tile{t, top} {
					if t = sets.Frame(t, ms, p.X, p.Y); t.Empty() {
						continue
					}
					e.drawTile(dst, e.sheets.Tile(sets.Get(t.Set()).Name, t.Index()), sx, sy, t.FlipH(), t.FlipV())
				}
			}
		}
	}
}

func (e *Explore) drawTile(dst, img *ebiten.Image, x, y int, flipH, flipV bool) {
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	if flipH {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(tile, 0)
	}
	if flipV {
		op.GeoM.Scale(1, -1)
		op.GeoM.Translate(0, tile)
	}
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(img, op)
}

// Tiles of the project's own sheet (assets/tiles/worlds.png).
const (
	sheetWorlds = "worlds"
	tileBicycle = 0
	tileScooter = 1
	waterline   = 11 // rows of a swimmer's sprite that show above the water
	riderRaise  = 2  // riders sit a little higher, on the saddle
	vehicleDrop = 3  // and the vehicle shows below them
)

var colorRipple = color.RGBA{0xd8, 0xf4, 0xff, 0xff}

type drawable struct {
	a        *entity.Actor // nil for a train car: img and flip instead
	img      *ebiten.Image
	flip     bool
	x, y     float64 // relative to the camera, in game pixels
	priority int
	swimming bool
	vehicle  *ebiten.Image // bicycle or scooter, if riding
}

// offscreen reports whether a tile drawn at screen pixel (x, y) (its
// top-left corner, relative to the camera) is out of sight.
func (e *Explore) offscreen(x, y float64) bool {
	return x < -tile || y < -tile || x > float64(e.viewW) || y > float64(e.viewH)
}

// drawActors draws NPCs and the party onto the physical screen.
func (e *Explore) drawActors(screen *ebiten.Image, m world.MapRef, s, offX, offY, alpha float64) {
	var ds []drawable
	add := func(a *entity.Actor, priority int, vehicle *ebiten.Image) {
		if a.Pos.Map != m {
			return
		}
		d := drawable{a: a, priority: priority}
		d.x, d.y, d.swimming = e.placement(a, vehicle != nil, alpha)
		if vehicle != nil && !d.swimming {
			d.vehicle = vehicle
		}
		if e.offscreen(d.x, d.y) {
			return
		}
		ds = append(ds, d)
	}
	for _, n := range e.npcs {
		if n.active {
			add(&n.Actor, 0, nil)
		}
	}
	for i, a := range e.party.Members {
		var vehicle *ebiten.Image
		if e.riding {
			vehicle = e.sheets.Tile(sheetWorlds, tileBicycle)
			if i%2 == 1 {
				vehicle = e.sheets.Tile(sheetWorlds, tileScooter)
			}
		}
		add(a, len(e.party.Members)-i, vehicle) // leader on top when stacked after a warp
	}
	ds = append(ds, e.vehicleDrawables(m, alpha)...)
	ds = append(ds, e.puzzleDrawables(m, alpha)...)
	ds = append(ds, e.pickupDrawables(m, alpha)...)
	ds = append(ds, e.fogDrawables(m, alpha)...)
	ds = append(ds, e.bellDrawables(m, alpha)...)
	ds = append(ds, e.sailDrawables(m, alpha)...)
	sort.SliceStable(ds, func(i, j int) bool {
		if ds[i].y != ds[j].y {
			return ds[i].y < ds[j].y
		}
		return ds[i].priority < ds[j].priority
	})
	// sprite draws img with its top-left corner at game pixel (x, y)
	// relative to the camera, snapped to physical pixels.
	sprite := func(img *ebiten.Image, x, y float64, flip bool) {
		if img == nil {
			return
		}
		op := &ebiten.DrawImageOptions{}
		if flip {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(float64(img.Bounds().Dx()), 0)
		}
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(offX+math.Round(x*s), offY+math.Round(y*s))
		screen.DrawImage(img, op)
	}
	for _, d := range ds {
		if d.a == nil {
			sprite(d.img, d.x, d.y, d.flip)
			continue
		}
		index, flip := d.a.Frame()
		img := e.sheets.Tile(d.a.Sprite.Sheet, index)
		switch {
		case d.swimming && img != nil:
			// Only the upper body shows above the water, with a ripple.
			b := img.Bounds()
			top := img.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+waterline)).(*ebiten.Image)
			sprite(top, d.x, d.y+1, flip)
			px, py := offX+math.Round((d.x+2)*s), offY+math.Round((d.y+waterline+1)*s)
			gfx.FillRect(screen, image.Rect(int(px), int(py), int(px+12*s), int(py+s)), colorRipple)
		case d.vehicle != nil:
			sprite(img, d.x, d.y-riderRaise, flip)
			sprite(d.vehicle, d.x, d.y+vehicleDrop, flip)
		default:
			sprite(img, d.x, d.y, flip)
		}
	}
}

// drawNotice draws the passive message in the dialog box position, sized to
// its text. It has no "more" marker because it needs no confirmation.
func (e *Explore) drawNotice(dst *ebiten.Image) {
	sw, sh := dst.Bounds().Dx(), dst.Bounds().Dy()
	rows := gfx.Wrap(e.notice.text, sw-2*boxMargin-2*boxPad)
	h := len(rows)*gfx.LineHeight + 2*boxPad
	box := image.Rect(boxMargin, sh-boxMargin-h, sw-boxMargin, sh-boxMargin)
	gfx.Box(dst, box)
	if sp := e.notice.speaker; sp != "" {
		tw := gfx.TextWidth(sp) + 2*boxPad
		tag := image.Rect(box.Min.X+4, box.Min.Y-gfx.LineHeight-4, box.Min.X+4+tw, box.Min.Y+1)
		gfx.Box(dst, tag)
		gfx.Text(dst, sp, tag.Min.X+boxPad, tag.Min.Y+1, gfx.ColorAccent)
	}
	for i, row := range rows {
		gfx.Text(dst, row, box.Min.X+boxPad, box.Min.Y+boxPad-1+i*gfx.LineHeight, gfx.ColorInk)
	}
}

func (e *Explore) drawDebug(dst *ebiten.Image) {
	for _, mv := range e.path {
		x, y := e.screen(mv.To.Map, mv.To.X*tile, mv.To.Y*tile)
		gfx.FillRect(dst, image.Rect(x+6, y+6, x+10, y+10), gfx.ColorAccent)
	}
	l := e.party.Leader()
	st := e.w.Stats()
	lines := []string{
		fmt.Sprintf("%s  light %d%%", e.clock, int(e.ambient().Brightness()*100+0.5)),
		fmt.Sprintf("%s chunk(%d,%d)", l.Pos,
			geom.FloorDiv(l.Pos.X, world.ChunkSize), geom.FloorDiv(l.Pos.Y, world.ChunkSize)),
		fmt.Sprintf("chunks %d  bg %d  sync %d  %.0f fps", e.w.CachedChunks(), st.Prefetched, st.SyncBuilt, ebiten.ActualFPS()),
		fmt.Sprintf("worst ms: chunks %.1f update %.1f draw %.1f", ms(Perf.Pump), ms(Perf.Update), ms(Perf.Draw)),
	}
	w := 0
	for _, s := range lines {
		w = max(w, gfx.TextWidth(s))
	}
	gfx.FillRect(dst, image.Rect(0, 0, w+4, len(lines)*gfx.LineHeight+2), color.RGBA{A: 0xa0})
	for i, s := range lines {
		gfx.Text(dst, s, 2, i*gfx.LineHeight, color.White)
	}
}

var debugOverlay bool

// DebugOverlay reports whether the debug overlay (F3) is on.
func DebugOverlay() bool { return debugOverlay }

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
