// Package macos_notification_center implements the macos_notification_center format parser.
package macos_notification_center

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

// Parser parses macos_notification_center format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_notification_center" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Notification Center database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := strings.ToLower(filepath.Base(path))
	lower := strings.ToLower(path)

	return strings.Contains(lower, "notification") && strings.HasSuffix(base, ".db") &&
		sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open notification center db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if sqliteutil.TableExists(db, "record") {
		return p.parseRecordTable(ctx, db, path, emit)
	}

	if sqliteutil.TableExists(db, "delivered") {
		return p.parseDeliveredTable(ctx, db, path, emit)
	}

	return nil
}

func (p *Parser) parseRecordTable(ctx context.Context, db *sql.DB, path string, emit func(*event.Event)) error {
	rows, err := db.QueryContext(ctx, `
		SELECT app_id, delivered_date, presented
		FROM record
		WHERE delivered_date IS NOT NULL AND delivered_date > 0
		ORDER BY delivered_date ASC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			appID sql.NullString
			date  sql.NullFloat64
			shown sql.NullInt64
		)
		if err := rows.Scan(&appID, &date, &shown); err != nil {
			continue
		}

		if !date.Valid || date.Float64 <= 0 {
			continue
		}

		presented := "not presented"
		if shown.Valid && shown.Int64 == 1 {
			presented = "presented"
		}

		emit(&event.Event{
			Timestamp:     sqliteutil.MacAbsoluteToTime(date.Float64),
			TimestampDesc: "Creation Time",
			DataType:      "macos:notification_center:entry",
			Source:        "LOG",
			SourceLong:    "Notification Center",
			Message:       fmt.Sprintf("Notification from %s (%s)", appID.String, presented),
			Filename:      path,
			Extra: map[string]any{
				"app_id":    appID.String,
				"presented": shown.Int64,
			},
		})
	}

	return rows.Err()
}

func (p *Parser) parseDeliveredTable(ctx context.Context, db *sql.DB, path string, emit func(*event.Event)) error {
	rows, err := db.QueryContext(ctx, `
		SELECT identifier, date_presented
		FROM delivered
		WHERE date_presented IS NOT NULL AND date_presented > 0
		ORDER BY date_presented ASC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			identifier sql.NullString
			date       sql.NullFloat64
		)
		if err := rows.Scan(&identifier, &date); err != nil {
			continue
		}

		if !date.Valid || date.Float64 <= 0 {
			continue
		}

		emit(&event.Event{
			Timestamp:     sqliteutil.MacAbsoluteToTime(date.Float64),
			TimestampDesc: "Creation Time",
			DataType:      "macos:notification_center:entry",
			Source:        "LOG",
			SourceLong:    "Notification Center",
			Message:       "Notification: " + identifier.String,
			Filename:      path,
			Extra: map[string]any{
				"identifier": identifier.String,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
