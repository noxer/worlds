package scene

import (
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// The Tidecallers (the chapter after the archive): the ward under Draymoor
// was cracked by hand. Maren points to Saltmere, a fishing town on the
// cliffs along the coast (a hand-made outdoor detail map), where Fenn's
// boat goes from Draymoor's inn; below the town the Gullet, sea caves open
// at low tide (gullet_1, gullet_2), where the Tidecallers are breaking a
// second ward.

const (
	saltmereMap world.MapID = "saltmere"
	kelmouthMap world.MapID = "kelmouth" // the chapter after (see fog.go)
)

// gulletBoss is Morwen, the high caller, at the Gullet's ward.
const gulletBoss = "gullet_2_high_caller_1"

// draymoorDoor returns the door of a building of a role in Draymoor.
func (e *Explore) draymoorDoor(role string) (world.Pos, bool) {
	if e.infra == nil {
		return world.Pos{}, false
	}
	for _, s := range e.infra.Near(e.home.X, e.home.Y, 80000, infra.City) {
		if e.infra.Name(s) != archiveCity {
			continue
		}
		for _, c := range e.infra.CitiesIn(s.X, s.Y, 1, 1) {
			for _, b := range c.Buildings(s.X-300, s.Y-300, 600, 600) {
				if b.Role == role {
					d := e.infra.Door(b)
					return world.Pos{Map: world.Main, X: d.X, Y: d.Y}, true
				}
			}
		}
	}
	return world.Pos{}, false
}

// passage carries the party by boat (the dialog action "go"): to a spawn
// of a detail map, or ("draymoor") back to the step before Draymoor's inn.
// It takes a couple of hours.
func (e *Explore) passage(args []string) {
	var sp world.Spawn
	switch {
	case len(args) == 1 && args[0] == "draymoor":
		d, ok := e.draymoorDoor(infra.RoleInn)
		if !ok {
			return
		}
		sp = world.Spawn{Pos: world.Pos{Map: world.Main, X: d.X, Y: d.Y + 1}, Facing: world.Down, HasFacing: true}
	case len(args) == 2:
		var ok bool
		if sp, ok = e.w.Spawn(world.MapID(args[0]), args[1]); !ok {
			return
		}
	default:
		return
	}
	e.clock.Advance(2 * 60)
	e.warpToSpawn(sp, 0)
	e.pendingNotice = "Two hours of oars and salt spray later, you step ashore."
}
