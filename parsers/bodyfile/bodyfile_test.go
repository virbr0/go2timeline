package bodyfile

import (
	"context"
	"strings"
	"testing"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// TestParseBodyfile verifies parsing of Sleuth Kit bodyfile format (pipe-delimited, 4 timestamps per entry).
func TestParseBodyfile(t *testing.T) {
	t.Parallel()

	input := `0|/etc/passwd|1234|100644|0|0|1024|1700000000|1700000100|1700000200|1700000300
0|/etc/shadow|5678|-rwxr-xr-x|0|0|512|1700001000|1700001100|0|0
`
	p := &Parser{}

	var events []*event.Event

	err := p.Parse(context.Background(), "test.body", strings.NewReader(input), func(e *event.Event) {
		events = append(events, e)
	})
	if err != nil {
		t.Fatal(err)
	}

	// First line: 4 timestamps, second line: 2 non-zero timestamps
	if len(events) != 6 {
		t.Fatalf("expected 6 events, got %d", len(events))
	}

	if events[0].Filename != "/etc/passwd" {
		t.Fatalf("expected /etc/passwd, got %s", events[0].Filename)
	}

	if events[0].DataType != "fs:bodyfile" {
		t.Fatalf("expected fs:bodyfile, got %s", events[0].DataType)
	}

	if events[0].INode != 1234 {
		t.Fatalf("expected inode 1234, got %d", events[0].INode)
	}
}

// TestCanParse verifies detection by .body/.bodyfile extension and pipe-delimited header.
func TestCanParse(t *testing.T) {
	t.Parallel()

	p := &Parser{}

	if !p.CanParse("disk.body", nil) {
		t.Fatal("should match .body extension")
	}

	if !p.CanParse("disk.bodyfile", nil) {
		t.Fatal("should match .bodyfile extension")
	}

	header := []byte("0|/etc/passwd|1234|100644|0|0|1024|170|170|170|170\n")
	if !p.CanParse("somefile", header) {
		t.Fatal("should match by pipe-delimited header")
	}
}
