// Package event provides its declared functionality.
package event

import (
	"testing"
)

// TestNewStream performs the TestNewStream operation.
func TestNewStream(t *testing.T) {
	t.Parallel()

	s := NewStream(100)
	if s.Events == nil {
		t.Fatal("Events channel is nil")
	}

	if s.Errors == nil {
		t.Fatal("Errors channel is nil")
	}

	if s.Done == nil {
		t.Fatal("Done channel is nil")
	}

	if cap(s.Events) != 100 {
		t.Fatalf("expected buffer size 100, got %d", cap(s.Events))
	}
}
