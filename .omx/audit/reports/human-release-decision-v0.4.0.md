# Human Release Decision — v0.4.0

**Status:** APPROVED — approved by human release owner; not approved by automation.
**Date:** 2026-05-14
**Branch:** `feature/v0.4.0-recoverable-run-kernel`
**Commit under review:** `f81c840c218ca854d9308ef58a85cee6b82932a3`

## Decision

Choose exactly one and replace `PENDING` only after human review:

- `APPROVED`
- `APPROVED WITH RISKS`
- `REJECTED`
- `PENDING`

Current decision: `APPROVED`

## Evidence reviewed

- Release gate closeout report: `.omx/audit/reports/release-gate-closeout-20260514.md`
- Final local verification: `.omx/audit/release-gate/final-local-verification-20260514T0820Z.log`
- Remote CI summary: `.omx/audit/release-gate/remote-ci-run-summary-20260514T0818Z.json`
- Remote CI log: `.omx/audit/release-gate/remote-ci-run-log-20260514T0818Z.log`
- Vulnerability scan: `.omx/audit/release-gate/govulncheck-after-toolchain-bump-20260514T0801Z.log`
- Disposable smoke: `.omx/audit/release-gate/build-version-smoke-20260514T0812Z.log`
- Gate report/event linkage: `.omx/audit/release-gate/smoke-20260514T0812Z/gate-release-smoke.json`, `.omx/audit/release-gate/smoke-20260514T0812Z/event.log`

## Known residual risks

- Release approval is human-gated and cannot be granted by automation.
- The disposable smoke gate result is `ADVISORY`, with hard checks passing, because independent review is intentionally human-gated.
- If tag/publish is delayed, rerun final sanity verification immediately before tagging.

## Approver

- Name: Project owner / user
- Role: Release owner
- Decision timestamp: 2026-05-14T11:00:00Z
- Signature / approval record: Approved in OMX/Codex session
