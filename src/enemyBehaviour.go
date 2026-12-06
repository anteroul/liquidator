package main

import rl "github.com/gen2brain/raylib-go/raylib"

func updateEnemy(g *Game) {
	for i := 0; i < MaxEnemies; i++ {
		switch g.enemy[i].state {
		case EnemyAlive:
			g.enemy[i].position.Y -= float32(rl.GetRandomValue(1, int32(g.enemy[i].speed)))
			// Crossing the border
			if g.enemy[i].position.Y < -120 {
				g.enemy[i].position.X = float32(rl.GetRandomValue(0, screenWidth-100))
				g.enemy[i].position.Y = float32(rl.GetRandomValue(screenHeight+200, screenHeight+1000))
				if !g.gameOver {
					score -= 500
					g.player.lives--
				}
			}
			// Collision with player
			if !g.gameOver {
				if rl.CheckCollisionRecs(rl.Rectangle{X: g.enemy[i].position.X, Y: g.enemy[i].position.Y, Width: 90, Height: 40}, rl.Rectangle{X: g.player.position.X, Y: g.player.position.Y, Width: 90, Height: 40}) {
					g.enemy[i].kill()
					g.player.lives--
					tangoDown(g)
				}
			}
			// Collision with barbed wire
			if rl.CheckCollisionRecs(rl.Rectangle{X: g.enemy[i].position.X, Y: g.enemy[i].position.Y, Width: 90, Height: 40}, g.barbedWire) {
				g.enemy[i].speed = 0.3
			} else {
				g.enemy[i].speed = 3
			}
		case EnemyDying:
			if !animTick {
				break
			}
			g.enemy[i].deathFrame++
			if g.enemy[i].deathFrame > 3 { // Splatter animation finished
				// Only bring the enemy back if the wave still needs more of them on the field
				if aliveEnemies(g) < killsRequired-kills {
					g.enemy[i].position.X = float32(rl.GetRandomValue(0, screenWidth-100))
					g.enemy[i].position.Y = float32(rl.GetRandomValue(screenHeight+200, screenHeight+1000))
					g.enemy[i].state = EnemyAlive
				} else {
					g.enemy[i].state = EnemyDead
				}
			}
		}
		updateEnemyRec(g, g.enemy[i])
	}
}

func tangoDown(g *Game) {
	poolDeath.play()
	score += 100 * ((int)(g.difficulty) + 1)
	if score >= 0 {
		money += ((int)(g.difficulty) + 1) * 50
	}
	if RandBool() && g.player.lives != PlayerMaxLife {
		g.player.lives++
	}
	kills++
}

func (e *Enemy) kill() {
	e.state = EnemyDying
	e.deathFrame = 0
}

func aliveEnemies(g *Game) int {
	alive := 0
	for i := 0; i < MaxEnemies; i++ {
		if g.enemy[i].state == EnemyAlive {
			alive++
		}
	}
	return alive
}

func updateEnemyRec(g *Game, enemy Enemy) {
	if enemy.state == EnemyAlive {
		g.enemyRec.X = float32(enemyFrame * g.enemyTexture.Width / 4)
	}
}
