// Package install_history implements the install_history format parser.
package install_history

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	plutil "github.com/go2timeline/go2timeline/parsers/plist"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

type installEntry struct {
	Date               time.Time `plist:"date"`
	DisplayName        string    `plist:"displayName"`
	DisplayVersion     string    `plist:"displayVersion"`
	ProcessName        string    `plist:"processName"`
	PackageIdentifiers []string  `plist:"packageIdentifiers"`
}

// Parser parses install_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "install_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS InstallHistory.plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(path, "InstallHistory.plist")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var entries []installEntry
	if err := plutil.Decode(r, &entries); err != nil {
		return err
	}

	for _, e := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if e.Date.IsZero() {
			continue
		}

		msg := fmt.Sprintf("Installed %s %s via %s", e.DisplayName, e.DisplayVersion, e.ProcessName)

		emit(&event.Event{
			Timestamp:     e.Date,
			TimestampDesc: "Installation Time",
			DataType:      "macos:install_history:entry",
			Source:        "PLIST",
			SourceLong:    "macOS Install History",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"display_name":        e.DisplayName,
				"display_version":     e.DisplayVersion,
				"process_name":        e.ProcessName,
				"package_identifiers": e.PackageIdentifiers,
			},
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
