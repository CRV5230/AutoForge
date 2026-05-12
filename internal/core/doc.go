// Package core defines the central interfaces and state machine for AutoForge V2.
//
// Import rule: Spoke packages (spec, plan, verify, confirm, memory) may import
// internal/core for interface types ONLY. They MUST NOT import concrete types
// (machine, orchestrator, etc.). The core package MUST NOT import any spoke package.
//
// All spoke packages accept interfaces defined here as parameters, enabling
// the wiring in cmd/autoforge/main.go to connect implementations without
// circular imports.
package core
