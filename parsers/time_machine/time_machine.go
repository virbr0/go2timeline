// Package time_machine implements the time_machine format parser.
package time_machine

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

// Parser parses time_machine format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "time_machine" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Time Machine plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "timemachine") || strings.Contains(lower, "com.apple.timemachine.plist")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	destinations, ok := data["Destinations"].([]any)
	if !ok {
		return nil
	}

	for i, dest := range destinations {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		d, ok := dest.(map[string]any)
		if !ok {
			continue
		}

		destID, _ := d["DestinationID"].(string)

		snapshots, ok := d["SnapshotDates"].([]any)
		if !ok {
			continue
		}

		for j, snap := range snapshots {
			ts, ok := snap.(time.Time)
			if !ok {
				continue
			}

			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Backup Time",
				DataType:      "macos:time_machine:entry",
				Source:        "PLIST",
				SourceLong:    "macOS Time Machine",
				Message:       fmt.Sprintf("Time Machine backup snapshot %d to destination %s", j+1, destID),
				Filename:      path,
				Extra: map[string]any{
					"destination_id":    destID,
					"destination_index": i,
					"snapshot_index":    j,
				},
			})
		}
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
