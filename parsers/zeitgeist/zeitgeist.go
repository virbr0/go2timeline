// Package zeitgeist implements the zeitgeist format parser.
package zeitgeist

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/go2timeline/go2timeline/parsers/sqliteutil"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses zeitgeist format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "zeitgeist" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "GNOME Zeitgeist activity log" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return filepath.Base(path) == "activity.sqlite" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open zeitgeist db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "event") {
		return nil
	}

	query := `SELECT e.timestamp, e.interpretation, e.manifestation, e.actor,
		s.uri, s.text, s.mimetype
		FROM event e
		LEFT JOIN event_subjects es ON e.id = es.event_id
		LEFT JOIN subjects s ON es.subject_id = s.id
		ORDER BY e.timestamp ASC`

	if !sqliteutil.TableExists(db, "event_subjects") || !sqliteutil.TableExists(db, "subjects") {
		query = `SELECT timestamp, interpretation, manifestation, actor, '', '', ''
			FROM event ORDER BY timestamp ASC`
	}

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("query zeitgeist: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			timestamp      sql.NullInt64
			interpretation sql.NullString
			manifestation  sql.NullString
			actor          sql.NullString
			uri            sql.NullString
			text           sql.NullString
			mimetype       sql.NullString
		)
		if err := rows.Scan(&timestamp, &interpretation, &manifestation, &actor, &uri, &text, &mimetype); err != nil {
			continue
		}

		if !timestamp.Valid || timestamp.Int64 <= 0 {
			continue
		}

		ts := time.UnixMilli(timestamp.Int64)

		msg := uri.String
		if text.Valid && text.String != "" {
			msg = text.String
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "zeitgeist:activity:entry",
			Source:        "LOG",
			SourceLong:    "Zeitgeist Activity",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"interpretation": interpretation.String,
				"manifestation":  manifestation.String,
				"actor":          actor.String,
				"uri":            uri.String,
				"mimetype":       mimetype.String,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
