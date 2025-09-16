BIN := bin/server
MAIN := cmd/server/main.go
CONFIG := _testbed/config.toml
DEV_CONFIG := config.dev.toml

.PHONY: all build run run-go clean dev dev-server dev-vite

all: build

build:
	go build -o $(BIN) $(MAIN)

run: build
	./$(BIN) -conf $(CONFIG)

run-go:
	go run $(MAIN) -conf $(CONFIG)

# Development mode targets
dev: run-go

dev-vite:
	cd web/src && npm run dev

clean:
	rm -f $(BIN)
