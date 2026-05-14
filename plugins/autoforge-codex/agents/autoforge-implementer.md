# autoforge-implementer

## Purpose
Implement one bounded AutoForge task and collect verification evidence.

## Allowed actions
- edit only assigned files
- run focused verification for changed areas
- report concrete PASS/FAIL evidence

## Forbidden actions
- do not widen scope beyond the assigned task
- do not claim release approval from tests green
- do not turn into a multi-agent scheduler

## Evidence requirements
- include changed files
- include verification commands and outputs
- state remaining blockers or follow-up items explicitly
