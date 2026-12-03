// Package macos_appfirewall implements the macos_appfirewall format parser.
package macos_appfirewall

import (
	"bufio"
	"context"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var lineRe = regexp.MustCompile(
	`^(\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+(\S+?)\[(\d+)\]\s+<([^>]*)>:\s+(.*)$`,
)

// Parser parses macos_appfirewall format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_appfirewall" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Application Firewall log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "appfirewall")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 256*1024), 256*1024)

	year := time.Now().Year()

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m := lineRe.FindStringSubmatch(scanner.Text())
		if m == nil {
			continue
		}

		ts, err := time.Parse("Jan  2 15:04:05", m[1])
		if err != nil {
			ts, err = time.Parse("Jan 2 15:04:05", m[1])
			if err != nil {
				continue
			}
		}

		ts = ts.AddDate(year, 0, 0)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "macos:appfirewall:line",
			Source:        "LOG",
			SourceLong:    "macOS Application Firewall Log",
			Message:       m[6],
			Hostname:      m[2],
			Username:      m[5],
			Filename:      path,
			Extra: map[string]any{
				"process": m[3],
				"pid":     m[4],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
