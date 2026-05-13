# Lane 6 — Build/Release Evidence Summary

Scope: read-only probe for build/test/vet/race/gofmt/release verification commands supported by the repo.

## Evidence found

- `Makefile` defines the only repo-local build/test targets found in this checkout:
  - `build`: `go build -ldflags "-X main.Version=0.3.0" -o autoforge ./cmd/autoforge`
  - `test`: `go test -race ./...`
  - `test-cover`: `go test -cover ./...`
  - `lint`: `golangci-lint run ./...`
  - `vet`: `go vet ./...`
  - `bench`: `go test -bench=. -benchmem ./internal/memory/ ./internal/verify/`
  - `clean`: `rm -f autoforge`
- `docs/release-evidence-checklist.md` and `docs/v0.5.0-verification-gate-depth.md` define release verification commands with temp-cache and release-smoke paths.
- `docs/v0.4.0-spec.md` and `docs/v0.4.0-closeout-evidence.md` repeat the baseline test/race/vet/gofmt commands and add focused package tests for CLI and MCP auth.
- No `.github/workflows/*`, `Taskfile.*`, or `package.json` files were present in this checkout.

## Supported exact command strings

### Baseline build/test/lint/vet

- `go build -ldflags "-X main.Version=0.3.0" -o autoforge ./cmd/autoforge`
- `go test -race ./...`
- `go test -cover ./...`
- `golangci-lint run ./...`
- `go vet ./...`
- `go test -bench=. -benchmem ./internal/memory/ ./internal/verify/`

### Release evidence checklist commands

- `GOCACHE=/tmp/autoforge-v2-v050-gocache GOPROXY=off go test -count=1 ./...`
- `GOCACHE=/tmp/autoforge-v2-v050-racecache GOPROXY=off go test -race -count=1 ./...`
- `GOCACHE=/tmp/autoforge-v2-v050-gocache GOPROXY=off go vet ./...`
- `gofmt -l $(find cmd internal pkg test -name '*.go' | sort)`
- `TMPDIR=$(mktemp -d /tmp/autoforge-v050-smoke-XXXXXX)`
- `PROJECT="$TMPDIR/project"`
- `RUN_ID="v050-smoke-run"`
- `REPORT="$PROJECT/.autoforge/reports/gate-v050-smoke.json"`
- `mkdir -p "$PROJECT"`
- `autoforge --dir "$PROJECT" init`
- `autoforge --dir "$PROJECT" run --run-id "$RUN_ID"`
- `autoforge --dir "$PROJECT" verify --report "$REPORT"`
- `python -m json.tool "$REPORT" >/dev/null`
- `autoforge --dir "$PROJECT" gate --report "$REPORT"`
- `autoforge --dir "$PROJECT" status --run-id "$RUN_ID"`
- `autoforge --dir "$PROJECT" status --report "$REPORT"`
- `grep -F 'gate_result' "$PROJECT/.autoforge/event.log"`
- `grep -F 'gate-v050-smoke.json' "$PROJECT/.autoforge/event.log"`

### v0.4/v0.3 closeout commands

- `go test -count=1 ./...`
- `go test -race -count=1 ./...`
- `go vet ./...`
- `gofmt -l $(find cmd internal pkg test -name '*.go' | sort)`
- `GOCACHE=/tmp/autoforge-v2-gocache GOPROXY=off go test -count=1 ./internal/cli -run 'TestRunResumeBlocksStaleAttemptByDefault|TestRunRetryStaleCreatesNewAttemptID|TestRunCreatesRunProjectionAndStatusRunID'`
- `GOCACHE=/tmp/autoforge-v2-gocache GOPROXY=off go test -count=1 ./internal/mcp -run 'TestServeHTTP_BearerTokenAuth|TestServeHTTP_NoAuthTokenAllowsRequest'`
- `GOCACHE=/tmp/autoforge-v2-remediation-gocache GOPROXY=off go test -count=1 ./...`
- `GOCACHE=/tmp/autoforge-v2-remediation-racecache GOPROXY=off go test -race -count=1 ./...`
- `GOCACHE=/tmp/autoforge-v2-remediation-gocache GOPROXY=off go vet ./...`
- `bash /tmp/autoforge-v2-v040-remediation-smoke.sh` (external script, not repo-local)

## Writes / network / secrets

- `go build ... -o autoforge ./cmd/autoforge` writes a binary at repo root.
- `clean` deletes `./autoforge`.
- The release-smoke `autoforge --dir "$PROJECT" ...` commands write under the disposable temp project, not inside the repository checkout.
- Commands with `GOPROXY=off` are explicitly offline; no repo secrets are required.
- `AUTOFORGE_MCP_TOKEN` is only relevant for optional HTTP MCP auth tests/docs, not for the baseline build/test/vet/race/gofmt commands.
