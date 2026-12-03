// Package opera implements the opera format parser.
package opera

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

// Parser parses opera format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "opera_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Opera browser browsing history" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := filepath.Base(path)
	lower := strings.ToLower(path)

	return base == "History" &&
		(strings.Contains(lower, "/opera/") || strings.Contains(lower, "opera stable") || strings.Contains(lower, "opera software")) &&
		sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open opera history db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "urls") || !sqliteutil.TableExists(db, "visits") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT u.url, u.title, u.visit_count, v.visit_time, v.transition
		FROM visits v JOIN urls u ON v.url = u.id
		ORDER BY v.visit_time ASC`)
	if err != nil {
		return fmt.Errorf("query opera history: %w", err)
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
			visitTime  sql.NullInt64
			transition sql.NullInt64
		)
		if err := rows.Scan(&url, &title, &visitCount, &visitTime, &transition); err != nil {
			continue
		}

		if !visitTime.Valid || visitTime.Int64 <= 0 {
			continue
		}

		ts := sqliteutil.WebKitToTime(visitTime.Int64)

		msg := url.String
		if title.Valid && title.String != "" {
			msg = title.String + " (" + url.String + ")"
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Last Visited Time",
			DataType:      "opera:history:page_visited",
			Source:        "WEBHIST",
			SourceLong:    "Opera History",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"url":         url.String,
				"title":       title.String,
				"visit_count": visitCount.Int64,
				"transition":  transition.Int64,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
