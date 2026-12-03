// Package firefox_history implements the firefox_history format parser.
package firefox_history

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

// Parser parses firefox_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "firefox_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Mozilla Firefox browsing history" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return filepath.Base(path) == "places.sqlite" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open firefox history db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "moz_places") || !sqliteutil.TableExists(db, "moz_historyvisits") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT p.url, p.title, p.visit_count, v.visit_date, v.visit_type
		FROM moz_historyvisits v JOIN moz_places p ON v.place_id = p.id
		ORDER BY v.visit_date ASC`)
	if err != nil {
		return fmt.Errorf("query firefox history: %w", err)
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
			visitDate  sql.NullInt64
			visitType  sql.NullInt64
		)
		if err := rows.Scan(&url, &title, &visitCount, &visitDate, &visitType); err != nil {
			continue
		}

		if !visitDate.Valid || visitDate.Int64 <= 0 {
			continue
		}

		ts := sqliteutil.PRTimeToTime(visitDate.Int64)

		msg := url.String
		if title.Valid && title.String != "" {
			msg = title.String + " (" + url.String + ")"
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Last Visited Time",
			DataType:      "firefox:places:page_visited",
			Source:        "WEBHIST",
			SourceLong:    "Firefox History",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"url":         url.String,
				"title":       title.String,
				"visit_count": visitCount.Int64,
				"visit_type":  visitType.Int64,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
