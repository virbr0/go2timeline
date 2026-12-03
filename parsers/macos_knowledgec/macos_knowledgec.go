// Package macos_knowledgec implements the macos_knowledgec format parser.
package macos_knowledgec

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

// Parser parses macos_knowledgec format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_knowledgec" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS KnowledgeC application usage database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := strings.ToLower(filepath.Base(path))
	return base == "knowledgec.db" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open knowledgeC db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "ZOBJECT") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT ZSTREAMNAME, ZVALUESTRING, ZSTARTDATE, ZENDDATE, ZCREATIONDATE
		FROM ZOBJECT
		WHERE ZSTARTDATE IS NOT NULL
		ORDER BY ZSTARTDATE ASC`)
	if err != nil {
		return fmt.Errorf("query knowledgeC: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			streamName   sql.NullString
			valueString  sql.NullString
			startDate    sql.NullFloat64
			endDate      sql.NullFloat64
			creationDate sql.NullFloat64
		)
		if err := rows.Scan(&streamName, &valueString, &startDate, &endDate, &creationDate); err != nil {
			continue
		}

		if !startDate.Valid || startDate.Float64 <= 0 {
			continue
		}

		ts := sqliteutil.MacAbsoluteToTime(startDate.Float64)

		msg := streamName.String
		if valueString.Valid && valueString.String != "" {
			msg = streamName.String + ": " + valueString.String
		}

		extra := map[string]any{
			"stream": streamName.String,
			"value":  valueString.String,
		}
		if endDate.Valid && endDate.Float64 > 0 {
			extra["end_time"] = sqliteutil.MacAbsoluteToTime(endDate.Float64).String()
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Start Time",
			DataType:      "macos:knowledgec:entry",
			Source:        "LOG",
			SourceLong:    "KnowledgeC",
			Message:       msg,
			Filename:      path,
			Extra:         extra,
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
