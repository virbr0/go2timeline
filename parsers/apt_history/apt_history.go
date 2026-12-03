// Package apt_history implements the apt_history format parser.
package apt_history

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

// Parser parses apt_history format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "apt_history" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "APT package manager history parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "apt") && strings.Contains(lower, "history.log") {
		return true
	}

	return strings.HasPrefix(string(header), "Start-Date:")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	var startTime time.Time

	stanza := make(map[string]string)

	flush := func() {
		if startTime.IsZero() {
			return
		}

		action := ""

		for _, key := range []string{"Install", "Upgrade", "Remove", "Purge"} {
			if v, ok := stanza[key]; ok {
				action = key + ": " + v
				break
			}
		}

		if action == "" {
			action = stanza["Commandline"]
		}

		emit(&event.Event{
			Timestamp:     startTime,
			TimestampDesc: "Content Modification Time",
			DataType:      "linux:apt:history",
			Source:        "LOG",
			SourceLong:    "APT History",
			Message:       action,
			Filename:      path,
			Extra: map[string]any{
				"commandline":  stanza["Commandline"],
				"install":      stanza["Install"],
				"upgrade":      stanza["Upgrade"],
				"remove":       stanza["Remove"],
				"purge":        stanza["Purge"],
				"requested_by": stanza["Requested-By"],
			},
		})
		startTime = time.Time{}
		stanza = make(map[string]string)
	}

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()

		if line == "" {
			flush()
			continue
		}

		if after, ok := strings.CutPrefix(line, "Start-Date: "); ok {
			val := after

			val = strings.TrimSpace(val)
			if t, err := time.Parse("2006-01-02  15:04:05", val); err == nil {
				startTime = t
			}

			continue
		}

		if idx := strings.Index(line, ": "); idx > 0 {
			key := line[:idx]
			value := strings.TrimSpace(line[idx+2:])
			stanza[key] = value
		}
	}

	flush()

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
