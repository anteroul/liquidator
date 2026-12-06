package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Virtual resolution the game is drawn at; the frame is scaled to fit the window
var screenWidth int32 = 1280
var screenHeight int32 = 720

const PlayerMaxLife = 5
const MaxBullets = 30
const MaxEnemies = 8
const Guns = 5
const ShopItems = Guns - 1 // Every gun except the starting AR-15 is sold in the shop

var cWeapon = 0 // 0 = AR-15, 1 = Galil, 2 = Barrett, 3 = Groza, 4 = M60
var currentFrame int32 = 0
var playerFramesCounter = 0
var enemyFrame int32 = 0
var animTick = false // True on frames where sprite animations advance
var kills = 0
var killsRequired int
var wave = 1
var inShop = false
var gamerMode = false
var firingRateCounter = 0
var framesCounter = 0
var reloadCounter = 0
var score = 0
var money = 0
var sfxDeath rl.Sound
var sfxGroza rl.Sound
var sfxRifle rl.Sound
var sfxSniper rl.Sound
var sfxReload rl.Sound
var sfxExplosion rl.Sound
var playerName string // Pre-filled in the hiscore name prompt

type GameOverPhase byte

const (
	GameOverNone        GameOverPhase = iota // Playing, or showing "Mission Failed!"
	GameOverEnterName                        // Typing a name for a new hiscore
	GameOverLeaderboard                      // Showing the hiscores
)

var gameOverPhase = GameOverNone
var enableSuicide bool

// The gunshot sounds are 3-4 seconds long and the Groza fires 15 shots per
// second, so up to ~50 shots overlap. Aliases share the sample data, so a large
// pool is cheap.
const soundPoolSize = 64

type soundPool struct {
	aliases [soundPoolSize]rl.Sound
	next    int // Next alias to use; cycling through them reuses the oldest one
}

func newSoundPool(source rl.Sound, volume float32) soundPool {
	var p soundPool
	for i := range p.aliases {
		p.aliases[i] = rl.LoadSoundAlias(source)
		rl.SetSoundVolume(p.aliases[i], volume)
	}
	return p
}

func (p *soundPool) play() {
	rl.PlaySound(p.aliases[p.next])
	p.next = (p.next + 1) % soundPoolSize
}

func (p *soundPool) unload() {
	for i := range p.aliases {
		rl.UnloadSoundAlias(p.aliases[i])
	}
}

var poolRifle soundPool
var poolSniper soundPool
var poolGroza soundPool
var poolDeath soundPool

type GameDifficulty byte

const (
	Easy      GameDifficulty = iota
	Normal    GameDifficulty = 1
	Hard      GameDifficulty = 2
	Insane    GameDifficulty = 3
	Nightmare GameDifficulty = 4
)

type Player struct {
	position  rl.Vector2
	lives     int
	speed     float32
	reloading bool
}

type EnemyState byte

const (
	EnemyAlive EnemyState = iota
	EnemyDying            // Playing the splatter animation
	EnemyDead             // Not needed for the rest of the wave
)

type Enemy struct {
	position   rl.Vector2
	state      EnemyState
	speed      float32
	deathFrame int32
}

type Bullet struct {
	rec    rl.Rectangle
	speed  rl.Vector2
	active bool
	Color  rl.Color
	// Taken from the gun that fired the bullet, so switching weapons mid-flight doesn't change it
	armourPiercing bool
}

type Gun struct {
	name           string
	automatic      bool
	armourPiercing bool
	inInventory    bool
	firingRate     int // Low number = fast rate of fire
	ammo           int
	maxAmmo        int
	gunIcon        rl.Texture2D
	price          int
}

type Game struct {
	difficulty   GameDifficulty
	target       rl.RenderTexture2D
	gameOver     bool
	pause        bool
	player       Player
	enemy        [MaxEnemies]Enemy
	bullet       [MaxBullets]Bullet
	gun          [Guns]Gun
	button       [ShopItems]Button
	char         rl.Texture2D
	dead         rl.Texture2D
	heart        rl.Texture2D
	bg           rl.Texture2D
	menuScreen   rl.Texture2D
	shopScreen   rl.Texture2D
	enemyTexture rl.Texture2D
	splatter     rl.Texture2D
	blood        rl.Texture2D
	explosion    rl.Texture2D
	frag         rl.Texture2D // Thrown grenade
	grenadeIcon  rl.Texture2D // Grenade count in the HUD
	grenade      [maxGrenadesInFlight]Grenade
	bulletTex    rl.Texture2D
	armalite     rl.Texture2D
	barrett      rl.Texture2D
	galil        rl.Texture2D
	groza        rl.Texture2D
	machineGun   rl.Texture2D
	playerRec    rl.Rectangle
	enemyRec     rl.Rectangle
	splatterRec  rl.Rectangle
	barbedWire   rl.Rectangle
}
