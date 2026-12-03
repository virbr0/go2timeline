// Package safari implements the safari format parser.
package safari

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

// Parser parses safari format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "safari_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apple Safari browsing history" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return filepath.Base(path) == "History.db" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open safari history db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "history_items") || !sqliteutil.TableExists(db, "history_visits") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT hi.url, hv.title, hi.visit_count, hv.visit_time
		FROM history_visits hv JOIN history_items hi ON hv.history_item = hi.id
		ORDER BY hv.visit_time ASC`)
	if err != nil {
		return fmt.Errorf("query safari history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			url        sql.NullString
			title      sql.NullString
			visitCount sql.NullInt64
			visitTime  sql.NullFloat64
		)
		if err := rows.Scan(&url, &title, &visitCount, &visitTime); err != nil {
			continue
		}

		if !visitTime.Valid || visitTime.Float64 <= 0 {
			continue
		}

		ts := sqliteutil.MacAbsoluteToTime(visitTime.Float64)

		msg := url.String
		if title.Valid && title.String != "" {
			msg = title.String + " (" + url.String + ")"
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Last Visited Time",
			DataType:      "safari:history:entry",
			Source:        "WEBHIST",
			SourceLong:    "Safari History",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"url":         url.String,
				"title":       title.String,
				"visit_count": visitCount.Int64,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
