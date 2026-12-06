# Liquidator-Game
First fully functional version of my Arcade Shooter Game. You are a mercenary soldier guarding the border of a quarantined area. Do not let anyone through!

Hiscores are saved locally (`~/.config/liquidator/hiscores.json` on Linux) and work without the server. When the hiscore server is reachable, its online leaderboard is shown and new scores are submitted to it as well. The game uses the online hiscore server at `https://liquidator-hiscores.antero-lindell.workers.dev` by default; set `LIQUIDATOR_HISCORE_URL` to use another server, e.g. `LIQUIDATOR_HISCORE_URL=http://localhost:8080` for the local Go backend.

See [CHANGELOG.md](CHANGELOG.md) for release history.

# Running
On Nix, enter the development shell first with `nix develop`.

Client (run from the repository root so the game can find `res/`):
```
go build -o liquidator ./src
./liquidator
```
Hiscore server (optional; see [backend/cloudflare](backend/cloudflare/README.md) to deploy it to Cloudflare instead):
```
cd backend
go build
./backend
```
### Controls:
- Arrow keys = movement
- Spacebar = fire weapon
- G = throw a grenade (buy more in the shop, or press G there)
- Numeric keys 1-5 = select weapon
- R = reload weapon
- P = pause game
- F1 = toggle frame limiter on/off
- End = commit suicide
- Esc = main menu (resume, new game, hiscores, options, quit)

### Credits:
- Valiant (Programming, Art & Game Design)
- xXAshuraXx (Art)
- Jarpdzonson (Art)
- SuperPhat (Sound FX)

### License:
The source code is licensed under the [MIT License](LICENSE). The art and sound
effects in `res/` belong to their creators listed above and are not covered by
the MIT License.
