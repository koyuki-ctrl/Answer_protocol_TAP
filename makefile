install:
	go mod download

build:
	go build -o bin/server ./cmd/server
	go build -o bin/client-cli ./cmd/client/cli
	go build -o bin/client-gui ./cmd/client/gui

run-server:
	go run ./cmd/server

run-client:
	go run ./cmd/client/cli

run-client-gui:
	go run ./cmd/client/gui

lint:
	go vet ./...

clean:
	go clean -cache -testcache
	rm -rf bin/

.PHONY: install build run-server run-client run-client-gui lint clean