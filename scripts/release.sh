#!/bin/sh
# Builds the files of a release into dist/: a program per system and processor, the licences and the
# checksums.
#
# Needs a clean checkout of a tag, because the version comes from Git. The same commit and the same
# Go version give the same bytes.
set -eu
cd "$(dirname "$0")/.."

fail() {
  echo "release: $1" >&2
  exit 1
}

tag=$(git describe --exact-match --tags) || fail "this commit has no tag"
[ -z "$(git status --porcelain)" ] || fail "the checkout has changes"

mkdir -p dist
cd dist
set -- # the programs
for os in linux windows; do
  for arch in amd64 arm64; do
    program=mosaic-$tag-$os-$arch
    [ $os = linux ] || program=$program.exe
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=true -ldflags="-s -w" -o "$program" ../cmd/mosaic
    set -- "$@" "$program"
  done
done

# The libraries inside the programs require that their licences come along. The list comes from the
# finished programs, so it cannot forget one. The files are called LICENSE… or COPYING….
{
  cat ../LICENSE
  for module in $(go version -m "$@" | awk '$1 == "dep" { print $2 }' | sort -u); do
    printf '\n======== %s ========\n\n' "$module"
    cat "$(go list -m -f '{{.Dir}}' "$module")"/[LC][IO][CP][EY]*
  done
  printf '\n======== Go ========\n\n'
  cat "$(go env GOROOT)/LICENSE"
} > "LICENSES-$tag.txt"

sha256sum "$@" | tee "SHA256SUMS-$tag"
