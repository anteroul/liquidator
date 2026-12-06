# Liquidator-Game
First fully functional version of my Arcade Shooter Game. You are a mercenary soldier guarding the border of a quarantined area. Do not let anyone through!

IMPORTANT! Leaderboards are currently running only on local host.

See [CHANGELOG.md](CHANGELOG.md) for release history.

# Running
On Nix, enter the development shell first with `nix develop`.

Client (run from the repository root so the game can find `res/`):
```
go build -o liquidator ./src
./liquidator
```
Server:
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
