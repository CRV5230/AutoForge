package memory

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFilterSecrets_RedactsAPIKeys(t *testing.T) {
	input := []byte(`{"api_key": "sk-abcdef1234567890", "data": "safe"}`)
	output := FilterSecrets(input)
	if string(output) == string(input) {
		t.Error("expected secrets to be redacted, got unchanged output")
	}
	if contains(output, "sk-abcdef1234567890") {
		t.Error("secret value was not redacted")
	}
	if !contains(output, "[REDACTED]") {
		t.Error("expected [REDACTED] marker in output")
	}
	if !contains(output, `"data": "safe"`) {
		t.Error("non-secret data should be preserved")
	}
}

func TestFilterSecrets_RedactsToken(t *testing.T) {
	input := []byte(`token: abcdefghijklmnopqrstuvwxyz`)
	output := FilterSecrets(input)
	if contains(output, "abcdefghijklmnopqrstuvwxyz") {
		t.Error("token value was not redacted")
	}
}

func TestFilterSecrets_RedactsPassword(t *testing.T) {
	input := []byte(`{"password": "supersecretpassword", "user": "admin"}`)
	output := FilterSecrets(input)
	if contains(output, "supersecretpassword") {
		t.Error("password was not redacted")
	}
	if !contains(output, `"user": "admin"`) {
		t.Error("non-secret field should be preserved")
	}
}

func TestFilterSecrets_NoSecrets_Unchanged(t *testing.T) {
	input := []byte(`{"name": "hello", "value": 42}`)
	output := FilterSecrets(input)
	if string(output) != string(input) {
		t.Errorf("expected unchanged output, got %q", string(output))
	}
}

func TestPruneOldSnapshots_KeepsN(t *testing.T) {
	dir := t.TempDir()

	createFile := func(name string, age time.Duration) {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
		past := time.Now().Add(-age)
		if err := os.Chtimes(path, past, past); err != nil {
			t.Fatal(err)
		}
	}

	createFile("snap_1.json", 10*time.Hour)
	createFile("snap_2.json", 5*time.Hour)
	createFile("snap_3.json", 1*time.Hour)

	if err := PruneOldSnapshots(dir, 2); err != nil {
		t.Fatalf("PruneOldSnapshots: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}

	if len(names) != 2 {
		t.Fatalf("got %d files, want 2; names: %v", len(names), names)
	}

	// Newest files should be kept.
	if !containsStr(names, "snap_2.json") {
		t.Error("snap_2.json should be kept (newest)")
	}
	if !containsStr(names, "snap_3.json") {
		t.Error("snap_3.json should be kept (newest)")
	}
}

func TestPruneOldSnapshots_FewerThanN(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := PruneOldSnapshots(dir, 10); err != nil {
		t.Fatalf("PruneOldSnapshots: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d files, want 1", len(entries))
	}
}

func TestPruneOldSnapshots_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	if err := PruneOldSnapshots(dir, 2); err != nil {
		t.Fatalf("PruneOldSnapshots on empty dir: %v", err)
	}
}

func TestPruneOldSnapshots_NonExistentDir(t *testing.T) {
	if err := PruneOldSnapshots("/nonexistent/path", 2); err != nil {
		t.Fatalf("PruneOldSnapshots on nonexistent dir should not error: %v", err)
	}
}

func TestEnforceRetention_PrunesByCount(t *testing.T) {
	dir := t.TempDir()

	// Create prunable files (Tier 4: .log extension).
	logDir := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		path := filepath.Join(logDir, "log_"+string(rune('a'+i))+".log")
		if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	policy := DefaultRetentionPolicy()
	policy.Tier4Prunable.MaxFiles = 2

	if err := EnforceRetention(dir, policy); err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}

	entries, err := os.ReadDir(logDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) > 2 {
		t.Errorf("got %d log files, want <= 2", len(entries))
	}
}

func TestEnforceRetention_PrunesSecrets(t *testing.T) {
	dir := t.TempDir()

	secretPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(secretPath, []byte("SECRET=value"), 0644); err != nil {
		t.Fatal(err)
	}

	policy := DefaultRetentionPolicy()
	if err := EnforceRetention(dir, policy); err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}

	if _, err := os.Stat(secretPath); !os.IsNotExist(err) {
		t.Error("secret file should have been removed")
	}
}

func TestEnforceRetention_NeverPrunesAuditLog(t *testing.T) {
	dir := t.TempDir()

	auditPath := filepath.Join(dir, "events.jsonl")
	if err := os.WriteFile(auditPath, []byte(`{"event_id":"1"}`), 0644); err != nil {
		t.Fatal(err)
	}

	policy := DefaultRetentionPolicy()
	policy.Tier1Audit.MaxFiles = 1 // This should still not trigger pruning of tier 1.

	if err := EnforceRetention(dir, policy); err != nil {
		t.Fatalf("EnforceRetention: %v", err)
	}

	if _, err := os.Stat(auditPath); os.IsNotExist(err) {
		t.Error("audit log should never be pruned")
	}
}

func TestEnforceRetention_MissingDir(t *testing.T) {
	policy := DefaultRetentionPolicy()
	if err := EnforceRetention("/nonexistent/base", policy); err != nil {
		t.Fatalf("EnforceRetention on missing dir should not error: %v", err)
	}
}

func TestDefaultRetentionPolicy(t *testing.T) {
	p := DefaultRetentionPolicy()
	if p.Tier1Audit.MaxFiles != 0 {
		t.Error("Tier 1 should have unlimited MaxFiles")
	}
	if p.Tier1Audit.MaxAge != 0 {
		t.Error("Tier 1 should have unlimited MaxAge")
	}
	if p.Tier2Hot.MaxFiles != 2 {
		t.Errorf("Tier 2 MaxFiles = %d, want 2", p.Tier2Hot.MaxFiles)
	}
	if p.Tier3Warm.Compress != true {
		t.Error("Tier 3 should have Compress = true")
	}
	if p.Tier4Prunable.MaxAge == 0 {
		t.Error("Tier 4 should have a MaxAge limit")
	}
}

// Helpers

func contains(b []byte, s string) bool {
	return stringContains(string(b), s)
}

func stringContains(haystack, needle string) bool {
	for i := 0; i <= len(haystack)-len(needle); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

func containsStr(strs []string, s string) bool {
	for _, x := range strs {
		if x == s {
			return true
		}
	}
	return false
}
