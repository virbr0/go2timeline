// Package snort implements the snort format parser.
package snort

import (
	"bufio"
	"context"
	"fmt"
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

// Snort fast alert format:
// MM/DD-HH:MM:SS.usec  [**] [gid:sid:rev] message [**] [Classification: class] [Priority: N] {PROTO} SRC:PORT -> DST:PORT.
var snortRe = regexp.MustCompile(
	`^(\d{2}/\d{2})-(\d{2}:\d{2}:\d{2}\.\d+)\s+\[\*\*\]\s+\[(\d+:\d+:\d+)\]\s+(.*?)\s+\[\*\*\]\s*(?:\[Classification:\s*([^\]]*)\])?\s*(?:\[Priority:\s*(\d+)\])?\s*\{(\w+)\}\s+(\S+)\s+->\s+(\S+)`,
)

// Parser parses snort format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "snort" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Snort IDS fast alert log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "snort") || strings.Contains(lower, "alert") {
		line := string(header)
		if idx := strings.IndexByte(line, '\n'); idx > 0 {
			line = line[:idx]
		}

		return strings.Contains(line, "[**]")
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	year := time.Now().Year()

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		m := snortRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		tsStr := fmt.Sprintf("%d/%s-%s", year, m[1], m[2])

		ts, err := time.Parse("2006/01/02-15:04:05.000000", tsStr)
		if err != nil {
			ts, _ = time.Parse("2006/01/02-15:04:05.0", tsStr)
		}

		priority, _ := strconv.Atoi(m[6])

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "ids:snort:alert",
			Source:        "LOG",
			SourceLong:    "Snort Alert",
			Message:       m[4],
			Filename:      path,
			Extra: map[string]any{
				"signature_id":   m[3],
				"classification": m[5],
				"priority":       priority,
				"protocol":       m[7],
				"source":         m[8],
				"destination":    m[9],
			},
		})
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
