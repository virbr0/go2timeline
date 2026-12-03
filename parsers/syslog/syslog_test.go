package syslog

import (
	"context"
	"strings"
	"testing"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// TestParseBSD verifies parsing of traditional BSD syslog format (Mon DD HH:MM:SS).
func TestParseBSD(t *testing.T) {
	t.Parallel()

	input := `Jan  5 14:32:01 myhost sshd[1234]: Accepted publickey for root
Jan  5 14:32:02 myhost sudo[1235]: root : TTY=pts/0 ; PWD=/root ; COMMAND=/bin/ls
`
	p := &Parser{}

	var events []*event.Event

	err := p.Parse(context.Background(), "/var/log/auth.log", strings.NewReader(input), func(e *event.Event) {
		events = append(events, e)
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}

	if events[0].Hostname != "myhost" {
		t.Fatalf("expected hostname myhost, got %s", events[0].Hostname)
	}

	if events[0].DataType != "syslog:line" {
		t.Fatalf("expected data_type syslog:line, got %s", events[0].DataType)
	}

	if events[0].Extra["reporter"] != "sshd" {
		t.Fatalf("expected reporter sshd, got %v", events[0].Extra["reporter"])
	}
}

// TestParseRFC3339 verifies parsing of ISO 8601 / RFC 3339 timestamped syslog lines.
func TestParseRFC3339(t *testing.T) {
	t.Parallel()

	input := `2024-06-15T10:30:00Z myhost app[999]: something happened
`
	p := &Parser{}

	var events []*event.Event

	err := p.Parse(context.Background(), "test.log", strings.NewReader(input), func(e *event.Event) {
		events = append(events, e)
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].Timestamp.Year() != 2024 {
		t.Fatalf("expected year 2024, got %d", events[0].Timestamp.Year())
	}
}

// TestCanParse verifies file path and header-based detection of syslog files.
func TestCanParse(t *testing.T) {
	t.Parallel()

	p := &Parser{}

	if !p.CanParse("/var/log/syslog", nil) {
		t.Fatal("should match syslog path")
	}

	if !p.CanParse("/var/log/auth.log", nil) {
		t.Fatal("should match auth.log path")
	}

	if p.CanParse("/var/log/random.txt", []byte("not a syslog line\n")) {
		t.Fatal("should not match random file")
	}

	header := []byte("Jan  1 00:00:00 host process[1]: msg\n")
	if !p.CanParse("/some/file", header) {
		t.Fatal("should match by header content")
	}
}
