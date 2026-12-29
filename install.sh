#!/bin/sh
# Downloads the mrydex-ai binary from its GitHub release, verifies it against its SHA-256 and leaves it in
# ~/.mrydex-ai/bin. It installs nothing else: at the end it prints the command that installs the skills.
#
#   curl -fsSL https://raw.githubusercontent.com/MRydex/mrydex-ai/main/install.sh | sh
#
# MRYDEX_AI_VERSION picks a version (without the "v"); without it, the latest release.
set -eu

name="mrydex-ai"
releases="${MRYDEX_AI_RELEASE_URL:-https://github.com/MRydex/$name/releases/download}"
version_url="${MRYDEX_AI_VERSION_URL:-https://github.com/MRydex/$name/releases/latest/download/package.json}"
bin_dir="${MRYDEX_AI_HOME:-$HOME/.mrydex-ai}/bin"

fail() {
  echo "$name: $1" >&2
  exit 1
}

fetch() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then
    # curl reads a release copied to a folder (file://); wget does not
    case "$1" in
      file://*) fail "installing from file:// needs curl" ;;
    esac
    wget -q -O "$2" "$1"
  else
    fail "curl or wget is required"
  fi
}

case "$(uname -s)" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *) fail "no binary for $(uname -s). On Windows: install.ps1" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) fail "no binary for $(uname -m)" ;;
esac

# Cleanup is set up before anything is created: a signal at any moment leaves nothing behind
work=""
staged=""
trap '[ -z "$work" ] || rm -rf "$work"; [ -z "$staged" ] || rm -f "$staged"' EXIT
# A signal stops the script (and goes through the EXIT cleanup): without this it would continue after the trap
trap 'exit 130' INT
trap 'exit 143' TERM
work="$(mktemp -d)"

version="${MRYDEX_AI_VERSION:-}"
if [ -z "$version" ]; then
  fetch "$version_url" "$work/package.json" || fail "could not read the latest version ($version_url)"
  version="$(sed -n 's/^ *"version": *"\([0-9][0-9.]*\)".*/\1/p' "$work/package.json" | head -n 1)"
fi
# The value comes from the network or the environment and ends up in a URL and in the terminal: a version number only
case "$version" in
  "" | *[!0-9.]*) fail "invalid version: '$version'" ;;
esac

asset="${name}_${version}_${os}_${arch}"
fetch "$releases/v$version/$asset" "$work/$asset" || fail "release v$version does not include $asset"
fetch "$releases/v$version/checksums.txt" "$work/checksums.txt" || fail "release v$version does not include checksums.txt"

expected="$(awk -v file="$asset" '$2 == file || $2 == "*" file { print $1; exit }' "$work/checksums.txt")"
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$work/$asset" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$work/$asset" | awk '{ print $1 }')"
else
  fail "sha256sum or shasum is required to verify the binary"
fi
[ -n "$expected" ] || fail "checksums.txt does not include $asset"
[ "$expected" = "$actual" ] || fail "the downloaded binary does not match its published SHA-256: not installed"

mkdir -p "$bin_dir"
chmod 755 "$work/$asset"
# First next to it and then a rename: if the command is running, no half-written file is left
staged="$bin_dir/$name.tmp.$$"
cp "$work/$asset" "$staged"
# It is checked there (the temp folder may not allow execution) and before touching the existing one: a binary that
# does not run never replaces one that does
if [ "$("$staged" --version 2>/dev/null)" != "v$version" ]; then
  rm -f "$staged"
  fail "the v$version binary does not run on this machine: not installed"
fi
mv -f "$staged" "$bin_dir/$name"

echo "$name v$version at $bin_dir/$name"
echo "Install the skills: $bin_dir/$name install"
case ":$PATH:" in
  *":$bin_dir:"*) ;;
  *) echo "To type just \"$name\", add $bin_dir to PATH." ;;
esac
