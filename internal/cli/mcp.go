package cli

import "github.com/spf13/cobra"

// NewMCPCmd creates the "autoforge mcp" cobra command.
func NewMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP server",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println("MCP server: not yet implemented")
		},
	}
}
