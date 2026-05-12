package cli

import (
	"os"

	"github.com/autoforge/autoforge/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// NewInitCmd creates the "autoforge init" cobra command.
func NewInitCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize an AutoForge project",
		Long: `Initialize the .autoforge/ directory with event log, state directory,
and default config. Use --dry-run to preview without creating files.`,
		Run: func(cmd *cobra.Command, args []string) {
			if dryRun {
				cmd.Println("Dry run: would initialize .autoforge/ directory")
				cmd.Println("  .autoforge/event.log  (JSONL append-only)")
				cmd.Println("  .autoforge/state/     (state file snapshots)")
				cmd.Println("  .autoforge/config.yaml (project config)")
				return
			}

			if _, err := os.Stat(".autoforge"); err == nil {
				cmd.Println("Already initialized")
				return
			}

			if err := os.MkdirAll(".autoforge", 0755); err != nil {
				cmd.Printf("Error creating .autoforge: %v\n", err)
				return
			}

			f, err := os.Create(".autoforge/event.log")
			if err != nil {
				cmd.Printf("Error creating event log: %v\n", err)
				return
			}
			f.Close()

			if err := os.MkdirAll(".autoforge/state", 0755); err != nil {
				cmd.Printf("Error creating state directory: %v\n", err)
				return
			}

			cfg := config.DefaultConfig()
			data, err := yaml.Marshal(cfg)
			if err != nil {
				cmd.Printf("Error marshaling config: %v\n", err)
				return
			}

			if err := os.WriteFile(".autoforge/config.yaml", data, 0644); err != nil {
				cmd.Printf("Error writing config: %v\n", err)
				return
			}

			cmd.Println("Initialized .autoforge/ with event log and config")
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview initialization without creating files")
	return cmd
}
