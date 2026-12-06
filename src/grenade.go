package main

import (
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Frag grenades: thrown down toward the enemies in an arc, they explode on
// landing and kill every enemy within the blast radius.

const StartingGrenades = 3
const MaxGrenades = 9
const GrenadePrice = 1000

const maxGrenadesInFlight = 4
const grenadeFlightFrames = 45   // Time from throw to explosion
const grenadeThrowDistance = 330 // How far down the grenade lands
const grenadeBlastRadius = 140
const explosionFrameDuration = 3 // Game frames per explosion animation frame
const explosionSheetFrames = 17  // 200x250 each

// The explosion sheet starts mid-explosion: the blast grows in frames 8-16
// and fades out as smoke and debris in frames 0-6 (7 is empty).
var explosionFrameOrder = []int{8, 9, 10, 11, 12, 13, 14, 15, 16, 0, 1, 2, 3, 4, 5, 6}

var grenades = StartingGrenades // Grenades the player has left
var poolExplosion soundPool

type Grenade struct {
	active         bool
	start, target  rl.Vector2
	flightFrame    int
	exploding      bool
	explosionFrame int // Index into explosionFrameOrder
	frameCounter   int
}

func throwGrenade(g *Game) {
	if grenades <= 0 {
		return
	}
	for i := range g.grenade {
		if g.grenade[i].active {
			continue
		}
		// Thrown from the player's hand, straight down toward the enemies
		start := rl.Vector2{X: g.player.position.X + 45, Y: g.player.position.Y + 95}
		g.grenade[i] = Grenade{
			active: true,
			start:  start,
			target: rl.Vector2{X: start.X, Y: start.Y + grenadeThrowDistance},
		}
		grenades--
		return
	}
}

func updateGrenades(g *Game) {
	for i := range g.grenade {
		gr := &g.grenade[i]
		if !gr.active {
			continue
		}
		if !gr.exploding {
			gr.flightFrame++
			if gr.flightFrame >= grenadeFlightFrames {
				gr.exploding = true
				explode(g, gr.target)
			}
			continue
		}
		gr.frameCounter++
		if gr.frameCounter >= explosionFrameDuration {
			gr.frameCounter = 0
			gr.explosionFrame++
			if gr.explosionFrame >= len(explosionFrameOrder) {
				gr.active = false
			}
		}
	}
}

func explode(g *Game, at rl.Vector2) {
	poolExplosion.play()
	for i := 0; i < MaxEnemies; i++ {
		enemy := &g.enemy[i]
		if enemy.state != EnemyAlive {
			continue
		}
		center := rl.Vector2{X: enemy.position.X + 45, Y: enemy.position.Y + 20}
		if rl.Vector2Distance(center, at) <= grenadeBlastRadius {
			enemy.kill()
			tangoDown(g)
		}
	}
}

func clearGrenades(g *Game) {
	for i := range g.grenade {
		g.grenade[i] = Grenade{}
	}
}

func drawGrenades(g *Game) {
	frameWidth := float32(g.explosion.Width) / explosionSheetFrames
	for i := range g.grenade {
		gr := &g.grenade[i]
		if !gr.active {
			continue
		}
		if gr.exploding {
			frame := float32(explosionFrameOrder[gr.explosionFrame])
			source := rl.Rectangle{X: frame * frameWidth, Width: frameWidth, Height: float32(g.explosion.Height)}
			dest := rl.Rectangle{X: gr.target.X, Y: gr.target.Y, Width: frameWidth, Height: float32(g.explosion.Height)}
			rl.DrawTexturePro(g.explosion, source, dest, rl.Vector2{X: frameWidth / 2, Y: float32(g.explosion.Height) / 2}, 0, rl.White)
			continue
		}

		// In flight: moving along the ground toward the target, with the height
		// of the arc shown by scaling the grenade up and its shadow lagging behind
		t := float32(gr.flightFrame) / grenadeFlightFrames
		ground := rl.Vector2Lerp(gr.start, gr.target, t)
		height := float32(math.Sin(math.Pi * float64(t)))
		rl.DrawEllipse(int32(ground.X), int32(ground.Y+6), 12-4*height, 5-2*height, rl.Fade(rl.Black, 0.4-0.2*height))

		scale := 1 + 0.6*height
		w, h := float32(g.frag.Width)*scale, float32(g.frag.Height)*scale
		dest := rl.Rectangle{X: ground.X, Y: ground.Y - 40*height, Width: w, Height: h}
		source := rl.Rectangle{Width: float32(g.frag.Width), Height: float32(g.frag.Height)}
		rl.DrawTexturePro(g.frag, source, dest, rl.Vector2{X: w / 2, Y: h / 2}, t*720, rl.White)
	}
}

// drawGrenadeCount shows the grenade icon and how many are left in the HUD.
func drawGrenadeCount(g *Game) {
	const iconScale = 0.75
	x, y := float32(screenWidth-440), float32(screenHeight-80)
	color := rl.White
	if grenades == 0 {
		color = rl.Fade(rl.White, 0.4)
	}
	rl.DrawTextureEx(g.grenadeIcon, rl.Vector2{X: x, Y: y}, 0, iconScale, color)
	countColor := rl.White
	if grenades == 0 {
		countColor = rl.Red
	}
	rl.DrawText("x"+strconv.Itoa(grenades), int32(x)+int32(float32(g.grenadeIcon.Width)*iconScale)+4, int32(y)+24, 30, countColor)
}

// grenadeShopButton is where grenades are sold in the shop.
func grenadeShopButton() rl.Rectangle {
	return rl.Rectangle{X: float32(screenWidth) - 280, Y: 120, Width: 240, Height: 120}
}

// buyGrenade reports whether the player could afford and carry another one.
func buyGrenade() bool {
	if money < GrenadePrice || grenades >= MaxGrenades {
		return false
	}
	money -= GrenadePrice
	grenades++
	return true
}

func drawGrenadeShopButton(g *Game) {
	button := grenadeShopButton()
	rl.DrawRectangleRec(button, rl.DarkGray)
	rl.DrawTextureEx(g.grenadeIcon, rl.Vector2{X: button.X + 10, Y: button.Y + 15}, 0, 1.1, rl.White)
	textX := int32(button.X) + 95
	rl.DrawText("Grenade", textX, int32(button.Y)+18, 25, rl.Green)
	rl.DrawText("$"+strconv.Itoa(GrenadePrice), textX, int32(button.Y)+48, 25, rl.Green)
	owned := "Owned: " + strconv.Itoa(grenades) + "/" + strconv.Itoa(MaxGrenades)
	rl.DrawText(owned, textX, int32(button.Y)+80, 20, rl.LightGray)
}
