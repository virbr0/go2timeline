// Package apache_error implements the apache_error format parser.
package apache_error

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

// Apache 2.4 error format:
// [Day Mon DD HH:MM:SS.usec YYYY] [module:level] [pid N] [client IP:port] message.
var errorRe = regexp.MustCompile(
	`^\[([^\]]+)\]\s+\[([^\]]*)\]\s+\[pid\s+(\d+)[^\]]*\]\s*(?:\[client\s+([^\]]+)\])?\s*(.*)`,
)

// Apache 2.2 error format:
// [Day Mon DD HH:MM:SS YYYY] [level] [client IP] message.
var error22Re = regexp.MustCompile(
	`^\[(\w+ \w+ \d+ [\d:.]+ \d{4})\]\s+\[(\w+)\]\s*(?:\[client\s+([^\]]+)\])?\s*(.*)`,
)

// Parser parses apache_error format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "apache_error" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apache error log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "error.log") || strings.Contains(lower, "error_log") {
		line := string(header)
		if idx := strings.IndexByte(line, '\n'); idx > 0 {
			line = line[:idx]
		}

		return strings.HasPrefix(line, "[")
	}

	return false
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

		if m := errorRe.FindStringSubmatch(line); m != nil {
			ts := parseApacheTime(m[1])
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "apache:error:entry",
				Source:        "LOG",
				SourceLong:    "Apache Error Log",
				Message:       m[5],
				Filename:      path,
				Extra: map[string]any{
					"module_level": m[2],
					"pid":          m[3],
					"client":       m[4],
				},
			})

			continue
		}

		if m := error22Re.FindStringSubmatch(line); m != nil {
			ts := parseApacheTime(m[1])
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "apache:error:entry",
				Source:        "LOG",
				SourceLong:    "Apache Error Log",
				Message:       m[4],
				Filename:      path,
				Extra: map[string]any{
					"level":  m[2],
					"client": m[3],
				},
			})
		}
	}

	return scanner.Err()
}

func parseApacheTime(s string) time.Time {
	for _, layout := range []string{
		"Mon Jan 02 15:04:05.000000 2006",
		"Mon Jan 02 15:04:05 2006",
		"Mon Jan  2 15:04:05.000000 2006",
		"Mon Jan  2 15:04:05 2006",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

var _ parser.FileEntryParser = (*Parser)(nil)
