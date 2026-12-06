# Liquidator-Game
First fully functional version of my Arcade Shooter Game. You are a mercenary soldier guarding the border of a quarantined area. Do not let anyone through!

Hiscores are saved locally (`~/.config/liquidator/hiscores.json` on Linux) and work without the server. When the hiscore server is reachable, its online leaderboard is shown and new scores are submitted to it as well. The game uses `http://localhost:8080` by default; set `LIQUIDATOR_HISCORE_URL` to use another server.

See [CHANGELOG.md](CHANGELOG.md) for release history.

# Running
On Nix, enter the development shell first with `nix develop`.

Client (run from the repository root so the game can find `res/`):
```
go build -o liquidator ./src
./liquidator
```
Hiscore server (optional):
```
cd backend
go build
./backend
```
### Controls:
- Arrow keys = movement
- Spacebar = fire weapon
- Numeric keys 1-5 = select weapon
- R = reload weapon
- P = pause game
- F1 = toggle frame limiter on/off
- End = commit suicide
- Esc = Exit game

### Credits:
- Valiant (Programming, Art & Game Design)
- xXAshuraXx (Art)
- Jarpdzonson (Art)
- SuperPhat (Sound FX)
