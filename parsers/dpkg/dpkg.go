// Package dpkg implements the dpkg format parser.
package dpkg

import (
	"bufio"
	"context"
	"io"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses dpkg format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "dpkg" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Debian dpkg log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "dpkg.log")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		// Format: 2024-01-15 10:30:45 action package arch version
		if len(line) < 20 {
			continue
		}

		ts, err := time.Parse("2006-01-02 15:04:05", line[:19])
		if err != nil {
			continue
		}

		rest := strings.TrimSpace(line[19:])

		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}

		action := fields[0]
		pkg := fields[1]
		arch := ""
		version := ""

		if len(fields) >= 3 {
			arch = fields[2]
		}

		if len(fields) >= 4 {
			version = fields[3]
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "linux:dpkg:line",
			Source:        "LOG",
			SourceLong:    "dpkg Log",
			Message:       rest,
			Filename:      path,
			Extra: map[string]any{
				"action":  action,
				"package": pkg,
				"arch":    arch,
				"version": version,
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
