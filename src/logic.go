package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (g *Game) update() {
	if !inShop {

		if !g.pause {

			framesCounter++

			if kills >= killsRequired && g.player.lives > 0 {
				inShop = true
			}

			animTick = framesCounter%4 == 0
			if animTick {
				enemyFrame++
				if g.player.reloading {
					reloadCounter++
				}
				// The sprite sheets have 4 frames (0-3)
				if enemyFrame > 3 {
					enemyFrame = 0
				}
			}

			updatePlayerLogic(g)
			updateBullets(g) // Update shooting logic
			updateGrenades(g)
			updateEnemy(g) // Update enemy logic
			// Update controls if player is alive
			if !g.gameOver {
				keyCallback(g) // Game controls
			}
		}
	} else {
		kills = 0
		enterShopScreen(g)
		if rl.IsKeyPressed(rl.KeyEnter) {
			rl.PlaySound(sfxUISelect)
			exitShopScreen(g)
			inShop = false
		}
	}
	draw(g) // Display graphics
}
