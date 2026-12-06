package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Settings struct {
	Fullscreen bool   `json:"fullscreen"`
	Width      int    `json:"width"`   // Window size when not fullscreen
	Height     int    `json:"height"`  //
	Monitor    string `json:"monitor"` // Monitor name; empty picks it automatically
	Gore       bool   `json:"gore"`    // Blood splatter instead of the plain splatter
}

var settings = Settings{Width: 1280, Height: 720, Gore: true}

type Resolution struct{ Width, Height int }

var windowResolutions = []Resolution{
	{1280, 720}, {1366, 768}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3840, 2160},
}

func configFilePath(name string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "liquidator", name)
}

func loadSettings() {
	data, err := os.ReadFile(configFilePath("settings.json"))
	if err != nil {
		return // Keep the defaults
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		fmt.Println("settings:", err)
	}
	if settings.Width <= 0 || settings.Height <= 0 {
		settings.Width, settings.Height = 1280, 720
	}
}

func saveSettings() {
	path := configFilePath("settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Println("settings:", err)
		return
	}
	data, _ := json.MarshalIndent(settings, "", "  ")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fmt.Println("settings:", err)
	}
}

// targetMonitor is the monitor used for fullscreen and the frame limiter: the
// one chosen in the options, or else the one the game is on.
func targetMonitor() int {
	if settings.Monitor != "" {
		for m := 0; m < rl.GetMonitorCount(); m++ {
			if rl.GetMonitorName(m) == settings.Monitor {
				return m
			}
		}
	}
	return currentMonitor()
}

// currentMonitor returns the monitor the game window is on. raylib works this
// out from the window position, which Wayland doesn't reveal to applications
// (it always reports monitor 0 there), so on Wayland the compositor is asked
// for the focused monitor instead, which is the one the game is played on.
func currentMonitor() int {
	if rl.IsWindowFullscreen() || os.Getenv("WAYLAND_DISPLAY") == "" {
		return rl.GetCurrentMonitor()
	}
	if name := waylandFocusedMonitor(); name != "" {
		for m := 0; m < rl.GetMonitorCount(); m++ {
			if rl.GetMonitorName(m) == name {
				return m
			}
		}
	}
	return rl.GetCurrentMonitor()
}

var focusedMonitorCache string
var focusedMonitorCachedAt time.Time

// waylandFocusedMonitor asks the compositor for the focused monitor's name,
// at most once a second since the menus call this every frame. Only Hyprland
// is supported; it returns "" elsewhere.
func waylandFocusedMonitor() string {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return ""
	}
	if time.Since(focusedMonitorCachedAt) < time.Second {
		return focusedMonitorCache
	}
	focusedMonitorCache = queryHyprlandFocusedMonitor()
	focusedMonitorCachedAt = time.Now()
	return focusedMonitorCache
}

func queryHyprlandFocusedMonitor() string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "hyprctl", "-j", "monitors").Output()
	if err != nil {
		return ""
	}
	var monitors []struct {
		Name    string `json:"name"`
		Focused bool   `json:"focused"`
	}
	if json.Unmarshal(out, &monitors) != nil {
		return ""
	}
	for _, m := range monitors {
		if m.Focused {
			return m.Name
		}
	}
	return ""
}

// applyDisplaySettings switches between fullscreen (at the monitor's native
// resolution) and a window of the chosen size, on the target monitor.
func applyDisplaySettings() {
	monitor := targetMonitor()
	if settings.Fullscreen {
		if !rl.IsWindowFullscreen() {
			rl.ToggleFullscreen()
		}
		if rl.GetCurrentMonitor() != monitor {
			rl.SetWindowMonitor(monitor)
		}
		return
	}
	if rl.IsWindowFullscreen() {
		rl.ToggleFullscreen()
	}
	rl.SetWindowSize(settings.Width, settings.Height)
	// Wayland doesn't let applications position their windows
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		rl.SetWindowMonitor(monitor)
	}
}

// availableResolutions lists the window sizes that fit on the target monitor.
func availableResolutions() []Resolution {
	monitor := targetMonitor()
	maxW, maxH := rl.GetMonitorWidth(monitor), rl.GetMonitorHeight(monitor)
	var fits []Resolution
	for _, r := range windowResolutions {
		if r.Width <= maxW && r.Height <= maxH {
			fits = append(fits, r)
		}
	}
	if len(fits) == 0 {
		fits = windowResolutions[:1]
	}
	return fits
}
