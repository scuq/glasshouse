#!/bin/sh
# repo.sh makes the signed apt repository of glasshouse from Debian packages
# (F003). The GnuPG home in GNUPGHOME must hold the signing key. It follows
# packaging/apt/repo.sh of farglass.
#
# usage: repo.sh SITE KEYID DEB...
#   SITE   the directory of the site; repo.sh writes dists/, pool/, and glasshouse.asc
#   KEYID  the fingerprint of the signing key
set -eu

[ $# -ge 3 ] || { echo "usage: repo.sh SITE KEYID DEB..." >&2; exit 2; }
site=$1 key=$2
shift 2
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
