package game

import "syscall/js"

// touchScreen reports whether the browser's main pointer is a finger.
func touchScreen() bool {
	return js.Global().Get("matchMedia").Truthy() && js.Global().Call("matchMedia", "(pointer: coarse)").Get("matches").Bool()
}

// onLeave calls f when the player goes to another tab or app, or closes the
// page.
func onLeave(f func()) {
	doc := js.Global().Get("document")
	leave := js.FuncOf(func(js.Value, []js.Value) any {
		if doc.Get("visibilityState").String() == "hidden" {
			f()
		}
		return nil
	})
	doc.Call("addEventListener", "visibilitychange", leave)
}
