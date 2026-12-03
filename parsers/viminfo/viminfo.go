// Package viminfo implements the viminfo format parser.
package viminfo

import (
	"bufio"
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses viminfo format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "viminfo" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Vim .viminfo file parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.Contains(strings.ToLower(path), "viminfo") {
		return true
	}

	return strings.HasPrefix(string(header), "# This viminfo file")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	section := ""

	var pendingTimestamp int64

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()

		if strings.HasPrefix(line, "# ") {
			section = detectSection(line, section)

			continue
		}

		if after, ok := strings.CutPrefix(line, "\t|"); ok {
			pendingTimestamp = parseTimestampLine(after)

			continue
		}

		pendingTimestamp = p.emitEntry(line, section, path, pendingTimestamp, emit)
	}

	return scanner.Err()
}

func detectSection(line, current string) string {
	switch {
	case strings.Contains(line, "Command Line History"):
		return "cmdline"
	case strings.Contains(line, "Search String History"):
		return "search"
	case strings.Contains(line, "File marks"):
		return "filemarks"
	default:
		if !strings.HasPrefix(line, "# This viminfo") {
			return ""
		}

		return current
	}
}

func parseTimestampLine(after string) int64 {
	parts := strings.Split(after, "|")
	if len(parts) >= 1 {
		if epoch, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
			return epoch
		}
	}

	return 0
}

func (p *Parser) emitEntry(line, section, path string, pendingTimestamp int64, emit func(*event.Event)) int64 {
	if (section == "cmdline" || section == "search") && len(line) > 0 && !strings.HasPrefix(line, "\t") {
		ts, remaining := consumeTimestamp(pendingTimestamp)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "app:viminfo:entry",
			Source:        "LOG",
			SourceLong:    "Viminfo",
			Message:       line,
			Filename:      path,
			Extra:         map[string]any{"section": section},
		})

		return remaining
	}

	if section == "filemarks" && len(line) > 0 && line[0] == '\'' {
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			ts, remaining := consumeTimestamp(pendingTimestamp)

			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "app:viminfo:entry",
				Source:        "LOG",
				SourceLong:    "Viminfo",
				Message:       "File mark " + parts[0] + ": " + parts[3],
				Filename:      path,
				Extra: map[string]any{
					"section":   "filemarks",
					"mark":      parts[0],
					"mark_file": parts[3],
				},
			})

			return remaining
		}
	}

	return pendingTimestamp
}

func consumeTimestamp(pending int64) (time.Time, int64) {
	if pending > 0 {
		return time.Unix(pending, 0).UTC(), 0
	}

	return time.Time{}, 0
}

var _ parser.FileEntryParser = (*Parser)(nil)
