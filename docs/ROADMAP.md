## Overview
**Goal:** replace [fedora_tweed](https://github.com/shailesh097/fedora_tweed) (Bash) with a declarative, idempotent, single-binary Go tool, then go beyond it.
## Principles

1. **Idempotent or it doesn't ship.** Every step has a `Check` that makes no changes; a second run applies nothing.
2. **Config is data, code is behavior.** Adding an app is a YAML edit; adding a *kind* of change is a new step type with tests.
3. **Dry-run is always safe** and shows exactly what would run.
4. **Single static binary**, few dependencies, default config embedded.
5. **Runs as the normal user**; `sudo` only for the commands that need it.
6. **`commands:` is an escape hatch.** When the same command appears twice, it becomes a step type.

## Versioning and releases (before 1.0)

- **Minor** (`v0.N.0`) = a milestone below. **Patch** (`v0.N.x`) = fixes only.
- Breaking config changes are allowed in minor versions but must use `feat!:`/`fix!:`
  and appear under **Changed (breaking)** in the CHANGELOG with a migration note.
- From v0.10 on, deprecate first: old keys keep working for one minor release with a warning.

**Release checklist**

1. All milestone issues closed or moved to the next milestone
2. CHANGELOG: move **Unreleased** under the new version
3. `make check` and the container apply jobs are green
4. Fresh-VM run on both supported Fedora releases (for changes that touch the system)
5. Tag, push, check the release assets, test `install.sh` on a clean machine

## Testing matrix

| Layer | What | Where | When |
|---|---|---|---|
| Unit | Each step with `runner.Fake`: already done / needs apply / check error | `go test` | Every PR |
| Golden | Dry-run output of the built-in config vs `testdata/*.golden` | `go test` | Every PR |
| Container apply | Non-GNOME modules applied for real, then applied again (must change nothing) | GitHub Actions, `fedora:44` + `fedora:45` | Every PR |
| Rawhide | Same as above, allowed to fail | GitHub Actions, scheduled | Weekly |
| VM end-to-end | Full `workstation` incl. GNOME steps, then a second run | GNOME Boxes / libvirt | Before each minor release |

---

## ✅ v0.2.0–v0.2.2: Foundation

- [x] Go module, `cmd/` + `internal/` layout
- [x] Config: profiles + modules, strict YAML parsing, validation of all errors at once
- [x] Runner with dry-run and a fake for tests
- [x] Steps: `dnf_config`, `repos` (RPM Fusion, Flathub, COPR, repo file, inline), `upgrade`, `dnf`, `flatpak`, `gsettings`, `commands`
- [x] CLI: `apply` (`--dry-run`, `--yes`, `--keep-going`, `--no-upgrade`), `list`, `doctor`, `init`, `version`
- [x] Default config ported from fedora_tweed, embedded in the binary
- [x] CI (test, lint, Fedora container dry-run), GoReleaser, install script, Dependabot
- [x] First real run in a Fedora 44 VM
- [x] v0.2.1: `upgrade` module option; v0.2.2: `~/.local/bin` on the fish PATH

## v0.2.3: Fixes and housekeeping

- [x] Remove the hardcoded git name and email from the built-in `configs/tweed.yaml`
      (anyone running the default profile would commit as you). Keep them in your own
      `~/.config/tweed/tweed.yaml` until v0.5 adds variables.
- [x] fish PATH step: check `$fish_user_paths`, not `$PATH`. On a fresh install tweed runs from
      bash, whose default `~/.bashrc` already puts `~/.local/bin` on `PATH`, so the current
      `unless` passes and the step never runs. Use `set -Up fish_user_paths ~/.local/bin`.
- [x] Show `Check` errors during `--dry-run` as warnings (today a missing `flatpak` binary just looks like "would change")
- [ ] `dnf` step: after installing with `--skip-unavailable`, re-check and warn about packages that are
      still missing (a typo is currently skipped silently and shows as pending on every run)
- [x] Bump `go.mod` to a supported Go (1.26+, or add `toolchain go1.27.x`); release binaries are
      currently built with Go 1.24, which no longer gets security fixes
- [ ] Add `govulncheck` to CI
- [ ] `tweed version` also prints commit and build date (ldflags; GoReleaser provides both)
- [x] Merge the Dependabot update for `upload-artifact` (v4 → v7; its branch is still unmerged); delete merged branches
- [ ] README: requirements → Fedora 44+; add "What the default profile changes" (packages, NVIDIA, login shell, GNOME settings)
- [x] CHANGELOG: record the fish PATH fix that is already on `main`

---

## Phase 1: Solid core

### v0.3.0: Test harness

Goal: CI catches the bugs that dry-run can't.

- [ ] CI job that **really applies** `core` (and the non-GNOME steps of `desktop`) in a Fedora container as a non-root user with passwordless sudo
- [ ] Idempotency check: apply twice; the second run must report `0 applied`
- [ ] Matrix: `fedora:44`, `fedora:45`; weekly `fedora:rawhide` job allowed to fail
- [ ] Golden tests for dry-run output of the built-in config (`go test ./... -update` refreshes them)
- [ ] Table-driven tests for every step type: already done / needs apply / check error
- [ ] `FuzzParse` for the config parser
- [ ] Coverage report in CI; target ≥ 70 % for `internal/steps` and `internal/config`
- [ ] `docs/testing.md`: how to test GNOME-only steps in a GNOME Boxes VM (snapshot → apply → revert)

**Done when:** a PR that breaks idempotency fails CI.

### v0.4.0: Fedora 44/45 hardening

Goal: everything that exists today works on both supported releases.

- [ ] `dnf_config`: apply with `dnf config-manager setopt key=value`, check with `dnf --dump-main-config`
      (handles drop-in files, `key = value` spacing and special characters that break the current `sed`)
- [ ] Repo checks ask dnf (`dnf repo list --all` / `--dump-repo-config`) instead of looking for files in
      `/etc/yum.repos.d` (Fedora 45 moved its own repo files to `/usr/share/dnf5/repos.d`)
- [ ] Verify RPM Fusion setup on Fedora 45, which enforces RPM signature checks by default
- [ ] `doctor`: read `SUPPORT_END` from `/etc/os-release` and warn on end-of-life releases; warn on untested releases
- [ ] `doctor`: only require the tools the selected profile needs (no `flatpak`/`gsettings` for `server`)
- [ ] `server` profile: install `flatpak` before adding Flathub, or move Flathub out of `core`
- [ ] Deprecate the `x11` module (recent Fedora has no GNOME X11 session)
- [ ] Network check before apply with a clear error
- [ ] Timeout and one retry for network steps (dnf, flatpak, git clone)

**Done when:** a full `workstation` apply passes on fresh F44 and F45 VMs, and a second run applies nothing.

### v0.5.0: Variables and personal settings

Goal: the built-in config contains no personal data, and one config works on several machines.

- [ ] `vars:` block and templates in string values: `{{ .User }}`, `{{ .Home }}`, `{{ .Hostname }}`, `{{ .Fedora }}`, `{{ env "NAME" }}`
- [ ] Prompted vars: asked once on first apply, saved to `~/.config/tweed/vars.yaml` (git name/email, dotfiles repo URL)
- [ ] `git_config` step: `{user.name: "{{ .Vars.git_name }}"}`, checked with `git config --global --get`
- [ ] `include:` to split a config across files
- [ ] `tweed.local.yaml` machine overrides merged on top; merge rules documented
- [ ] Optional top-level `version: 1` (required from v0.19)

**Done when:** `configs/tweed.yaml` has no name, email or username in it.

---

## Phase 2: Parity with fedora_tweed

### v0.6.0: GNOME Shell extensions

- [ ] `extensions` step: list of UUIDs; download from extensions.gnome.org for the running
      `gnome-shell --version`, install with `gnome-extensions install`, enable
- [ ] Check with `gnome-extensions list --enabled`
- [ ] Wayland: a newly installed extension only loads after logging out, so enable it via
      `org.gnome.shell enabled-extensions` and show a "log out to finish" notice
- [ ] Warn when an extension doesn't support the installed GNOME version
- [ ] Port dash-to-dock, clipboard-indicator, Coverflow Alt-Tab; remove the zip/clone/`make` hacks

**Done when:** `gnome_shell_extensions.sh` is fully replaced without `commands:`.

### v0.7.0: Keyboard shortcuts and dconf

- [ ] `shortcuts` step: custom keybindings (`name`, `command`, `binding`) such as `<Super>Return` → kitty,
      `<Super>b` → Brave, `<Super>f` → Files. Keeps shortcuts the user made by hand; no Python `ast` workaround.
- [ ] `keybindings` step for built-in WM/shell bindings (close window, settings, switch to workspace N)
- [ ] `dconf` step: set keys under a path, or `dconf load` a dump file; check with `dconf read`
- [ ] Extension preferences through `dconf` (dock position, icon size, etc.)

**Done when:** `keyboard_shortcut_setup.sh` and `keyboard_shortcuts/` are fully replaced.

### v0.8.0: Files and dotfiles

- [ ] `files` step: write a file from inline content or a template, with mode; check by content hash
- [ ] `links` step: symlinks, backing up whatever was there
- [ ] `dotfiles` step: clone/pull a repo, then link or copy folders into `~/.config`
      (conky, fish, kitty, i3, fastfetch, nvim); timestamped backups in `~/.local/state/tweed/backups/`
- [ ] Fonts, icons, themes and wallpapers from the dotfiles repo; `fc-cache` only when fonts changed
- [ ] `tweed sync`: copy live configs back into the dotfiles repo and show the diff
      (replaces `bins/dotfiles_sync.sh` and `bins/nvim_sync.sh`, no more `shc`)

**Done when:** `dotfiles_setup.sh` and `bins/*` are fully replaced.

### v0.9.0: systemd and services

- [ ] `systemd` step: enable/start system units (`sshd`, `fstrim.timer`, …)
- [ ] `systemd_user` step: install unit files, `daemon-reload`, `enable --now`
- [ ] Dynamic wallpaper as a user **timer** + oneshot service (no `while true; sleep`, no hardcoded `/home/<user>` path)
- [ ] Collect logout/reboot notices (extensions, NVIDIA, login shell, groups) and show them once at the end of a run
- [ ] Parity review against fedora_tweed, then archive it with a pointer to tweed

**Done when:** every row of the migration checklist below is ✅.

---

## Phase 3: Power features

### v0.10.0: Facts, conditions and dependencies

- [ ] `internal/facts`: GPU vendor, edition (`VARIANT_ID`), Fedora version, architecture, hostname,
      laptop (battery present), virtual machine (`systemd-detect-virt`), desktop session
- [ ] `tweed facts` prints them
- [ ] `when:` on modules and steps, e.g. `{gpu: nvidia}`, `{variant: workstation}`, `{laptop: true}`, `{fedora: ">=45"}`
- [ ] `requires:` between modules: dependencies added and ordered automatically, cycles reported by `Validate`
- [ ] Merge `workstation` and `workstation-no-gpu` (NVIDIA skipped automatically without an NVIDIA GPU)
- [ ] NVIDIA: wait for the akmod build to finish; Secure Boot / MOK enrollment hint

**Done when:** one `workstation` profile works on machines with and without an NVIDIA GPU.

### v0.11.0: More install sources

- [ ] `dnf_groups` (e.g. `development-tools`)
- [ ] `dnf_remove`: remove preinstalled packages you don't want
- [ ] Flatpak options: user vs system install, per-app remote, permission overrides, removal
- [ ] `github_release` step: download a release binary, verify its checksum, install to `~/.local/bin`
- [ ] Language tool installers: `go install`, `cargo install`, `pipx`, `npm -g` (user prefix)

### v0.12.0: System settings

- [ ] `login_shell` step (replaces the `chsh` command)
- [ ] `groups`: add the user to groups (`libvirt`, `dialout`, …) with a logout notice
- [ ] `hostname` (`hostnamectl`), `timezone` (`timedatectl`), `locale` and keyboard layout (`localectl`)
- [ ] `firewall`: firewalld services and ports (for `server`: ssh, cockpit)
- [ ] `sysctl` drop-ins in `/etc/sysctl.d/`
- [ ] Power profile (`powerprofilesctl` / `tuned`), laptop-only via `when:`

### v0.13.0: Visibility and safety rails

- [ ] `tweed status`: run every check and show done/pending per module; exit code 1 when anything is pending
- [ ] `--json` output for `apply`, `status`, `list`
- [ ] Log file per run in `~/.local/state/tweed/logs/`; `tweed log` shows the last run
- [ ] sudo keep-alive: ask once up front and refresh in the background so long runs don't stop at a password prompt
- [ ] `--only` / `--skip` filters by step type (e.g. `--skip flatpak`)
- [ ] `--verbose` / `--quiet`; documented exit codes
- [ ] Lock file so two runs can't overlap

### v0.14.0: Interactive mode

- [ ] Module picker (charmbracelet/huh) when no `--profile`/`--module` is given and stdin is a terminal
- [ ] `tweed init --interactive`: choose profile and modules, git identity, dotfiles repo; writes `tweed.yaml` + `vars.yaml`
- [ ] Progress display: one line per step with a spinner; full command output goes to the log
- [ ] Non-terminal and `NO_COLOR` output stays plain

### v0.15.0: Config tooling

- [ ] `tweed validate [file]`
- [ ] JSON Schema for `tweed.yaml`, published with releases; `tweed init` adds the
      `# yaml-language-server: $schema=…` header so editors autocomplete keys
- [ ] `tweed export`: generate a config from the current machine (user-installed dnf packages,
      Flatpaks, enabled extensions, custom shortcuts)
- [ ] `tweed init --from <url>`: start from someone else's config
- [ ] `tweed edit`: open `$EDITOR`, validate on save
- [ ] Example configs in `configs/examples/`: minimal, developer, server, laptop, gaming

---

## Phase 4: Distribution and polish

### v0.16.0: Packaging

- [ ] RPM package via GoReleaser `nfpms`, attached to each release
- [ ] COPR repository: `sudo dnf copr enable shailesh097/tweed && sudo dnf install tweed`
- [ ] Shell completions (bash, fish, zsh) in the archive and the RPM
- [ ] Man page `tweed(1)`
- [ ] `tweed self-update` (disabled when installed from RPM)
- [ ] Build provenance attestations and SBOM; `install.sh` verifies them when `gh` is available

### v0.17.0: Undo and snapshots

- [ ] Record previous values (gsettings, dconf, files) before changing them
- [ ] `tweed revert <module>`: restore recorded values; list (don't touch) changes that can't be undone, like installed packages
- [ ] Optional Btrfs snapshot before apply (`--snapshot`), using snapper when installed
- [ ] `tweed history`: past runs with what changed

### v0.18.0: Documentation

- [ ] Docs site on GitHub Pages built from `docs/`
- [ ] One reference page per step type
- [ ] Guides: first install, writing your own module, sharing configs, troubleshooting, FAQ
- [ ] Terminal recording (asciinema/GIF) in the README
- [ ] CONTRIBUTING: step-type template and walkthrough

---

## Phase 5: Road to 1.0

### v0.19.0: Config v1 freeze

- [ ] One-time naming review of all config keys before they are frozen
- [ ] `version: 1` required; unknown versions fail with a clear message
- [ ] `tweed migrate` rewrites older configs
- [ ] Remove everything deprecated during 0.x
- [ ] Freeze CLI flags and exit codes

### v1.0.0-rc.N: Release candidates

- [ ] Feature freeze: bug fixes only
- [ ] Full VM matrix: Workstation and Server on both supported Fedora releases; Server also on aarch64
- [ ] Use the RC to set up your own machine from scratch
- [ ] Review how config values reach commands (no shell injection outside `commands:`)

### v1.0.0: Stable

- [ ] Stability promise: config `version: 1` and the CLI don't break within 1.x
- [ ] Support policy published in the docs
- [ ] Announce on Fedora Discussion and r/Fedora

## GitHub labels

| Label | Use |
|---|---|
| `bug` · `enhancement` · `docs` · `ci` | Type of work |
| `step-type` · `config` · `cli` · `ux` | Area |
| `migration` | Needed for parity with fedora_tweed |
| `fedora-compat` | Breaks or changes on a new Fedora release |
| `breaking` | Changes the config format or CLI |
| `security` | Supply chain, command injection, permissions |
| `testing` · `packaging` | Test harness, RPM/COPR/releases |
| `needs-vm-test` | Must be tried on a real Fedora VM before merging |
| `good first issue` · `help wanted` | For contributors |
