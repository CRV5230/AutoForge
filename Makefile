.PHONY: build test test-cover lint vet clean

# AutoForge V2 — Codex enhancement harness build targets.

build:
	go build -ldflags "-X main.Version=0.1.0-dev" -o autoforge ./cmd/autoforge

test:
	go test ./...

test-cover:
	go test -cover ./...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

clean:
	rm -f autoforge
