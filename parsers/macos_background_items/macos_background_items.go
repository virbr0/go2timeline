// Package macos_background_items implements the macos_background_items format parser.
package macos_background_items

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

// Parser parses macos_background_items format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_background_items" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Background Items plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)

	return (strings.Contains(lower, "backgrounditems") && strings.HasSuffix(lower, ".plist")) ||
		strings.HasSuffix(lower, ".btm")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	items, ok := data["backgroundItems"].([]any)
	if !ok {
		return nil
	}

	for _, item := range items {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m, ok := item.(map[string]any)
		if !ok {
			continue
		}

		name, _ := m["Name"].(string)
		bundleID, _ := m["BundleIdentifier"].(string)
		teamID, _ := m["TeamIdentifier"].(string)
		urlStr, _ := m["URL"].(string)

		extra := map[string]any{
			"name":              name,
			"bundle_identifier": bundleID,
			"team_identifier":   teamID,
			"url":               urlStr,
		}

		ts := time.Time{}
		desc := "Entry Modification Time"

		if added, ok := m["AssociatedBundleDate"].(time.Time); ok {
			ts = added
		}

		if ts.IsZero() {
			continue
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: desc,
			DataType:      "macos:background_items:entry",
			Source:        "PLIST",
			SourceLong:    "macOS Background Items",
			Message:       "Background item: " + name + " (" + bundleID + ")",
			Filename:      path,
			Extra:         extra,
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
