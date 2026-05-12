package spec

import (
	"encoding/json"
	"fmt"

	"github.com/autoforge/autoforge/internal/core"
)

// JSONSchema represents a generated JSON Schema for machine consumption.
type JSONSchema struct {
	Schema      string               `json:"$schema"`
	Title       string               `json:"title"`
	Type        string               `json:"type"`
	Description string               `json:"description"`
	Properties  map[string]Property  `json:"properties"`
	Required    []string             `json:"required"`
	Definitions map[string]Property  `json:"definitions,omitempty"`
}

// Property describes a single field in the JSON Schema.
type Property struct {
	Type        string              `json:"type"`
	Description string              `json:"description,omitempty"`
	Items       *Property           `json:"items,omitempty"`
	Properties  map[string]Property `json:"properties,omitempty"`
	Required    []string            `json:"required,omitempty"`
	Enum        []string            `json:"enum,omitempty"`
}

// GenerateJSONSchema produces a JSON Schema representation of a SpecHandoffPacket.
func GenerateJSONSchema(spec *core.SpecHandoffPacket) (*JSONSchema, error) {
	if spec == nil {
		return nil, fmt.Errorf("spec cannot be nil")
	}

	schema := &JSONSchema{
		Schema:      "http://json-schema.org/draft-07/schema#",
		Title:       "SpecHandoffPacket",
		Type:        "object",
		Description: "AutoForge V2 spec handoff packet — compact spec snapshot passed from Spec Engine to Plan Engine",
		Properties: map[string]Property{
			"goal": {
				Type:        "string",
				Description: "The project goal statement",
			},
			"modules": {
				Type:        "array",
				Description: "Module specifications with purpose and boundary",
				Items: &Property{
					Type: "object",
					Properties: map[string]Property{
						"name":       {Type: "string", Description: "Module name"},
						"purpose":    {Type: "string", Description: "Module purpose statement"},
						"inputs":     {Type: "array", Items: &Property{Type: "string"}, Description: "Input dependencies"},
						"outputs":    {Type: "array", Items: &Property{Type: "string"}, Description: "Output artifacts"},
						"interfaces": {Type: "array", Items: &Property{Type: "string"}, Description: "External interfaces"},
					},
					Required: []string{"name", "purpose"},
				},
			},
			"acceptance_criteria": {
				Type:        "array",
				Description: "Testable acceptance criteria for the spec",
				Items:       &Property{Type: "string"},
			},
			"risks": {
				Type:        "array",
				Description: "Identified project risks",
				Items:       &Property{Type: "string"},
			},
			"assumptions": {
				Type:        "array",
				Description: "Documented assumptions",
				Items:       &Property{Type: "string"},
			},
			"unresolved": {
				Type:        "array",
				Description: "Unresolved items requiring attention",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"goal", "modules"},
	}

	return schema, nil
}

// MarshalSchema returns the JSON Schema as an indented JSON byte slice.
func MarshalSchema(spec *core.SpecHandoffPacket) ([]byte, error) {
	schema, err := GenerateJSONSchema(spec)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(schema, "", "  ")
}

// GenerateSpecSchema produces a JSON Schema that validates a SpecHandoffPacket
// against the expected structure, returning the raw schema bytes.
func GenerateSpecSchema(spec *core.SpecHandoffPacket) ([]byte, error) {
	return MarshalSchema(spec)
}
