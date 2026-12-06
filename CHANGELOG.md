# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.1.0] - 2026-12-06

### Added
- UI sound effects for menus, the shop (a cash register on purchases and a
  buzz when you can't afford something), the game over screens and typing a
  name.
- Frag grenades: press G to throw one. It explodes where it lands and kills
  every enemy nearby. You start with 3 and can buy more in the shop (up to 9).
- Main menu with Resume, New game, Hiscores, Options, Credits, Support me!
  (opens the developer's Buy Me a Coffee page) and Quit. Esc opens it during
  a game.
- Options for fullscreen, window resolution, monitor and blood (turning blood
  off uses the plain splatter animation). Settings are saved between runs.
- Typing your name for a new hiscore after the game ends.
- Hiscores are saved locally and work without the server. The online
  leaderboard is shown when the server is reachable.
- Online hiscores hosted on Cloudflare, used by default. Set
  `LIQUIDATOR_HISCORE_URL` to use another server, such as the local Go backend.
- Cloudflare Worker with a D1 database in `backend/cloudflare/`, serving the
  same hiscore API as the Go backend.
- MIT License for the source code.
- Nix flake (`flake.nix`) providing a development shell via `nix develop`.

### Changed
- The game is drawn at 1280×720 and scaled to fit the window or screen,
  with black bars when the aspect ratio differs. The window is resizable.
- Each wave needs a round number of kills (20, 40, ...) instead of one extra.
- Fullscreen always uses the monitor's native resolution.
- Each enemy plays its own death animation; killing one no longer restarts
  the animation of the others.
- Moved the game client's Go source files into `src/`. Build with
  `go build -o liquidator ./src` from the repository root.
- Moved release notes from `README.md` into this changelog.

### Removed
- `shell.nix`, superseded by the flake.

### Fixed
- The M60 is now removed on game reset and refilled between waves.
- Crash at startup when the current OS user can't be looked up.
- The leaderboard is fetched once instead of every frame, and HTTP
  responses are closed, so connections no longer pile up.
- The blood texture is no longer unloaded twice on exit.
- Reloading and enemy animation no longer slow down while the player walks.
- Player and enemy sprite animations no longer step past the last frame.
- Armour piercing is decided by the gun that fired the bullet, not the gun
  held when it hits.
- The leaderboard shows 10 entries instead of 11.
- No sound on NixOS with PipeWire/PulseAudio: the dev shell now provides
  `libpulseaudio` on the library path so the PulseAudio backend is used.
- Rapid fire no longer cuts off gunshot sounds: the sound pool is larger and
  reuses the oldest sound instead of always restarting the first one.
- Hiscores no longer use the OS user name, and server requests no longer
  block the game.
- Fullscreen and the frame limiter used monitor 0 instead of the monitor the
  game is on. On Wayland, where applications can't see their window position,
  the focused monitor is used (Hyprland), or the one chosen in the options.
- A stray dark pixel at the bottom of a player walk frame, which was part of
  the melee animation below it.
- An extra heart was drawn just off the right edge of the screen.
- Leftover splatters of enemies no longer needed in a wave were drawn at the
  bottom of the screen.

## [1.0.4-beta] - 2026-06-26

### Changed
- Reworked sound playback to use per-effect sound pools.

## [1.0.3-beta] - 2026-06-26

### Changed
- Improved shop screen visuals.
- Updated `.gitignore` to exclude client and backend build outputs.

## [1.0.2-beta] - 2026-06-26

### Added
- `shell.nix` development environment.

### Changed
- Updated dependencies.
- Replaced deprecated raylib functions.

## [1.0.1-beta] - 2023-11-29

### Added
- WASD and mouse controls, toggled with F2.

### Changed
- Minor tweaks.

## [1.0.0-beta] - 2022-09-15

### Added
- First beta release.

## [0.9.0-alpha] - 2022-09-15

### Added
- Hiscore leaderboards.

### Removed
- Unused assets and code.

## [0.8.0-alpha] - 2022-09-10

### Changed
- Closing the program from the setup launcher window is more convenient.
- Target FPS set back to 60.

### Fixed
- A game-breaking bug.

[Unreleased]: https://github.com/anteroul/liquidator/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/anteroul/liquidator/releases/tag/v1.1.0
