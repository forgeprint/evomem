#!/usr/bin/env bash
# install.sh against a fake release on disk: it installs what the checksums
# vouch for and refuses what they do not. Offline, so ci.sh runs it.
set -euo pipefail
cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

case "$(uname -s)" in Darwin) os=darwin ;; *) os=linux ;; esac
case "$(uname -m)" in x86_64 | amd64) arch=amd64 ;; *) arch=arm64 ;; esac
version=v9.9.9
file="evomem-${version}-${os}-${arch}"
release="$work/release/$version"
mkdir -p "$release"

printf '#!/bin/sh\necho %s\n' "$version" > "$release/$file"
(cd "$release" && { sha256sum "$file" 2>/dev/null || shasum -a 256 "$file"; } > SHA256SUMS)

run() {
	EVOMEM_DOWNLOAD_BASE="file://$work/release" EVOMEM_INSTALL_DIR="$work/bin" \
		sh scripts/install.sh "$@"
}

echo "==> install.sh: a release whose checksum matches"
run "$version" > "$work/out" 2>&1 || { cat "$work/out"; exit 1; }
[ "$("$work/bin/evomem")" = "$version" ] || { echo "installed the wrong thing" >&2; exit 1; }

echo "==> install.sh: a binary that is not what was listed"
rm -rf "$work/bin"
printf 'tampered\n' >> "$release/$file"
if run "$version" > "$work/out" 2>&1; then
	echo "installed a binary whose checksum does not match" >&2
	exit 1
fi
grep -q 'checksum mismatch' "$work/out" || { cat "$work/out"; exit 1; }
[ ! -e "$work/bin/evomem" ] || { echo "left the binary behind" >&2; exit 1; }

echo "==> install.sh: a binary the checksums do not list"
printf 'deadbeef  someone-else\n' > "$release/SHA256SUMS"
if run "$version" > "$work/out" 2>&1; then
	echo "installed a binary SHA256SUMS does not list" >&2
	exit 1
fi
grep -q 'does not list' "$work/out" || { cat "$work/out"; exit 1; }

echo "==> install.sh: a version that is not one"
if run "latest; rm -rf ~" > "$work/out" 2>&1; then
	echo "accepted a malformed version" >&2
	exit 1
fi
