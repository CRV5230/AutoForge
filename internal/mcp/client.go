package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// Client is a minimal MCP JSON-RPC 2.0 client over stdio.
// It spawns a server subprocess and communicates via stdin/stdout.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser

	mu      sync.Mutex
	reqID   int64
	pending map[int64]chan rawResponse

	readerWG sync.WaitGroup
	done     chan struct{}
	cancel   context.CancelFunc
}

type rawResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// StartClient spawns the server binary as a subprocess, sends the MCP initialize
// request, and starts an async goroutine reading JSON-RPC responses from stdout.
func StartClient(ctx context.Context, serverBinary string, args ...string) (*Client, error) {
	ctx, cancel := context.WithCancel(ctx)

	cmd := exec.CommandContext(ctx, serverBinary, args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("mcp client: stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("mcp client: stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("mcp client: start %q: %w", serverBinary, err)
	}

	c := &Client{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		pending: make(map[int64]chan rawResponse),
		done:    make(chan struct{}),
		cancel:  cancel,
	}

	// Start the async stdout reader goroutine.
	c.readerWG.Add(1)
	go c.readLoop()

	// Send MCP initialize request.
	initResp, err := c.callRaw(ctx, "initialize", nil)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("mcp client: initialize: %w", err)
	}

	var caps map[string]any
	if len(initResp) > 0 {
		var result struct {
			Capabilities map[string]any `json:"capabilities"`
		}
		if err := json.Unmarshal(initResp, &result); err == nil {
			caps = result.Capabilities
		}
	}
	_ = caps // available for version negotiation in future

	return c, nil
}

// CallTool sends a tools/call JSON-RPC request with the given tool name and arguments.
// Returns the raw JSON result or an error. Blocks until the response arrives or the
// context deadline expires (default 30s).
func (c *Client) CallTool(ctx context.Context, toolName string, arguments map[string]any) (json.RawMessage, error) {
	params := map[string]any{
		"name":      toolName,
		"arguments": arguments,
	}
	return c.callRaw(ctx, "tools/call", params)
}

// Close gracefully shuts down the client: cancels context, closes stdin,
// waits for the reader goroutine, and waits for the subprocess.
func (c *Client) Close() error {
	c.cancel()

	c.mu.Lock()
	select {
	case <-c.done:
	default:
		close(c.done)
	}
	c.mu.Unlock()

	// Close stdin to signal EOF to the server.
	if c.stdin != nil {
		c.stdin.Close()
	}

	// Wait for the reader goroutine to drain.
	c.readerWG.Wait()

	// Wait for the subprocess.
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Wait()
	}
	return nil
}

// callRaw sends a JSON-RPC request and waits for the matching response.
func (c *Client) callRaw(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := atomic.AddInt64(&c.reqID, 1)

	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		ID:      id,
	}
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("mcp client: marshal params: %w", err)
		}
		req.Params = b
	}

	ch := make(chan rawResponse, 1)

	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	// Write the request to stdin.
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("mcp client: marshal request: %w", err)
	}
	// Append newline for line-delimited JSON-RPC.
	reqBytes = append(reqBytes, '\n')

	if c.stdin == nil {
		return nil, fmt.Errorf("mcp client: stdin closed")
	}

	c.mu.Lock()
	_, err = c.stdin.Write(reqBytes)
	c.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("mcp client: write request: %w", err)
	}

	// Wait for the response or deadline.
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("mcp error [%d]: %s", resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("mcp client: request timed out: %w", ctx.Err())
	case <-c.done:
		return nil, fmt.Errorf("mcp client: connection closed")
	}
}

// readLoop continuously reads JSON-RPC responses from stdout and delivers them
// to the appropriate pending channel.
func (c *Client) readLoop() {
	defer c.readerWG.Done()

	scanner := bufio.NewScanner(c.stdout)
	// Use a custom split function for line-delimited JSON-RPC.
	// Default bufio.ScanLines handles up to 64KB per line — sufficient for JSON-RPC.

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var resp rawResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			continue // skip unparsable lines
		}

		c.mu.Lock()
		ch, ok := c.pending[resp.ID]
		c.mu.Unlock()

		if ok {
			select {
			case ch <- resp:
			default:
				// channel full (shouldn't happen with buffer size 1 and single reader)
			}
		}
	}
}
