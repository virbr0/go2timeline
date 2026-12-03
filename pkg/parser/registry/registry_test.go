// Package registry provides its declared functionality.
package registry

import (
	"context"
	"io"
	"testing"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
)

type testParser struct{ name string }

// Name returns the parser name.
func (p *testParser) Name() string { return p.name }

// Description returns a human-readable description.
func (p *testParser) Description() string { return "test" }

// Parse extracts events from the given file.
func (p *testParser) Parse(_ context.Context, _ string, _ io.ReadSeeker, _ func(*event.Event)) error {
	return nil
}

// TestRegisterAndGet performs the TestRegisterAndGet operation.
func TestRegisterAndGet(t *testing.T) { //nolint:paralleltest // mutates global registry state
	// Save and restore global state
	mu.Lock()
	saved := parsers
	parsers = make(map[string]parser.Parser)

	mu.Unlock()
	defer func() {
		mu.Lock()
		parsers = saved
		mu.Unlock()
	}()

	Register(&testParser{name: "test_a"})
	Register(&testParser{name: "test_b"})

	p, ok := Get("test_a")
	if !ok {
		t.Fatal("expected to find test_a")
	}

	if p.Name() != "test_a" {
		t.Fatalf("expected test_a, got %s", p.Name())
	}

	_, ok = Get("nonexistent")
	if ok {
		t.Fatal("expected not to find nonexistent")
	}

	all := All()
	if len(all) != 2 {
		t.Fatalf("expected 2 parsers, got %d", len(all))
	}

	names := Names()
	if len(names) != 2 {
		t.Fatalf("expected 2 names, got %d", len(names))
	}
}

// TestRegisterDuplicate performs the TestRegisterDuplicate operation.
func TestRegisterDuplicate(t *testing.T) { //nolint:paralleltest // mutates global registry state
	mu.Lock()
	saved := parsers
	parsers = make(map[string]parser.Parser)

	mu.Unlock()
	defer func() {
		mu.Lock()
		parsers = saved
		mu.Unlock()
	}()

	Register(&testParser{name: "dup"})

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate registration")
		}
	}()

	Register(&testParser{name: "dup"})
}
