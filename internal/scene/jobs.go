package scene

import "github.com/noxer/worlds/internal/world"

// noticeBoard shows a village's notice board.
func (e *Explore) noticeBoard(ctx *Context, p world.Pos) {
	e.say("Nothing is pinned up today.")
}
