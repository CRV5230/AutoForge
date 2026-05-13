# Lane 2 — Code Quality Evidence (worker-4)

Timestamp: 2026-05-14T05:42+08:00  
Scope: read-only audit; source/docs not modified.

## Evidence-backed findings

### CQ-1 — Security advisory checker marks clean state as high severity
- `checkSecurityConcern` returns `Severity: "high"` even when no findings exist and the description says `No obvious security concerns detected` (`internal/verify/gateway.go:237-240`; captured in command output).
- Runtime smoke showed the gate card rendering that no-issue message under red/high review: `Security Concern (high): No obvious security concerns detected` (`.omx/audit/logs/worker-4-cli-smoke.log`).
- Renderer maps high severity advisories to failure labels (`internal/confirm/renderer.go:85-95`).

Impact: false-positive red review item reduces trust in Evidence Gates and can block or distract release review even when the checker found nothing.

### CQ-2 — Pattern checks use literal substring matching for regex-shaped patterns
- `checkSecurityConcern` defines patterns such as `TODO.*security` and `FIXME.*auth` (`internal/verify/gateway.go:210-224`) but uses `strings.Contains`, so ordinary text like `TODO security` is not matched unless it contains literal `.*`.
- A second advisory implementation has the same pattern shape (`internal/verify/advisory_checks.go:142-157`).

Impact: intended security/auth TODO detection is likely weaker than advertised; evidence gates can miss relevant comments.
