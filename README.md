# tweed

[![CI](https://github.com/shailesh097/tweed/actions/workflows/ci.yml/badge.svg)](https://github.com/shailesh097/tweed/actions/workflows/ci.yml)

**Set up a fresh Fedora install from one config file.**

You describe *what* you want in `tweed.yaml` (default location: `~/.config/tweed/tweed.yaml`), grouped into **modules** and **profiles**,
and tweed works out what's missing and applies only that.

## Configuration

A config has `profiles` and `modules`. Unknown keys are an error, so typos fail loudly.
See [`configs/tweed.yaml`](configs/tweed.yaml) for the full default setup and
[`docs/config.md`](docs/config.md) for the reference.

```yaml
profiles:
  <name>: [<module>, <module>, ...]   # applied in this order

modules:
  <name>:
    description: <text shown by `tweed list`>
    dnf_config:  {<key>: "<value>"}
    repos:       [<repo>, ...] # available repos: builtin, copr, repofile, inline
    upgrade:     true | false
    dnf:         [<package>, ...]
    flatpak:     [<app id>, ...]
    gsettings:   [{schema, key, value}, ...]
    commands:    [{name, run, unless, sudo}, ...]
```

**Example configuration:**
```yaml
profiles:
  server: [shell]

modules:
  shell:
    repos:
      - copr: atim/starship
    dnf: [fish, starship]
    commands:
      - name: set fish as login shell
        run: sudo chsh -s /usr/bin/fish "$USER"
        unless: getent passwd "$USER" | grep -q fish
```

## Features

- **Declarative**: your setup lives in YAML, not in shell logic
- **Profiles**: `workstation`, `server`, or your own mix of modules
- **Idempotent**: run it as often as you like; finished steps are skipped
- **Dry run**: see every command before anything changes
- **Single binary**: no need to clone the repo on a fresh install; the default config is built in

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/shailesh097/tweed/main/scripts/install.sh | bash
```

Or from source (Go 1.26+):

```bash
git clone https://github.com/shailesh097/tweed && cd tweed
make install        # → ~/.local/bin/tweed
```

## Usage

```bash
tweed doctor                                  # is this system ready?
tweed list                                    # show profiles and modules
tweed apply --profile workstation --dry-run   # preview
tweed apply --profile workstation             # do it
tweed apply -m core,desktop                   # just some modules
tweed init                                    # copy the default config to ~/.config/tweed/tweed.yaml to customise
tweed version                                 # version, commit, build date and Go version
```

| Flag | Meaning |
|---|---|
| `-p, --profile` | Profile to apply |
| `-m, --module` | Module(s) to apply; repeatable or comma-separated |
| `-n, --dry-run` | Show commands, change nothing |
| `-y, --yes` | Skip the confirmation prompt |
| `--keep-going` | Don't stop at the first failed step |
| `--no-upgrade` | Skip `dnf upgrade` in modules with `upgrade: true` |
| `--skip` | Leave out step types, e.g. `--skip gsettings,flatpak`; repeatable |
| `-c, --config` | Use a specific config file |

Config lookup order: `--config` → `~/.config/tweed/tweed.yaml` → built-in default.

## What the default profile changes

The built-in config is an opinionated workstation setup. Preview it with
`tweed apply -p workstation --dry-run`, or run `tweed init` and edit your copy before applying.

| Profile | Modules |
|---|---|
| `workstation` | `core`, `desktop`, `nvidia` |
| `workstation-no-gpu` | `core`, `desktop` |
| `server` | `core` |

### `core` (all profiles)

- **dnf:** sets `defaultyes=True` (prompts default to *yes*) and `max_parallel_downloads=10` in `/etc/dnf/dnf.conf`
- **Repositories:** RPM Fusion (free and nonfree), Flathub, COPR `atim/starship`
- **System upgrade:** `dnf upgrade --refresh` after the repos are added (skip with `--no-upgrade`)
- **Packages:** curl, wget, git, neovim, fzf, btop, nvtop, fastfetch, zoxide, tldr, eza, npm, rsync,
  unzip, make, golang, golangci-lint, fish, starship
- **Login shell:** changed to **fish**; takes effect at your next login
- **fish PATH:** `~/.local/bin` added to `$fish_user_paths`
- **Folder:** creates `~/Workspace`

### `desktop` (workstation profiles)

- **Third-party repositories:** Visual Studio Code (Microsoft; its signing key is imported), Sublime Text, Brave
- **Packages:** GNOME Tweaks; GNOME Shell extensions User Themes, Caffeine, AppIndicator and Workspace Indicator
  (installed, not enabled; turn them on in Extension Manager); kitty, conky, xdotool; VS Code, Sublime Text;
  Brave, Discord, VLC, GParted, RawTherapee
- **Flatpaks (Flathub):** Extension Manager, Spotify, Obsidian, ART, LocalSend
- **GNOME settings:**
  - title bar shows minimize, maximize and close
  - the screen blanks after 500 seconds (about 8 minutes) of inactivity
  - on AC power the computer never suspends automatically (battery behavior is unchanged)
  - the power button does nothing
- **kitty:** Catppuccin Mocha theme, only if no kitty theme is set yet
- **Neovim:** clones the NvChad starter config into `~/.config/nvim`, only if that folder doesn't exist

### `nvidia` (`workstation` only)

- Installs the proprietary driver (`akmod-nvidia`, `xorg-x11-drv-nvidia-cuda`) from RPM Fusion nonfree
- The kernel module builds in the background after installing. Wait until `modinfo -F version nvidia`
  prints a version, then reboot
- With Secure Boot on, the module must be signed and its key enrolled, or it won't load
  (see the [RPM Fusion NVIDIA howto](https://rpmfusion.org/Howto/NVIDIA))
- On machines without an NVIDIA GPU, use `workstation-no-gpu`

### What it doesn't do

- **No git identity:** add your name and email in your own config (`tweed init` gives you a commented example)
- **Nothing is removed:** tweed installs packages and changes settings, but never uninstalls anything
- **Existing kitty and Neovim configs are kept:** those steps only run if nothing is there yet
- The `x11` module is in no profile; it is kept for older releases and shown by `tweed list`

## Requirements

- **Fedora 44 or 45**, the two currently supported releases (dnf5). Older releases may work but aren't tested
- **Fedora Workstation (GNOME)** for the `desktop` module; **Fedora Server** works with the `server` profile
- Run as your **normal user**, not root; tweed calls `sudo` for the commands that need it
- A network connection

On Fedora Server, `flatpak` isn't installed by default, so the Flathub step in `core` fails.
Run `sudo dnf install flatpak` first (this will be fixed in v0.4).

## Project

- [Roadmap](docs/ROADMAP.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Contributing](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)

## License

[MIT](LICENSE)
