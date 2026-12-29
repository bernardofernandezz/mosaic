# The development tasks. On Windows, use the go commands directly.

# Pinned here and used by CI, so that both see the same findings.
GOLANGCI_LINT = github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK = golang.org/x/vuln/cmd/govulncheck@v1.11.0
ACTIONLINT = github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

# Tasks that look at the code for one system. A tool is built for this machine and then told to
# look at the code for the other one.
LINT = lint-linux lint-windows
VULNERABILITIES = vulnerabilities-linux vulnerabilities-windows
BUILDS = build-linux build-windows

.PHONY: help build fmt check lint test vulnerabilities test-windows release tidy workflows $(LINT) $(VULNERABILITIES) $(BUILDS)

help: ## List the tasks
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "make %-16s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Build ./mosaic
	CGO_ENABLED=0 go build -trimpath -o mosaic ./cmd/mosaic

fmt: ## Format the code and sort the imports
	go run $(GOLANGCI_LINT) fmt

check: lint test vulnerabilities $(BUILDS) ## Run what CI checks. With -j, side by side

lint: tidy workflows $(LINT) ## Check format, conventions, package boundaries and workflows

test: ## Run the tests with the race detector
	go test -race ./...

vulnerabilities: $(VULNERABILITIES) ## Look for known vulnerabilities in what the program calls

test-windows: ## Run the tests natively on Windows, from WSL2
	./scripts/test-windows.sh

release: ## Build the files of a release from a tag
	./scripts/release.sh

tidy:
	go mod tidy -diff

# Without shellcheck and pyflakes, which it uses only where they happen to be installed.
workflows:
	go run $(ACTIONLINT) -shellcheck= -pyflakes=

$(LINT): lint-%:
	go run -exec "env GOOS=$*" $(GOLANGCI_LINT) run --allow-parallel-runners

$(VULNERABILITIES): vulnerabilities-%:
	go run -exec "env GOOS=$*" $(GOVULNCHECK) ./...

$(BUILDS): build-%:
	CGO_ENABLED=0 GOOS=$* go build -trimpath -o /dev/null ./cmd/mosaic
