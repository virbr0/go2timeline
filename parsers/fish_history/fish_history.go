// Package fish_history implements the fish_history format parser.
package fish_history

import (
	"bufio"
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses fish_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "fish_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Fish shell history parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "fish_history")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var (
		currentCmd  string
		currentWhen time.Time
	)

	flush := func() {
		if currentCmd != "" {
			emit(&event.Event{
				Timestamp:     currentWhen,
				TimestampDesc: "Content Modification Time",
				DataType:      "shell:fish:history",
				Source:        "LOG",
				SourceLong:    "Fish History",
				Message:       currentCmd,
				Filename:      path,
			})
			currentCmd = ""
			currentWhen = time.Time{}
		}
	}

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()

		if strings.HasPrefix(line, "- cmd: ") {
			flush()

			currentCmd = strings.TrimPrefix(line, "- cmd: ")
		} else if after, ok := strings.CutPrefix(line, "  when: "); ok {
			val := strings.TrimSpace(after)
			if epoch, err := strconv.ParseInt(val, 10, 64); err == nil {
				currentWhen = time.Unix(epoch, 0).UTC()
			}
		}
	}

	flush()

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
