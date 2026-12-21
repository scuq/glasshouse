#!/bin/sh
# install.sh makes a minimal Debian a glasshouse machine (F001, ADR-016, ADR-018).
#
# It adds the apt repositories of farglass and jad, installs farglassctl, jad,
# the desktop parts that Linux apps need, and the policy hub, installs the
# farglass host and the jad gateway, and lets jad start for each user at the first login.
# A second run changes nothing.
#
# usage: install.sh [--user USER]... [--browser chromium|firefox-esr|none] [--farglass-release TAG] [--no-hub] [--dry-run]
set -eu

# The fingerprints that the farglass and jad pages publish. A key file with a
# different fingerprint stops the install.
FARGLASS_URL=https://scuq.github.io/farglass
FARGLASS_FPR=77F77988560201DE61F2891303B2806BE2ABDFE0
JAD_URL=https://scuq.github.io/jad
JAD_FPR=6FFA71EFF8CEB5C5D88147E9175AD59699150889
GLASSHOUSE_URL=https://scuq.github.io/glasshouse
GLASSHOUSE_FPR=66AF569698C278B3BA64E7CC6616462EB0602A9C

KEYRINGS=/usr/share/keyrings
SOURCES=/etc/apt/sources.list.d
LIBEXEC=/usr/libexec/glasshouse
USER_UNITS=/etc/systemd/user

# Each desktop part and its reason. farglassctl install adds the session
# parts of farglass: PipeWire, WirePlumber, the GTK portal, Xwayland, and the
# D-Bus user session.
DESKTOP_PARTS="
dconf-gsettings-backend    farglass writes the dark or light scheme to GSettings, and GTK apps read it there
gsettings-desktop-schemas  the GSettings keys of color-scheme and gtk-theme
gnome-themes-extra         Adwaita-dark for GTK3 apps
adwaita-icon-theme         the icons of GTK apps
hicolor-icon-theme         the icon directory that the launcher of farglass reads
breeze                     the Breeze Dark and Breeze Light colors that farglass writes for KDE apps
breeze-icon-theme          the icons of KDE apps
qt6-wayland                Qt 6 apps draw on Wayland, because Xwayland is off by default
qtwayland5                 the same for Qt 5 apps
fonts-noto-core            one font family for the scripts of most languages
fonts-noto-color-emoji     emoji in apps and in terminals
xdg-utils                  xdg-open, which opens a link or a file in the right app
"

# The packages that jad recommends: rootless podman, the subordinate IDs, and
# certutil for the trust of the local CA. passt gives pasta, the network of a
# rootless container that is not a jad container. apt with
# --no-install-recommends does not install it with podman.
JAD_PARTS="podman uidmap libnss3-tools passt"

users=""
browser=chromium
hub=true
farglass_release=""
dry=false

say() { printf 'glasshouse: %s\n' "$*"; }
die() { printf 'glasshouse: %s\n' "$*" >&2; exit 1; }

# run does a command, or shows it with --dry-run.
run() {
	if $dry; then
		printf '  would run: %s\n' "$*"
	else
		"$@"
	fi
}

usage() {
	echo "usage: install.sh [--user USER]... [--browser chromium|firefox-esr|none] [--farglass-release TAG] [--no-hub] [--dry-run]" >&2
	exit 2
}

while [ $# -gt 0 ]; do
	case $1 in
	--user)
		[ $# -ge 2 ] || usage
		users="$users $2"
		shift 2
		;;
	--browser)
		[ $# -ge 2 ] || usage
		browser=$2
		shift 2
		;;
	--farglass-release)
		[ $# -ge 2 ] || usage
		farglass_release=$2
		shift 2
		;;
	--no-hub)
		hub=false
		shift
		;;
	--dry-run)
		dry=true
		shift
		;;
	-h | --help) usage ;;
	*) usage ;;
	esac
done

case $browser in
chromium | firefox-esr | none) ;;
*) die "the browser must be chromium, firefox-esr, or none" ;;
esac

[ "$(id -u)" -eq 0 ] || die "run install.sh as root"

# shellcheck disable=SC1091
. /etc/os-release
[ "${ID:-}" = debian ] || die "glasshouse needs Debian, this is ${ID:-unknown}"
case ${VERSION_ID:-} in
12 | 13) ;;
*) die "glasshouse needs Debian 12 or 13, this is ${VERSION_ID:-unknown}" ;;
esac
arch=$(dpkg --print-architecture)
case $arch in
amd64 | arm64) ;;
*) die "glasshouse needs amd64 or arm64, this is $arch" ;;
esac

for u in $users; do
	id -u "$u" >/dev/null 2>&1 || die "the user $u does not exist"
	[ "$u" != root ] || die "root cannot log in to farglass or jad"
done

# put writes stdin to a file only if the content is different, and reports
# if it changed the file. Thus a second run changes nothing.
put() {
	p_file=$1 p_mode=$2
	p_tmp=$(mktemp)
	cat >"$p_tmp"
	if [ -f "$p_file" ] && cmp -s "$p_tmp" "$p_file"; then
		rm -f "$p_tmp"
		return 1
	fi
	if $dry; then
		printf '  would write: %s\n' "$p_file"
		rm -f "$p_tmp"
		return 0
	fi
	mkdir -p "$(dirname "$p_file")"
	chmod "$p_mode" "$p_tmp"
	mv "$p_tmp" "$p_file"
	say "wrote $p_file"
	return 0
}

# missing prints each package of the arguments that is not installed.
missing() {
	for p in "$@"; do
		dpkg-query -W -f '${db:Status-Status}' "$p" 2>/dev/null | grep -qx installed || echo "$p"
	done
}

