package cli

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"

	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewMemoryCmd creates the "autoforge memory" cobra command with its "check" subcommand.
func NewMemoryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "memory",
		Short: "Event log and state memory commands",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Verify event log integrity",
		Long:  "Read .autoforge/event.log, validate the SHA-256 hash chain, and report integrity status.",
		Run:   runMemoryCheck,
	})

	return cmd
}

func runMemoryCheck(cmd *cobra.Command, args []string) {
	data, err := os.ReadFile(".autoforge/event.log")
	if err != nil {
		if os.IsNotExist(err) {
			cmd.Println("NOT VERIFIED: no event log found")
			return
		}
		cmd.Println("NOT VERIFIED:", err)
		return
	}

	if len(bytes.TrimSpace(data)) == 0 {
		cmd.Println("NOT VERIFIED: event log is empty")
		return
	}

	var entries []types.EventLogEntry
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var entry types.EventLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			cmd.Printf("NOT VERIFIED: invalid JSON at entry %d: %v\n", len(entries), err)
			return
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		cmd.Println("NOT VERIFIED: read error:", err)
		return
	}

	if len(entries) == 0 {
		cmd.Println("NOT VERIFIED: no entries found in event log")
		return
	}

	for i, e := range entries {
		if i == 0 {
			if e.PrevHash != "" {
				cmd.Printf("NOT VERIFIED: entry %d: expected empty PrevHash, got %q\n", i, e.PrevHash)
				return
			}
		} else if e.PrevHash != entries[i-1].Checksum {
			cmd.Printf("NOT VERIFIED: entry %d: PrevHash mismatch: got %q, expected %q\n",
				i, e.PrevHash, entries[i-1].Checksum)
			return
		}

		saved := e.Checksum
		e.Checksum = ""
		j, err := json.Marshal(e)
		if err != nil {
			cmd.Printf("NOT VERIFIED: entry %d: marshal error: %v\n", i, err)
			return
		}
		h := sha256.Sum256(j)
		if saved != hex.EncodeToString(h[:]) {
			cmd.Printf("NOT VERIFIED: entry %d: Checksum mismatch\n", i)
			return
		}
	}

	cmd.Printf("OK: event log hash chain verified (%d entries)\n", len(entries))
}
