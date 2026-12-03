// Package selinux implements the selinux format parser.
package selinux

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

// type=EVENT msg=audit(1700000000.123:456): key=value key=value.
var auditRe = regexp.MustCompile(
	`^type=(\S+)\s+msg=audit\((\d+)\.(\d+):(\d+)\):\s*(.*)`,
)

// Parser parses selinux format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "selinux" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "SELinux/auditd audit log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "audit.log") || strings.Contains(lower, "audit/audit") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	return strings.Contains(line, "type=") && strings.Contains(line, "msg=audit(")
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

		m := auditRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		sec, _ := strconv.ParseInt(m[2], 10, 64)
		msec, _ := strconv.ParseInt(m[3], 10, 64)
		serial := m[4]
		ts := time.Unix(sec, msec*1000000).UTC()

		extra := map[string]any{
			"audit_type": m[1],
			"serial":     serial,
		}

		// Parse key=value pairs from the body
		body := m[5]
		parseKV(body, extra)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "selinux:audit:entry",
			Source:        "LOG",
			SourceLong:    "SELinux Audit Log",
			Message:       m[1] + ": " + body,
			Filename:      path,
			Extra:         extra,
		})
	}

	return scanner.Err()
}

func parseKV(s string, m map[string]any) {
	for part := range strings.FieldsSeq(s) {
		idx := strings.IndexByte(part, '=')
		if idx <= 0 {
			continue
		}

		key := part[:idx]
		val := strings.Trim(part[idx+1:], "\"")
		m[key] = val
	}
}

var _ parser.FileEntryParser = (*Parser)(nil)
