// Package macos_notes implements the macos_notes format parser.
package macos_notes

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

// Parser parses macos_notes format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_notes" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apple Notes database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return strings.ToLower(filepath.Base(path)) == "notestore.sqlite" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open notes db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "ZICCLOUDSYNCINGOBJECT") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT ZTITLE1, ZSNIPPET, ZCREATIONDATE, ZMODIFICATIONDATE
		FROM ZICCLOUDSYNCINGOBJECT
		WHERE ZCREATIONDATE IS NOT NULL
		ORDER BY ZCREATIONDATE ASC`)
	if err != nil {
		return fmt.Errorf("query notes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			title    sql.NullString
			snippet  sql.NullString
			created  sql.NullFloat64
			modified sql.NullFloat64
		)
		if err := rows.Scan(&title, &snippet, &created, &modified); err != nil {
			continue
		}

		msg := title.String
		if snippet.Valid && snippet.String != "" {
			msg = title.String + ": " + snippet.String
		}

		extra := map[string]any{
			"title":   title.String,
			"snippet": snippet.String,
		}

		if created.Valid && created.Float64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.MacAbsoluteToTime(created.Float64),
				TimestampDesc: "Creation Time",
				DataType:      "macos:notes:entry",
				Source:        "LOG",
				SourceLong:    "Apple Notes",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}

		if modified.Valid && modified.Float64 > 0 {
			emit(&event.Event{
				Timestamp:     sqliteutil.MacAbsoluteToTime(modified.Float64),
				TimestampDesc: "Modification Time",
				DataType:      "macos:notes:entry",
				Source:        "LOG",
				SourceLong:    "Apple Notes",
				Message:       msg,
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
