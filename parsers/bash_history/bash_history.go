// Package bash_history implements the bash_history format parser.
package bash_history

import (
	"bufio"
	"context"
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

// Parser parses bash_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "bash_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Bash shell history parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, ".bash_history") || strings.Contains(lower, "bash_history")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	lineNum := 0

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		lineNum++
		emit(&event.Event{
			Timestamp:     time.Time{},
			TimestampDesc: "Content Modification Time",
			DataType:      "shell:bash:history",
			Source:        "LOG",
			SourceLong:    "Bash History",
			Message:       line,
			Filename:      path,
			Extra: map[string]any{
				"line_number": lineNum,
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
