#!/bin/sh
# Installs MOSAIC for the current user on Linux or WSL2, or updates it:
#
#   curl -fsSL https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.sh | sh
#
# It downloads one program and its checksum from the GitHub release, compares them, and moves the
# program to ~/.local/bin. It changes nothing else, needs no root and stops no process.
#
#   MOSAIC_VERSION      the release to install, for example v0.0.1. Without it, the latest one
#   MOSAIC_INSTALL_DIR  another directory for the program
#
# They belong in front of sh:  curl ... | MOSAIC_VERSION=v0.0.1 sh
#
# Everything is in a function that the last line calls, so that a download that breaks off runs nothing.
set -eu

fail() {
  echo "mosaic: $1" >&2
  exit 1
}

main() {
  # Only the tests set this one.
  releases=${MOSAIC_RELEASES_URL:-https://github.com/bernardofernandezz/mosaic/releases}

  [ "$(uname -s)" = Linux ] || fail "this script is for Linux and WSL2. For Windows there is install.ps1. Other systems are not supported"
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) fail "there is no MOSAIC for this processor ($(uname -m)), only for x86-64 and ARM64" ;;
  esac
  command -v curl > /dev/null || fail "this script needs curl"

  version=${MOSAIC_VERSION:-}
  if [ -z "$version" ]; then
    # This page redirects to the latest release, whose address ends in its tag.
    latest=$(curl -fsS -o /dev/null -w '%{redirect_url}' "$releases/latest") || fail "cannot reach $releases"
    case $latest in
      */tag/v*) version=${latest##*/tag/} ;;
      *) fail "cannot find the latest release. Choose one from $releases with MOSAIC_VERSION" ;;
    esac
  fi
  tag=v${version#v}
  case $tag in
    *[!0-9A-Za-z.-]*) fail "\"$version\" is not a version" ;;
  esac

  file=mosaic-$tag-linux-$arch
  sums=$(fetch "$releases/download/$tag/SHA256SUMS-$tag") ||
    fail "cannot read the checksums of $tag. Is it one of the versions in $releases?"
  want=$(printf '%s\n' "$sums" | awk -v file="$file" '$2 == file { print $1 }')
  [ -n "$want" ] || fail "release $tag has no program for Linux on $arch. Look for a newer one in $releases"

  dir=${MOSAIC_INSTALL_DIR:-$HOME/.local/bin}
  mkdir -p -- "$dir"
  dir=$(cd -- "$dir" && pwd)
  [ ! -d "$dir/mosaic" ] || fail "$dir/mosaic is a directory"

  # In the same directory, because only a move inside one file system is atomic.
  temporary=$(mktemp "$dir/.mosaic.XXXXXX")
  trap 'rm -f -- "$temporary"' EXIT
  trap 'exit 1' HUP INT TERM
  echo "Downloading $file"
  fetch "$releases/download/$tag/$file" > "$temporary" || fail "the download failed. Nothing was installed"
  got=$(sha256sum < "$temporary")
  [ "${got%% *}" = "$want" ] || fail "the checksum of $file is wrong. Nothing was installed"

  chmod 755 "$temporary"
  updated=
  [ ! -e "$dir/mosaic" ] || updated=yes
  mv -f -- "$temporary" "$dir/mosaic"

  echo "Installed MOSAIC $tag as $dir/mosaic"
  if [ -n "$updated" ]; then
    echo "A daemon that is running keeps the old version until you restart it: mosaic daemon stop, then mosaic daemon start"
  fi
  case :$PATH: in
    *":$dir:"*) ;;
    *)
      echo "This directory is not in your PATH. Add this line to the startup file of your shell, such as ~/.bashrc:"
      echo "  export PATH=\"$dir:\$PATH\""
      ;;
  esac
}

# A redirect may not leave HTTPS.
fetch() {
  curl -fsSL --proto-redir '=https' "$1"
}

main
