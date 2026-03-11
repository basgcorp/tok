VERSION := $(shell cat VERSION 2>/dev/null || echo "dev")
GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown")
GIT_DIRTY := $(shell git status --porcelain 2>/dev/null | head -1)
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X github.com/basgcorp/tok/version.Version=$(VERSION) \
	-X github.com/basgcorp/tok/version.GitCommit=$(GIT_COMMIT) \
	-X github.com/basgcorp/tok/version.GitDirty=$(GIT_DIRTY) \
	-X github.com/basgcorp/tok/version.BuildDate=$(BUILD_DATE)

.PHONY: build clean test install

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -trimpath -o bin/tok .

clean:
	rm -rf bin/

test:
	go test ./...

install:
	CGO_ENABLED=0 go install -ldflags "$(LDFLAGS)" -trimpath .

.PHONY: release-snapshot
release-snapshot:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -trimpath -o bin/tok-linux-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -trimpath -o bin/tok-darwin-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -trimpath -o bin/tok-darwin-arm64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -trimpath -o bin/tok-windows-amd64.exe .
