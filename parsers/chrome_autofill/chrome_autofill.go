// Package chrome_autofill implements the chrome_autofill format parser.
package chrome_autofill

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/go2timeline/go2timeline/parsers/sqliteutil"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses chrome_autofill format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "chrome_autofill" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Google Chrome/Chromium autofill data" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := filepath.Base(path)
	if base == "Web Data" && sqliteutil.IsSQLite(header) {
		return true
	}

	lower := strings.ToLower(path)

	return (strings.Contains(lower, "/chrome/") || strings.Contains(lower, "/chromium/")) &&
		base == "Web Data"
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open chrome autofill db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "autofill") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT name, value, count, date_created, date_last_used
		FROM autofill ORDER BY date_created ASC`)
	if err != nil {
		return fmt.Errorf("query chrome autofill: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			name         sql.NullString
			value        sql.NullString
			count        sql.NullInt64
			dateCreated  sql.NullInt64
			dateLastUsed sql.NullInt64
		)
		if err := rows.Scan(&name, &value, &count, &dateCreated, &dateLastUsed); err != nil {
			continue
		}

		extra := map[string]any{
			"field_name": name.String,
			"value":      value.String,
			"count":      count.Int64,
		}
		msg := fmt.Sprintf("Autofill %s=%s (used %d times)", name.String, value.String, count.Int64)

		if dateCreated.Valid && dateCreated.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.WebKitToTime(dateCreated.Int64),
				TimestampDesc: "Creation Time",
				DataType:      "chrome:autofill:entry",
				Source:        "WEBHIST",
				SourceLong:    "Chrome Autofill",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}

		if dateLastUsed.Valid && dateLastUsed.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.WebKitToTime(dateLastUsed.Int64),
				TimestampDesc: "Last Used Time",
				DataType:      "chrome:autofill:entry",
				Source:        "WEBHIST",
				SourceLong:    "Chrome Autofill",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
