#!/bin/sh
# repo.sh makes the signed apt repository of glasshouse from Debian packages
# (F003). The GnuPG home in GNUPGHOME must hold the signing key. It follows
# packaging/apt/repo.sh of farglass.
#
# usage: repo.sh SITE KEYID DEB...
#   SITE   the directory of the site; repo.sh writes dists/, pool/, glasshouse.asc, and index.html
#   KEYID  the fingerprint of the signing key
set -eu

[ $# -ge 3 ] || { echo "usage: repo.sh SITE KEYID DEB..." >&2; exit 2; }
site=$1 key=$2
shift 2
# shellcheck disable=SC2016
version=$(dpkg-deb --showformat '${Version}' --show "$1")
# The single quotes keep the format fields of dpkg-deb.
# shellcheck disable=SC2016
for deb in "$@"; do
	name=$(dpkg-deb --showformat '${Package}' --show "$deb")
	file=$(dpkg-deb --showformat '${Package}_${Version}_${Architecture}.deb' --show "$deb")
	mkdir -p "$site/pool/main/g/$name"
	cp "$deb" "$site/pool/main/g/$name/$file"
done
cd "$site"
for arch in amd64 arm64; do
	dir=dists/stable/main/binary-$arch
	mkdir -p "$dir"
	apt-ftparchive --arch "$arch" packages pool >"$dir/Packages"
	gzip -9nkf "$dir/Packages"
done
apt-ftparchive \
	-o APT::FTPArchive::Release::Origin=glasshouse \
	-o APT::FTPArchive::Release::Label=glasshouse \
	-o APT::FTPArchive::Release::Suite=stable \
	-o APT::FTPArchive::Release::Codename=stable \
	-o APT::FTPArchive::Release::Architectures="amd64 arm64" \
	-o APT::FTPArchive::Release::Components=main \
	release dists/stable >dists/stable/Release
gpg --batch --yes --local-user "$key" --clearsign -o dists/stable/InRelease dists/stable/Release
gpg --batch --yes --local-user "$key" --armor --detach-sign -o dists/stable/Release.gpg dists/stable/Release
gpg --batch --yes --armor --export "$key" >glasshouse.asc

# The start page. apt does not read it.
cat >index.html <<EOF
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>glasshouse - the apt repository of the policy hub</title>
<style>
:root { color-scheme: dark; }
body { margin: 0 auto; padding: 32px 24px; max-width: 760px; background: #000; color: #d4d4d4;
  font: 15px/1.6 system-ui, sans-serif; }
h1 { color: #e6a446; font-size: 24px; margin: 8px 0 0; }
h2 { color: #e6a446; font-size: 18px; margin-top: 32px; border-bottom: 1px solid #333; padding-bottom: 4px; }
a { color: #9cc3ff; }
pre { background: #1a1a1a; padding: 12px 16px; border-radius: 4px; overflow-x: auto; }
code, pre { font: 13px/1.5 ui-monospace, monospace; }
.muted { color: #a0a0a0; }
</style>
</head>
<body>
<h1>glasshouse</h1>
<p>glasshouse makes a minimal Debian a desktop in a web browser, with farglass, jad, and a policy hub.
The hub records each connection with its user and app.</p>
<p>Version: <code>$version</code></p>

<h2>Install a glasshouse machine</h2>
<p>Install a minimal Debian 12 or 13 without a desktop. Then run the install script as root, and let the Linux user <code>alice</code> log in:</p>
<pre>curl -fsSLO https://raw.githubusercontent.com/scuq/glasshouse/main/install.sh
sudo sh install.sh --user alice</pre>
<p>The script adds this repository and the repositories of farglass and jad.</p>

<h2>Add only this apt repository</h2>
<p>The repository has the package <code>glasshouse-hub</code> for amd64 and arm64.</p>
<pre>sudo curl -fsSLo /usr/share/keyrings/glasshouse.asc https://scuq.github.io/glasshouse/glasshouse.asc
printf '%s\\n' 'Types: deb' 'URIs: https://scuq.github.io/glasshouse' 'Suites: stable' \\
  'Components: main' 'Signed-By: /usr/share/keyrings/glasshouse.asc' |
  sudo tee /etc/apt/sources.list.d/glasshouse.sources
sudo apt update
sudo apt install glasshouse-hub</pre>
<p class="muted">The fingerprint of the signing key is <code>$key</code>.</p>

<h2>More</h2>
<p><a href="https://github.com/scuq/glasshouse">The source, the documentation, and the releases</a>.</p>
</body>
</html>
EOF
