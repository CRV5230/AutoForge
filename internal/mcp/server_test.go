package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

func TestInitializeReportsConfiguredServerVersion(t *testing.T) {
	s := NewMCPServerWithVersion("", newStubDispatcher(), "9.8.7-test")
	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		ID:      1,
	})
	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	result := resp.Result.(map[string]any)
	info := result["serverInfo"].(map[string]any)
	if info["version"] != "9.8.7-test" {
		t.Fatalf("initialize version = %v, want configured version", info["version"])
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

func TestServeHTTP_BearerTokenAuth(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)
	s.SetAuthToken("secret")

	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		ID:      1,
	})

	for name, auth := range map[string]string{
		"missing": "",
		"wrong":   "Bearer wrong",
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
			if auth != "" {
				req.Header.Set("Authorization", auth)
			}
			w := httptest.NewRecorder()
			s.ServeHTTP(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
		})
	}

	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("authorized status = %d, want 200", w.Code)
	}
}

func TestServeHTTP_NoAuthTokenAllowsRequest(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer("", d)
	body, _ := json.Marshal(JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		ID:      1,
	})
	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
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

// panicDispatcher panics in Dispatch for panic-recovery testing.
type panicDispatcher struct{}

func (p *panicDispatcher) ListTools(ctx context.Context) ([]ToolDefinition, error) {
	return ToolDefinitions(), nil
}
func (p *panicDispatcher) Dispatch(ctx context.Context, toolName string, params json.RawMessage) (any, error) {
	panic("boom")
}

func TestMCPServer_GracefulShutdown(t *testing.T) {
	d := newStubDispatcher()
	s := NewMCPServer(":0", d)

	// Start in background.
	errCh := make(chan error, 1)
	go func() { errCh <- s.Start() }()

	// Wait for the server to start listening. Under -race the listener can take
	// longer than a fixed short sleep to become visible.
	var port int
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		port = s.Port()
		if port != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if port == 0 {
		t.Fatal("expected non-zero port after start")
	}
	_ = port

	// Graceful stop.
	if err := s.Stop(); err != nil {
		t.Fatalf("Stop() failed: %v", err)
	}

	// After Stop(), the server should unblock Start().
	select {
	case err := <-errCh:
		// Listener close produces "use of closed network connection" — expected.
		if err != nil && !contains(err.Error(), "closed") {
			t.Errorf("Start() returned unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start() did not return within 2s of Stop()")
	}
}

func TestServeHTTP_PanicRecovery(t *testing.T) {
	d := &panicDispatcher{}
	s := NewMCPServer("", d)

	params, _ := json.Marshal(map[string]any{
		"name":      "autoforge.status",
		"arguments": map[string]any{},
	})

	type callReq struct {
		JSONRPC string          `json:"jsonrpc"`
		Method  string          `json:"method"`
		ID      int             `json:"id"`
		Params  json.RawMessage `json:"params"`
	}

	body, _ := json.Marshal(callReq{
		JSONRPC: "2.0",
		Method:  "tools/call",
		ID:      1,
		Params:  params,
	})

	req := httptest.NewRequest(http.MethodPost, "/jsonrpc", bytes.NewReader(body))
	w := httptest.NewRecorder()

	// Should not panic — panic recovery in ServeHTTP catches it.
	s.ServeHTTP(w, req)

	var resp JSONRPCResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Error == nil {
		t.Fatal("expected error from panic recovery, got nil")
	}
	if resp.Error.Code != -32603 {
		t.Errorf("expected error code -32603, got %d", resp.Error.Code)
	}
	if !contains(resp.Error.Message, "Internal error") {
		t.Errorf("expected 'Internal error' in message, got: %s", resp.Error.Message)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
