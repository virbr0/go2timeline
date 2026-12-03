// Package popcontest implements the popcontest format parser.
package popcontest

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

// Parser parses popcontest format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "popcontest" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Debian popularity-contest log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "popularity-contest")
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
		if line == "" || strings.HasPrefix(line, "POPULARITY") || strings.HasPrefix(line, "END-") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		atime, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			continue
		}

		ctime, _ := strconv.ParseInt(fields[1], 10, 64)
		filepath := fields[2]

		pkg := ""
		if len(fields) >= 4 {
			pkg = fields[3]
		}

		emit(&event.Event{
			Timestamp:     time.Unix(atime, 0).UTC(),
			TimestampDesc: "Access Time",
			DataType:      "linux:popularity_contest:entry",
			Source:        "LOG",
			SourceLong:    "Popularity Contest",
			Message:       pkg + ": " + filepath,
			Filename:      path,
			Extra: map[string]any{
				"atime":        atime,
				"ctime":        ctime,
				"package":      pkg,
				"package_path": filepath,
			},
		})

		if ctime > 0 {
			emit(&event.Event{
				Timestamp:     time.Unix(ctime, 0).UTC(),
				TimestampDesc: "Metadata Modification Time",
				DataType:      "linux:popularity_contest:entry",
				Source:        "LOG",
				SourceLong:    "Popularity Contest",
				Message:       pkg + ": " + filepath,
				Filename:      path,
				Extra: map[string]any{
					"atime":        atime,
					"ctime":        ctime,
					"package":      pkg,
					"package_path": filepath,
				},
			})
		}
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
