#!/usr/bin/env bash
# Apply tweed for real in a fresh Fedora container, as a normal user with
# passwordless sudo. Used by CI and `make container-apply`. Run as root.
set -euo pipefail
bin=${1:?usage: container-apply.sh /path/to/tweed}

# A fresh Workstation already has these and tweed relies on them; the
# container image doesn't. Remove each once tweed installs it itself (v0.4).
#   sudo, shadow-utils (useradd)  test user setup
#   flatpak                       Flathub step in core
#   dnf5-plugins                  dnf copr / dnf config-manager
#   util-linux-user               chsh (fish as login shell)
dnf install -y sudo shadow-utils flatpak dnf5-plugins util-linux-user

useradd --create-home tester
echo 'tester ALL=(ALL) NOPASSWD: ALL' > /etc/sudoers.d/tester
chmod 0440 /etc/sudoers.d/tester
install -m 0755 "$bin" /usr/local/bin/tweed

# No GNOME session here: gsettings and Flatpak apps are tested in a VM.
sudo -u tester -H tweed apply -m core,desktop --skip gsettings,flatpak --yes
