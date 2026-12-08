package scene

import (
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// Sound in the exploration scene. The music follows where the party is:
//
//   - a detail map says its tune in its property "music" (the mine's
//     "mine"); vehicles play "country", other interiors "village";
//   - on the main map, "village" in and round settlements, "country"
//     elsewhere;
//   - fights play "fight", or "boss" when a boss is in it (combat rules).
//
// The tune is checked every musicEvery ticks and when the map changes.

const musicEvery = 30

// sfx plays a sound effect, if there is sound.
func (e *Explore) sfx(name string) {
	if e.sounds != nil {
		e.sounds.Play(name)
	}
}

// tune fades over to a song, if there is sound.
func (e *Explore) tune(name string) {
	if e.sounds != nil {
		e.sounds.Music(name)
	}
}

// musicHere is the tune for where the party stands.
func (e *Explore) musicHere() string {
	p := e.party.Leader().Pos
	if !p.Map.IsMain() {
		if m := e.w.TemplateProps(p.Map.Template).String("music"); m != "" {
			return m
		}
		if e.w.TemplateProps(p.Map.Template).String("vehicle") != "" {
			return "country"
		}
		return "village"
	}
	if e.infra != nil {
		for _, s := range e.infra.Near(p.X, p.Y, 600, infra.Village) {
			dx, dy, _ := e.w.Delta(p, world.Pos{Map: world.Main, X: s.X, Y: s.Y})
			if r := s.Radius + 30; dx*dx+dy*dy < r*r {
				return "village"
			}
		}
	}
	return "country"
}

// updateMusic plays the tune for where the party is.
func (e *Explore) updateMusic() {
	if e.sounds == nil {
		return
	}
	if m := e.party.Leader().Pos.Map; m != e.musicMap || e.clock.Ticks()%musicEvery == 0 {
		e.musicMap = m
		e.tune(e.musicHere())
	}
}
