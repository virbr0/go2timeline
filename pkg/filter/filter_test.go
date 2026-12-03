package filter

import (
	"testing"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// TestFilterNil verifies a nil filter matches everything (no filtering).
func TestFilterNil(t *testing.T) {
	t.Parallel()

	var f *Filter

	e := &event.Event{Timestamp: time.Now()}
	if !f.Match(e) {
		t.Fatal("nil filter should match everything")
	}
}

// TestFilterTimeRange verifies events outside the start/end window are excluded.
func TestFilterTimeRange(t *testing.T) {
	t.Parallel()

	start := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC)
	f := &Filter{StartTime: &start, EndTime: &end}

	tests := []struct {
		name  string
		ts    time.Time
		match bool
	}{
		{"before", time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC), false},
		{"in range", time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC), true},
		{"after", time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			e := &event.Event{Timestamp: tt.ts}
			if got := f.Match(e); got != tt.match {
				t.Fatalf("expected %v, got %v", tt.match, got)
			}
		})
	}
}

// TestFilterDataTypes verifies only events matching the allowed data types pass.
func TestFilterDataTypes(t *testing.T) {
	t.Parallel()

	f := &Filter{DataTypes: []string{"syslog:line", "fs:stat"}}

	if !f.Match(&event.Event{DataType: "syslog:line"}) {
		t.Fatal("should match syslog:line")
	}

	if f.Match(&event.Event{DataType: "linux:utmp:event"}) {
		t.Fatal("should not match linux:utmp:event")
	}
}

// TestFilterContains verifies case-insensitive substring search in message and filename.
func TestFilterContains(t *testing.T) {
	t.Parallel()

	f := &Filter{Contains: "login"}

	if !f.Match(&event.Event{Message: "User Login successful"}) {
		t.Fatal("should match message containing login")
	}

	if f.Match(&event.Event{Message: "File opened"}) {
		t.Fatal("should not match message without login")
	}

	if !f.Match(&event.Event{Filename: "/var/log/login.log"}) {
		t.Fatal("should match filename containing login")
	}
}
