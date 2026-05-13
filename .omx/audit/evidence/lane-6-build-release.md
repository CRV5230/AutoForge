# Lane 6 — Build / Release Auditor Evidence

Scope: build, CI/CD, deployment/packaging, configuration/environment variables, and release readiness for `/home/crv/project/project/Hermes/projects/AutoForge_V2`. Source files were read-only; this audit artifact is under the allowed `.omx/audit/**` path.

## Verdict

**IMPLEMENTATION-LEVEL BUILD CHECKS PASS; RELEASE PIPELINE NOT READY / NOT AUTOMATED.** The Go build/test/vet/race/gofmt checks passed locally with temp caches, but the repository has no tracked CI workflow or release packaging automation, and release proof remains manual/operator-driven.

## Evidence-backed findings

### 1. Local Go build and verification commands pass

- Command log: `/tmp/autoforge-v2-lane6-go-test.log`
  - `GOCACHE=/tmp/autoforge-v2-audit-caches/gocache GOPROXY=off go test -count=1 ./...` exited 0 and reported `ok` for `cmd/autoforge`, `internal/cli`, `internal/config`, `internal/confirm`, `internal/core`, `internal/mcp`, `internal/memory`, `internal/plan`, `internal/spec`, `internal/verify`, `pkg/types`, and `test/integration`.
- Command log: `/tmp/autoforge-v2-lane6-go-vet.log`
  - `GOCACHE=/tmp/autoforge-v2-audit-caches/gocache GOPROXY=off go vet ./...` exited 0 with no diagnostics.
- Command log: `/tmp/autoforge-v2-lane6-go-race.log`
  - `GOCACHE=/tmp/autoforge-v2-audit-caches/racecache GOPROXY=off go test -race -count=1 ./...` exited 0 across all packages.
- Command log: `/tmp/autoforge-v2-lane6-go-build.log`
  - `GOCACHE=/tmp/autoforge-v2-audit-caches/gocache GOPROXY=off go build -ldflags "-X main.Version=0.4.0-audit" -o /tmp/autoforge-v2-lane6-autoforge ./cmd/autoforge` exited 0.
  - `/tmp/autoforge-v2-lane6-autoforge version` printed `autoforge version 0.4.0-audit`.
- Command log: `/tmp/autoforge-v2-lane6-gofmt.log`
  - `gofmt -l .` printed no files.
- Command log: `/tmp/autoforge-v2-lane6-lint.log`
  - `golangci-lint run ./...` was not executable in this environment: `SKIP: golangci-lint not installed`.

### 2. Makefile supports local build/test targets, but version stamping is drift-prone

- `Makefile:1-24` declares `build`, `test`, `test-cover`, `lint`, `vet`, `bench`, and `clean`.
- `Makefile:5-6` builds `./cmd/autoforge` with `go build -ldflags "-X main.Version=0.3.0" -o autoforge`.
- `cmd/autoforge/main.go:34-35` says `Version is set via ldflags at build time` and defaults `Version = "0.4.0"`.
- Risk: the default source version and Makefile release stamp disagree (`0.4.0` vs `0.3.0`), so `make build` can produce a binary whose version lags the current source/release evidence.

### 3. No tracked CI/CD or release-packaging workflow is present

- Command log: `/tmp/autoforge-v2-lane6-repo-hygiene.log`
  - `find .github -maxdepth 3 -type f` returned no files.
  - `git ls-files .github Dockerfile docker-compose.yml .goreleaser.yml` returned no tracked files.
- Evidence: `README.md:78-87` documents Makefile targets only; no CI workflow is listed there.
- Release impact: build/test enforcement appears local/manual rather than repository-enforced by CI.

### 4. Release evidence is specified as a manual gate, not automated promotion

- `docs/release-evidence-checklist.md:3-12` says release decisions must separate implementation proof from release proof and record deterministic test command output.
- `docs/release-evidence-checklist.md:21-29` requires disposable-project smoke, report artifact JSON, and recorded smoke paths.
- `docs/release-evidence-checklist.md:51-69` requires `gate_result` event-log linkage, explicit human decision boundaries, independent review, and maintainer confirmation before merge.
- `docs/alpha-limitations.md:21-23` states cross-platform packaging, installers, and release automation are not part of v0.4.0.
- `docs/alpha-limitations.md:29-31` states tests-green, implementation-ready, release-ready, and merge-ready are separate decisions; `FAILED`, `NOT_VERIFIED`, or `REQUIRES_HUMAN` blocks release promotion until resolved or human-approved.

### 5. Disposable smoke proves report/event surfaces exist, but also exposes release-readiness blockers in a minimal project

