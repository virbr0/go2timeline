// Package formatter provides event formatting for display.
package formatter

import (
	"strings"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Formatter converts an event to a display string.
type Formatter interface {
	Format(e *event.Event) string
}

// Default is the standard event formatter.
type Default struct{}

// Format returns a semicolon-separated summary of the event.
func (d *Default) Format(e *event.Event) string {
	parts := []string{}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}

	if e.Filename != "" {
		parts = append(parts, "File: "+e.Filename)
	}

	if e.Username != "" {
		parts = append(parts, "User: "+e.Username)
	}

	return strings.Join(parts, "; ")
}
