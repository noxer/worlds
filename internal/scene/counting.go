package scene

import "github.com/noxer/worlds/internal/world"

// The counting house (after the story's end): the wise folk of Draymoor who
// struck the bargain with the sea set somebody to keep the count of it, and
// nobody ever told them to stop. A stair in a ruin south of Glenminster
// (world.yaml's stairs) leads down three hand-made levels (counting_1..3,
// tools/art/counting.py). The stair is there from the start, but shut until
// Maren has told of it: it needs the word that she found.

const (
	countingMap  world.MapID = "counting_1"
	countingTold             = "count_lead" // Maren told of the house
	countingIn               = "count_house"
)

// enterCounting goes down the old stair.
func (e *Explore) enterCounting(stair world.Pos) {
	if !e.story.Flag(countingTold) {
		e.sfx("refuse")
		e.say("A stair goes down among the flagstones, to a black door without a lock. Letters over it, worn away: \"Say who it is that owes.\"")
		return
	}
	sp, ok := e.w.Spawn(countingMap, "entrance")
	if !ok {
		return
	}
	if !e.story.Flag(countingIn) {
		e.story.SetFlag(countingIn, true)
		e.updateQuests()
	}
	e.enterFrom(stair, sp, 0)
}

// ending says how the story ended: "slept", "freed", or "" before that.
func (e *Explore) ending() string {
	switch {
	case e.story.Flag("hollow_freed"):
		return "freed"
	case e.story.Flag("hollow_slept"):
		return "slept"
	}
	return ""
}