- Command log: `/tmp/autoforge-v2-lane6-smoke-pass.log`
  - Built binary initialized a temp project under `/tmp/autoforge-v2-lane6-smoke-pass-so0MDA/project`.
  - `interview --non-interactive` persisted `.autoforge/spec.json`.
  - `plan` produced 1 task and `Plan Readiness Gate: VERIFIED`.
  - `run --run-id lane6-smoke-run --max-tasks 1` completed one local-mode attempt and wrote run/attempt evidence.
  - `gate --report .../.autoforge/reports/gate-lane6-smoke.json` wrote a report; `python3 -m json.tool` parsed it successfully.
  - `status --run-id lane6-smoke-run` showed one completed attempt and an evidence path.
  - `grep -n 'gate_result' .../.autoforge/event.log` found a `gate_result` event with `report_id` and `report_path`.
- The same smoke returned gate result `FAILED` because hard checks expected source-project files in the disposable project:
  - `status --latest-report` reported `Result: FAILED`, `Hard Blocks: 10`.
  - Evidence included `FAILED (missing: README.md, go.mod)` and `FAILED (pattern ./...: directory prefix . does not contain main module or its selected dependencies)`.
- Release impact: the report/event mechanics work, but an operator cannot treat this minimal smoke as release-ready without choosing a smoke fixture that satisfies the build/file checks or explicitly documenting the expected failure.

### 6. Configuration and environment-variable surface is small and local-first

- `internal/config/config.go:10-22` defines project config fields for event log path, state dir, decision timeout, retry budget, task/graph limits, interview cap, and `no_git`.
- `internal/config/config.go:24-38` defaults to `.autoforge/event.log`, `.autoforge/state`, 24h decision timeout, retry budget 3, phase max tasks 12, active frontier 5, interview cap 20, and `NoGit: false`.
- `internal/cli/mcp.go:51-56` reads `AUTOFORGE_MCP_TOKEN` only when no CLI `--token` is provided, then applies it via `server.SetAuthToken(token)`.
- `internal/cli/mcp.go:97-99` exposes `--token` but warns operator preference for `AUTOFORGE_MCP_TOKEN` because CLI flags can be visible in process listings.
- `internal/cli/run.go:69-75` performs a Codex CLI health check only when `--codex` is requested.
- `internal/cli/run.go:788-800` checks `codex --version` and errors if `codex` is absent from `PATH`.

## Verification summary

- PASS — Go test suite: `/tmp/autoforge-v2-lane6-go-test.log`.
- PASS — Go vet: `/tmp/autoforge-v2-lane6-go-vet.log`.
- PASS — Race test: `/tmp/autoforge-v2-lane6-go-race.log`.
- PASS — Build/version smoke: `/tmp/autoforge-v2-lane6-go-build.log`.
- PASS — gofmt empty: `/tmp/autoforge-v2-lane6-gofmt.log`.
- SKIP — golangci-lint unavailable in worker environment: `/tmp/autoforge-v2-lane6-lint.log`.
- PASS with release blocker evidence — disposable smoke wrote report, parsed JSON, status output, run evidence, and event-log linkage, but gate result was intentionally recorded as `FAILED`: `/tmp/autoforge-v2-lane6-smoke-pass.log`.

## Lane 6 release-readiness blockers / risks

1. **No CI workflow evidence**: no tracked `.github`, Docker, compose, or goreleaser files were found (`/tmp/autoforge-v2-lane6-repo-hygiene.log`).
2. **Version stamping drift**: `Makefile:5-6` stamps `0.3.0`, while `cmd/autoforge/main.go:34-35` defaults to `0.4.0`.
3. **Release automation deferred**: `docs/alpha-limitations.md:21-23` explicitly excludes cross-platform packaging, installers, and release automation from v0.4.0.
4. **Release gate still requires human/operator proof**: `docs/release-evidence-checklist.md:64-69` requires independent review and maintainer confirmation; tests green alone are insufficient.
5. **Disposable smoke fixture must be release-calibrated**: current minimal temp-project smoke proves report linkage but fails hard checks for missing source-project files (`/tmp/autoforge-v2-lane6-smoke-pass.log`).

## Subagent integration evidence

- Subagents spawned: 3 (`build-ci-map`, `env-config`, `verification-commands`).
- Model requested: `gpt-5.4-mini`.
- Integrated findings:
  - Build/CI probe confirmed Makefile targets, absence of `.github/workflows`, manual release checklist, and Makefile version drift.
  - Env/config probe reported no additional concrete blocker beyond the local-first config/token surface.
  - Verification probe did not complete before timeout and was shut down; local worker verification commands above provide the command evidence.
