// Package chrome_cookies implements the chrome_cookies format parser.
package chrome_cookies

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

// Parser parses chrome_cookies format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "chrome_cookies" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Google Chrome/Chromium cookies" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := filepath.Base(path)
	if base == "Cookies" && sqliteutil.IsSQLite(header) {
		return true
	}

	lower := strings.ToLower(path)

	return (strings.Contains(lower, "/chrome/") || strings.Contains(lower, "/chromium/")) &&
		base == "Cookies"
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open chrome cookies db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "cookies") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT host_key, name, value, creation_utc, last_access_utc, expires_utc
		FROM cookies ORDER BY creation_utc ASC`)
	if err != nil {
		return fmt.Errorf("query chrome cookies: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			hostKey    sql.NullString
			name       sql.NullString
			value      sql.NullString
			creation   sql.NullInt64
			lastAccess sql.NullInt64
			expires    sql.NullInt64
		)
		if err := rows.Scan(&hostKey, &name, &value, &creation, &lastAccess, &expires); err != nil {
			continue
		}

		extra := map[string]any{
			"host":  hostKey.String,
			"name":  name.String,
			"value": value.String,
		}

		if creation.Valid && creation.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.WebKitToTime(creation.Int64),
				TimestampDesc: "Creation Time",
				DataType:      "chrome:cookie:entry",
				Source:        "WEBHIST",
				SourceLong:    "Chrome Cookies",
				Message:       fmt.Sprintf("%s: %s=%s", hostKey.String, name.String, value.String),
				Filename:      path,
				Extra:         extra,
			})
		}

		if lastAccess.Valid && lastAccess.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.WebKitToTime(lastAccess.Int64),
				TimestampDesc: "Access Time",
				DataType:      "chrome:cookie:entry",
				Source:        "WEBHIST",
				SourceLong:    "Chrome Cookies",
				Message:       fmt.Sprintf("%s: %s=%s", hostKey.String, name.String, value.String),
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
