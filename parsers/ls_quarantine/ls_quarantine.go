// Package ls_quarantine implements the ls_quarantine format parser.
package ls_quarantine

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

// Parser parses ls_quarantine format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "ls_quarantine" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS GateKeeper quarantine events" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := strings.ToLower(filepath.Base(path))

	return (strings.Contains(base, "quarantineevents") ||
		base == "com.apple.launchservices.quarantineeventsv2") &&
		sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open quarantine db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "LSQuarantineEvent") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT LSQuarantineTimeStamp, LSQuarantineAgentBundleIdentifier,
			LSQuarantineAgentName, LSQuarantineDataURLString,
			LSQuarantineOriginURLString, LSQuarantineSenderName
		FROM LSQuarantineEvent
		WHERE LSQuarantineTimeStamp IS NOT NULL AND LSQuarantineTimeStamp > 0
		ORDER BY LSQuarantineTimeStamp ASC`)
	if err != nil {
		return fmt.Errorf("query quarantine events: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			timestamp sql.NullFloat64
			bundleID  sql.NullString
			agentName sql.NullString
			dataURL   sql.NullString
			originURL sql.NullString
			sender    sql.NullString
		)
		if err := rows.Scan(&timestamp, &bundleID, &agentName, &dataURL, &originURL, &sender); err != nil {
			continue
		}

		msg := fmt.Sprintf("Quarantine: %s from %s via %s",
			dataURL.String, originURL.String, agentName.String)

		emit(&event.Event{
			Timestamp:     sqliteutil.MacAbsoluteToTime(timestamp.Float64),
			TimestampDesc: "Creation Time",
			DataType:      "macos:quarantine:entry",
			Source:        "LOG",
			SourceLong:    "Quarantine Events",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"agent_bundle_id": bundleID.String,
				"agent_name":      agentName.String,
				"data_url":        dataURL.String,
				"origin_url":      originURL.String,
				"sender":          sender.String,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
