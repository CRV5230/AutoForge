package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewMCPCmd creates the "autoforge mcp" cobra command.
func NewMCPCmd(rt *Runtime) *cobra.Command {
	var port int
	var stdio bool
	var token string

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP JSON-RPC server",
		Long: `Start an MCP (Model Context Protocol) JSON-RPC server that Codex
can connect to for task dispatch, verification, and decision flow.

The server listens on localhost. Use --port 0 for a random port.
Use --stdio for line-delimited JSON-RPC over stdin/stdout (for subprocess clients).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(false); err != nil {
					return err
				}
			}
			// Load DAG and spec from disk so handlers have context.
			handler := mcp.NewHandler(rt.Machine, rt.EventLog, rt.SpecEngine, rt.PlanEngine, rt.VerifyGateway, rt.ConfirmSurface)
			root, err := rt.ProjectRoot()
			if err != nil {
				return err
			}
			loadHandlerContext(handler, root)

			if stdio {
				ctx := context.Background()
				return mcp.RunStdioWithVersion(ctx, handler, rt.Version)
			}

			if token == "" {
				token = os.Getenv("AUTOFORGE_MCP_TOKEN")
			}
			addr := fmt.Sprintf("127.0.0.1:%d", port)
			server := mcp.NewMCPServerWithVersion(addr, handler, rt.Version)
			server.SetAuthToken(token)

			// Start the server in a goroutine.
			errCh := make(chan error, 1)
			go func() {
				if err := server.Start(); err != nil {
					errCh <- err
				}
			}()

			// Wait for the listener to be ready.
			for server.Port() == 0 {
				select {
				case err := <-errCh:
					return fmt.Errorf("server failed to start: %w", err)
				default:
				}
			}
			actualPort := server.Port()

			cmd.Printf("MCP server listening on http://%s\n", fmt.Sprintf("127.0.0.1:%d", actualPort))
			cmd.Printf("JSON-RPC endpoint: http://%s/jsonrpc\n", fmt.Sprintf("127.0.0.1:%d", actualPort))

			// Handle graceful shutdown on SIGTERM/SIGINT.
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
			select {
			case sig := <-sigCh:
				cmd.Printf("Received %s, shutting down gracefully...\n", sig)
			case err := <-errCh:
				return fmt.Errorf("server error: %w", err)
			}

			if err := server.Stop(); err != nil {
				return fmt.Errorf("shutdown error: %w", err)
			}
			cmd.Println("MCP server stopped")
			return nil
		},
	}

	cmd.Flags().IntVarP(&port, "port", "p", 0, "Port to listen on (0 = random)")
	cmd.Flags().BoolVar(&stdio, "stdio", false, "Run in stdio mode (line-delimited JSON-RPC over stdin/stdout)")
	cmd.Flags().StringVar(&token, "token", "", "Bearer token for HTTP MCP; prefer AUTOFORGE_MCP_TOKEN for operator use because CLI flags can be visible in process listings; stdio is unaffected")
	return cmd
}

// loadHandlerContext loads plan.json and spec.json from disk into the handler
// so that tools like autoforge.task.complete have access to the current DAG.
func loadHandlerContext(h *mcp.Handler, projectDir string) {
	planPath := filepath.Join(projectDir, ".autoforge", "plan.json")
	if data, err := os.ReadFile(planPath); err == nil {
		var dag types.TaskDAG
		if err := json.Unmarshal(data, &dag); err == nil {
			h.DAG = &dag
		}
	}

	specPath := filepath.Join(projectDir, ".autoforge", "spec.json")
	h.SpecPath = specPath
	if data, err := os.ReadFile(specPath); err == nil {
		var handoff core.SpecHandoffPacket
		if err := json.Unmarshal(data, &handoff); err == nil && handoff.Goal != "" {
			h.Handoff = &handoff
		}
	}
}
