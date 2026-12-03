// Package jsonl implements the jsonl format parser.
package jsonl

import (
	"bufio"
	"context"
	"encoding/json"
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

// Parser parses jsonl format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "jsonl" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "JSON Lines log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.HasSuffix(strings.ToLower(path), ".jsonl") ||
		strings.HasSuffix(strings.ToLower(path), ".ndjson") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	line = strings.TrimSpace(line)

	return len(line) > 0 && line[0] == '{'
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			continue
		}

		ts := extractTimestamp(record)
		msg := extractMessage(record)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "json:entry",
			Source:        "LOG",
			SourceLong:    "JSON Line",
			Message:       msg,
			Filename:      path,
			Extra:         record,
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)

var timeFields = []string{
	"timestamp", "time", "datetime", "date", "@timestamp",
	"ts", "created_at", "created", "logged_at",
}

func extractTimestamp(record map[string]any) time.Time {
	for _, field := range timeFields {
		if v, ok := record[field]; ok {
			switch val := v.(type) {
			case string:
				for _, layout := range []string{
					time.RFC3339Nano,
					time.RFC3339,
					"2006-01-02T15:04:05",
					"2006-01-02 15:04:05",
					"2006-01-02 15:04:05.000",
				} {
					if t, err := time.Parse(layout, val); err == nil {
						return t
					}
				}
			case float64:
				if val > 1e12 {
					return time.UnixMilli(int64(val))
				}

				return time.Unix(int64(val), 0)
			}
		}
	}

	return time.Time{}
}

var msgFields = []string{"message", "msg", "text", "log", "body", "description"}

func extractMessage(record map[string]any) string {
	for _, field := range msgFields {
		if v, ok := record[field]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}

	b, _ := json.Marshal(record)

	return string(b)
}
