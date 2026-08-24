# okf-builder — Go toolchain
#
# The Go binaries in build/ are the canonical implementation; the legacy
# bash scripts live in src/scripts/legacy/ and are not used by these targets.

BIN_DIR ?= build

GO      ?= go
GOFLAGS ?=

BINS := okf-validate okf-regenerate-index okf-check-links okf-migrate-v01-to-v02

.PHONY: all clean test fmt vet $(BINS)

all: $(BINS)

# Pattern rule for the per-binary targets: `make okf-validate` builds only that
# binary; `make` builds all three.
$(BINS): %: FORCE
	cd src && $(GO) build $(GOFLAGS) -o ../$(BIN_DIR)/$@ ./cmd/$@

# Always rebuild (binaries have no source prerequisites in this shape).
.PHONY: FORCE
FORCE:

test:
	cd src && $(GO) test ./...

fmt:
	cd src && gofmt -w $$(find . -name '*.go')

vet:
	cd src && $(GO) vet ./...

clean:
	rm -rf $(BIN_DIR)
