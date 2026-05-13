package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
)

// ToolDispatcher is the minimal boundary between the MCP transport layer
// and the business tool handlers. The server depends only on this interface.
type ToolDispatcher interface {
	ListTools(ctx context.Context) ([]ToolDefinition, error)
	Dispatch(ctx context.Context, toolName string, params json.RawMessage) (any, error)
}

// ToolDefinition describes a single MCP tool.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// JSONRPCRequest represents a JSON-RPC 2.0 request.
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	ID      any             `json:"id"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response.
type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      any           `json:"id"`
	Result  any           `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error object.
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCPServer is the MCP JSON-RPC server. It owns protocol parsing only;
// business tool dispatch is delegated to the ToolDispatcher interface.
type MCPServer struct {
	Addr         string
	version      string
	authToken    string
	dispatcher   ToolDispatcher
	dispatcherMu sync.RWMutex
	ln           net.Listener
	lnMu         sync.RWMutex
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewMCPServer creates a new MCPServer with the given ToolDispatcher.
func NewMCPServer(addr string, dispatcher ToolDispatcher) *MCPServer {
	return NewMCPServerWithVersion(addr, dispatcher, "0.3.0")
}

// NewMCPServerWithVersion creates a new MCPServer with the given ToolDispatcher
// and version reported during initialize.
func NewMCPServerWithVersion(addr string, dispatcher ToolDispatcher, version string) *MCPServer {
	if version == "" {
		version = "unknown"
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &MCPServer{
		Addr:       addr,
		version:    version,
		dispatcher: dispatcher,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// SetAuthToken configures optional bearer-token auth for HTTP transport.
// Stdio transport does not use this field.
func (s *MCPServer) SetAuthToken(token string) {
	s.authToken = token
}

// SetDispatcher sets the tool dispatcher.
func (s *MCPServer) SetDispatcher(d ToolDispatcher) {
	s.dispatcherMu.Lock()
	s.dispatcher = d
	s.dispatcherMu.Unlock()
}

// Start begins listening and serving HTTP. Blocks until Stop() is called.
func (s *MCPServer) Start() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("mcp: listen: %w", err)
	}
	s.lnMu.Lock()
	s.ln = ln
	s.lnMu.Unlock()
	mux := http.NewServeMux()
	mux.Handle("/jsonrpc", s)
	return http.Serve(ln, mux)
}

// Stop performs graceful shutdown: closes the listener to stop new connections,
// cancels the context, and waits for in-flight requests to drain.
func (s *MCPServer) Stop() error {
	s.lnMu.RLock()
	ln := s.ln
	s.lnMu.RUnlock()
	if ln == nil {
		return nil
	}
	// Close listener first — unblocks http.Serve, stops new connections.
	if err := ln.Close(); err != nil {
		return err
	}
	// Signal in-flight handlers to wrap up.
	s.cancel()
	// Wait for in-flight requests to complete.
	s.wg.Wait()
	return nil
}

// ServeHTTP handles incoming HTTP requests on /jsonrpc.
func (s *MCPServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.wg.Add(1)
	defer s.wg.Done()
	defer func() {
		if rec := recover(); rec != nil {
			writeError(w, nil, -32603, fmt.Sprintf("Internal error: %v", rec))
		}
	}()
	if s.authToken != "" && r.Header.Get("Authorization") != "Bearer "+s.authToken {
		w.WriteHeader(http.StatusUnauthorized)
		writeError(w, nil, -32001, "Unauthorized")
		return
	}
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nil, -32700, "Parse error")
		return
	}

	resp := s.processRequest(r.Context(), req)
	if resp.Error != nil {
		writeError(w, resp.ID, resp.Error.Code, resp.Error.Message)
		return
	}
	writeResult(w, resp.ID, resp.Result)
}

// processRequest handles a single JSON-RPC request against the configured
// dispatcher and returns a response. Extracted from ServeHTTP so it can be
// shared with the stdio transport path.
func (s *MCPServer) processRequest(ctx context.Context, req JSONRPCRequest) JSONRPCResponse {
	// Handle protocol-level methods that don't require a dispatcher.
	switch req.Method {
	case "initialize":
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "autoforge",
					"version": s.version,
				},
			},
		}
	}

	s.dispatcherMu.RLock()
	dispatcher := s.dispatcher
	s.dispatcherMu.RUnlock()

	if dispatcher == nil {
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &JSONRPCError{Code: -32603, Message: "No dispatcher configured"},
		}
	}

	switch req.Method {
	case "tools/list":
		tools, err := dispatcher.ListTools(ctx)
		if err != nil {
			return JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32603, Message: fmt.Sprintf("List tools failed: %v", err)},
			}
		}
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": tools},
		}

	case "tools/call":
		var callParams struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &callParams); err != nil {
			return JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32602, Message: fmt.Sprintf("Invalid params: %v", err)},
			}
		}
		if callParams.Name == "" {
			return JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32602, Message: "Missing tool name in params"},
			}
		}
		result, err := dispatcher.Dispatch(ctx, callParams.Name, callParams.Arguments)
		if err != nil {
			return JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &JSONRPCError{Code: -32603, Message: fmt.Sprintf("Tool error: %v", err)},
			}
		}
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
		}

	default:
		return JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &JSONRPCError{Code: -32601, Message: fmt.Sprintf("Method %q not implemented", req.Method)},
		}
	}
}

// RunStdio runs the MCP server in stdio mode: reads JSON-RPC requests from
// os.Stdin and writes responses to os.Stdout. Blocks until EOF or context
// cancellation. Each request is a single newline-delimited JSON object.
func RunStdio(ctx context.Context, dispatcher ToolDispatcher) error {
	return RunStdioWithVersion(ctx, dispatcher, "0.3.0")
}

// RunStdioWithVersion runs the MCP server in stdio mode and reports version
// during initialize.
func RunStdioWithVersion(ctx context.Context, dispatcher ToolDispatcher, version string) error {
	if version == "" {
		version = "unknown"
	}
	s := &MCPServer{
		dispatcher: dispatcher,
		ctx:        ctx,
		version:    version,
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			resp := JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      nil,
				Error:   &JSONRPCError{Code: -32700, Message: "Parse error"},
			}
			writeStdioResp(resp)
			continue
		}

		resp := s.processRequest(ctx, req)
		writeStdioResp(resp)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("mcp stdio: read error: %w", err)
	}
	return nil
}

// writeStdioResp writes a JSON-RPC response as a single line to os.Stdout.
func writeStdioResp(resp JSONRPCResponse) {
	b, err := json.Marshal(resp)
	if err != nil {
		b, _ = json.Marshal(JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error:   &JSONRPCError{Code: -32603, Message: "Internal error writing response"},
		})
	}
	b = append(b, '\n')
	os.Stdout.Write(b)
}

// Port returns the actual listening port, or 0 if not started.
func (s *MCPServer) Port() int {
	s.lnMu.RLock()
	defer s.lnMu.RUnlock()
	if s.ln == nil {
		return 0
	}
	return s.ln.Addr().(*net.TCPAddr).Port
}

func writeError(w http.ResponseWriter, id any, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &JSONRPCError{Code: code, Message: message},
	})
}

func writeResult(w http.ResponseWriter, id any, result any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}
