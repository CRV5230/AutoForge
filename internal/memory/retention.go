package memory

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// RetentionTier labels which tier a given file or entry belongs to.
type RetentionTier int

const (
	TierAuditLog    RetentionTier = 1 // Permanent audit ledger (never pruned)
	TierHotState    RetentionTier = 2 // Hot working state (current state files, kept)
	TierWarmSnap    RetentionTier = 3 // Warm compressed (older state snapshots)
	TierPrunable    RetentionTier = 4 // Prunable advisory (logs, metrics, temp data)
	TierNeverStore  RetentionTier = 5 // Never-store secrets filter
)

func (t RetentionTier) String() string {
	switch t {
	case TierAuditLog:
		return "audit"
	case TierHotState:
		return "hot"
	case TierWarmSnap:
		return "warm"
	case TierPrunable:
		return "prunable"
	case TierNeverStore:
		return "never_store"
	default:
		return "unknown"
	}
}

// TierConfig controls pruning behaviour per retention tier.
type TierConfig struct {
	MaxFiles  int           // Maximum number of files to keep (0 = unlimited)
	MaxAge    time.Duration // Maximum age before pruning (0 = unlimited)
	Extension string        // File extension to match (empty = all files)
	Compress  bool          // Whether to compress before archiving
}

// RetentionPolicy holds the configuration for all retention tiers.
type RetentionPolicy struct {
	Tier1Audit    TierConfig
	Tier2Hot      TierConfig
	Tier3Warm     TierConfig
	Tier4Prunable TierConfig
}

// DefaultRetentionPolicy returns a sensible default retention configuration.
func DefaultRetentionPolicy() RetentionPolicy {
	return RetentionPolicy{
		Tier1Audit: TierConfig{
			MaxFiles:  0,           // unlimited
			MaxAge:    0,           // never expire
			Extension: ".jsonl",
		},
		Tier2Hot: TierConfig{
			MaxFiles:  2,
			MaxAge:    0,
			Extension: ".json",
		},
		Tier3Warm: TierConfig{
			MaxFiles:  5,
			MaxAge:    30 * 24 * time.Hour,
			Extension: ".gz",
			Compress:  true,
		},
		Tier4Prunable: TierConfig{
			MaxFiles:  20,
			MaxAge:    7 * 24 * time.Hour,
			Extension: "",
		},
	}
}

// EnforceRetention walks the base directory tree and prunes files according
// to the retention policy. Files in tier 1 (audit log) are never pruned.
// Files in tier 5 (secrets) are removed unconditionally if found.
func EnforceRetention(baseDir string, policy RetentionPolicy) error {
	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		return nil
	}

	var allFiles []pruneEntry
	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		allFiles = append(allFiles, pruneEntry{path: path, info: info})
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk %s: %w", baseDir, err)
	}

	// Classify files into tiers.
	tierFiles := map[RetentionTier][]pruneEntry{
		TierAuditLog:   {},
		TierHotState:   {},
		TierWarmSnap:   {},
		TierPrunable:   {},
		TierNeverStore: {},
	}

	for _, f := range allFiles {
		tier := classifyFile(f, baseDir)
		tierFiles[tier] = append(tierFiles[tier], f)
	}

	// Tier 5: remove unconditionally.
	for _, f := range tierFiles[TierNeverStore] {
		if err := os.Remove(f.path); err != nil {
			return fmt.Errorf("remove secret file %s: %w", f.path, err)
		}
	}

	// Tier 1: never prune (skip).

	// Tier 2: prune by count.
	if err := pruneByCount(tierFiles[TierHotState], policy.Tier2Hot.MaxFiles); err != nil {
		return err
	}

	// Tier 3: prune by count and age.
	if err := pruneByCount(tierFiles[TierWarmSnap], policy.Tier3Warm.MaxFiles); err != nil {
		return err
	}
	if err := pruneByAge(tierFiles[TierWarmSnap], policy.Tier3Warm.MaxAge); err != nil {
		return err
	}

	// Tier 4: prune by count and age.
	if err := pruneByCount(tierFiles[TierPrunable], policy.Tier4Prunable.MaxFiles); err != nil {
		return err
	}
	if err := pruneByAge(tierFiles[TierPrunable], policy.Tier4Prunable.MaxAge); err != nil {
		return err
	}

	return nil
}

