# Changelog

All notable changes are documented here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
versioning: [SemVer](https://semver.org/).

## [Unreleased]

### Removed
- Personal git identity from the built-in config. Add your own in `~/.config/tweed/tweed.yaml` (a commented example is included; run `tweed init` to get a copy)

## [0.2.2] - 2026-11-30

### Added
- Added ~/.local/bin to fish PATH variable

## [0.2.1] - 2026-11-27

### Added
- `upgrade` module option: runs `dnf upgrade` after the repos are set up and before packages are installed; on by default in `base`
- `apply --no-upgrade` to skip it

## [0.2.0] - 2026-11-25

### Added
- Go rewrite of [fedora_tweed](https://github.com/shailesh097/fedora_tweed): declarative `tweed.yaml` with profiles and modules
- Step types: `dnf_config`, `repos` (RPM Fusion, Flathub, COPR, repo file, inline), `dnf`, `flatpak`, `gsettings`, `commands`
- Commands: `apply` (with `--dry-run`, `--keep-going`, `--yes`), `list`, `doctor`, `init`, `version`
- Default config built into the binary
- CI (tests, lint, Fedora container dry-run), GoReleaser release pipeline, install script
