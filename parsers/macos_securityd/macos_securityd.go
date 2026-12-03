// Package macos_securityd implements the macos_securityd format parser.
package macos_securityd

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
	`^(\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+securityd\[(\d+)\]:\s+(.*)$`,
)

// Parser parses macos_securityd format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_securityd" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS securityd log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "security") && strings.HasSuffix(lower, ".log")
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
			DataType:      "macos:securityd:line",
			Source:        "LOG",
			SourceLong:    "macOS securityd Log",
			Message:       m[4],
			Hostname:      m[2],
			Filename:      path,
			Extra: map[string]any{
				"pid": m[3],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
