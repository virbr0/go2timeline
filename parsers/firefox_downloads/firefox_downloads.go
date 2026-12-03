// Package firefox_downloads implements the firefox_downloads format parser.
package firefox_downloads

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

// Parser parses firefox_downloads format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "firefox_downloads" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Mozilla Firefox download records" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return filepath.Base(path) == "places.sqlite" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open firefox downloads db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if sqliteutil.TableExists(db, "moz_downloads") {
		if err := p.parseMozDownloads(ctx, db, path, emit); err != nil {
			return err
		}
	}

	if sqliteutil.TableExists(db, "moz_annos") && sqliteutil.TableExists(db, "moz_places") {
		if err := p.parseAnnotations(ctx, db, path, emit); err != nil {
			return err
		}
	}

	return nil
}

func (p *Parser) parseMozDownloads(ctx context.Context, db *sql.DB, path string, emit func(*event.Event)) error {
	rows, err := db.QueryContext(ctx, `
		SELECT name, source, startTime, endTime, currBytes, maxBytes
		FROM moz_downloads ORDER BY startTime ASC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			name      sql.NullString
			source    sql.NullString
			startTime sql.NullInt64
			endTime   sql.NullInt64
			currBytes sql.NullInt64
			maxBytes  sql.NullInt64
		)
		if err := rows.Scan(&name, &source, &startTime, &endTime, &currBytes, &maxBytes); err != nil {
			continue
		}

		extra := map[string]any{
			"filename":   name.String,
			"source_url": source.String,
			"bytes":      currBytes.Int64,
			"total":      maxBytes.Int64,
		}

		if startTime.Valid && startTime.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.PRTimeToTime(startTime.Int64),
				TimestampDesc: "Creation Time",
				DataType:      "firefox:downloads:entry",
				Source:        "WEBHIST",
				SourceLong:    "Firefox Downloads",
				Message:       fmt.Sprintf("Downloaded %s from %s", name.String, source.String),
				Filename:      path,
				Extra:         extra,
			})
		}

		if endTime.Valid && endTime.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.PRTimeToTime(endTime.Int64),
				TimestampDesc: "Completion Time",
				DataType:      "firefox:downloads:entry",
				Source:        "WEBHIST",
				SourceLong:    "Firefox Downloads",
				Message:       "Completed download " + name.String,
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return rows.Err()
}

func (p *Parser) parseAnnotations(ctx context.Context, db *sql.DB, path string, emit func(*event.Event)) error {
	rows, err := db.QueryContext(ctx, `
		SELECT p.url, a.content, a.dateAdded, a.lastModified, n.name
		FROM moz_annos a
		JOIN moz_places p ON a.place_id = p.id
		JOIN moz_anno_attributes n ON a.anno_attribute_id = n.id
		WHERE n.name LIKE '%download%'
		ORDER BY a.dateAdded ASC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			url          sql.NullString
			content      sql.NullString
			dateAdded    sql.NullInt64
			lastModified sql.NullInt64
			annoName     sql.NullString
		)
		if err := rows.Scan(&url, &content, &dateAdded, &lastModified, &annoName); err != nil {
			continue
		}

		if dateAdded.Valid && dateAdded.Int64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.PRTimeToTime(dateAdded.Int64),
				TimestampDesc: "Creation Time",
				DataType:      "firefox:downloads:entry",
				Source:        "WEBHIST",
				SourceLong:    "Firefox Downloads",
				Message:       fmt.Sprintf("Download annotation: %s %s", url.String, content.String),
				Filename:      path,
				Extra: map[string]any{
					"url":             url.String,
					"annotation":      annoName.String,
					"annotation_data": content.String,
				},
			})
		}
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
