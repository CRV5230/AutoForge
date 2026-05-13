.PHONY: build test test-cover lint vet bench clean

# AutoForge V2 — Codex enhancement harness build targets.

build:
	go build -ldflags "-X main.Version=0.1.0-alpha" -o autoforge ./cmd/autoforge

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
