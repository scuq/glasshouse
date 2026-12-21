# glasshouse install - make a minimal Debian a glasshouse machine

## BLUF

`install.sh` makes a minimal Debian 12 or 13 a glasshouse machine in one run.
It installs farglass, jad, the desktop parts that Linux apps need, and the policy hub, and jad starts for each user at the first login.
A second run changes nothing.
The hub records each connection and refuses none.
Install a minimal Debian without a desktop, then run the script as root.

## Usage

**install.sh** [**--user** *user*]... [**--browser** **chromium** | **firefox-esr** | **none**] [**--farglass-release** *tag*] [**--no-hub**] [**--dry-run**]

## Description

The script does these steps:

1. It checks that the machine runs Debian 12 or 13 on amd64 or arm64.
2. It installs `curl` and `gpg` if they are missing.
3. It downloads the keys of the farglass, jad, and glasshouse repositories and compares each fingerprint with the fingerprint in the script.
4. It writes one source file for each repository. Each source permits only its own key.
5. It installs `farglassctl`, `jad`, `glasshouse-hub`, rootless podman with `passt` for the network of a container, the desktop parts, and the browser.
6. It runs `farglassctl install` one time, which installs the farglass host from its signed release.
7. It runs `jad gateway install` one time.
8. It adds each user of `--user` to the groups `farglass-users` and `jad-users`.
9. It enables the user unit `glasshouse-jad-setup.service` for all users.

The script does not install `farglass-client`, because a glasshouse machine needs no desktop client.
If a file has the same content, the script does not write it again.

### jad for each user

`glasshouse-jad-setup.service` starts at the first login of each user.
For a member of `jad-users`, it runs `jad install --now` one time.
After that, the user has `~/.config/systemd/user/jad.service`, and the setup unit does not start again.

`jad install` builds the container image of jad, which takes several minutes.
To build the image later, write `JAD_IMAGE=never` to `/etc/default/glasshouse-jad` before the first login.

### Updates

apt updates `farglassctl`, `jad`, `glasshouse-hub`, and the desktop parts.
`farglassctl update` updates the farglass host, because the farglass host is not a package.

### The desktop parts

The script installs these packages for Linux apps:

| Package | Reason |
|---|---|
| `dconf-gsettings-backend` | farglass writes the dark or light scheme to GSettings, and GTK apps read it there |
| `gsettings-desktop-schemas` | The GSettings keys of `color-scheme` and `gtk-theme` |
| `gnome-themes-extra` | Adwaita-dark for GTK3 apps |
| `adwaita-icon-theme` | The icons of GTK apps |
| `hicolor-icon-theme` | The icon directory that the launcher of farglass reads |
| `breeze` | The Breeze Dark and Breeze Light colors that farglass writes for KDE apps |
| `breeze-icon-theme` | The icons of KDE apps |
| `qt6-wayland` | Qt 6 apps draw on Wayland, because Xwayland is off by default |
| `qtwayland5` | The same for Qt 5 apps |
| `fonts-noto-core` | One font family for the scripts of most languages |
| `fonts-noto-color-emoji` | Emoji in apps and in terminals |
| `xdg-utils` | `xdg-open`, which opens a link or a file in the right app |

`farglassctl install` adds the session parts of farglass: PipeWire, WirePlumber, the GTK portal, Xwayland, and the D-Bus user session.

## Options

`--user` *user*
: Let *user* log in to farglass and jad. The user must exist. You can give the option more than one time.

`--browser` *name*
: The web browser of the machine: `chromium`, `firefox-esr`, or `none`. The default is `chromium`, because the video redirection of farglass works with the host Chromium.

`--farglass-release` *tag*
: The release of the farglass host to install, for example `v0.4.1`. The default is the newest release.
The script reads it from the release page of github.com, because the GitHub API refuses many calls without a token from one address.

`--no-hub`
: Do not add the glasshouse repository and do not install `glasshouse-hub`.

`--dry-run`
: Show each change and do none. The script still downloads the keys to check them.

## Exit status

0
: The machine is a glasshouse machine.

1
: A check failed or a step failed. The message names the cause.

2
: An option is not correct.

## Files

`/usr/share/keyrings/farglass.asc`, `/usr/share/keyrings/jad.asc`, `/usr/share/keyrings/glasshouse.asc`
: The keys of the three repositories.

`/etc/apt/sources.list.d/farglass.sources`, `/etc/apt/sources.list.d/jad.sources`, `/etc/apt/sources.list.d/glasshouse.sources`
: The three sources.

`/etc/systemd/user/glasshouse-jad-setup.service`
: The user unit that sets up jad at the first login.

`/usr/libexec/glasshouse/jad-setup`
: The script that the user unit runs.

`/etc/default/glasshouse-jad`
: Optional. `JAD_IMAGE=never` builds no jad image at the first login.

## Examples

Install glasshouse and let the users alice and bob log in:

```sh
sudo sh install.sh --user alice --user bob
```

Show what the script does on this machine, and change nothing:

```sh
sudo sh install.sh --user alice --dry-run
```

Then open `https://HOST:8443` for farglass and `https://HOST:7433` for jad.

## Caveats

- farglass and jad each make a certificate of their own, thus the browser shows a warning the first time.
- The script does not open a firewall port. Debian has no firewall by default.
- A user that you add later needs `farglassctl user add` and `usermod -aG jad-users`, or a new run of the script with `--user`.

## See also

- `docs/testing.md`
- farglassctl
- jad
