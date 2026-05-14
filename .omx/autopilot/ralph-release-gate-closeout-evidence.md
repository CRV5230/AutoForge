# Ralph Evidence — Release Gate Closeout

**Date:** 2026-05-14 Asia/Shanghai  
**Branch:** `feature/v0.4.0-recoverable-run-kernel`  
**Scope:** Complete locally actionable release-gate evidence gaps without granting release approval.

## Implementation changes

- Updated `go.mod` from `go 1.22.2` to `go 1.25.10` so release builds and GitHub Actions `go-version-file: go.mod` resolve to a vulnerability-clean Go toolchain.

## Verification evidence

| Gate item | Status | Evidence |
|---|---:|---|
| Deterministic tests/vet/format on release toolchain | PASS | `.omx/audit/release-gate/deterministic-verification-go12510-20260514T0800Z.log` |
| Vulnerability scan on release toolchain | PASS | `.omx/audit/release-gate/govulncheck-after-toolchain-bump-20260514T0801Z.log` (`No vulnerabilities found.`) |
| Build/version smoke | PASS | `.omx/audit/release-gate/build-version-smoke-20260514T0812Z.log` (`autoforge version 0.4.0`) |
| Disposable run/status/gate/report/event-log smoke | PASS with advisory gate result | `.omx/audit/release-gate/build-version-smoke-20260514T0812Z.log`; `.omx/audit/release-gate/smoke-20260514T0812Z/gate-release-smoke.json`; `.omx/audit/release-gate/smoke-20260514T0812Z/event.log` |
| Event-log integrity proof in smoke | PASS | Smoke gate evidence includes `VERIFIED (7 entries, hash chain intact)` in `.omx/audit/release-gate/build-version-smoke-20260514T0812Z.log` |
| Remote CI evidence | PASS | `.omx/audit/release-gate/remote-ci-run-summary-20260514T0818Z.json`; `.omx/audit/release-gate/remote-ci-run-log-20260514T0818Z.log`; GitHub Actions run `25849632639` succeeded |

## Superseded negative evidence retained

Earlier scans/builds are retained as audit trail:

- `.omx/audit/release-gate/govulncheck-20260514T0745Z.log` — old Go 1.22.2 toolchain produced reachable stdlib vulnerability findings.
- `.omx/audit/release-gate/govulncheck-go12510-20260514T0758Z.log` — proved `GOTOOLCHAIN=go1.25.10` scan can pass after toolchain download/cache fix.
- `.omx/audit/release-gate/build-version-smoke-20260514T0802Z.log`, `...T0805Z.log`, `...T0806Z.log`, `...T0808Z.log` — superseded smoke harness iterations; final passing/advisory evidence is `...T0812Z.log`.

## Residual release blockers

1. Human release approval/signoff remains pending by policy.
2. The disposable gate result is `ADVISORY`, not `VERIFIED`, due expected review/advisory checks on a synthetic disposable project. Hard checks passed (`10/10 checks passed`), but release promotion still requires human review.
3. Final local verification after CI passed in `.omx/audit/release-gate/final-local-verification-20260514T0820Z.log`.
