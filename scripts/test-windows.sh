#!/bin/sh
# Runs the tests natively on Windows, from WSL2: builds the test programs into dist/test and starts
# them on the host. There is no race detector, because it needs a C compiler for Windows.
set -eu
cd "$(dirname "$0")/.."
export GOOS=windows

programs=$PWD/dist/test
mkdir -p "$programs"
go test -c -o "$programs/" ./...

failed=0
for package in $(go list -f '{{if .TestGoFiles}}{{.Dir}}{{end}}' ./...); do
  name=$(basename "$package")
  printf '%s: ' "$name"
  (cd "$package" && "$programs/$name.test.exe" -test.count=1) || failed=1
done
exit $failed
