// Package docker_logs implements the docker_logs format parser.
package docker_logs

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

type logEntry struct {
	Log    string `json:"log"`
	Stream string `json:"stream"`
	Time   string `json:"time"`
}

// Parser parses docker_logs format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "docker_logs" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Docker container JSON log files" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.HasSuffix(path, "-json.log") {
		return true
	}

	if strings.Contains(path, "containers/") && len(header) > 0 && header[0] == '{' {
		line := string(header)
		if idx := strings.IndexByte(line, '\n'); idx > 0 {
			line = line[:idx]
		}

		return strings.Contains(line, `"log"`) && strings.Contains(line, `"stream"`)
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

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var entry logEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}

		ts, _ := time.Parse(time.RFC3339Nano, entry.Time)
		if ts.IsZero() {
			continue
		}

		msg := strings.TrimRight(entry.Log, "\n")

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "docker:container:log",
			Source:        "Docker",
			SourceLong:    "Docker Container Log",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"stream": entry.Stream,
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
