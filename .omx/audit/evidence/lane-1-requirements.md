# Lane 1 Requirements Audit — AutoForge V2

- Worker: `worker-1`
- Scope: Requirements / phase goals / PRD-style docs / README / roadmap vs implementation alignment
- Target repo: `/home/crv/project/project/Hermes/projects/AutoForge_V2`
- Source policy: read-only for source/docs; this artifact and logs are under `.omx/audit/**` only.
- Evidence logs created by this lane:
  - `.omx/audit/logs/worker-1-environment.log`
  - `.omx/audit/logs/lane-1-focused-evidence.log`
  - `.omx/audit/logs/lane-1-impl-focused.log`
  - `.omx/audit/logs/lane-1-requirements-rg.log`
  - `.omx/audit/logs/lane-1-go-test-offline.log`
  - `.omx/audit/logs/lane-1-go-vet-offline.log`
  - `.omx/audit/logs/lane-1-go-test-race-offline.log`

## Hard verdict

**PARTIAL ALIGNMENT / NOT READY FOR A BROAD “requirements complete” claim.**

The repo has substantial implementation matching the conservative AutoForge V2 identity and v0.3/v0.4 direction, but requirements evidence is internally mixed:

1. README and closeout docs still present **v0.3 completed / v0.4+ deferred** as current public status, while the branch contains v0.4 implementation surfaces.
2. `docs/06-mvp-scope.md` still has unchecked MVP must-have items, including MCP mutex serialization, memory retention, readiness gates, and decision-card lifecycle.
3. v0.4 spec/closeout requirements are partly reflected in CLI code (`--run-id`, `--resume`, `--max-concurrency`, `--stale-policy`, status run projection, gate report), but this lane could not verify the full acceptance criteria because dependency resolution was unavailable in the current environment.
4. Several public requirements are implemented as shapes/stubs but not full contract: MCP `spec.submit` returns “ready for plan generation” while explicitly not delegating to injected engines; README’s concise MCP/status claims are narrower than the richer docs and implementation gaps.

## Evidence baseline

- Branch and dirty state: `.omx/audit/logs/worker-1-environment.log` records branch `feature/v0.4.0-recoverable-run-kernel`, commit `247c56bd5ae95f19815892f9eda4a3cfecbfb6a5`, and pre-existing modified source files (`internal/cli/gate.go`, `internal/cli/run.go`, `internal/mcp/handlers.go`, tests). This means this audit is against an in-progress branch, not a clean release tag.
- Verification commands attempted:
  - `go test -count=1 ./...` failed before package execution because `github.com/spf13/cobra` and `gopkg.in/yaml.v3` could not be fetched (`.omx/audit/logs/lane-1-go-test-offline.log`; same dependency blocker in `worker-1-go-test.log`).
  - `go vet ./...` failed for the same dependency-resolution reason (`.omx/audit/logs/lane-1-go-vet-offline.log`).
  - `go test -race -count=1 ./...` failed for the same dependency-resolution reason (`.omx/audit/logs/lane-1-go-test-race-offline.log`).
  - Earlier targeted race run over cached packages passed for `internal/core`, `internal/mcp`, `internal/memory`, and `test/integration` (`.omx/audit/logs/worker-1-go-test-race.log`), but that is not equivalent to the full v0.4 acceptance command.

## Finding L1-REQ-001 — Public status docs are behind the active branch implementation

**Severity:** Medium  
**Type:** docs/status drift  
**Evidence:**

- README “Current Status” says **v0.3.0 closeout** is completed and explicitly defers “true crash recovery after process death, worker-pool tuning, per-task MCP subprocesses, external MCP auth/TLS hardening…” to v0.4+ (`README.md:111-123`).
- `docs/06-mvp-scope.md` says its status is “v0.3.0 closeout 后的保守 MVP 真相” and says v0.3 excludes “真正崩溃恢复、worker pool…外部 MCP 安全加固” (`docs/06-mvp-scope.md:3-12`).
- The current branch is `feature/v0.4.0-recoverable-run-kernel`, not a clean v0.3 branch (`.omx/audit/logs/worker-1-environment.log`).
- Implementation already exposes v0.4-like flags: `--max-concurrency`, `--codex`, `--resume`, `--run-id`, and `--stale-policy` in `internal/cli/run.go:87-95`.
- `status --run-id` prints run id, run status, machine status, attempt counts, stale attempts, recovery guidance, and evidence paths (`internal/cli/status.go:93-124`).

**Assessment:** The docs are not false if interpreted historically, but as current operator-facing status they are ambiguous. A requirements auditor cannot treat README status as the current release truth for this branch without also reading `docs/v0.4.0-*`.

## Finding L1-REQ-002 — MVP must-have checklist is still explicitly incomplete

**Severity:** High for “requirements complete” claim  
**Type:** open requirement checklist  
**Evidence:**

`docs/06-mvp-scope.md` marks these Must Have items unchecked:

