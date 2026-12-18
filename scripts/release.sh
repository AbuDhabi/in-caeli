#!/bin/sh
# Cross-compile In Caeli for every release target and zip each build with
# the player README and licenses. Usage: scripts/release.sh [outdir]
# Run from the repository root. Archives are named in-caeli-<ref>-<os>-<arch>.zip,
# where <ref> is the exact git tag at HEAD, or the short commit hash.
set -eu

out=${1:-dist}
ref=$(git describe --tags --exact-match 2>/dev/null || git rev-parse --short HEAD)
targets="linux/amd64 linux/arm64 windows/amd64 windows/arm64 darwin/amd64 darwin/arm64"

rm -rf "$out"
mkdir -p "$out"
for t in $targets; do
	os=${t%/*}
	arch=${t#*/}
	name=in-caeli-$ref-$os-$arch
	dir=$out/$name
	exe=in-caeli
	[ "$os" = windows ] && exe=in-caeli.exe
	mkdir -p "$dir"
	echo "build $name"
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "$dir/$exe" .
	cp LICENSE assets/DejaVu-LICENSE.txt "$dir/"
	cp scripts/release-README.txt "$dir/README.txt"
	(cd "$out" && zip -qr "$name.zip" "$name")
	rm -rf "$dir"
done
