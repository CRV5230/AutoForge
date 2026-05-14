# Deep Interview Transcript — v0.5.0 AutoForge-native Release Workflow

**Profile:** standard  
**Context:** brownfield  
**Final ambiguity:** 12%  
**Threshold:** 20%  
**Context snapshot:** `.omx/context/v050-autoforge-native-gate-decision-20260514T104940Z.md`

## Round 1 — Scope + decision boundary

**Question:** v0.5.0 first product slice?  
**Answer:** Full release workflow.

**Interpretation:** v0.5.0 should go beyond report/status hardening and provide a product-native release workflow, but not by depending on OMX artifacts.

## Round 2 — Non-goals + scope guard

**Question:** Which first-pass full release workflow capabilities must stay out of scope?  
**Answer:**
- No GitHub API dependency.
- No tag/publish automation.
- No `.omx` product dependency.
- No web UI/SaaS.

**Interpretation:** Product state belongs in `.autoforge/**`; external CI/tag/publish remains operator-managed.

## Round 3 — Success criteria pressure pass

**Question:** If GitHub API and tag/publish are excluded, what makes the workflow “full”?  
**Answer:** Evidence bundle plus decision.

**Pressure-pass finding:** The workflow is full because AutoForge owns the evidence bundle, report, event-log linkage, human decision event, and readiness verdict. External systems are represented by user-provided evidence references, not fetched or controlled by AutoForge.
