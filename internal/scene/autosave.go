package scene

import (
	"log"

	"github.com/noxer/worlds/internal/save"
)

// The game saves itself, in a slot of its own (save.AutoSlot): on coming to
// another map, after a quest's news or a fight won, and every minute; never in a
// fight, a talk or a vehicle. Without it a closed browser tab would lose
// everything since the last Save.

const autosaveEvery = 60 * 60 // ticks of walking about: a minute

// autosave saves the game in its own slot, if it can be saved now.
func (e *Explore) autosave() {
	e.sinceSave, e.saveSoon = 0, false
	if e.saves == nil {
		return
	}
	if err := e.saveSlot(e.saves, save.AutoSlot); err != nil {
		log.Printf("not saved by itself: %v", err)
	}
}

// tickAutosave saves when it is time to, with nothing else going on.
func (e *Explore) tickAutosave() {
	e.sinceSave++
	if (e.saveSoon || e.sinceSave >= autosaveEvery) && e.ride == nil && e.fade == 0 && e.warp == nil && e.pendingBattle == nil {
		e.autosave()
	}
}

// saveSlot saves the game in a slot.
func (e *Explore) saveSlot(store save.Store, slot int) error {
	st, err := e.Snapshot()
	if err != nil {
		return err
	}
	data, err := save.Encode(st)
	if err != nil {
		return err
	}
	return store.Save(slot, data)
}

// loadSlot loads the game from a slot.
func (e *Explore) loadSlot(store save.Store, slot int) error {
	data, err := store.Load(slot)
	if err != nil {
		return err
	}
	st, err := save.Decode(data)
	if err != nil {
		return err
	}
	return e.Restore(st)
}
