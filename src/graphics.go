package main

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func draw(g *Game) {
	rl.BeginTextureMode(g.target)
	rl.ClearBackground(rl.DarkGray)
	rl.DrawTextureEx(g.menuScreen, rl.Vector2{X: float32(screenWidth / 14), Y: 0}, 0, 0.7, rl.White)
	if !displayLeaderboards {
		if !inShop {
			rl.DrawTexture(g.bg, 0, 0, rl.White) // Draw background
			// Draw player character
			if !g.gameOver {
				rl.DrawTextureRec(g.char, g.playerRec, g.player.position, rl.White)
			} else {
				rl.DrawTexture(g.dead, int32(g.player.position.X-50), int32(g.player.position.Y-60), rl.White)
			}
			// Draw enemies
			for i := 0; i < MaxEnemies; i++ {
				switch g.enemy[i].state {
				case EnemyAlive:
					rl.DrawTextureRec(g.enemyTexture, g.enemyRec, g.enemy[i].position, rl.White)
				case EnemyDying:
					g.splatterRec.X = float32(g.enemy[i].deathFrame * g.splatter.Width / 4)
					rl.DrawTextureRec(g.splatter, g.splatterRec, g.enemy[i].position, rl.White)
				}
			}
			// Draw bullets
			for i := 0; i < MaxBullets; i++ {
				if g.bullet[i].active {
					rl.DrawRectangleRec(g.bullet[i].rec, g.bullet[i].Color)
					if g.bullet[i].rec.Y < g.player.position.Y+140 {
						rl.DrawCircle(int32(g.player.position.X+41.5), int32(g.player.position.Y+112.5), 15, rl.Orange)
					}
				}
			}
			// Draw ammo
			rl.DrawTexture(g.bulletTex, screenWidth-55, screenHeight-100, rl.RayWhite)
			if !g.player.reloading {
				if g.gun[cWeapon].ammo == 0 {
					rl.DrawText(strconv.Itoa(g.gun[cWeapon].ammo), screenWidth-35, screenHeight-30, 20, rl.Red)
				} else {
					rl.DrawText(strconv.Itoa(g.gun[cWeapon].ammo), screenWidth-35, screenHeight-30, 20, rl.Black)
				}
			} else {
				rl.DrawText("reloading", screenWidth-100, screenHeight-30, 20, rl.Red)
			}

			rl.DrawTexture(g.gun[cWeapon].gunIcon, screenWidth-325, screenHeight-100, rl.White)

			// Game Over screen
			if g.gameOver {
				rl.DrawText("Mission Failed!", screenWidth/2-280, screenHeight/2, 80, rl.Black)
				rl.DrawText("Press Enter to retry", screenWidth/2-220, screenHeight/2+100, 40, rl.Violet)
			}

			// Draw hearts
			for i := 1; i <= g.player.lives; i++ {
				rl.DrawTexture(g.heart, int32(int(screenWidth)-50*i), 0, rl.RayWhite)
			}

			// Draw score
			if score < 0 {
				rl.DrawText(strconv.Itoa(score), 20, screenHeight-120, 40, rl.Maroon)
			} else {
				rl.DrawText(strconv.Itoa(score), 20, screenHeight-120, 40, rl.White)
			}

			rl.DrawText("Kills: "+strconv.Itoa(kills), 280, screenHeight-60, 40, rl.SkyBlue)
			rl.DrawText(" / "+strconv.Itoa(killsRequired), 420, screenHeight-60, 40, rl.SkyBlue)

		} else { // Draw shop screen
			rl.DrawTexture(g.shopScreen, 0, 0, rl.White)

			for i := 0; i < ShopItems; i++ {
				if !g.gun[i+1].inInventory {
					rl.DrawRectangle(int32(int(screenWidth)/4*i+40), screenHeight/3*2, int32(g.button[i].size.X), int32(g.button[i].size.Y+15), rl.DarkGray)
					rl.DrawTexture(*g.button[i].icon, int32(int(screenWidth)/4*i+45), screenHeight/3*2, rl.Black)
					rl.DrawText(g.gun[i+1].name+" $"+strconv.Itoa(g.gun[i+1].price), int32(int(screenWidth)/4*i+60), int32(float32(screenHeight)*0.8), 25, rl.Green)
				}
			}
			rl.DrawText("Press enter to exit shop", screenWidth/3, int32(float32(screenHeight)*0.9), 40, rl.SkyBlue)
		}
		rl.DrawText(strconv.Itoa(money)+"$", 20, screenHeight-60, 40, rl.Green)
	} else {
		// Show the top 10
		for i := 0; i < len(leaderboards) && i < 10; i++ {
			if leaderboards[i].Name != username {
				rl.DrawText(strconv.Itoa(i+1)+": "+leaderboards[i].Name, screenWidth/3, int32(int(screenHeight)/10*i), 30, rl.White)
				rl.DrawText(strconv.Itoa(leaderboards[i].Score), screenWidth/3*2, int32(int(screenHeight)/10*i), 30, rl.White)
			} else {
				rl.DrawText(strconv.Itoa(i+1)+": "+leaderboards[i].Name, screenWidth/3, int32(int(screenHeight)/10*i), 30, rl.Magenta)
				rl.DrawText(strconv.Itoa(leaderboards[i].Score), screenWidth/3*2, int32(int(screenHeight)/10*i), 30, rl.Magenta)
			}
		}
	}
	rl.DrawFPS(5, 0)
	rl.EndTextureMode()
	presentFrame(g)
}

// presentFrame scales the virtual-resolution frame to fit the window, keeping
// the aspect ratio with black bars, and maps the mouse back to game coordinates.
func presentFrame(g *Game) {
	windowW := float32(rl.GetScreenWidth())
	windowH := float32(rl.GetScreenHeight())
	scale := min(windowW/float32(screenWidth), windowH/float32(screenHeight))
	dest := rl.Rectangle{Width: float32(screenWidth) * scale, Height: float32(screenHeight) * scale}
	dest.X = (windowW - dest.Width) / 2
	dest.Y = (windowH - dest.Height) / 2
	// Render textures are stored upside down, hence the negative height
	source := rl.Rectangle{Width: float32(g.target.Texture.Width), Height: -float32(g.target.Texture.Height)}

	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.DrawTexturePro(g.target.Texture, source, dest, rl.Vector2{}, 0, rl.White)
	rl.EndDrawing()

	rl.SetMouseOffset(-int(dest.X), -int(dest.Y))
	rl.SetMouseScale(1/scale, 1/scale)
}
