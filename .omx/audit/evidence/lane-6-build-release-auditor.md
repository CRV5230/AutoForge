# Lane 6 — Build/Release Auditor Evidence (worker-2)

## Commands / evidence logs

- `go build -buildvcs=false -o .omx/audit/bin/autoforge ./cmd/autoforge`: `.omx/audit/logs/worker-2-build-cli-smoke.log`
- `go test ./...`: `.omx/audit/logs/worker-2-go-test-all.log`
- `go test -race ./...`: `.omx/audit/logs/worker-2-go-test-race.log`
- `go vet ./...`: `.omx/audit/logs/worker-2-go-vet.log`
- `gofmt -l cmd internal pkg test`: `.omx/audit/logs/worker-2-lint-quality.log`
- Env/deps: `.omx/audit/logs/worker-2-env-deps.log`
- Git status under review: `.omx/audit/logs/worker-2-git-status.log`

## Evidence-backed findings

1. **Deterministic local build/test baseline is green.**
   - Build succeeds.
   - `go test ./...`, `go test -race ./...`, `go vet ./...`, and gofmt check all pass.

2. **Repository under audit had pre-existing uncommitted source changes.**
   - `git status --short` showed modifications in `internal/cli/gate.go`, `internal/cli/gate_test.go`, `internal/cli/root_test.go`, `internal/cli/run.go`, `internal/cli/run_test.go`, `internal/mcp/handlers.go`, `internal/mcp/handlers_test.go` before worker audit artifacts were written (`.omx/audit/logs/worker-2-git-status.log`).
   - This audit does not attribute those changes to worker-2 and does not modify source files.

3. **Makefile release version is stale relative to source default.**
   - Source default version is `0.4.0` (`cmd/autoforge/main.go:20-21`; `.omx/audit/logs/worker-2-version.log`).
   - Makefile injects `-X main.Version=0.3.0` (`Makefile:5-7`).
   - Reproduced by building with that ldflag under `.omx/audit/bin`: output is `autoforge version 0.3.0` (`.omx/audit/logs/worker-2-make-version-skew.log`).
   - Release implication: `make build` can publish a binary reporting the wrong version.

4. **Release-ready proof is incomplete by project’s own checklist.**
   - The checklist requires disposable run/report/event-linkage/status proof and human signoff (`docs/release-evidence-checklist.md:21-69`).
   - This audit produced build/test/init/status evidence, but not full release-smoke report artifacts. Verdict: **not release-ready on current evidence alone**.

## Subagent-integrated build/release probe findings

5. **No CI workflow was found in the shallow repository scan.**
   - `find . -maxdepth 3 ... .github/workflows ...` produced no workflow files in `.omx/audit/logs/worker-2-subagent-integrated-excerpts.log`.
   - Release readiness therefore currently depends on local/manual command evidence unless another external CI surface exists outside this checkout.
