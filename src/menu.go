package main

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Screen byte

const (
	ScreenMainMenu Screen = iota
	ScreenOptions
	ScreenHiscores
	ScreenCredits
	ScreenPlaying
)

var screen = ScreenMainMenu
var gameInProgress = false // Enables "Resume" in the main menu
var quitRequested = false
var menuSelection = 0

const menuFontSize = 40
const menuItemSpacing = 55
const menuTop = 230

const supportURL = "https://buymeacoffee.com/anteroul"

type credit struct{ name, role string }

var credits = []credit{
	{"Valiant", "Programming, Art & Game Design"},
	{"xXAshuraXx", "Art"},
	{"Jarpdzonson", "Art"},
	{"SuperPhat", "Sound FX"},
}

type menuItem struct {
	label    string
	disabled bool
	activate func(g *Game, direction int) // direction is -1 or 1 for left/right, 1 for Enter/click
}

func mainMenuItems() []menuItem {
	var items []menuItem
	if gameInProgress {
		items = append(items, menuItem{label: "Resume", activate: func(*Game, int) { screen = ScreenPlaying }})
	}
	newGameLabel := "Start game"
	if gameInProgress {
		newGameLabel = "New game"
	}
	return append(items,
		menuItem{label: newGameLabel, activate: func(g *Game, _ int) { startNewGame(g) }},
		menuItem{label: "Hiscores", activate: func(*Game, int) {
			lastSubmitted = nil
			fetchRemoteHiScores()
			openScreen(ScreenHiscores)
		}},
		menuItem{label: "Options", activate: func(*Game, int) { openScreen(ScreenOptions) }},
		menuItem{label: "Credits", activate: func(*Game, int) { openScreen(ScreenCredits) }},
		menuItem{label: "Support me!", activate: func(*Game, int) { rl.OpenURL(supportURL) }},
		menuItem{label: "Quit", activate: func(*Game, int) { quitRequested = true }},
	)
}

func optionsMenuItems() []menuItem {
	display := "Windowed"
	if settings.Fullscreen {
		display = "Fullscreen"
	}

	resolution := fmt.Sprintf("%dx%d", settings.Width, settings.Height)
	if settings.Fullscreen {
		resolution = fmt.Sprintf("Native %dx%d", rl.GetMonitorWidth(targetMonitor()), rl.GetMonitorHeight(targetMonitor()))
	}

	monitor := "Auto (" + rl.GetMonitorName(currentMonitor()) + ")"
	if settings.Monitor != "" {
		monitor = settings.Monitor
	}

	blood := "On"
	if !settings.Gore {
		blood = "Off"
	}

	return []menuItem{
		{label: "Display: " + display, activate: func(*Game, int) {
			settings.Fullscreen = !settings.Fullscreen
			applyDisplaySettings()
			saveSettings()
		}},
		{label: "Resolution: " + resolution, disabled: settings.Fullscreen, activate: func(_ *Game, direction int) {
			sizes := availableResolutions()
			i := slices.Index(sizes, Resolution{settings.Width, settings.Height})
			if i < 0 { // A size not in the list starts from either end
				i = len(sizes)
				if direction > 0 {
					i = -1
				}
			}
			i = (i + direction + len(sizes)) % len(sizes)
			settings.Width, settings.Height = sizes[i].Width, sizes[i].Height
			applyDisplaySettings()
			saveSettings()
		}},
		{label: "Monitor: " + monitor, activate: func(_ *Game, direction int) {
			// Cycle through Auto and each monitor by name
			choices := []string{""}
			for m := 0; m < rl.GetMonitorCount(); m++ {
				choices = append(choices, rl.GetMonitorName(m))
			}
			i := slices.Index(choices, settings.Monitor)
			settings.Monitor = choices[(i+direction+len(choices))%len(choices)]
			applyDisplaySettings()
			saveSettings()
		}},
		{label: "Blood: " + blood, activate: func(*Game, int) {
			settings.Gore = !settings.Gore
			saveSettings()
		}},
		{label: "Back", activate: func(*Game, int) { openScreen(ScreenMainMenu) }},
	}
}

func openScreen(s Screen) {
	screen = s
	menuSelection = 0
}

func startNewGame(g *Game) {
	Reset(g)
	gameOverPhase = GameOverNone
	lastSubmitted = nil
	gameInProgress = true
	screen = ScreenPlaying
}

