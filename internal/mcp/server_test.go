package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// stubDispatcher is a minimal ToolDispatcher for tests.
type stubDispatcher struct {
	tools []ToolDefinition
}

func (s *stubDispatcher) ListTools(ctx context.Context) ([]ToolDefinition, error) {
	return s.tools, nil
}

func (s *stubDispatcher) Dispatch(ctx context.Context, toolName string, params json.RawMessage) (any, error) {
	return map[string]any{"ok": true}, nil
}

func newStubDispatcher() *stubDispatcher {
	return &stubDispatcher{tools: ToolDefinitions()}
}

func TestToolDefinitions(t *testing.T) {
	tools := ToolDefinitions()
	if len(tools) != 6 {
		t.Fatalf("expected 6 tools, got %d", len(tools))
	}
	names := make(map[string]bool)
	for _, tool := range tools {
		if tool.Name == "" {
			t.Error("tool with empty name found")
		}
		names[tool.Name] = true
	}
	expected := []string{
		"autoforge.task.dispatch",
		"autoforge.task.complete",
		"autoforge.status",
		"autoforge.verify.run",
		"autoforge.spec.submit",
		"autoforge.decision.respond",
	}
	for _, n := range expected {
		if !names[n] {
			t.Errorf("missing tool %q", n)
		}
	}
}

func TestNewMCPServer(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer(":9999", d)
	if s.Addr != ":9999" {
		t.Fatalf("expected :9999, got %q", s.Addr)
	}
	if s.dispatcher == nil {
		t.Fatal("expected dispatcher to be set")
	}
}

func TestServeHTTP_ToolsList(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)

	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      1,
	})

	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
}

func TestServeHTTP_ToolsCall(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)

	type callReq struct {
		JSONRPC string          `json:"jsonrpc"`
		Method  string          `json:"method"`
		ID      int             `json:"id"`
		Params  json.RawMessage `json:"params"`
	}

	params, _ := json.Marshal(map[string]any{
		"name":      "autoforge.status",
		"arguments": map[string]any{},
	})

	body, _ := json.Marshal(callReq{
		JSONRPC: "2.0",
		Method:  "tools/call",
		ID:      1,
		Params:  params,
	})

	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %s", resp.Error.Message)
	}
}

func TestServeHTTP_UnknownMethod(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)

	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "unknown.method",
		ID:      1,
	})
	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil {
		t.Fatal("expected error, got nil")
	}
	if resp.Error.Code != -32601 {
		t.Fatalf("expected code -32601, got %d", resp.Error.Code)
	}
}

func TestServeHTTP_NoDispatcher(t *testing.T) {
	s := NewMCPServer("", nil)

	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      1,
	})
	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil || resp.Error.Code != -32603 {
		t.Fatalf("expected error -32603, got %v", resp.Error)
	}
}

func TestServeHTTP_NotJSONRPC(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)

	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil {
		t.Fatal("expected error, got nil")
	}
	if resp.Error.Code != -32700 {
		t.Fatalf("expected code -32700, got %d", resp.Error.Code)
	}
}

func TestPort_NotStarted(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer(":9999", d)
	if p := s.Port(); p != 0 {
		t.Fatalf("expected 0, got %d", p)
	}
}

func TestToolNames(t *testing.T) {
	expected := []string{
		"autoforge.task.dispatch",
		"autoforge.task.complete",
		"autoforge.status",
		"autoforge.verify.run",
		"autoforge.spec.submit",
		"autoforge.decision.respond",
	}
	tools := ToolDefinitions()
	if len(tools) != len(expected) {
		t.Fatalf("expected %d tools, got %d", len(expected), len(tools))
	}
	for i, name := range expected {
		if tools[i].Name != name {
			t.Fatalf("tool[%d].Name = %q, want %q", i, tools[i].Name, name)
		}
	}
}
