package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/autoforge/autoforge/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// NewInitCmd creates the "autoforge init" cobra command.
func NewInitCmd(rt *Runtime) *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize an AutoForge project",
		Long: `Initialize the .autoforge/ directory with event log, state directory,
and default config. Use --dry-run to preview without creating files.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			autoforgeDir, err := rt.AutoforgeDir()
			if err != nil {
				return err
			}
			if dryRun {
				cmd.Printf("Dry run: would initialize %s/ directory\n", autoforgeDir)
				cmd.Printf("  %s/event.log  (JSONL append-only)\n", autoforgeDir)
				cmd.Printf("  %s/state/     (state file snapshots)\n", autoforgeDir)
				cmd.Printf("  %s/config.yaml (project config)\n", autoforgeDir)
				return nil
			}

			if _, err := os.Stat(autoforgeDir); err == nil {
				cmd.Println("Already initialized")
				return nil
			}

			if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
				cmd.PrintErrf("Error creating .autoforge: %v\n", err)
				return fmt.Errorf("error creating .autoforge: %w", err)
			}

			f, err := os.Create(filepath.Join(autoforgeDir, "event.log"))
			if err != nil {
				cmd.PrintErrf("Error creating event log: %v\n", err)
				return fmt.Errorf("error creating event log: %w", err)
			}
			f.Close()

			if err := os.MkdirAll(filepath.Join(autoforgeDir, "state"), 0755); err != nil {
				cmd.PrintErrf("Error creating state directory: %v\n", err)
				return fmt.Errorf("error creating state directory: %w", err)
			}

			cfg := config.DefaultConfig()
			data, err := yaml.Marshal(cfg)
			if err != nil {
				cmd.PrintErrf("Error marshaling config: %v\n", err)
				return fmt.Errorf("error marshaling config: %w", err)
			}

			if err := os.WriteFile(filepath.Join(autoforgeDir, "config.yaml"), data, 0644); err != nil {
				cmd.PrintErrf("Error writing config: %v\n", err)
				return fmt.Errorf("error writing config: %w", err)
			}

			cmd.Printf("Initialized %s/ with event log and config\n", autoforgeDir)
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview initialization without creating files")
	return cmd
}
