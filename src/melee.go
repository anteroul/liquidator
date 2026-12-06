package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Knife attack using the bottom row of the player sprite sheet. It kills
// enemies right in front of the player, so they don't cost a life by walking
// into them.

// Disabled for now; set to true to enable the attack (V / right mouse button)
const meleeEnabled = false

const meleeFrames = 4
const meleeFrameDuration = 5 // Game frames per animation frame
const meleeHitFrame = 1      // Animation frame where the slash lands

var meleeFrame int32 = -1 // -1 when not attacking
var meleeFrameCounter = 0

func meleeActive() bool {
	return meleeFrame >= 0
}

func startMelee() {
	if !meleeActive() {
		meleeFrame = 0
		meleeFrameCounter = 0
	}
}

func cancelMelee() {
	meleeFrame = -1
}

func updateMelee(g *Game) {
	if !meleeActive() {
		return
	}
	meleeFrameCounter++
	if meleeFrameCounter < meleeFrameDuration {
		return
	}
	meleeFrameCounter = 0
	meleeFrame++
	if meleeFrame == meleeHitFrame {
		meleeHit(g)
	}
	if meleeFrame >= meleeFrames {
		meleeFrame = -1
	}
}

// meleeRange is the area in front of (below) the player that the knife reaches.
func meleeRange(g *Game) rl.Rectangle {
	return rl.Rectangle{X: g.player.position.X - 15, Y: g.player.position.Y + 40, Width: 120, Height: 100}
}

func meleeHit(g *Game) {
	reach := meleeRange(g)
	for i := 0; i < MaxEnemies; i++ {
		enemy := &g.enemy[i]
		if enemy.state != EnemyAlive {
			continue
		}
		if rl.CheckCollisionRecs(rl.Rectangle{X: enemy.position.X, Y: enemy.position.Y, Width: 90, Height: 40}, reach) {
			enemy.kill()
			tangoDown(g)
		}
	}
}

// playerSourceRec picks the sprite sheet frame: the knife attack's row while
// attacking, the walk cycle otherwise.
func playerSourceRec(g *Game) rl.Rectangle {
	if !meleeActive() {
		return g.playerRec
	}
	rec := g.playerRec
	rec.X = float32(meleeFrame * g.char.Width / 4)
	rec.Y = float32(g.char.Height / 2)
	return rec
}
