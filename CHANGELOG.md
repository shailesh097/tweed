# Changelog

All notable changes are documented here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
versioning: [SemVer](https://semver.org/).

## [Unreleased]

### Fixed
- Flathub is added with `sudo`, so it no longer needs a polkit agent (failed over SSH, on Server and in containers)

### Added
- `apply --skip <type>` leaves out step types (`dnf_config`, `repos`, `upgrade`, `dnf`, `flatpak`, `gsettings`, `commands`), e.g. `--skip gsettings,flatpak` on a machine without a GNOME session

## [0.2.3] - 2026-12-07

### Added
- `tweed version` also prints the git commit, build date, Go version and platform; builds made with plain `go build` or `go install` show the commit and version too

### Changed (breaking)
- Supported Fedora releases are now 44 and 45 (Fedora 43 reaches end of life on 2026-12-09); the README lists everything the default profile changes
- Default config: modules merged into `core` (was `base` + `shell`), `desktop` (was `desktop` + `dev` + `apps`) and `nvidia`.
  Profiles: `workstation` = `[core, desktop, nvidia]`, `workstation-no-gpu` = `[core, desktop]`, `server` = `[core]`.
  The same packages, repos, settings and commands are applied. **Migration:** replace `-m base`/`-m shell` with `-m core`
  and `-m dev`/`-m apps` with `-m desktop`; your own `~/.config/tweed/tweed.yaml` is not affected.

### Changed
- Release binaries are built with the latest stable Go instead of the minimum version in `go.mod`, so they include the latest standard-library security fixes

### Fixed
- `dnf` step: packages that are still missing after `dnf install --skip-unavailable` (e.g. a typo or a package from a repo that isn't enabled) are now reported as warnings instead of being skipped silently.
- fish PATH step was skipped on a fresh install because it checked `$PATH`, which already contains `~/.local/bin` when tweed runs from bash; it now checks `$fish_user_paths`.
- `--dry-run` now warns when a step can't check its state (e.g. a missing `flatpak` binary) instead of silently showing it as "would change"; the summary counts these steps.

### Removed
- Personal git identity from the built-in config. Add your own in `~/.config/tweed/tweed.yaml` (a commented example is included; run `tweed init` to get a copy).

## [0.2.2] - 2026-11-30

### Added
- Added ~/.local/bin to fish PATH variable.

## [0.2.1] - 2026-11-27

### Added
- `upgrade` module option: runs `dnf upgrade` after the repos are set up and before packages are installed; on by default in `base`.
- `apply --no-upgrade` to skip it.

## [0.2.0] - 2026-11-25

### Added
- Go rewrite of [fedora_tweed](https://github.com/shailesh097/fedora_tweed): declarative `tweed.yaml` with profiles and modules.
- Step types: `dnf_config`, `repos` (RPM Fusion, Flathub, COPR, repo file, inline), `dnf`, `flatpak`, `gsettings`, `commands`.
- Commands: `apply` (with `--dry-run`, `--keep-going`, `--yes`), `list`, `doctor`, `init`, `version`.
- Default config built into the binary.
- CI (tests, lint, Fedora container dry-run), GoReleaser release pipeline, install script.
