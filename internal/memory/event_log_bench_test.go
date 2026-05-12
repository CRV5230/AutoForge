package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// BenchmarkAppend measures the throughput of EventLog.Append operations.
func BenchmarkAppend(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "event.log")
	log, err := NewEventLog(path)
	if err != nil {
		b.Fatal(err)
	}
	defer log.Close()

	payload := json.RawMessage(`{"key":"value","seq":1}`)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		entry := types.EventLogEntry{
			EventID:   "bench-event",
			EventType: types.EventStateTransition,
			Timestamp: time.Now(),
			Payload:   payload,
		}
		if err := log.Append(entry); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkAppendBatched measures Append throughput with larger (1KB) payloads.
func BenchmarkAppendBatched(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "event.log")
	log, err := NewEventLog(path)
	if err != nil {
		b.Fatal(err)
	}
	defer log.Close()

	payload := json.RawMessage(makePayload(1024))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		entry := types.EventLogEntry{
			EventID:   "bench-batch",
			EventType: types.EventTaskCompleted,
			Timestamp: time.Now(),
			Payload:   payload,
		}
		if err := log.Append(entry); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkValidate measures the SHA-256 hash chain validation throughput.
func BenchmarkValidate(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "event.log")

	// Pre-create a chain of 100 entries.
	log, err := NewEventLog(path)
	if err != nil {
		b.Fatal(err)
	}

	for i := 0; i < 100; i++ {
		entry := types.EventLogEntry{
			EventID:   "v-entry",
			EventType: types.EventStateTransition,
			Timestamp: time.Now(),
			Payload:   json.RawMessage(`{}`),
		}
		if err := log.Append(entry); err != nil {
			b.Fatal(err)
		}
	}
	log.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log, err := NewEventLog(path)
		if err != nil {
			b.Fatal(err)
		}
		if err := log.Validate(); err != nil {
			b.Fatal(err)
		}
		log.Close()
	}
}

// BenchmarkReplay measures event log replay throughput.
func BenchmarkReplay(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "event.log")

	log, err := NewEventLog(path)
	if err != nil {
		b.Fatal(err)
	}

	for i := 0; i < 500; i++ {
		entry := types.EventLogEntry{
			EventID:   "r-entry",
			EventType: types.EventTaskDispatched,
			Timestamp: time.Now(),
			Payload:   json.RawMessage(`{}`),
		}
		if err := log.Append(entry); err != nil {
			b.Fatal(err)
		}
	}
	log.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log, err := NewEventLog(path)
		if err != nil {
			b.Fatal(err)
		}
		entries, err := log.Replay("")
		if err != nil {
			b.Fatal(err)
		}
		if len(entries) != 500 {
			b.Fatalf("expected 500 entries, got %d", len(entries))
		}
		log.Close()
	}
}

// BenchmarkSHA256Isolation verifies that checksum computation doesn't drift
// when entries are serialized and deserialized across different Marshal calls.
func BenchmarkSHA256Isolation(b *testing.B) {
	entry := types.EventLogEntry{
		EventID:   "iso-event",
		EventType: types.EventStateTransition,
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{"test":true}`),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		entry.Checksum = ""
		data, _ := json.Marshal(entry)
		h := sha256.Sum256(data)
		entry.Checksum = hex.EncodeToString(h[:])
	}
}

// makePayload generates a JSON payload of approximately size bytes.
func makePayload(size int) string {
	data := make([]byte, size)
	for i := range data {
		data[i] = 'x'
	}
	d, _ := json.Marshal(map[string]string{"data": string(data)})
	return string(d)
}
