.PHONY: build test test-cover lint vet bench clean

# AutoForge V2 — Codex enhancement harness build targets.
VERSION ?= 0.4.0

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o autoforge ./cmd/autoforge

test:
	go test -race ./...

test-cover:
	go test -cover ./...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

bench:
	go test -bench=. -benchmem ./internal/memory/ ./internal/verify/

clean:
	rm -f autoforge
