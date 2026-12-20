#!/bin/sh
# build.sh makes the Debian package glasshouse-hub from the binaries of one
# architecture (F003). The package holds glasshouse-hub, ghctl, and the
# systemd unit of the hub.
#
# usage: build.sh VERSION ARCH BINDIR OUTDIR
#   VERSION  the release without "v", for example 0.1.0
#   ARCH     amd64 or arm64
#   BINDIR   the directory with glasshouse-hub and ghctl of ARCH
#   OUTDIR   the directory for glasshouse-hub_VERSION_ARCH.deb
set -eu

[ $# -eq 4 ] || { echo "usage: build.sh VERSION ARCH BINDIR OUTDIR" >&2; exit 2; }
version=$1 arch=$2 bin=$3 out=$4
case $version in
[0-9]*.[0-9]*.[0-9]* | 0~dev*) ;;
dev) version=0~dev ;;
*) echo "build.sh: $version is not a version such as 0.1.0" >&2; exit 2 ;;
esac
case $arch in
amd64 | arm64) ;;
*) echo "build.sh: the architecture must be amd64 or arm64" >&2; exit 2 ;;
esac
here=$(cd "$(dirname "$0")/.." && pwd)

root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
chmod 0755 "$root"
install -d -m 0755 "$root/DEBIAN" "$root/usr/sbin" "$root/usr/bin" \
	"$root/usr/lib/systemd/system" "$root/usr/share/doc/glasshouse-hub"
install -m 0755 "$bin/glasshouse-hub" "$root/usr/sbin/glasshouse-hub"
install -m 0755 "$bin/ghctl" "$root/usr/bin/ghctl"
install -m 0644 "$here/systemd/glasshouse-hub.service" "$root/usr/lib/systemd/system/glasshouse-hub.service"
cat >"$root/usr/share/doc/glasshouse-hub/copyright" <<COPY
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: glasshouse
Source: https://github.com/scuq/glasshouse
COPY
chmod 0644 "$root/usr/share/doc/glasshouse-hub/copyright"

# The members of the group glasshouse-admin are the operators of the hub.
# The unit starts at the install and again after an update.
cat >"$root/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = configure ] && ! getent group glasshouse-admin >/dev/null; then
	groupadd --system glasshouse-admin
fi
if [ "$1" = configure ] && [ -d /run/systemd/system ]; then
	systemctl daemon-reload
	systemctl enable glasshouse-hub.service >/dev/null
	systemctl restart glasshouse-hub.service
fi
EOF
# A remove stops the hub and detaches its programs. An update keeps them:
# the new hub gives each pinned link its new program.
cat >"$root/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = remove ] && [ -d /run/systemd/system ]; then
	systemctl disable --now glasshouse-hub.service >/dev/null || true
	/usr/sbin/glasshouse-hub -remove >/dev/null || true
fi
EOF
cat >"$root/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
	systemctl daemon-reload || true
fi
EOF
chmod 0755 "$root/DEBIAN/postinst" "$root/DEBIAN/prerm" "$root/DEBIAN/postrm"

size=$(du -sk "$root/usr" | cut -f1)
# The binaries are static, thus the package depends on systemd only.
cat >"$root/DEBIAN/control" <<CONTROL
Package: glasshouse-hub
Version: $version
Architecture: $arch
Maintainer: glasshouse <scuq@users.noreply.github.com>
Installed-Size: $size
Depends: systemd, passwd
Section: admin
Priority: optional
Homepage: https://github.com/scuq/glasshouse
Description: policy hub of glasshouse
 glasshouse-hub knows each cgroup of the machine as a subject and records
 each connection with its user and app. It attaches eBPF programs to the
 cgroup root. Its clients use the Varlink interface io.glasshouse.Hub on
 /run/glasshouse/hub.sock. ghctl is its command-line client.
CONTROL
mkdir -p "$out"
dpkg-deb --root-owner-group -Zxz --build "$root" "$out/glasshouse-hub_${version}_${arch}.deb" >/dev/null
echo "$out/glasshouse-hub_${version}_${arch}.deb"
