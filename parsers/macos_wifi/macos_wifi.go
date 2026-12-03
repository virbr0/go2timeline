// Package macos_wifi implements the macos_wifi format parser.
package macos_wifi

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
	`^(\w{3}\s+\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2}\.\d+)\s+<(\S+?)\[(\d+)\]>\s+\(([^)]*)\)\s+(.*)$`,
)

// Parser parses macos_wifi format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_wifi" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Wi-Fi log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "wifi.log")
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

		ts, err := time.Parse("Mon Jan  2 15:04:05.000", m[1])
		if err != nil {
			ts, err = time.Parse("Mon Jan 2 15:04:05.000", m[1])
			if err != nil {
				continue
			}
		}

		ts = ts.AddDate(year, 0, 0)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "macos:wifi:line",
			Source:        "LOG",
			SourceLong:    "macOS Wi-Fi Log",
			Message:       m[5],
			Filename:      path,
			Extra: map[string]any{
				"process":  m[2],
				"pid":      m[3],
				"category": m[4],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
