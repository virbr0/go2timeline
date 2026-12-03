// Package macos_document_versions implements the macos_document_versions format parser.
package macos_document_versions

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

// Parser parses macos_document_versions format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_document_versions" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Document Revisions database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	return strings.Contains(strings.ToLower(filepath.Base(path)), "documentrevisions") &&
		sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open document versions db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "files") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT file_path, file_name, file_last_seen, file_storage_id
		FROM files
		WHERE file_last_seen IS NOT NULL AND file_last_seen > 0
		ORDER BY file_last_seen ASC`)
	if err != nil {
		return fmt.Errorf("query document versions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			filePath  sql.NullString
			fileName  sql.NullString
			lastSeen  sql.NullFloat64
			storageID sql.NullString
		)
		if err := rows.Scan(&filePath, &fileName, &lastSeen, &storageID); err != nil {
			continue
		}

		emit(&event.Event{
			Timestamp:     sqliteutil.MacAbsoluteToTime(lastSeen.Float64),
			TimestampDesc: "Last Seen Time",
			DataType:      "macos:document_versions:entry",
			Source:        "FILE",
			SourceLong:    "Document Revisions",
			Message:       "Document version: " + fileName.String,
			Filename:      path,
			Extra: map[string]any{
				"file_path":  filePath.String,
				"file_name":  fileName.String,
				"storage_id": storageID.String,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
