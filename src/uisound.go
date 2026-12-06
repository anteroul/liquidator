package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Sound effects for menus and the shop. Re-triggering one restarts it, which
// suits quick repeated sounds like moving through a menu.
var sfxUIMove, sfxUISelect, sfxUIBack, sfxUIBuy, sfxUIDeny rl.Sound

func loadUISounds() {
	sfxUIMove = rl.LoadSound("res/sounds/ui_move.wav")
	sfxUISelect = rl.LoadSound("res/sounds/ui_select.wav")
	sfxUIBack = rl.LoadSound("res/sounds/ui_back.wav")
	sfxUIBuy = rl.LoadSound("res/sounds/ui_buy.wav")
	sfxUIDeny = rl.LoadSound("res/sounds/ui_deny.wav")
}

func unloadUISounds() {
	for _, s := range []rl.Sound{sfxUIMove, sfxUISelect, sfxUIBack, sfxUIBuy, sfxUIDeny} {
		rl.UnloadSound(s)
	}
}
