package scene

import "github.com/noxer/worlds/internal/dialog"

// What the party's members say to each other after a rest, camping or in an
// inn: the dialog partyTalk (assets/dialog/party.yaml), a scene for each part
// of the story, once each.
const partyTalk = "camp"

// partyTalks returns the dialog if there is something to say now.
func (e *Explore) partyTalks() (*dialog.Dialog, bool) {
	d := e.dialogs[partyTalk]
	if d == nil {
		return nil, false
	}
	for _, s := range d.Starts {
		if e.story.All(s.If) {
			return d, true
		}
	}
	return nil, false
}

// talkAfterRest begins the party's talk once the notice about the rest has
// been read; it reports whether it did.
func (e *Explore) talkAfterRest(ctx *Context) bool {
	if !e.rested || e.notice != nil || e.pendingNotice != "" || e.party.Leader().Moving() {
		return false
	}
	e.rested = false
	d, ok := e.partyTalks()
	if ok {
		e.cancelPath()
		e.converse(ctx, d)
	}
	return ok
}
