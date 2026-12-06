# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Nix flake (`flake.nix`) providing a development shell via `nix develop`.

### Changed
- Moved the game client's Go source files into `src/`. Build with
  `go build -o liquidator ./src` from the repository root.
- Moved release notes from `README.md` into this changelog.

### Removed
- `shell.nix`, superseded by the flake.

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
