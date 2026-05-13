package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewLogCmd creates the "autoforge log" cobra command.
func NewLogCmd(rt *Runtime) *cobra.Command {
	eventLogPath := filepath.Join(rt.ProjectDir, ".autoforge", "event.log")

	return &cobra.Command{
		Use:   "log",
		Short: "Display recent event log entries",
		Run: func(cmd *cobra.Command, args []string) {
			data, err := os.ReadFile(eventLogPath)
			if err != nil {
				if os.IsNotExist(err) {
					cmd.Println("No event log found")
					return
				}
				cmd.Printf("Error: %v\n", err)
				return
			}

			var entries []types.EventLogEntry
			scanner := bufio.NewScanner(bytes.NewReader(data))
			for scanner.Scan() {
				line := bytes.TrimSpace(scanner.Bytes())
				if len(line) == 0 {
					continue
				}
				var entry types.EventLogEntry
				if err := json.Unmarshal(line, &entry); err != nil {
					cmd.Printf("Error: %v\n", err)
					return
				}
				entries = append(entries, entry)
			}

			if len(entries) == 0 {
				cmd.Println("No entries found in event log")
				return
			}

			start := 0
			if len(entries) > 10 {
				start = len(entries) - 10
			}
			for _, e := range entries[start:] {
				cmd.Printf("%s | %s | %s\n", e.EventID, e.EventType, e.Timestamp.Format(time.RFC3339))
			}
		},
	}
}
