.PHONY: build test lint clean run install

BINARY := agentx
BUILD_DIR := bin
CMD := ./cmd/agentx

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

build:
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(CMD)

test:
	go test -race -coverprofile=coverage.txt ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf $(BUILD_DIR) dist coverage.txt coverage.html

run: build
	./$(BUILD_DIR)/$(BINARY)

install:
	go install -ldflags "$(LDFLAGS)" $(CMD)
