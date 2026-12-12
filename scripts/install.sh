#!/bin/sh
# Installs the evomem binary from a GitHub release (ADR-0048).
#
#   sh install.sh            the latest published release
#   sh install.sh v0.2.0     that release
#
# It downloads the one binary for this machine and the release's SHA256SUMS,
# and refuses to install a binary whose checksum is not the one listed. It
# installs into ~/.local/bin, or EVOMEM_INSTALL_DIR, and never asks for root.
#
# Read it before you run it: that is the point of it being short.
set -eu

repo="forgeprint/evomem"
base="${EVOMEM_DOWNLOAD_BASE:-https://github.com/${repo}/releases/download}"
dir="${EVOMEM_INSTALL_DIR:-$HOME/.local/bin}"

fail() {
	echo "install: $*" >&2
	exit 1
}

case "$(uname -s)" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) fail "no release binary for $(uname -s); build from source instead" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "no release binary for $(uname -m); build from source instead" ;;
esac

version="${1:-${EVOMEM_VERSION:-}}"
if [ -z "$version" ]; then
	# Drafts and prereleases are not "latest": a release is published by a
	# person (release.yml leaves it a draft), and this installs only that.
	version=$(curl -fsSL "https://api.github.com/repos/${repo}/releases/latest" |
		sed -n 's/^[[:space:]]*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
	[ -n "$version" ] || fail "could not find the latest release; name one, e.g. sh install.sh v0.2.0"
fi
case "$version" in
v[0-9]*.[0-9]*.[0-9]*) ;;
*) fail "a version is vMAJOR.MINOR.PATCH, such as v0.2.0; got $version" ;;
esac

file="evomem-${version}-${os}-${arch}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "==> downloading $file"
curl -fsSL -o "$tmp/$file" "$base/$version/$file" || fail "no $file in $version"
curl -fsSL -o "$tmp/SHA256SUMS" "$base/$version/SHA256SUMS" || fail "no SHA256SUMS in $version"

echo "==> checking its checksum"
want=$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")
[ -n "$want" ] || fail "SHA256SUMS does not list $file"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$file" | awk '{ print $1 }')
else
	got=$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')
fi
[ "$got" = "$want" ] || fail "checksum mismatch for $file: the download is not what was released"

mkdir -p "$dir"
chmod 755 "$tmp/$file"
mv "$tmp/$file" "$dir/evomem"
echo "==> installed $("$dir/evomem" version) to $dir/evomem"

case ":$PATH:" in
*":$dir:"*) ;;
*) echo "$dir is not on your PATH; add it to run evomem by name" ;;
esac
