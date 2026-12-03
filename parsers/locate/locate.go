// Package locate implements the locate format parser.
package locate

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var mlocateMagic = []byte("\x00mlocate")

const (
	mlocateHeaderSize = 16
	entryTypeFile     = 0
	entryTypeDir      = 1
	entryTypeEndOfDir = 2
)

// Parser parses locate format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "locate" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "mlocate/plocate database parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "mlocate.db") || strings.Contains(lower, "plocate.db") {
		return true
	}

	if len(header) >= 8 && bytes.Equal(header[:8], mlocateMagic) {
		return true
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read locate db: %w", err)
	}

	if len(data) < 16 {
		return errors.New("file too small for mlocate header")
	}

	if !bytes.Equal(data[:8], mlocateMagic) {
		return errors.New("not a mlocate database")
	}

	configSize := binary.BigEndian.Uint32(data[8:12])

	fileInfo, statErr := os.Stat(path)

	dbTime := time.Time{}
	if statErr == nil {
		dbTime = fileInfo.ModTime()
	}

	offset := 12 + int(configSize)

	rootPath := ""

	if offset < len(data) {
		end := bytes.IndexByte(data[offset:], 0)
		if end >= 0 {
			rootPath = string(data[offset : offset+end])
		}
	}

	dirCount, fileCount, countErr := countEntries(ctx, data, offset)
	if countErr != nil {
		return countErr
	}

	emit(&event.Event{
		Timestamp:     dbTime,
		TimestampDesc: "Modification Time",
		DataType:      "linux:locate:entry",
		Source:        "LOG",
		SourceLong:    "Locate Database",
		Message:       fmt.Sprintf("mlocate database: %d directories, %d files indexed, root: %s", dirCount, fileCount, rootPath),
		Filename:      path,
		Extra: map[string]any{
			"root_path":  rootPath,
			"dir_count":  dirCount,
			"file_count": fileCount,
		},
	})

	return nil
}

func countEntries(ctx context.Context, data []byte, offset int) (dirs, files int, _ error) {
	pos := offset
	for pos < len(data) {
		if ctx.Err() != nil {
			return 0, 0, ctx.Err()
		}

		secBytes := data[pos:]
		if len(secBytes) < 16 {
			break
		}

		pos += 16

		nameEnd := bytes.IndexByte(data[pos:], 0)
		if nameEnd < 0 {
			break
		}

		pos += nameEnd + 1
		dirs++

		for pos < len(data) {
			entryType := data[pos]
			pos++

			if entryType == entryTypeEndOfDir {
				break
			}

			entryEnd := bytes.IndexByte(data[pos:], 0)
			if entryEnd < 0 {
				break
			}

			pos += entryEnd + 1
			files++
		}
	}

	return dirs, files, nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
