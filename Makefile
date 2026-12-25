# One entry point for every check. CI runs the same targets.

GO_ARCH_LINT_VERSION  := v1.19.3
GOLANGCI_LINT_VERSION := v2.16.0
GITLEAKS_VERSION      := v8.30.1
GOVULNCHECK_VERSION   := v1.11.0

BIN       := $(CURDIR)/.bin
PLATFORMS := linux/amd64 linux/arm64 darwin/arm64

.PHONY: check tools tidy arch lint test gates leaks vuln build

# Everything CI runs, in the same order.
check: tidy arch lint test gates leaks vuln build

# ensure-tool installs a pinned tool into .bin unless that exact version is
# already there. Arguments: name, version, Go package.
define ensure-tool
	@if [ "$$(cat $(BIN)/.$(1).version 2>/dev/null)" != "$(2)" ]; then \
		echo "install $(1) $(2)"; \
		GOBIN=$(BIN) go install $(3)@$(2) && echo "$(2)" > $(BIN)/.$(1).version; \
	fi
endef

tools:
	$(call ensure-tool,go-arch-lint,$(GO_ARCH_LINT_VERSION),github.com/fe3dback/go-arch-lint)
	$(call ensure-tool,golangci-lint,$(GOLANGCI_LINT_VERSION),github.com/golangci/golangci-lint/v2/cmd/golangci-lint)
	$(call ensure-tool,gitleaks,$(GITLEAKS_VERSION),github.com/zricethezav/gitleaks/v8)
	$(call ensure-tool,govulncheck,$(GOVULNCHECK_VERSION),golang.org/x/vuln/cmd/govulncheck)

tidy:
	go mod tidy -diff

# The config is named explicitly: a second config file must not replace it.
arch: tools
	$(BIN)/go-arch-lint check --arch-file .go-arch-lint.yml

# A linter sees only the files of one platform and one set of build tags, so
# it runs once for every platform the program is built for, and once more for
# the canary tests, which carry the `gates` tag. Every run happens even if an
# earlier one failed.
lint: tools
	@status=0; \
	for platform in $(PLATFORMS); do \
		echo "lint $$platform"; \
		GOOS=$${platform%/*} GOARCH=$${platform#*/} \
			$(BIN)/golangci-lint run --config .golangci.yml ./... || status=1; \
	done; \
	echo "lint tools/gatetest with the gates tag"; \
	$(BIN)/golangci-lint run --config .golangci.yml --build-tags gates ./tools/gatetest/... || status=1; \
	exit $$status

test:
	CGO_ENABLED=1 go test -race -count=1 ./...

gates: tools
	go test -tags gates -count=1 ./tools/gatetest/

leaks: tools
	scripts/leaks.sh

vuln: tools
	$(BIN)/govulncheck ./...

build:
	@for platform in $(PLATFORMS); do \
		echo "build $$platform"; \
		CGO_ENABLED=0 GOOS=$${platform%/*} GOARCH=$${platform#*/} go build ./... || exit 1; \
	done