// PruneOldSnapshots keeps only the most recent keepN snapshot files in the
// state directory, deleting the rest.
func PruneOldSnapshots(stateDir string, keepN int) error {
	entries, err := os.ReadDir(stateDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read state dir: %w", err)
	}

	type snapEntry struct {
		name    string
		modTime time.Time
	}
	var snaps []snapEntry
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		snaps = append(snaps, snapEntry{name: e.Name(), modTime: info.ModTime()})
	}

	if len(snaps) <= keepN {
		return nil
	}

	sort.Slice(snaps, func(i, j int) bool {
		return snaps[i].modTime.After(snaps[j].modTime)
	})

	for i := keepN; i < len(snaps); i++ {
		path := filepath.Join(stateDir, snaps[i].name)
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove old snapshot %s: %w", path, err)
		}
	}
	return nil
}

// FilterSecrets scans a byte slice and redacts patterns that look like
// API keys, tokens, or other secrets. Returns a copy with secrets replaced
// by [REDACTED].
func FilterSecrets(entry []byte) []byte {
	result := make([]byte, len(entry))
	copy(result, entry)
	result = secretPatterns.ReplaceAll(result, []byte("[REDACTED]"))
	return result
}

var secretPatterns = regexp.MustCompile(
	`(?i)["']?(api[_-]?key|secret|token|password|passwd|auth[_-]?token|access[_-]?key|private[_-]?key)["']?\s*[:=]\s*["']?[a-zA-Z0-9_\-\.]{16,}["']?`)

// ---------------------------------------------------------------------------
// Internal helpers

type pruneEntry struct {
	path string
	info os.FileInfo
}

func classifyFile(f pruneEntry, baseDir string) RetentionTier {
	name := f.info.Name()
	ext := filepath.Ext(name)
	path := f.path

	// Tier 5: secret patterns in filename.
	if bytes.Contains(bytes.ToLower([]byte(name)), []byte("secret")) ||
		bytes.Contains(bytes.ToLower([]byte(name)), []byte(".env")) ||
		bytes.Contains(bytes.ToLower([]byte(name)), []byte("credential")) ||
		bytes.Contains(bytes.ToLower([]byte(name)), []byte("key.")) {
		return TierNeverStore
	}

	// Tier 1: audit event logs.
	if ext == ".jsonl" {
		return TierAuditLog
	}

	// Tier 1 & 2: state files.
	if ext == ".json" {
		if bytes.Contains(bytes.ToLower([]byte(name)), []byte("snapshot")) {
			return TierWarmSnap
		}
		return TierHotState
	}

	// Tier 3: compressed archives.
	if ext == ".gz" || ext == ".tar" || ext == ".zip" {
		return TierWarmSnap
	}

	// Tier 4: everything else (logs, metrics, temp).
	_ = path
	return TierPrunable
}

func pruneByCount(files []pruneEntry, maxFiles int) error {
	if maxFiles <= 0 || len(files) <= maxFiles {
		return nil
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].info.ModTime().After(files[j].info.ModTime())
	})

	for i := maxFiles; i < len(files); i++ {
		if err := os.Remove(files[i].path); err != nil {
			return fmt.Errorf("remove %s: %w", files[i].path, err)
		}
	}
	return nil
}

func pruneByAge(files []pruneEntry, maxAge time.Duration) error {
	if maxAge <= 0 {
		return nil
	}

	cutoff := time.Now().Add(-maxAge)
	for _, f := range files {
		if f.info.ModTime().Before(cutoff) {
			// Only remove if the file still exists (may have been removed by count pruning).
			if _, err := os.Stat(f.path); err == nil {
				if err := os.Remove(f.path); err != nil {
					return fmt.Errorf("remove aged file %s: %w", f.path, err)
				}
			}
		}
	}
	return nil
}
