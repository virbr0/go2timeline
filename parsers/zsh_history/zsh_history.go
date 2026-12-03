// Package zsh_history implements the zsh_history format parser.
package zsh_history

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

// Parser parses zsh_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "zsh_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Zsh shell history parser (extended format)" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, ".zsh_history") || strings.Contains(lower, "zsh_history")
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

		ts, command := parseZshLine(line)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "shell:zsh:history",
			Source:        "LOG",
			SourceLong:    "Zsh History",
			Message:       command,
			Filename:      path,
			Extra: map[string]any{
				"line_number": lineNum,
			},
		})
	}

	return scanner.Err()
}

func parseZshLine(line string) (time.Time, string) {
	if !strings.HasPrefix(line, ": ") {
		return time.Time{}, line
	}

	rest := line[2:]

	idx := strings.Index(rest, ":")
	if idx <= 0 {
		return time.Time{}, line
	}

	epoch, err := strconv.ParseInt(rest[:idx], 10, 64)
	if err != nil {
		return time.Time{}, line
	}

	ts := time.Unix(epoch, 0).UTC()
	after := rest[idx+1:]

	if _, cmd, ok := strings.Cut(after, ";"); ok {
		return ts, cmd
	}

	return ts, after
}

var _ parser.FileEntryParser = (*Parser)(nil)
