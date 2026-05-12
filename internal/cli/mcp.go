package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/spf13/cobra"
)

// NewMCPCmd creates the "autoforge mcp" cobra command.
func NewMCPCmd(rt *Runtime) *cobra.Command {
	var port int

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP JSON-RPC server",
		Long: `Start an MCP (Model Context Protocol) JSON-RPC server that Codex
can connect to for task dispatch, verification, and decision flow.

The server listens on localhost. Use --port 0 for a random port.`,
		Run: func(cmd *cobra.Command, args []string) {
			addr := fmt.Sprintf("127.0.0.1:%d", port)

			handler := mcp.NewHandler(rt.Machine, rt.EventLog, rt.SpecEngine, rt.PlanEngine, rt.VerifyGateway, rt.ConfirmSurface)
			server := mcp.NewMCPServer(addr, handler)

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
					cmd.PrintErrf("Server failed to start: %v\n", err)
					return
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
				cmd.PrintErrf("Server error: %v\n", err)
				return
			}

			if err := server.Stop(); err != nil {
				cmd.PrintErrf("Shutdown error: %v\n", err)
				return
			}
			cmd.Println("MCP server stopped")
		},
	}

	cmd.Flags().IntVarP(&port, "port", "p", 0, "Port to listen on (0 = random)")
	return cmd
}
