// Package apache_access implements the apache_access format parser.
package apache_access

import (
	"bufio"
	"context"
	"io"
	"regexp"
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

// Combined Log Format:
// IP - - [DD/Mon/YYYY:HH:MM:SS +ZZZZ] "METHOD /path HTTP/1.1" STATUS SIZE "referer" "useragent".
var combinedRe = regexp.MustCompile(
	`^(\S+)\s+(\S+)\s+(\S+)\s+\[([^\]]+)\]\s+"([^"]*)"\s+(\d{3})\s+(\S+)(?:\s+"([^"]*)")?\s*(?:"([^"]*)")?`,
)

// Parser parses apache_access format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "apache_access" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apache/Nginx Combined Log Format access log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "access.log") || strings.Contains(lower, "access_log") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	return combinedRe.MatchString(line)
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

		m := combinedRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		ts, err := time.Parse("02/Jan/2006:15:04:05 -0700", m[4])
		if err != nil {
			continue
		}

		status, _ := strconv.Atoi(m[6])

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "apache:access:entry",
			Source:        "LOG",
			SourceLong:    "Apache Access Log",
			Message:       m[5],
			Filename:      path,
			Extra: map[string]any{
				"client_ip":   m[1],
				"ident":       m[2],
				"remote_user": m[3],
				"request":     m[5],
				"status":      status,
				"size":        m[7],
				"referer":     m[8],
				"user_agent":  m[9],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
