// Package apple_account implements the apple_account format parser.
package apple_account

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

// Parser parses apple_account format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "apple_account" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apple account plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)

	return (strings.Contains(lower, "apple_id") || strings.Contains(lower, "accounts")) &&
		strings.HasSuffix(lower, ".plist")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	accounts, ok := data["Accounts"].([]any)
	if !ok {
		// Try top-level as a single account
		emitAccount(data, path, emit)
		return nil
	}

	for _, acct := range accounts {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if m, ok := acct.(map[string]any); ok {
			emitAccount(m, path, emit)
		}
	}

	return nil
}

func emitAccount(m map[string]any, path string, emit func(*event.Event)) {
	desc, _ := m["AccountDescription"].(string)

	extra := map[string]any{
		"account_description": desc,
	}
	if id, ok := m["AccountIdentifier"].(string); ok {
		extra["account_identifier"] = id
	}

	if created, ok := m["CreationDate"].(time.Time); ok {
		emit(&event.Event{
			Timestamp:     created,
			TimestampDesc: "Creation Time",
			DataType:      "macos:apple_account:entry",
			Source:        "PLIST",
			SourceLong:    "Apple Account",
			Message:       "Apple account created: " + desc,
			Filename:      path,
			Extra:         extra,
		})
	}

	if lastConn, ok := m["LastSuccessfulConnect"].(time.Time); ok {
		emit(&event.Event{
			Timestamp:     lastConn,
			TimestampDesc: "Last Successful Connect Time",
			DataType:      "macos:apple_account:entry",
			Source:        "PLIST",
			SourceLong:    "Apple Account",
			Message:       "Apple account last connected: " + desc,
			Filename:      path,
			Extra:         extra,
		})
	}
}

var _ parser.FileEntryParser = (*Parser)(nil)
