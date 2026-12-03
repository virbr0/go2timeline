// Package postgresql implements the postgresql format parser.
package postgresql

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

// PostgreSQL log format:
// 2024-01-15 10:30:45.123 UTC [1234] user@db LOG:  message.
var pgRe = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}(?:\.\d+)?)\s+(\S+)\s+\[(\d+)\]\s+(?:(\S+)\s+)?(\w+):\s+(.*)`,
)

// Simpler format: timestamp [PID] LEVEL: message.
var pgSimpleRe = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}(?:\.\d+)?)\s+\[(\d+)\]\s+(\w+):\s+(.*)`,
)

// Parser parses postgresql format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "postgresql" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "PostgreSQL log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if (strings.Contains(lower, "postgresql") || strings.Contains(lower, "postgres")) &&
		strings.HasSuffix(lower, ".log") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	return pgRe.MatchString(line) || pgSimpleRe.MatchString(line)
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

		if m := pgRe.FindStringSubmatch(line); m != nil {
			ts := parsePGTime(m[1], m[2])
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "postgresql:log:entry",
				Source:        "LOG",
				SourceLong:    "PostgreSQL Log",
				Message:       m[6],
				Filename:      path,
				Extra: map[string]any{
					"timezone":  m[2],
					"pid":       m[3],
					"user_db":   m[4],
					"log_level": m[5],
				},
			})

			continue
		}

		if m := pgSimpleRe.FindStringSubmatch(line); m != nil {
			ts := parsePGTime(m[1], "")
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "postgresql:log:entry",
				Source:        "LOG",
				SourceLong:    "PostgreSQL Log",
				Message:       m[4],
				Filename:      path,
				Extra: map[string]any{
					"pid":       m[2],
					"log_level": m[3],
				},
			})
		}
	}

	return scanner.Err()
}

func parsePGTime(ts, _ string) time.Time {
	layouts := []string{
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, ts); err == nil {
			return t
		}
	}

	return time.Time{}
}

var _ parser.FileEntryParser = (*Parser)(nil)
