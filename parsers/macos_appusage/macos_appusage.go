// Package macos_appusage implements the macos_appusage format parser.
package macos_appusage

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

// Parser parses macos_appusage format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_appusage" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS application usage database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(filepath.Base(path))

	return strings.Contains(lower, "application_usage") && strings.HasSuffix(lower, ".sqlite") &&
		sqliteutil.IsSQLite(header)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	db, err := sqliteutil.OpenFromPath(path)
	if err != nil {
		return fmt.Errorf("open appusage db: %w", err)
	}
	defer func() { _ = db.Close() }()

	if !sqliteutil.TableExists(db, "app_usage") {
		return nil
	}

	rows, err := db.QueryContext(ctx, `
		SELECT app_path, app_name, launch_count, last_launch_time
		FROM app_usage
		WHERE last_launch_time IS NOT NULL AND last_launch_time > 0
		ORDER BY last_launch_time ASC`)
	if err != nil {
		return fmt.Errorf("query appusage: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var (
			appPath    sql.NullString
			appName    sql.NullString
			launchCnt  sql.NullInt64
			lastLaunch sql.NullFloat64
		)
		if err := rows.Scan(&appPath, &appName, &launchCnt, &lastLaunch); err != nil {
			continue
		}

		emit(&event.Event{
			Timestamp:     sqliteutil.MacAbsoluteToTime(lastLaunch.Float64),
			TimestampDesc: "Last Launched Time",
			DataType:      "macos:appusage:entry",
			Source:        "LOG",
			SourceLong:    "macOS App Usage",
			Message:       fmt.Sprintf("%s launched %d times", appName.String, launchCnt.Int64),
			Filename:      path,
			Extra: map[string]any{
				"app_name":     appName.String,
				"app_path":     appPath.String,
				"launch_count": launchCnt.Int64,
			},
		})
	}

	return rows.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
