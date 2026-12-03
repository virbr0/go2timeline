// Package macos_tcc implements the macos_tcc format parser.
package macos_tcc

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

// Parser parses macos_tcc format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_tcc" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS TCC (Transparency, Consent, Control) database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return strings.ToLower(filepath.Base(path)) == "tcc.db" && sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open TCC db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "access") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT service, client, auth_value, auth_reason, last_modified
		FROM access
		WHERE last_modified IS NOT NULL AND last_modified > 0
		ORDER BY last_modified ASC`)
	if err != nil {
		return fmt.Errorf("query TCC: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			service      sql.NullString
			client       sql.NullString
			authValue    sql.NullInt64
			authReason   sql.NullInt64
			lastModified sql.NullFloat64
		)
		if err := rows.Scan(&service, &client, &authValue, &authReason, &lastModified); err != nil {
			continue
		}

		ts := sqliteutil.MacAbsoluteToTime(lastModified.Float64)

		allowed := "denied"
		if authValue.Valid && authValue.Int64 == 2 {
			allowed = "allowed"
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Modification Time",
			DataType:      "macos:tcc:entry",
			Source:        "LOG",
			SourceLong:    "TCC Privacy Database",
			Message:       fmt.Sprintf("%s %s access to %s", client.String, allowed, service.String),
			Filename:      path,
			Extra: map[string]any{
				"service":     service.String,
				"client":      client.String,
				"auth_value":  authValue.Int64,
				"auth_reason": authReason.Int64,
				"allowed":     allowed,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
