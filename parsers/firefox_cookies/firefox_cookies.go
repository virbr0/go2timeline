// Package firefox_cookies implements the firefox_cookies format parser.
package firefox_cookies

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"path/filepath"

	"github.com/go2timeline/go2timeline/parsers/sqliteutil"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses firefox_cookies format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "firefox_cookies" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Mozilla Firefox cookies" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return filepath.Base(path) == "cookies.sqlite" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open firefox cookies db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "moz_cookies") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT host, name, value, creationTime, lastAccessed, expiry
		FROM moz_cookies ORDER BY creationTime ASC`)
	if err != nil {
		return fmt.Errorf("query firefox cookies: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			host         sql.NullString
			name         sql.NullString
			value        sql.NullString
			creationTime sql.NullInt64
			lastAccessed sql.NullInt64
			expiry       sql.NullInt64
		)
		if err := rows.Scan(&host, &name, &value, &creationTime, &lastAccessed, &expiry); err != nil {
			continue
		}

		extra := map[string]any{
			"host":  host.String,
			"name":  name.String,
			"value": value.String,
		}
		msg := fmt.Sprintf("%s: %s=%s", host.String, name.String, value.String)

		if creationTime.Valid && creationTime.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.PRTimeToTime(creationTime.Int64),
				TimestampDesc: "Creation Time",
				DataType:      "firefox:cookie:entry",
				Source:        "WEBHIST",
				SourceLong:    "Firefox Cookies",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}

		if lastAccessed.Valid && lastAccessed.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.PRTimeToTime(lastAccessed.Int64),
				TimestampDesc: "Access Time",
				DataType:      "firefox:cookie:entry",
				Source:        "WEBHIST",
				SourceLong:    "Firefox Cookies",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
