package cli

import "github.com/spf13/cobra"

// NewVersionCmd creates the "autoforge version" cobra command.
func NewVersionCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the AutoForge version",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println("autoforge version", version)
		},
	}
}
