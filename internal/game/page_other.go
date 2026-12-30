//go:build !js

package game

func touchScreen() bool { return false }

func onLeave(func()) {}
