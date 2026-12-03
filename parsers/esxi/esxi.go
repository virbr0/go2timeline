// Package esxi implements the esxi format parser.
package esxi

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

// ESXi log format: 2024-01-15T10:30:45.123Z component[pid]: message.
var esxiRe = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z?)\s+(\S+?)(?:\[(\d+)\])?:\s+(.*)`,
)

// Alternative ESXi syslog-like: YYYY-MM-DDTHH:MM:SSZ key: message.
var esxiAltRe = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z?)\s+(.*)`,
)

// Parser parses esxi format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "esxi" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "VMware ESXi log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)

	return strings.Contains(lower, "esxi") ||
		strings.Contains(lower, "vmkernel") ||
		strings.Contains(lower, "hostd") ||
		strings.Contains(lower, "vpxa") ||
		strings.Contains(lower, "vobd")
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

		if m := esxiRe.FindStringSubmatch(line); m != nil {
			ts := parseESXiTime(m[1])
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "vmware:esxi:log",
				Source:        "LOG",
				SourceLong:    "VMware ESXi Log",
				Message:       m[4],
				Filename:      path,
				Extra: map[string]any{
					"component": m[2],
					"pid":       m[3],
				},
			})

			continue
		}

		if m := esxiAltRe.FindStringSubmatch(line); m != nil {
			ts := parseESXiTime(m[1])
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Content Modification Time",
				DataType:      "vmware:esxi:log",
				Source:        "LOG",
				SourceLong:    "VMware ESXi Log",
				Message:       m[2],
				Filename:      path,
			})
		}
	}

	return scanner.Err()
}

func parseESXiTime(s string) time.Time {
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

var _ parser.FileEntryParser = (*Parser)(nil)
