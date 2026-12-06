package main

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func draw(g *Game) {
	rl.BeginTextureMode(g.target)
	rl.ClearBackground(rl.DarkGray)
	rl.DrawTextureEx(g.menuScreen, rl.Vector2{X: float32(screenWidth / 14), Y: 0}, 0, 0.7, rl.White)
	if screen != ScreenPlaying {
		drawMenu()
		rl.DrawFPS(5, 0)
		rl.EndTextureMode()
		presentFrame(g)
		return
	}
	switch gameOverPhase {
	case GameOverNone:
		if !inShop {
			rl.DrawTexture(g.bg, 0, 0, rl.White) // Draw background
			// Draw player character
			if !g.gameOver {
				rl.DrawTextureRec(g.char, playerSourceRec(g), g.player.position, rl.White)
			} else {
				rl.DrawTexture(g.dead, int32(g.player.position.X-50), int32(g.player.position.Y-60), rl.White)
			}
			// Draw enemies
			for i := 0; i < MaxEnemies; i++ {
				switch g.enemy[i].state {
				case EnemyAlive:
					rl.DrawTextureRec(g.enemyTexture, g.enemyRec, g.enemy[i].position, rl.White)
				case EnemyDying:
					death := g.deathTexture()
					g.splatterRec.X = float32(g.enemy[i].deathFrame * death.Width / 4)
					rl.DrawTextureRec(death, g.splatterRec, g.enemy[i].position, rl.White)
				}
			}
			drawGrenades(g)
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
			drawGrenadeCount(g)

			// Game Over screen
			if g.gameOver {
				rl.DrawText("Mission Failed!", screenWidth/2-280, screenHeight/2, 80, rl.Black)
				rl.DrawText("Press Enter to continue", screenWidth/2-220, screenHeight/2+100, 40, rl.Violet)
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
			drawGrenadeShopButton(g)
			rl.DrawText("Press enter to exit shop", screenWidth/3, int32(float32(screenHeight)*0.9), 40, rl.SkyBlue)
		}
		rl.DrawText(strconv.Itoa(money)+"$", 20, screenHeight-60, 40, rl.Green)
	case GameOverEnterName:
		drawNameEntry()
	case GameOverLeaderboard:
		drawLeaderboard("Press Enter to play again")
	}
	rl.DrawFPS(5, 0)
	rl.EndTextureMode()
	presentFrame(g)
}

func drawCentered(text string, y, fontSize int32, color rl.Color) {
	rl.DrawText(text, (screenWidth-rl.MeasureText(text, fontSize))/2, y, fontSize, color)
}

func drawNameEntry() {
	drawCentered("New hiscore: "+strconv.Itoa(score), screenHeight/3, 60, rl.Gold)
	drawCentered("Enter your name:", screenHeight/2, 30, rl.White)
	name := playerName
	if int(rl.GetTime()*2)%2 == 0 { // Blinking cursor
		name += "_"
	}
	box := rl.Rectangle{X: float32(screenWidth)/2 - 250, Y: float32(screenHeight)/2 + 45, Width: 500, Height: 60}
	rl.DrawRectangleRec(box, rl.Fade(rl.Black, 0.6))
	rl.DrawText(name, int32(box.X)+15, int32(box.Y)+12, 40, rl.White)
	drawCentered("Press Enter to submit", screenHeight/2+150, 30, rl.SkyBlue)
}

func drawLeaderboard(footer string) {
	scores, online := displayedHiScores()
	title := "Hiscores (local)"
	if online {
		title = "Hiscores (online)"
	}
	drawCentered(title, 30, 50, rl.Gold)
	for i, entry := range scores {
		color := rl.White
		if lastSubmitted != nil && entry == *lastSubmitted {
			color = rl.Magenta
		}
		y := int32(110 + i*50)
		rl.DrawText(strconv.Itoa(i+1)+": "+entry.Name, screenWidth/3, y, 30, color)
		rl.DrawText(strconv.Itoa(entry.Score), screenWidth/3*2, y, 30, color)
	}
	if len(scores) == 0 {
		drawCentered("No hiscores yet", screenHeight/2, 30, rl.White)
	}
	drawCentered(footer, screenHeight-70, 30, rl.SkyBlue)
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