apt_install() {
	need=$(missing "$@")
	[ -n "$need" ] || return 0
	say "install: $(echo "$need" | tr '\n' ' ')"
	# shellcheck disable=SC2086
	run env DEBIAN_FRONTEND=noninteractive apt-get install -y -q --no-install-recommends $need
}

# 1. The tools of this script.
if [ -n "$(missing ca-certificates curl gpg)" ]; then
	run apt-get update -q
	apt_install ca-certificates curl gpg
fi

# 2. The keys and the sources of farglass and jad.
fingerprint() {
	home=$(mktemp -d)
	GNUPGHOME=$home gpg --batch --with-colons --show-keys "$1" 2>/dev/null |
		awk -F: '/^fpr/ {print $10; exit}'
	rm -rf "$home"
}

changed=false
add_repo() {
	name=$1 url=$2 fpr=$3
	key=$KEYRINGS/$name.asc
	dl=$(mktemp)
	curl -fsSL --proto '=https' -o "$dl" "$url/$name.asc" || die "cannot download $url/$name.asc"
	got=$(fingerprint "$dl")
	[ "$got" = "$fpr" ] || die "the key of $name has the fingerprint ${got:-none}, not $fpr"
	if put "$key" 0644 <"$dl"; then changed=true; fi
	rm -f "$dl"
	if put "$SOURCES/$name.sources" 0644 <<EOF; then changed=true; fi
Types: deb
URIs: $url
Suites: stable
Components: main
Architectures: $arch
Signed-By: $key
EOF
}
add_repo farglass "$FARGLASS_URL" "$FARGLASS_FPR"
add_repo jad "$JAD_URL" "$JAD_FPR"
hub_parts=""
if $hub; then
	add_repo glasshouse "$GLASSHOUSE_URL" "$GLASSHOUSE_FPR"
	# The hub records each connection and refuses nothing (mode observe).
	hub_parts=glasshouse-hub
fi

# 3. The packages.
browser_parts=""
[ "$browser" = none ] || browser_parts=$browser
parts=$(echo "$DESKTOP_PARTS" | awk 'NF {print $1}')
# shellcheck disable=SC2086
if $changed || [ -n "$(missing farglassctl jad $JAD_PARTS $parts $browser_parts $hub_parts)" ]; then
	run apt-get update -q
fi
# shellcheck disable=SC2086
apt_install farglassctl jad $JAD_PARTS $parts $browser_parts $hub_parts

# 4. The farglass host. farglassctl install runs one time. After it, apt
# updates farglassctl and farglassctl update updates the host (ADR-018).
if [ -x /usr/libexec/farglass/farglassd ]; then
	for u in $users; do
		if ! id -nG "$u" | tr ' ' '\n' | grep -qx farglass-users; then
			say "add $u to farglass-users"
			run farglassctl user add "$u"
		fi
	done
else
	# farglassctl finds the newest release through api.github.com, which
	# refuses a caller without a token after 60 calls in one hour from one
	# address. The release page of github.com gives the tag with no limit.
	if [ -z "$farglass_release" ]; then
		farglass_release=$(curl -fsSI --proto '=https' https://github.com/scuq/farglass/releases/latest |
			tr -d '\r' | sed -n 's|^[Ll]ocation: .*/releases/tag/\(v[0-9][0-9A-Za-z.~+-]*\)$|\1|p') || true
	fi
	set -- install
	[ -z "$farglass_release" ] || set -- "$@" --release "$farglass_release"
	for u in $users; do set -- "$@" --user "$u"; done
	say "install the farglass host"
	run farglassctl "$@"
fi

# 5. The jad gateway, and the users of jad.
if [ ! -f /etc/jad/gateway.json ]; then
	say "install the jad gateway"
	run jad gateway install
fi
for u in $users; do
	if ! id -nG "$u" | tr ' ' '\n' | grep -qx jad-users; then
		say "add $u to jad-users"
		run usermod -aG jad-users "$u"
	fi
done

# 6. jad starts for each user at the first login. The user unit runs
# jad install one time for each member of jad-users.
put "$LIBEXEC/jad-setup" 0755 <<'EOF' || true
#!/bin/sh
# jad-setup runs `jad install --now` one time for a member of jad-users.
# glasshouse-jad-setup.service starts it at the first login of the user.
set -eu
id -nG | tr ' ' '\n' | grep -qx jad-users || exit 0
exec /usr/bin/jad install --now --image "${JAD_IMAGE:-auto}"
EOF
put "$USER_UNITS/glasshouse-jad-setup.service" 0644 <<'EOF' || true
[Unit]
Description=glasshouse: set up jad for this user
Documentation=https://github.com/scuq/glasshouse
# jad install writes this unit. After that, the setup does not run again.
ConditionPathExists=!%h/.config/systemd/user/jad.service

[Service]
Type=oneshot
# /etc/default/glasshouse-jad can set JAD_IMAGE=never, to build the image
# of jad later and not at the first login.
EnvironmentFile=-/etc/default/glasshouse-jad
ExecStart=/usr/libexec/glasshouse/jad-setup
TimeoutStartSec=infinity

[Install]
WantedBy=default.target
EOF
if [ ! -e "$USER_UNITS/default.target.wants/glasshouse-jad-setup.service" ]; then
	say "enable glasshouse-jad-setup.service for each user"
	run systemctl --global enable glasshouse-jad-setup.service
fi

say "done"
host=$(hostname -f 2>/dev/null || hostname)
say "farglass: https://$host:8443"
say "jad:      https://$host:7433"
