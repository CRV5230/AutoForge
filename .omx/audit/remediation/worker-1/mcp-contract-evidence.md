# Worker 1 MCP Contract Remediation Evidence

Date: 2026-05-14

Scope: F-001 spec.submit truthful durable handoff; F-012 verify.run check_names filtering.

## Changes
- internal/mcp/handlers.go: spec.submit validates/trims goal, rejects empty module names, persists SpecHandoffPacket to .autoforge/spec.json/handler SpecPath, updates handler Handoff, returns status/spec_path/validated/ready_for_plan/warnings without claiming automatic plan generation.
- internal/mcp/handlers.go: verify.run applies exact check_names filtering across hard blocks/advisories, rejects unknown/empty names, and returns checks_run.
- internal/mcp/tools.go: MCP descriptions clarified for persisted explicit plan handoff and check_names semantics.
- internal/cli/mcp.go: MCP handler SpecPath is bound to selected project root .autoforge/spec.json.
- internal/mcp/handlers_test.go, internal/cli/mcp_test.go, test/integration/mcp_test.go: regression coverage.

## Verification
PASS: GOCACHE=/tmp/autoforge-remediate-gocache GOPROXY=off go test -count=1 ./internal/mcp ./test/integration
Output: ok github.com/autoforge/autoforge/internal/mcp; ok github.com/autoforge/autoforge/test/integration

PASS: GOCACHE=/tmp/autoforge-remediate-gocache GOPROXY=off go test -count=1 ./internal/mcp ./test/integration ./internal/cli -run 'TestMCP|TestHandle|TestVerifyRun|TestSpecSubmit'
Output: ok internal/mcp; ok test/integration; ok internal/cli

PASS: GOCACHE=/tmp/autoforge-remediate-gocache GOPROXY=off go test -count=1 ./internal/cli -run 'TestMCPCLI|TestLoadHandlerContextSetsSpecPath'
Output: ok github.com/autoforge/autoforge/internal/cli

KNOWN OTHER-LANE FAIL: GOCACHE=/tmp/autoforge-remediate-gocache GOPROXY=off go test -count=1 ./internal/verify ./internal/cli
Output: internal/verify PASS; internal/cli FAIL TestVerifyCmd_ReportInvocationIncludesRuntimeContext invocation.project_root empty. This is F-005/worker-3 scope, not worker-1 MCP lane.

## Subagents
Subagents spawned: 3 (Review probe 019e252a-0c06-7f70-91fd-276fb436cf3d; Test probe 019e252a-0c64-7bd2-83e1-959b9735083d; Change-slice probe 019e252a-0cd2-7070-b68b-2d5c288b719e).
Subagent model: gpt-5.4-mini.
Findings integrated: none returned before timeout; worker integrated plan/local inspection findings directly.
Serial searches before spawn: 0.
