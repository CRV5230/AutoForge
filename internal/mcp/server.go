package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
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
	ctx, cancel := context.WithCancel(context.Background())
	return &MCPServer{
		Addr:       addr,
		dispatcher: dispatcher,
		ctx:        ctx,
		cancel:     cancel,
	}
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
	// Track in-flight requests and recover from panics.
	s.wg.Add(1)
	defer s.wg.Done()
	defer func() {
		if rec := recover(); rec != nil {
			writeError(w, nil, -32603, fmt.Sprintf("Internal error: %v", rec))
		}
	}()
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nil, -32700, "Parse error")
		return
	}

	s.dispatcherMu.RLock()
	dispatcher := s.dispatcher
	s.dispatcherMu.RUnlock()

	if dispatcher == nil {
		writeError(w, req.ID, -32603, "No dispatcher configured")
		return
	}

	ctx := r.Context()

	switch req.Method {
	case "tools/list":
		tools, err := dispatcher.ListTools(ctx)
		if err != nil {
			writeError(w, req.ID, -32603, fmt.Sprintf("List tools failed: %v", err))
			return
		}
		writeResult(w, req.ID, map[string]any{"tools": tools})

	case "tools/call":
		var callParams struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &callParams); err != nil {
			writeError(w, req.ID, -32602, fmt.Sprintf("Invalid params: %v", err))
			return
		}
		if callParams.Name == "" {
			writeError(w, req.ID, -32602, "Missing tool name in params")
			return
		}
		result, err := dispatcher.Dispatch(ctx, callParams.Name, callParams.Arguments)
		if err != nil {
			writeError(w, req.ID, -32603, fmt.Sprintf("Tool error: %v", err))
			return
		}
		writeResult(w, req.ID, result)

	default:
		writeError(w, req.ID, -32601, fmt.Sprintf("Method %q not implemented", req.Method))
	}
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
