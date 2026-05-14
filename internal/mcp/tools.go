package mcp

// ToolDefinitions returns the full list of autoforge MCP tools with their
// JSON Schema input definitions. These are the tools that Codex can invoke
// through the MCP protocol.
func ToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "autoforge.task.dispatch",
			Description: "Dispatch a task from the current plan DAG to Codex for execution. Returns the dispatched task's ID, intent, and completion check.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"task_id": map[string]any{
						"type":        "string",
						"description": "The task ID to dispatch from the active frontier",
					},
				},
				"required": []string{"task_id"},
			},
		},
		{
			Name:        "autoforge.task.complete",
			Description: "Mark a previously dispatched task as completed, providing evidence that the completion check was satisfied.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"task_id": map[string]any{
						"type":        "string",
						"description": "The task ID to mark as completed",
					},
					"evidence": map[string]any{
						"type":        "string",
						"description": "Evidence that the completion check was satisfied (e.g., test output, file paths, build result)",
					},
				},
				"required": []string{"task_id", "evidence"},
			},
		},
		{
			Name:        "autoforge.status",
			Description: "Get the current state machine status, including current state, active tasks, and pending decisions.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "autoforge.verify.run",
			Description: "Run phase-gate verification checks against the current project state. Returns a gate report with hard blocks and advisory flags.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"check_names": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "string",
						},
						"description": "Optional list of specific check names to run. If empty, all checks are run.",
					},
				},
			},
		},
		{
			Name:        "autoforge.spec.submit",
			Description: "Submit, validate, and persist a project specification handoff for explicit plan generation. This does not automatically generate a plan.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"goal": map[string]any{
						"type":        "string",
						"description": "The project goal statement",
					},
					"modules": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"name":       map[string]any{"type": "string", "description": "Module name"},
								"purpose":    map[string]any{"type": "string", "description": "Module purpose"},
								"inputs":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
								"outputs":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
								"interfaces": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
							},
						},
						"description": "List of module specifications",
					},
					"acceptance_criteria": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "List of acceptance criteria",
					},
					"risks": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "List of identified risks",
					},
					"assumptions": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "List of assumptions",
					},
				},
				"required": []string{"goal"},
			},
		},
		{
			Name:        "autoforge.decision.respond",
			Description: "Respond to a pending human decision card with an approve, revise, or block decision.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"card_id": map[string]any{
						"type":        "string",
						"description": "The ID of the decision card to respond to",
					},
					"decision": map[string]any{
						"type":        "string",
						"enum":        []string{"approve", "revise", "block"},
						"description": "The decision: approve (proceed to next phase), revise (modify and re-present), or block (hold at current gate)",
					},
					"feedback": map[string]any{
						"type":        "string",
						"description": "Optional feedback or revision notes when decision is 'revise'",
					},
				},
				"required": []string{"card_id", "decision"},
			},
		},
	}
}
