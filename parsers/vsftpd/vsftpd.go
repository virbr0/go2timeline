// Package vsftpd implements the vsftpd format parser.
package vsftpd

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

// vsftpd format: Day Mon DD HH:MM:SS YYYY [pid N] [user] STATUS message.
var vsftpdRe = regexp.MustCompile(
	`^(\w+ \w+ \s?\d+ [\d:]+ \d{4})\s+\[pid\s+(\d+)\]\s*(?:\[([^\]]*)\])?\s*(.*)`,
)

// Parser parses vsftpd format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "vsftpd" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "vsftpd FTP server log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return strings.Contains(strings.ToLower(path), "vsftpd")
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

		m := vsftpdRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		ts := parseVsftpdTime(m[1])

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "vsftpd:log:entry",
			Source:        "LOG",
			SourceLong:    "vsftpd Log",
			Message:       m[4],
			Username:      m[3],
			Filename:      path,
			Extra: map[string]any{
				"pid": m[2],
			},
		})
	}

	return scanner.Err()
}

func parseVsftpdTime(s string) time.Time {
	layouts := []string{
		"Mon Jan  2 15:04:05 2006",
		"Mon Jan 2 15:04:05 2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

var _ parser.FileEntryParser = (*Parser)(nil)
