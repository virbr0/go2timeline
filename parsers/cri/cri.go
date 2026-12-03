// Package cri implements the cri format parser.
package cri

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

// CRI log format: 2024-01-15T10:30:45.123456789Z stdout F message.
var criRe = regexp.MustCompile(
	`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z)\s+(stdout|stderr)\s+([FP])\s+(.*)`,
)

// Parser parses cri format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "cri" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Container Runtime Interface (CRI) log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if !strings.HasSuffix(strings.ToLower(path), ".log") {
		return false
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	return criRe.MatchString(line)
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

		m := criRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		ts, err := time.Parse(time.RFC3339Nano, m[1])
		if err != nil {
			continue
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "container:cri:entry",
			Source:        "LOG",
			SourceLong:    "CRI Container Log",
			Message:       m[4],
			Filename:      path,
			Extra: map[string]any{
				"stream": m[2],
				"tag":    m[3],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
