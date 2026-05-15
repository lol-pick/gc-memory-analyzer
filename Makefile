BINARY      := gc-memory-analyzer
PKG         := ./...
BUILD_DIR   := bin
BIN_DIR := ./bin

GOLANGCI_VERSION ?= v2.1.6
GOLANGCI         := $(BIN_DIR)/golangci-lint

.PHONY: run build vet test fmt tidy clean

run:
	go run ./cmd/server

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/server

vet:
	go vet $(PKG)

test:
	go test -race -count=1 $(PKG)

fmt:
	gofmt -w .

tidy:
	go mod tidy

clean:
	rm -rf $(BUILD_DIR)

$(GOLANGCI):
	@mkdir -p $(BIN_DIR)
	GOBIN=$(abspath $(BIN_DIR)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

.PHONY: lint
lint: $(GOLANGCI)
	$(GOLANGCI) run $(PKG)
	$(GOLANGCI) fmt --diff $(PKG)

.PHONY: lint-fix
lint-fix: $(GOLANGCI) 
	$(GOLANGCI) fmt $(PKG)
