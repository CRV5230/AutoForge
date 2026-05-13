package memory

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/autoforge/autoforge/pkg/types"
)

// EventLog implements core.EventLogger using a JSONL file with SHA-256 hash chain.
type EventLog struct {
	filePath     string
	file         *os.File
	mu           sync.RWMutex
	lastChecksum string
}

// NewEventLog opens or creates the event log file, performs startup recovery
// to discard trailing incomplete JSON, and reads the last known checksum.
func NewEventLog(filePath string) (*EventLog, error) {
	if err := recoverFile(filePath); err != nil {
		return nil, fmt.Errorf("startup recovery: %w", err)
	}

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open event log: %w", err)
	}

	l := &EventLog{
		filePath: filePath,
		file:     f,
	}

	lastHash, err := lastEntryChecksum(filePath)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("read last checksum: %w", err)
	}
	l.lastChecksum = lastHash

	return l, nil
}

// recoverFile truncates any trailing incomplete JSON line from the log file.
func recoverFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}

	// If the file does not end with a newline, the last line is incomplete.
	if data[len(data)-1] != '\n' {
		lastNewline := bytes.LastIndexByte(data, '\n')
		if lastNewline < 0 {
			// No complete line at all — clear the file.
			return os.WriteFile(path, nil, 0644)
		}
		// Keep data up to and including the last \n.
		if err := os.WriteFile(path, data[:lastNewline+1], 0644); err != nil {
			return fmt.Errorf("truncate: %w", err)
		}
	}
	return nil
}

// lastEntryChecksum reads the final entry's checksum from the log file.
func lastEntryChecksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	defer f.Close()

	var last types.EventLogEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var entry types.EventLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return "", fmt.Errorf("unmarshal: %w", err)
		}
		last = entry
	}
	return last.Checksum, scanner.Err()
}

// Close closes the underlying log file.
func (l *EventLog) Close() error {
	return l.file.Close()
}

// Append serialises an entry, computes its SHA-256 hash (over all fields
// except Checksum), sets PrevHash from the last entry, and writes the
// newline-terminated JSON line to the log with fsync.
func (l *EventLog) Append(entry types.EventLogEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry.PrevHash = l.lastChecksum
	entry.Checksum = ""

	// Marshal without Checksum to compute the hash over the remaining fields.
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	h := sha256.Sum256(data)
	checksum := hex.EncodeToString(h[:])

	entry.Checksum = checksum
	data, err = json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal with checksum: %w", err)
	}

	data = append(data, '\n')
	if _, err := l.file.Write(data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err := l.file.Sync(); err != nil {
		return fmt.Errorf("sync: %w", err)
	}

	l.lastChecksum = checksum
	return nil
}

// Replay reads the entire event log, validates the hash chain, and returns
// all entries. If fromEventID is non-empty it returns entries starting from
// (and including) that event ID.
func (l *EventLog) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	f, err := os.Open(l.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("open for replay: %w", err)
	}
	defer f.Close()

	var entries []types.EventLogEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var entry types.EventLogEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("unmarshal at index %d: %w", len(entries), err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	if err := validateChain(entries); err != nil {
		return nil, err
	}

	if fromEventID == "" {
		return entries, nil
	}

	for i, e := range entries {
		if e.EventID == fromEventID {
			return entries[i:], nil
		}
	}
	return nil, fmt.Errorf("event ID %q not found", fromEventID)
}

// Validate reads the log and verifies the full hash chain. Returns nil on
// success or a descriptive error on any integrity violation.
func (l *EventLog) Validate() error {
	_, err := l.Replay("")
	return err
}

// validateChain checks that every entry's PrevHash matches the previous
// entry's Checksum and that each entry's Checksum equals SHA-256 of its
// JSON-serialised content (with Checksum zeroed).
func validateChain(entries []types.EventLogEntry) error {
	for i, e := range entries {
		if i == 0 {
			if e.PrevHash != "" {
				return fmt.Errorf("entry %d: expected empty PrevHash, got %q", i, e.PrevHash)
			}
		} else if e.PrevHash != entries[i-1].Checksum {
			return fmt.Errorf("entry %d: PrevHash mismatch: got %q, expected %q",
				i, e.PrevHash, entries[i-1].Checksum)
		}

		saved := e.Checksum
		e.Checksum = ""
		data, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("entry %d: marshal for hash: %w", i, err)
		}
		h := sha256.Sum256(data)
		if saved != hex.EncodeToString(h[:]) {
			return fmt.Errorf("entry %d: Checksum mismatch", i)
		}
	}
	return nil
}