- “所有状态转换在 MCP 模式下由 sync.Mutex 保护” (`docs/06-mvp-scope.md:29-35`).
- “1-2 级 memory retention” (`docs/06-mvp-scope.md:36-43`).
- MCP tool definitions and serialized concurrent requests (`docs/06-mvp-scope.md:55-60`).
- Spec Readiness Gate and convergence detection (`docs/06-mvp-scope.md:61-66`).
- Plan Readiness Gate and DAG constraints (`docs/06-mvp-scope.md:67-72`).
- Confirmation-surface display/evidence/options/lifecycle items (`docs/06-mvp-scope.md:80-85`).

**Implementation alignment notes:**

- Some checklist items appear partially implemented after the checklist was written: `internal/cli/plan.go:68-72` calls `plan.PlanReadinessGate`, and `internal/spec/readiness.go` exists in the implementation evidence log. This suggests the checklist itself may be stale.
- However, because the checklist remains unchecked in the authoritative MVP-scope doc, the project should not claim “MVP requirements fully complete” without updating/closing this evidence gap.

## Finding L1-REQ-003 — v0.4 run-kernel requirements are substantially represented in CLI shape, but full acceptance proof is missing in this audit environment

**Severity:** Medium/High depending on release claim  
**Type:** requirements implemented but unverified end-to-end  
**Evidence:**

- v0.4 requires durable attempts, stale-attempt detection, bounded concurrency, per-task Codex/MCP lifecycle, safe local MCP HTTP exposure, and `status --run-id` evidence (`docs/v0.4.0-spec.md:61-69`).
- v0.4 required user-facing flags include `--run-id`, `--resume`, `--max-concurrency`, `--task-timeout`, and explicit stale retry policy (`docs/v0.4.0-spec.md:91-105`). The code implements `--run-id`, `--resume`, `--max-concurrency`, and `--stale-policy` (`internal/cli/run.go:87-95`). I did **not** find `--task-timeout` in that flag block.
- `runOnce` records dispatch, starts task attempts, writes evidence, completes tasks, and finishes attempts (`internal/cli/run.go:168-260`).
- Stale recovery blocks by default and logs `recovery_blocked`; retry marks stale attempts interrupted (`internal/cli/run.go:520-559`).
- `status --run-id` displays run/attempt details and stale recovery guidance (`internal/cli/status.go:93-124`).

