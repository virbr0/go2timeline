// Package macos_login_items implements the macos_login_items format parser.
package macos_login_items

import (
	"context"
	"io"
	"strings"
	"time"

	plutil "github.com/go2timeline/go2timeline/parsers/plist"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses macos_login_items format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_login_items" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Login Items plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "loginwindow.plist") || strings.Contains(lower, "loginitems")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	items, ok := data["SessionItems"].(map[string]any)
	if !ok {
		return nil
	}

	customListItems, ok := items["CustomListItems"].([]any)
	if !ok {
		return nil
	}

	for _, item := range customListItems {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m, ok := item.(map[string]any)
		if !ok {
			continue
		}

		name, _ := m["Name"].(string)
		isHidden, _ := m["Hide"].(bool)

		extra := map[string]any{
			"name":      name,
			"is_hidden": isHidden,
		}

		// Login item plists may not have timestamps, use file mod time as fallback
		ts := time.Time{}
		if added, ok := m["DateAdded"].(time.Time); ok {
			ts = added
		}

		if ts.IsZero() {
			continue
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Date Added",
			DataType:      "macos:login_items:entry",
			Source:        "PLIST",
			SourceLong:    "macOS Login Items",
			Message:       "Login item: " + name,
			Filename:      path,
			Extra:         extra,
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