func currentMenuItems() []menuItem {
	if screen == ScreenOptions {
		return optionsMenuItems()
	}
	return mainMenuItems()
}

func menuItemRect(i int) rl.Rectangle {
	return rl.Rectangle{X: float32(screenWidth)/2 - 300, Y: float32(menuTop + i*menuItemSpacing - 10), Width: 600, Height: menuItemSpacing}
}

// updateMenu handles keyboard and mouse input on the menu screens.
func updateMenu(g *Game) {
	if screen == ScreenHiscores || screen == ScreenCredits {
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyEscape) || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			rl.PlaySound(sfxUIBack)
			openScreen(ScreenMainMenu)
		}
		return
	}

	items := currentMenuItems()
	menuSelection = min(menuSelection, len(items)-1)
	previousSelection := menuSelection
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS) {
		menuSelection = (menuSelection + 1) % len(items)
	}
	if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW) {
		menuSelection = (menuSelection - 1 + len(items)) % len(items)
	}

	mouse := rl.GetMousePosition()
	clicked := false
	for i := range items {
		if rl.CheckCollisionPointRec(mouse, menuItemRect(i)) {
			if rl.GetMouseDelta() != (rl.Vector2{}) || rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				menuSelection = i // Hovering selects
			}
			clicked = rl.IsMouseButtonPressed(rl.MouseButtonLeft)
		}
	}

	if menuSelection != previousSelection {
		rl.PlaySound(sfxUIMove)
	}

	item := items[menuSelection]
	direction := 0
	switch {
	case rl.IsKeyPressed(rl.KeyEnter) || clicked:
		direction = 1
	case screen == ScreenOptions && (rl.IsKeyPressed(rl.KeyRight) || rl.IsKeyPressed(rl.KeyD)):
		direction = 1
	case screen == ScreenOptions && (rl.IsKeyPressed(rl.KeyLeft) || rl.IsKeyPressed(rl.KeyA)):
		direction = -1
	}
	if direction != 0 {
		switch {
		case item.disabled:
			rl.PlaySound(sfxUIDeny)
		case item.label == "Back":
			rl.PlaySound(sfxUIBack)
		default:
			rl.PlaySound(sfxUISelect)
		}
		if !item.disabled {
			item.activate(g, direction)
		}
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		if screen == ScreenOptions {
			rl.PlaySound(sfxUIBack)
			openScreen(ScreenMainMenu)
		} else if gameInProgress {
			rl.PlaySound(sfxUIBack)
			screen = ScreenPlaying
		}
	}
}

// drawMenu draws the menu screens over the menu background.
func drawMenu() {
	switch screen {
	case ScreenHiscores:
		drawLeaderboard("Press Enter to go back")
		return
	case ScreenCredits:
		drawCredits()
		return
	}

	items := currentMenuItems()
	panel := rl.Rectangle{X: float32(screenWidth)/2 - 320, Y: menuTop - 40, Width: 640, Height: float32(len(items)*menuItemSpacing + 60)}
	rl.DrawRectangleRec(panel, rl.Fade(rl.Black, 0.55))
	for i, item := range items {
		color := rl.White
		text := item.label
		switch {
		case item.disabled:
			color = rl.Gray
		case i == menuSelection:
			color = rl.Gold
		}
		if i == menuSelection {
			if screen == ScreenOptions && !item.disabled && item.label != "Back" {
				text = "< " + text + " >"
			} else {
				text = "> " + text + " <"
			}
		}
		drawCentered(text, int32(menuTop+i*menuItemSpacing), menuFontSize, color)
	}
	hint := "Up/Down to select, Enter to confirm"
	if screen == ScreenOptions {
		hint = "Left/Right or Enter to change, Esc to go back"
	}
	drawCentered(hint, screenHeight-60, 24, rl.LightGray)
}

func drawCredits() {
	panel := rl.Rectangle{X: float32(screenWidth)/2 - 320, Y: menuTop - 40, Width: 640, Height: float32(len(credits)*80 + 140)}
	rl.DrawRectangleRec(panel, rl.Fade(rl.Black, 0.55))
	drawCentered("Credits", menuTop, 50, rl.Gold)
	for i, c := range credits {
		y := int32(menuTop + 90 + i*80)
		drawCentered(c.name, y, 36, rl.White)
		drawCentered(c.role, y+38, 24, rl.LightGray)
	}
	drawCentered("Press Enter to go back", screenHeight-60, 24, rl.LightGray)
}
