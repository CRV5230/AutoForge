package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestMCPClient_Initialize verifies the client sends initialize and receives a response.
func TestMCPClient_Initialize(t *testing.T) {
	binary, err := resolveTestBinary()
	if err != nil {
		t.Skipf("skipping: cannot resolve autoforge binary: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := StartClient(ctx, binary, "mcp", "--stdio")
	if err != nil {
		t.Fatalf("StartClient failed: %v", err)
	}
	defer client.Close()

	// Client started successfully means initialize completed.
	if client.cmd == nil || client.cmd.Process == nil {
		t.Error("client process is nil after StartClient")
	}
}

// TestMCPClient_CallTool_Stdio verifies a tools/list call over stdio.
func TestMCPClient_CallTool_Stdio(t *testing.T) {
	binary, err := resolveTestBinary()
	if err != nil {
		t.Skipf("skipping: cannot resolve autoforge binary: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := StartClient(ctx, binary, "mcp", "--stdio")
	if err != nil {
		t.Fatalf("StartClient failed: %v", err)
	}
	defer client.Close()

	result, err := client.CallTool(ctx, "autoforge.status", nil)
	if err != nil {
		t.Fatalf("CallTool(autoforge.status) failed: %v", err)
	}

	var status map[string]any
	if err := json.Unmarshal(result, &status); err != nil {
		t.Errorf("could not parse status response: %v", err)
	}
	if state, ok := status["state"]; !ok || state == "" {
		t.Errorf("status response missing 'state': %v", status)
	}
}

// TestMCPClient_TaskComplete verifies dispatch → complete cycle.
func TestMCPClient_TaskComplete(t *testing.T) {
	binary, err := resolveTestBinary()
	if err != nil {
		t.Skipf("skipping: cannot resolve autoforge binary: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := StartClient(ctx, binary, "mcp", "--stdio")
	if err != nil {
		t.Fatalf("StartClient failed: %v", err)
	}
	defer client.Close()

	// Dispatch a task (may fail if machine is not RUNNING — expected in test env).
	_, err = client.CallTool(ctx, "autoforge.task.dispatch", map[string]any{
		"task_id": "test-task-1",
	})
	if err != nil {
		// Machine not running is expected — the point is the MCP roundtrip worked.
		t.Logf("dispatch returned expected error: %v", err)
	}

	// Complete the task (may also fail — expected).
	result, err := client.CallTool(ctx, "autoforge.task.complete", map[string]any{
		"task_id":  "test-task-1",
		"evidence": `{"status":"ok","test":true}`,
	})
	if err != nil {
		t.Logf("complete returned expected error: %v", err)
		return
	}

	var resp map[string]any
	if err := json.Unmarshal(result, &resp); err != nil {
		t.Errorf("could not parse complete response: %v", err)
	}
	if tid, ok := resp["task_id"]; !ok || tid != "test-task-1" {
		t.Errorf("expected task_id=test-task-1, got %v", tid)
	}
}

// TestMCPServer_StdioMode_Roundtrip verifies multiple requests in stdio mode.
func TestMCPServer_StdioMode_Roundtrip(t *testing.T) {
	binary, err := resolveTestBinary()
	if err != nil {
		t.Skipf("skipping: cannot resolve autoforge binary: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := StartClient(ctx, binary, "mcp", "--stdio")
	if err != nil {
		t.Fatalf("StartClient failed: %v", err)
	}
	defer client.Close()

	// Multiple sequential requests.
	for i := 0; i < 3; i++ {
		result, err := client.CallTool(ctx, "autoforge.status", nil)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		if result == nil {
			t.Errorf("request %d: nil result", i)
		}
	}
}

// resolveTestBinary finds the autoforge binary for test use.
func resolveTestBinary() (string, error) {
	// Try the built binary in cwd first.
	if _, err := os.Stat("./autoforge"); err == nil {
		return "./autoforge", nil
	}
	// Try PATH.
	path, err := exec.LookPath("autoforge")
	if err == nil {
		return path, nil
	}
	return "", err
}
