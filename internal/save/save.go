// Package save stores saved games: what a save holds (State) and where it
// is kept (a Store: files on desktop, the browser's localStorage on the
// web). Saves are JSON, versioned; the world itself is not saved, since it
// comes from the seed (nothing in it can be changed yet).
package save

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Version is the format of State. Decode converts older versions it knows
// and refuses the rest.
//
//	1: the clock in ticks of a 60-tick game minute
//	2: the clock in ticks of a 360-tick game minute (the game clock was
//	   slowed six times)
const Version = 2

// Slots is the number of save slots the player saves in.
const Slots = 3

// AutoSlot is the slot the game saves itself in.
const AutoSlot = Slots

// SettingsSlot is where a store keeps the player's settings (not a game).
const SettingsSlot = -1

// Settings are the player's choices that outlive a game.
type Settings struct {
	SoundOff bool `json:"sound_off,omitempty"`
}

// LoadSettings reads the settings (the defaults if there are none).
func LoadSettings(st Store) Settings {
	var s Settings
	if st == nil {
		return s
	}
	if data, err := st.Load(SettingsSlot); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

// SaveSettings writes the settings.
func SaveSettings(st Store, s Settings) error {
	if st == nil {
		return nil
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return st.Save(SettingsSlot, data)
}

// State is a saved game.
type State struct {
	Version int       `json:"version"`
	Seed    uint64    `json:"seed"`  // the world's seed: a save fits one world
	Saved   time.Time `json:"saved"` // when it was saved (wall clock)
	Place   string    `json:"place"` // where, for the slot list
	Ticks   int64     `json:"ticks"` // the game clock

	// The party: members by name, leader first; where the leader stands.
	Party    []string `json:"party"`
	Map      string   `json:"map"`      // "" for the main map
	Instance uint64   `json:"instance"` // detail-map instance
	X        int64    `json:"x"`
	Y        int64    `json:"y"`
	Facing   int      `json:"facing"`
	Riding   bool     `json:"riding"`

	// Places the party has been to (settlement IDs: tier, cell x, cell y).
	Visited [][3]int64 `json:"visited"`

	// The story: the flags that are set (enemies beaten among them) and
	// the items carried.
	Flags []string       `json:"flags,omitempty"`
	Items map[string]int `json:"items,omitempty"`

	// Puzzle blocks moved from where they started: "<map>/<name>" to x, y.
	Blocks map[string][2]int64 `json:"blocks,omitempty"`
	// Wounds is the hit points each member of the party is missing, by
	// name (members at full health are left out).
	Wounds map[string]int `json:"wounds,omitempty"`
	// XP is each member's experience, by name.
	XP map[string]int `json:"xp,omitempty"`
	// Gear is what each member wears: member -> slot -> item.
	Gear map[string]map[string]string `json:"gear,omitempty"`
	// Inn is the inn (its detail map) the party last slept at.
	Inn string `json:"inn,omitempty"`
	// InnInstance and InnBack: a generated village's inn, and the way out
	// of it (main-map x, y).
	InnInstance uint64    `json:"inn_instance,omitempty"`
	InnBack     *[2]int64 `json:"inn_back,omitempty"`
	// Back is where the way out of a generated interior leads (main-map
	// x, y), while the party is in one.
	Back *[2]int64 `json:"back,omitempty"`
	// Jobs are the jobs from notice boards in hand, as the game keeps
	// them; JobsDone the ids of those finished lately.
	Jobs     json.RawMessage `json:"jobs,omitempty"`
	JobsDone []string        `json:"jobs_done,omitempty"`
	// Wild is the groups in the wild beaten (by cell) and when, until
	// they are back.
	Wild map[string]int64 `json:"wild,omitempty"`
	// Roads is the encounters on the roads that are done with, and when,
	// for a day or two.
	Roads map[string]int64 `json:"roads,omitempty"`
}

// Encode returns s as JSON.
func Encode(s State) ([]byte, error) {
	s.Version = Version
	return json.MarshalIndent(s, "", " ")
}

// Decode reads a State.
func Decode(data []byte) (State, error) {
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("save: %w", err)
	}
	if s.Version == 1 {
		s.Ticks *= 6 // the same game time at the slower clock
		s.Version = 2
	}
	if s.Version != Version {
		return State{}, fmt.Errorf("save: version %d, want %d", s.Version, Version)
	}
	return s, nil
}

// ErrEmpty is returned for a slot that holds no save.
var ErrEmpty = errors.New("save: empty slot")

// Store keeps saves by slot (0 to AutoSlot).
type Store interface {
	Load(slot int) ([]byte, error) // ErrEmpty if nothing is saved there
	Save(slot int, data []byte) error
}

// Memory is a Store in memory (tests).
type Memory map[int][]byte

// Load implements Store.
func (m Memory) Load(slot int) ([]byte, error) {
	if d, ok := m[slot]; ok {
		return d, nil
	}
	return nil, ErrEmpty
}

// Save implements Store.
func (m Memory) Save(slot int, data []byte) error {
	m[slot] = append([]byte(nil), data...)
	return nil
}

// Newest returns the slot of the newest of a list of saves, or -1.
func Newest(l []*State) int {
	best := -1
	for k, s := range l {
		if s != nil && (best < 0 || s.Saved.After(l[best].Saved)) {
			best = k
		}
	}
	return best
}

// List returns the saves of all slots, the game's own last (nil where a
// slot is empty or unreadable).
func List(st Store) []*State {
	out := make([]*State, AutoSlot+1)
	for k := range out {
		d, err := st.Load(k)
		if err != nil {
			continue
		}
		if s, err := Decode(d); err == nil {
			out[k] = &s
		}
	}
	return out
}