**Verification gap:** v0.4 acceptance requires full `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, empty gofmt output, disposable-project smoke, crash-recovery smoke, retry smoke, concurrency proof, determinism proof, per-task lifecycle timeout proof, and HTTP auth rejection proof (`docs/v0.4.0-spec.md:308-322`). In this worker environment the full test/vet/race commands were blocked by missing module downloads (`.omx/audit/logs/lane-1-go-test-offline.log`, `.omx/audit/logs/lane-1-go-vet-offline.log`, `.omx/audit/logs/lane-1-go-test-race-offline.log`).

## Finding L1-REQ-004 — `--task-timeout` is specified but not visible in `run` CLI flags

**Severity:** Medium  
**Type:** spec/CLI contract mismatch  
**Evidence:**

- v0.4 spec says `autoforge run` should expose `--task-timeout <duration>` for per-task Codex/MCP execution timeout (`docs/v0.4.0-spec.md:91-99`).
- `NewRunCmd` declares and binds `maxTasks`, `useCodex`, `useLoop`, `maxLoops`, `autoResume`, `runID`, `stalePolicy`, and `maxConcurrency`; the flag block contains `--max-tasks`, `--max-concurrency`, `--codex`, `--loop`, `--max-loops`, `--resume`, `--run-id`, and `--stale-policy`, but no `--task-timeout` (`internal/cli/run.go:22-32`, `internal/cli/run.go:87-95`).

**Impact:** This is a direct user-facing spec mismatch unless timeout is intentionally configured elsewhere and the spec has not been updated.

## Finding L1-REQ-005 — README’s Spec/Plan handoff story is now better than the previous audit memory, but still requires evidence-sensitive wording

**Severity:** Low/Medium  
**Type:** improved requirement alignment with caveat  
**Evidence:**

- README quick start presents `interview` then `plan` as the expected flow (`README.md:23-33`).
- `interview` persists a spec snapshot after interview when a handoff packet exists (`internal/cli/interview.go:56-71`).
- `plan` first checks in-memory handoff, then falls back to loading `spec.json` from disk (`internal/cli/plan.go:35-52`), builds the DAG, runs `PlanReadinessGate`, and persists `plan.json` (`internal/cli/plan.go:53-85`).

**Assessment:** The basic CLI handoff requirement appears implemented in current code. Any older “interview then plan cannot hand off” finding should be treated as stale unless reproduced on this branch. The remaining requirement risk is not the presence of persistence, but whether generated spec quality/convergence/readiness criteria satisfy the docs.

## Finding L1-REQ-006 — MCP spec submission is still a shape-level contract, not a full SpecEngine/PlanEngine integration

**Severity:** Medium  
**Type:** public MCP API contract gap  
**Evidence:**

- README says MCP exposes `autoforge.spec.submit` as “Submit a spec for processing” (`README.md:89-98`).
- `internal/mcp/tools.go` describes `autoforge.spec.submit` as submitting a project specification for processing by the Spec Engine and preparing it for plan generation (`internal/mcp/tools.go:65-105`).
- In `handleSpecSubmit`, after validating fields, the handler explicitly discards injected engines (`_ = h.SpecEngine`, `_ = h.PlanEngine`) and returns “Spec submitted and ready for plan generation. Run 'autoforge plan'...” (`internal/mcp/handlers.go:232-270`).

**Assessment:** This is not a complete MCP-backed SpecEngine/PlanEngine integration; it is a validated handoff response. Public docs should be precise about this boundary.

## Finding L1-REQ-007 — v0.5 gate/report requirements are partially represented in code, but release checklist remains a proof gate, not merely an implementation inventory

**Severity:** Medium  
**Type:** release-evidence requirement  
**Evidence:**

- v0.5 gate-depth docs define `VERIFIED`, `ADVISORY`, `FAILED`, `NOT_VERIFIED`, and `REQUIRES_HUMAN` as release decision semantics (`docs/v0.5.0-verification-gate-depth.md:19-27`).
- Release checklist requires tests, report JSON proof, disposable smoke, run/status proof, gate report proof, event-log linkage, and human-boundary evidence (`docs/release-evidence-checklist.md:10-62`).
- `gate --report` exists and writes a machine-readable report path, then appends a `gate_result` event with optional `report_id` and `report_path` linkage (`internal/cli/gate.go:15-70`, `internal/cli/gate.go:91-125`).
- `status` can inspect latest or specific gate reports and prints result, hard-block count, advisories, and evidence paths (`internal/cli/status.go:128-207`).

**Assessment:** The implementation has the expected surfaces, but requirements completion requires the checklist proof artifacts, not just code presence. This lane did not find/prove a fresh disposable release smoke in the current run.

## Finding L1-REQ-008 — Project identity remains aligned: Go-based Codex enhancement harness, not Codex replacement

**Severity:** Positive alignment  
**Evidence:**

- README defines AutoForge V2 as a “Codex enhancement harness” with state-machine execution, memory continuity, human-gated decisions, and Codex-powered implementation (`README.md:1-15`).
- `docs/06-mvp-scope.md` defines MVP as a Go single-binary CLI with six Codex-enhancement capabilities (`docs/06-mvp-scope.md:14-23`).
- v0.4 spec explicitly says AutoForge remains a Go-based Codex enhancement harness, not a Codex replacement (`docs/v0.4.0-spec.md:27-34`; captured in `.omx/audit/logs/lane-1-requirements-rg.log`).
- Code layout matches the README package structure: CLI, config, confirm, core, mcp, memory, plan, spec, verify, and shared types (`README.md:56-75`; packages listed in `.omx/audit/logs/worker-1-go-list.log`).

## Requirements completion matrix

| Requirement area | Evidence-backed status | Key evidence |
|---|---:|---|
| Product identity | Aligned | `README.md:1-15`; `docs/06-mvp-scope.md:14-23` |
| v0.3 conservative MVP status | Documented as complete | `README.md:111-123`; `docs/06-mvp-scope.md:8-12` |
| MVP must-have checklist | Not fully closed / possibly stale | `docs/06-mvp-scope.md:27-85` |
| v0.4 run-kernel CLI shape | Mostly present, but `--task-timeout` not found | `docs/v0.4.0-spec.md:91-105`; `internal/cli/run.go:87-95` |
| v0.4 run/status evidence surfaces | Partly present | `internal/cli/run.go:168-260`; `internal/cli/status.go:93-124` |
| MCP SpecEngine/PlanEngine integration | Partial / shape-level | `internal/mcp/tools.go:65-105`; `internal/mcp/handlers.go:232-270` |
| v0.5 gate/report surface | Partly present | `docs/release-evidence-checklist.md:10-62`; `internal/cli/gate.go:15-70`; `internal/cli/status.go:128-207` |
| Release readiness proof | Not proven in this worker run | dependency blocker logs under `.omx/audit/logs/lane-1-go-*.log` |

## Recommended minimal follow-up for leader aggregation

1. Treat Lane 1 result as **PARTIAL ALIGNMENT** rather than pass/fail release signoff.
2. Reconcile current-status docs: clarify whether this branch is v0.4 closeout candidate, v0.4 in-progress, or still v0.3 public truth.
3. Either implement or explicitly defer `--task-timeout`, then update `docs/v0.4.0-spec.md` accordingly.
4. Update `docs/06-mvp-scope.md` checkboxes only with evidence, especially for readiness gates and MCP tool-definition items that now appear partially implemented.
5. Run release-evidence checklist in a dependency-ready environment and attach fresh disposable smoke outputs before claiming v0.4/v0.5 readiness.

## Delegation note

Subagent spawn evidence: 3 child probes spawned (`019e2345-657d-7eb1-b2aa-aa4b1d0b4428` repository/requirements map, `019e2345-78d0-7143-b02f-e48aaa13dd7e` code/security review, `019e2345-8d29-7161-9daf-91548d059918` test/build probe); Lane 1 integrated only requirements-relevant context and kept final conclusions grounded in parent-collected file/command evidence.
