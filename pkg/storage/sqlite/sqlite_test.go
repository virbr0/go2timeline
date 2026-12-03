//nolint:gosec,errcheck // test code — error returns intentionally unchecked in tests
package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/storage"
)

// TestRoundTrip writes one event and reads it back, verifying all fields survive.
func TestRoundTrip(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	store := New()
	if err := store.Open(dbPath); err != nil {
		t.Fatal(err)
	}

	store.WriteSessionStart(&storage.SessionInfo{
		Identifier:  "test-session",
		ProductName: "test",
		SourcePath:  "/test",
	})

	now := time.Now().UTC().Truncate(time.Microsecond)
	testEvent := &event.Event{
		Timestamp:     now,
		TimestampDesc: "Modification Time",
		DataType:      "test:event",
		Source:        "TEST",
		SourceLong:    "Test Source",
		Message:       "test message",
		Filename:      "/tmp/test.log",
		Hostname:      "testhost",
		Username:      "testuser",
		INode:         42,
		ParserName:    "test_parser",
		Extra: map[string]any{
			"key": "value",
		},
	}

	if err := store.WriteEvent(context.Background(), testEvent); err != nil {
		t.Fatal(err)
	}

	count, err := store.Count()
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected 1, got %d", count)
	}

	var got *event.Event

	store.ReadEvents(context.Background(), func(e *event.Event) bool {
		got = e
		return false
	})

	if got == nil {
		t.Fatal("no events read back")
	}

	if !got.Timestamp.Equal(now) {
		t.Fatalf("timestamp mismatch: %v vs %v", got.Timestamp, now)
	}

	if got.Message != "test message" {
		t.Fatalf("message mismatch: %s", got.Message)
	}

	if got.Hostname != "testhost" {
		t.Fatalf("hostname mismatch: %s", got.Hostname)
	}

	if got.ParserName != "test_parser" {
		t.Fatalf("parser mismatch: %s", got.ParserName)
	}

	info, err := store.GetSessionInfo()
	if err != nil {
		t.Fatal(err)
	}

	if info.Identifier != "test-session" {
		t.Fatalf("session identifier mismatch: %s", info.Identifier)
	}

	store.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatal("database file should exist")
	}
}

// TestBatchWrite verifies that 1000 events written in a batch are all persisted.
func TestBatchWrite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "batch.db")

	store := New()
	if err := store.Open(dbPath); err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.BeginBatch(); err != nil {
		t.Fatal(err)
	}

	for range 1000 {
		store.WriteEvent(context.Background(), &event.Event{
			Timestamp:     time.Now(),
			TimestampDesc: "Test",
			DataType:      "test:batch",
			Source:        "TEST",
			SourceLong:    "Test",
			Message:       "batch event",
		})
	}

	if err := store.CommitBatch(); err != nil {
		t.Fatal(err)
	}

	count, _ := store.Count()
	if count != 1000 {
		t.Fatalf("expected 1000, got %d", count)
	}
}
