// Package syslog implements the syslog format parser.
package syslog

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

var syslogRe = regexp.MustCompile(
	`^(\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+(\S+?)(?:\[(\d+)\])?:\s+(.*)$`,
)

var rfc3339Re = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2}))\s+(\S+)\s+(\S+?)(?:\[(\d+)\])?:\s+(.*)$`,
)

// Parser parses syslog format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "syslog" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "BSD/RFC3164 and RFC5424 syslog parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	name := strings.ToLower(path)
	if strings.Contains(name, "syslog") || strings.Contains(name, "messages") ||
		strings.Contains(name, "auth.log") || strings.Contains(name, "kern.log") ||
		strings.Contains(name, "daemon.log") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	return syslogRe.MatchString(line) || rfc3339Re.MatchString(line)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	year := time.Now().Year()

	lineNum := 0

	for scanner.Scan() {
		lineNum++

		if lineNum%4096 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if len(line) < 16 {
			continue
		}

		if line[0] >= '0' && line[0] <= '9' {
			if m := rfc3339Re.FindStringSubmatch(line); m != nil {
				ts, err := time.Parse(time.RFC3339Nano, m[1])
				if err != nil {
					continue
				}

				emit(&event.Event{
					Timestamp:     ts,
					TimestampDesc: "Content Modification Time",
					DataType:      "syslog:line",
					Source:        "LOG",
					SourceLong:    "Syslog",
					Message:       m[5],
					Hostname:      m[2],
					Filename:      path,
					Extra: map[string]any{
						"reporter": m[3],
						"pid":      m[4],
					},
				})

				continue
			}
		}

		if m := syslogRe.FindStringSubmatch(line); m != nil {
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
				DataType:      "syslog:line",
				Source:        "LOG",
				SourceLong:    "Syslog",
				Message:       m[5],
				Hostname:      m[2],
				Filename:      path,
				Extra: map[string]any{
					"reporter": m[3],
					"pid":      m[4],
				},
			})
		}
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
