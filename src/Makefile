# RogueGame
BINARY		:= bin/rogue
BUILD_PKG	:= ./cmd/rogue
LDFLAGS := -s -w

LOCAL_BIN := $(CURDIR)/bin

.PHONY: \
	all \
	help \
	build run \
	test cover \
	fmt vet \
	deps tidy verify \
	clean clean-tools \

# =========================
# Build & Run
# =========================
all: fmt run

build: deps		## Build binary
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(BUILD_PKG)

run: build		## Run binary
	./$(BINARY)

# =========================
# Tests
# =========================

test:		## Run tests
	go test -race -cover ./...

cover:		## Coverage HTML report
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# =========================
# Quality
# =========================

vet:		## go vet
	go vet ./...

fmt: tidy		## Run go fmt and go fix
	go fix ./...
	gofmt -s -w .

check: vet test		## Full CI check locally

# =========================
# Go modules
# =========================

deps:		## Download modules
	go mod download

tidy:		## Tidy modules
	go mod tidy

verify:		## Verify modules
	go mod verify

# =========================
# Tool installation
# =========================

$(LOCAL_BIN):
	mkdir -p $(LOCAL_BIN)

# =========================
# Cleanup
# =========================

clean:		## Remove build artifacts
	rm -rf $(BINARY) $(BINARY).tar coverage.out coverage.html

clean-tools:		## Remove local tools
	rm -rf $(LOCAL_BIN)

# =========================
# Help
# =========================
help:		## Show this help
	@grep -h -E '^[a-zA-Z0-9_.-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'
