# Shortcuts for Linux and WSL2. On Windows, use the go commands directly.

GO ?= go
# Pinned here and used by CI, so that both see the same findings.
GOLANGCI_LINT = github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK = golang.org/x/vuln/cmd/govulncheck@v1.11.0
# Builds a tool for this machine and lets it look at the code for another system.
FOR_LINUX = $(GO) run -exec "env GOOS=linux"
FOR_WINDOWS = $(GO) run -exec "env GOOS=windows"

.PHONY: build check lint test vulnerabilities test-windows release

build:
	CGO_ENABLED=0 $(GO) build -trimpath -o mosaic ./cmd/mosaic

check: lint test vulnerabilities
	CGO_ENABLED=0 GOOS=linux $(GO) build -o /dev/null ./cmd/mosaic
	CGO_ENABLED=0 GOOS=windows $(GO) build -o /dev/null ./cmd/mosaic

# golangci-lint includes go vet and gofmt.
lint:
	$(GO) mod tidy -diff
	$(FOR_LINUX) $(GOLANGCI_LINT) run
	$(FOR_WINDOWS) $(GOLANGCI_LINT) run

test:
	$(GO) test -race ./...

vulnerabilities:
	$(FOR_LINUX) $(GOVULNCHECK) ./...
	$(FOR_WINDOWS) $(GOVULNCHECK) ./...

# From WSL2: cross-compiles the tests into dist/test and runs them natively on the Windows host.
test-windows:
	@mkdir -p dist/test; failed=0; \
	for package in $$(GOOS=windows $(GO) list -f '{{if .TestGoFiles}}{{.Dir}}{{end}}' ./...); do \
		name=$$(basename "$$package"); program="$(CURDIR)/dist/test/$$name.test.exe"; \
		GOOS=windows $(GO) test -c -o "$$program" "$$package" || exit 1; \
		printf '%s: ' "$$name"; \
		(cd "$$package" && "$$program" -test.count=1) || failed=1; \
	done; exit $$failed

# Needs a clean checkout of a tag, because the version comes from Git. The same commit and the same
# Go version give the same bytes. The libraries inside the programs require that their licences come
# along, so those are collected from what the finished programs contain (LICENSE… or COPYING…).
release:
	@tag=$$(git describe --exact-match --tags) || { echo "this commit has no tag"; exit 1; }; \
	test -z "$$(git status --porcelain)" || { echo "the checkout has changes"; exit 1; }; \
	mkdir -p dist; \
	for system in linux windows; do \
		suffix=; [ $$system = windows ] && suffix=.exe; \
		CGO_ENABLED=0 GOOS=$$system GOARCH=amd64 $(GO) build -trimpath -buildvcs=true -ldflags="-s -w" \
			-o "dist/mosaic-$$tag-$$system-amd64$$suffix" ./cmd/mosaic || exit 1; \
	done; \
	{ cat LICENSE; \
	for module in $$($(GO) version -m dist/mosaic-$$tag-* | awk '$$1 == "dep" { print $$2 }' | sort -u); do \
		printf '\n======== %s ========\n\n' "$$module"; \
		cat "$$($(GO) list -m -f '{{.Dir}}' "$$module")"/[LC][IO][CP][EY]* || exit 1; \
	done; \
	printf '\n======== Go ========\n\n'; cat "$$($(GO) env GOROOT)/LICENSE"; } > "dist/LICENSES-$$tag.txt" || exit 1; \
	cd dist && sha256sum "mosaic-$$tag-linux-amd64" "mosaic-$$tag-windows-amd64.exe" | tee "SHA256SUMS-$$tag"
