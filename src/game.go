package main

import (
	"math/rand"
	"os"
	"os/user"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func GetEnemies() int {
	return wave * 20
}

func RandBool() bool {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(128) == 1
}

func LaunchGame() {
	game := setupGame()
	gameLoop(&game)
	game.deInit() // De-initialize everything and close window
}

// setupGame opens the window and loads all assets.
func setupGame() Game {
	var cDifficulty = Normal
	enableSuicide = false

	// Create window and set target FPS
	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(int32(settings.Width), int32(settings.Height), "The Liquidator")
	rl.SetTargetFPS(60)
	rl.SetExitKey(rl.KeyNull) // Esc opens the main menu instead of quitting
	if settings.Fullscreen {
		applyDisplaySettings()
	}

	// Init game
	game := NewGame()
	game.target = rl.LoadRenderTexture(screenWidth, screenHeight)
	rl.SetTextureFilter(game.target.Texture, rl.FilterBilinear)
	game.heart = rl.LoadTexture("res/heart.png")
	game.char = rl.LoadTexture("res/soldier.png")
	game.dead = rl.LoadTexture("res/dead_soldier.png")
	game.bg = rl.LoadTexture("res/background.png")
	game.menuScreen = rl.LoadTexture("res/menu_screen.png")
	game.shopScreen = rl.LoadTexture("res/shop_screen.png")
	game.enemyTexture = rl.LoadTexture("res/enemy.png")
	game.explosion = rl.LoadTexture("res/explosion.png")
	game.frag = rl.LoadTexture("res/frag.png")
	game.grenadeIcon = rl.LoadTexture("res/grenade.png")
	rl.SetTextureFilter(game.frag, rl.FilterBilinear) // It is drawn scaled and rotated
	game.bulletTex = rl.LoadTexture("res/bullet.png")
	game.armalite = rl.LoadTexture("res/armalite.png")
	game.barrett = rl.LoadTexture("res/barrett.png")
	game.galil = rl.LoadTexture("res/galil.png")
	game.groza = rl.LoadTexture("res/groza.png")
	game.machineGun = rl.LoadTexture("res/m60.png")
	game.blood = rl.LoadTexture("res/blood.png")
	game.splatter = rl.LoadTexture("res/splatter.png")

	game.playerRec = rl.Rectangle{Width: float32(game.char.Width / 4), Height: float32(game.char.Height / 2)}
	game.enemyRec = rl.Rectangle{Width: float32(game.enemyTexture.Width / 4), Height: float32(game.enemyTexture.Height)}
	game.splatterRec = rl.Rectangle{Width: float32(game.splatter.Width / 4), Height: float32(game.splatter.Height)}
	game.barbedWire = rl.Rectangle{X: 0, Y: 100, Width: float32(screenWidth), Height: 80}

	game.gun[0] = Gun{"AR-15", false, false, true, 6, 30, 30, game.armalite, 0}
	game.gun[1] = Gun{"Galil", true, false, false, 6, 30, 30, game.galil, 2000}
	game.gun[2] = Gun{"Barrett", false, true, false, 6, 20, 20, game.barrett, 5000}
	game.gun[3] = Gun{"Groza", true, true, false, 4, 40, 40, game.groza, 12500}
	game.gun[4] = Gun{"M60", true, false, false, 8, 100, 100, game.machineGun, 25000}

	game.button[0] = Button{size: rl.Vector2{X: float32(screenWidth / 5), Y: float32(screenHeight / 7)}, icon: &game.galil, gun: &game.gun[1]}
	game.button[1] = Button{size: rl.Vector2{X: float32(screenWidth / 5), Y: float32(screenHeight / 7)}, icon: &game.barrett, gun: &game.gun[2]}
	game.button[2] = Button{size: rl.Vector2{X: float32(screenWidth / 5), Y: float32(screenHeight / 7)}, icon: &game.groza, gun: &game.gun[3]}
	game.button[3] = Button{size: rl.Vector2{X: float32(screenWidth / 5), Y: float32(screenHeight / 7)}, icon: &game.machineGun, gun: &game.gun[4]}

	for i := 0; i < Guns; i++ {
		game.gun[i].ammo = game.gun[i].maxAmmo
	}

	game.difficulty = cDifficulty

	rl.InitAudioDevice()
	sfxRifle = rl.LoadSound("res/sounds/rifle.wav")
	sfxDeath = rl.LoadSound("res/sounds/loro.mp3")
	sfxGroza = rl.LoadSound("res/sounds/groza.wav")
	sfxSniper = rl.LoadSound("res/sounds/sniper.wav")
	sfxReload = rl.LoadSound("res/sounds/reload.mp3")
	poolRifle = newSoundPool(sfxRifle, 1.0)
	poolSniper = newSoundPool(sfxSniper, 1.0)
	poolGroza = newSoundPool(sfxGroza, 0.5)
	poolDeath = newSoundPool(sfxDeath, 1.0)
	sfxExplosion = rl.LoadSound("res/sounds/explosion.wav")
	poolExplosion = newSoundPool(sfxExplosion, 0.8)
	loadUISounds()

	killsRequired = GetEnemies()
	playerName = currentUsername()
	if len(playerName) > maxNameLength {
		playerName = playerName[:maxNameLength]
	}
	loadLocalHiScores()
	fetchRemoteHiScores()
	return game
}

func gameLoop(game *Game) {
	for !rl.WindowShouldClose() && !quitRequested {
		if screen != ScreenPlaying {
			updateMenu(game)
			draw(game)
			continue
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			openScreen(ScreenMainMenu)
			draw(game) // Drawing also polls input, so Esc isn't seen again by the menu
			continue
		}
		if game.gameOver {
			updateGameOver(game)
		}
		// Hotkeys would fire while typing a name
		if gameOverPhase != GameOverEnterName {
			specialKeyCallback(game)
		}
		game.update() // Keep the game running
	}
}

// currentUsername returns the OS user name for the leaderboard, with fallbacks
// for environments where the user can't be looked up.
func currentUsername() string {
	if current, err := user.Current(); err == nil && current.Username != "" {
		return current.Username
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return "player"
}

// updateGameOver moves from "Mission Failed!" to the name prompt (for a new
// hiscore) and the leaderboard, and resets the game after that.
func updateGameOver(game *Game) {
	switch gameOverPhase {
	case GameOverNone:
		if rl.IsKeyPressed(rl.KeyEnter) {
			rl.PlaySound(sfxUISelect)
			if qualifiesForHiScores(score) {
				gameOverPhase = GameOverEnterName
			} else {
				gameOverPhase = GameOverLeaderboard
			}
		}
	case GameOverEnterName:
		for c := rl.GetCharPressed(); c > 0; c = rl.GetCharPressed() {
			// The default font only has printable ASCII
			if c >= 32 && c <= 126 && len(playerName) < maxNameLength {
				playerName += string(rune(c))
				rl.PlaySound(sfxUIMove)
			}
		}
		if (rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)) && len(playerName) > 0 {
			playerName = playerName[:len(playerName)-1]
			rl.PlaySound(sfxUIMove)
		}
		name := strings.TrimSpace(playerName)
		if rl.IsKeyPressed(rl.KeyEnter) && name != "" {
			rl.PlaySound(sfxUISelect)
			submitHiScore(HiScore{Name: name, Score: score})
			gameOverPhase = GameOverLeaderboard
		}
	case GameOverLeaderboard:
		if rl.IsKeyPressed(rl.KeyEnter) {
			rl.PlaySound(sfxUISelect)
			Reset(game)
			gameOverPhase = GameOverNone
			lastSubmitted = nil
			fetchRemoteHiScores()
		}
	}
}

// deathTexture is the sprite sheet for the enemy death animation.
func (g *Game) deathTexture() rl.Texture2D {
	if settings.Gore {
		return g.blood
	}
	return g.splatter
}

func NewGame() (g Game) {
	money = 1000
	score = 0
	g.gameOver = false
	g.Init()
	return
}

func Reset(game *Game) {
	kills = 0
	score = 0
	money = 1000
	wave = 1
	killsRequired = GetEnemies()
	game.gameOver = false
	// Initialize player
	game.player.position = rl.NewVector2(float32(screenWidth)/2, 40)
	game.player.lives = PlayerMaxLife
	game.player.speed = 4.5
	// Initialize bullets
	for i := 0; i < MaxBullets; i++ {
		game.bullet[i] = Bullet{rec: rl.Rectangle{X: game.player.position.X + 40, Y: game.player.position.Y + 105, Width: 5, Height: 10}, speed: rl.Vector2{Y: 15}, active: false, Color: rl.Yellow}
	}
	// Initialize enemies
	for i := 0; i < MaxEnemies; i++ {
		game.enemy[i] = Enemy{position: rl.Vector2{X: float32(rl.GetRandomValue(0, screenWidth-100)), Y: float32(rl.GetRandomValue(screenHeight, screenHeight+1000))}, state: EnemyAlive, speed: float32(game.difficulty + 1)}
	}
	for i := 0; i < Guns; i++ {
		game.gun[i].ammo = game.gun[i].maxAmmo
		game.gun[i].inInventory = false
	}
	game.gun[0].inInventory = true
	cWeapon = 0
	inShop = false
	game.pause = false
	cancelMelee()
	grenades = StartingGrenades
	clearGrenades(game)
}

func (g *Game) Init() {
	// Initialize player
	g.player.position = rl.NewVector2(float32(screenWidth)/2, 40)
	g.player.lives = PlayerMaxLife
	g.player.speed = 4.5
	// Initialize bullets
	for i := 0; i < MaxBullets; i++ {
		g.bullet[i] = Bullet{rec: rl.Rectangle{X: g.player.position.X + 40, Y: g.player.position.Y + 105, Width: 5, Height: 10}, speed: rl.Vector2{Y: 15}, active: false, Color: rl.Yellow}
	}
	// Initialize enemies
	for i := 0; i < MaxEnemies; i++ {
		g.enemy[i] = Enemy{position: rl.Vector2{X: float32(rl.GetRandomValue(0, screenWidth-100)), Y: float32(rl.GetRandomValue(screenHeight, screenHeight+1000))}, state: EnemyAlive, speed: 3}
	}
}

func (g *Game) deInit() {
	// De-initialize everything and close window
	rl.UnloadRenderTexture(g.target)
	rl.UnloadTexture(g.bg)
	rl.UnloadTexture(g.shopScreen)
	rl.UnloadTexture(g.heart)
	rl.UnloadTexture(g.char)
	rl.UnloadTexture(g.dead)
	rl.UnloadTexture(g.enemyTexture)
	rl.UnloadTexture(g.splatter)
	rl.UnloadTexture(g.blood)
	rl.UnloadTexture(g.explosion)
	rl.UnloadTexture(g.frag)
	rl.UnloadTexture(g.grenadeIcon)
	rl.UnloadTexture(g.bulletTex)
	rl.UnloadTexture(g.armalite)
	rl.UnloadTexture(g.barrett)
	rl.UnloadTexture(g.galil)
	rl.UnloadTexture(g.groza)
	rl.UnloadTexture(g.machineGun)
	rl.UnloadTexture(g.menuScreen)
	poolRifle.unload()
	poolSniper.unload()
	poolGroza.unload()
	poolDeath.unload()
	poolExplosion.unload()
	rl.UnloadSound(sfxDeath)
	rl.UnloadSound(sfxGroza)
	rl.UnloadSound(sfxRifle)
	rl.UnloadSound(sfxSniper)
	rl.UnloadSound(sfxReload)
	rl.UnloadSound(sfxExplosion)
	unloadUISounds()
	rl.CloseAudioDevice()
	rl.CloseWindow()
}
