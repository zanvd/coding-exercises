#!/bin/sh
# Installs the released exercises binary into the repository root.
# Usage: sh tui/scripts/install.sh   (VERSION=v1.2.3 to pin a release)
set -eu

die() {
	echo "install: $*" >&2
	exit 1
}

root=$(cd "$(dirname "$0")/../.." && pwd)

# Release source: the update.repo URL in tui/config.yaml. The reference for what it may look like is update.ParseRepo,
# so keep the characters below in sync with it. The value must be a plain, unquoted URL on its own line.
repo=$(sed -n 's#^[[:space:]]*repo:[[:space:]]*https://github.com/\([A-Za-z0-9-][A-Za-z0-9-]*/[A-Za-z0-9_-][A-Za-z0-9._-]*\)/\{0,1\}[[:space:]]*$#\1#p' "$root/tui/config.yaml" | head -n 1)
repo=${repo%/}
repo=${repo%.git}
[ -n "$repo" ] || die "no update.repo in tui/config.yaml"

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "unsupported OS: $(uname -s)" ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported architecture: $(uname -m)" ;;
esac

asset="exercises_${os}_${arch}"
case ${VERSION:-} in
"" | v*) ;;
*) VERSION=v$VERSION ;;
esac
if [ -n "${VERSION:-}" ]; then
	base="https://github.com/$repo/releases/download/$VERSION"
else
	base="https://github.com/$repo/releases/latest/download"
fi

if command -v sha256sum >/dev/null 2>&1; then
	sha256() { sha256sum "$1" | cut -d ' ' -f 1; }
elif command -v shasum >/dev/null 2>&1; then
	sha256() { shasum -a 256 "$1" | cut -d ' ' -f 1; }
else
	die "neither sha256sum nor shasum found"
fi

target="$root/exercises"
tmp=$(mktemp "$root/.exercises.XXXXXX")
sums=$(mktemp)
trap 'rm -f "$tmp" "$sums"' EXIT
trap 'exit 1' INT TERM

echo "Downloading $asset from $repo ${VERSION:-(latest)}"
curl -fsSL -o "$tmp" "$base/$asset" || die "download of $asset failed"
curl -fsSL -o "$sums" "$base/checksums.txt" || die "download of checksums.txt failed"

want=$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1; exit }' "$sums")
[ -n "$want" ] || die "$asset not listed in checksums.txt"
[ "$(sha256 "$tmp")" = "$want" ] || die "checksum mismatch for $asset"

chmod 755 "$tmp"
mv "$tmp" "$target"
echo "Installed $target"
