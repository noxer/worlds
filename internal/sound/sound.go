// Package sound plays the game's sound effects and music, made by package
// synth, through Ebitengine's audio. Effects are rendered once, at start;
// a song is computed as it plays. In a browser nothing is heard until the
// first tap or key press (Ebitengine waits for it).
package sound

import (
	"fmt"
	"sort"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/noxer/worlds/internal/synth"
)

const (
	fadeTicks   = 60   // a song fades out and the next in over a second
	musicVolume = 0.8  // the music under the effects
	stepAlt     = 0.85 // every other step a little lower
)

// Player plays effects and music. Its methods are called from the game's
// update, one goroutine.
type Player struct {
	ctx     *audio.Context
	fx      map[string][]byte // PCM by name
	on      bool
	steps   int // footsteps so far, to vary them
	song    string
	music   *audio.Player  // playing (or fading in)
	old     *audio.Player  // fading out
	fade    int            // ticks into the fade
	playing map[string]int // effects started this tick, to keep from doubling
}

// New creates the player and renders the effects.
func New() (*Player, error) {
	p := &Player{ctx: audio.NewContext(synth.Rate), fx: map[string][]byte{}, on: true, playing: map[string]int{}}
	for name, e := range effects {
		p.fx[name] = synth.PCM16(e.Render())
	}
	// The footstep's other foot.
	alt := effects["step"]
	alt.Freq, alt.FreqEnd = alt.Freq*stepAlt, alt.FreqEnd*stepAlt
	p.fx["step2"] = synth.PCM16(alt.Render())
	for name, s := range jingles {
		pcm, err := Render(s)
		if err != nil {
			return nil, fmt.Errorf("jingle %s: %w", name, err)
		}
		p.fx[name] = pcm
	}
	for name, s := range songs {
		if _, err := s.Compile(); err != nil {
			return nil, fmt.Errorf("song %s: %w", name, err)
		}
	}
	return p, nil
}

// Render plays a song once into PCM.
func Render(s synth.Song) ([]byte, error) {
	st, err := s.Compile()
	if err != nil {
		return nil, err
	}
	buf := make([]byte, st.Len()*4)
	if _, err := st.Read(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// Names lists the effects and jingles, and the songs, for tests.
func Names() (fx, music []string) {
	for n := range effects {
		fx = append(fx, n)
	}
	for n := range jingles {
		fx = append(fx, n)
	}
	for n := range songs {
		music = append(music, n)
	}
	sort.Strings(fx)
	sort.Strings(music)
	return fx, music
}

// Play plays an effect by name ("step" alternates feet). The same effect
// twice in one tick plays once.
func (p *Player) Play(name string) {
	if !p.on {
		return
	}
	if name == "step" {
		p.steps++
		if p.steps%2 == 0 {
			name = "step2"
		}
	}
	pcm, ok := p.fx[name]
	if !ok || p.playing[name] > 0 {
		return
	}
	p.playing[name]++
	p.ctx.NewPlayerFromBytes(pcm).Play()
}

// Music fades over to a song by name ("" for silence).
func (p *Player) Music(name string) {
	if name == p.song {
		return
	}
	p.song = name
	if p.old != nil {
		p.old.PauseAndStopReading()
	}
	p.old, p.music, p.fade = p.music, nil, 0
	if name == "" || !p.on {
		return
	}
	st, err := songs[name].Compile()
	if err != nil {
		return
	}
	m, err := p.ctx.NewPlayer(st)
	if err != nil {
		return
	}
	m.SetVolume(0)
	m.Play()
	p.music = m
}

// Update runs the fades; call it every tick.
func (p *Player) Update() {
	clear(p.playing)
	if p.fade < fadeTicks {
		p.fade++
	}
	f := float64(p.fade) / fadeTicks
	if p.old != nil {
		p.old.SetVolume(musicVolume * (1 - f))
		if p.fade >= fadeTicks {
			p.old.PauseAndStopReading()
			p.old = nil
		}
	}
	if p.music != nil {
		p.music.SetVolume(musicVolume * f)
	}
}

// On reports whether sound is on.
func (p *Player) On() bool { return p.on }

// SetOn turns all sound on or off.
func (p *Player) SetOn(on bool) {
	if on == p.on {
		return
	}
	p.on = on
	song := p.song
	p.song = "-" // so Music starts it again
	if on {
		p.Music(song)
	} else {
		p.Music("")
		p.song = song // remembered for when it comes back on
	}
}
