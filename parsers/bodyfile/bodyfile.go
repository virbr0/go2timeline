// Package bodyfile implements the bodyfile format parser.
package bodyfile

import (
	"bufio"
	"context"
	"io"
	"maps"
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

// Parser parses bodyfile format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "bodyfile" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Sleuth Kit bodyfile (mactime) format parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.HasSuffix(strings.ToLower(path), ".body") ||
		strings.HasSuffix(strings.ToLower(path), ".bodyfile") {
		return true
	}

	line := string(header)
	if idx := strings.IndexByte(line, '\n'); idx > 0 {
		line = line[:idx]
	}

	parts := strings.Split(line, "|")

	return len(parts) >= 11
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, _ string, r io.ReadSeeker, emit func(*event.Event)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := scanner.Text()
		if line == "" || line[0] == '#' {
			continue
		}

		// Format: MD5|name|inode|mode_as_string|UID|GID|size|atime|mtime|ctime|crtime
		parts := strings.SplitN(line, "|", 12)
		if len(parts) < 11 {
			continue
		}

		name := parts[1]
		inode, _ := strconv.ParseInt(parts[2], 10, 64)
		uid := parts[4]
		size, _ := strconv.ParseInt(parts[6], 10, 64)

		base := &event.Event{
			DataType:   "fs:bodyfile",
			Source:     "FILE",
			SourceLong: "Bodyfile Entry",
			Filename:   name,
			INode:      inode,
			Username:   uid,
			Extra: map[string]any{
				"md5":       parts[0],
				"mode":      parts[3],
				"gid":       parts[5],
				"file_size": size,
			},
		}

		type tsEntry struct {
			field string
			desc  string
		}

		timestamps := []tsEntry{
			{parts[7], "Access Time"},
			{parts[8], "Modification Time"},
			{parts[9], "Metadata Modification Time"},
			{parts[10], "Creation Time"},
		}

		for _, ts := range timestamps {
			sec, err := strconv.ParseInt(ts.field, 10, 64)
			if err != nil || sec == 0 {
				continue
			}

			e := *base
			e.Timestamp = time.Unix(sec, 0).UTC()
			e.TimestampDesc = ts.desc
			e.Message = name

			extra := make(map[string]any, len(base.Extra))
			maps.Copy(extra, base.Extra)

			e.Extra = extra
			emit(&e)
		}
	}

	return scanner.Err()
}

var _ parser.FileEntryParser = (*Parser)(nil)
