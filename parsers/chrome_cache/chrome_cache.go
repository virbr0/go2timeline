// Package chrome_cache implements the chrome_cache format parser.
package chrome_cache

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/virbr0/go2timeline/parsers/sqliteutil"
	"github.com/virbr0/go2timeline/pkg/event"
	"github.com/virbr0/go2timeline/pkg/parser"
	"github.com/virbr0/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

const indexMagic = 0xC103CAC3

type indexHeader struct {
	Magic        uint32
	Version      uint32
	NumEntries   int32
	NumBytes     int32
	LastFile     int32
	ThisID       int32
	StatsAddress uint32
	TableLen     int32
	CrashCount   int32
	Experiment   int32
	CreateTime   int64
	_            [52]byte
}

// Parser parses chrome_cache format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "chrome_cache" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Chrome/Chromium disk cache index parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if filepath.Base(path) != "index" {
		return false
	}

	if len(header) >= 4 {
		magic := binary.LittleEndian.Uint32(header[:4])
		return magic == indexMagic
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var hdr indexHeader
	if err := binary.Read(r, binary.LittleEndian, &hdr); err != nil {
		return fmt.Errorf("read index header: %w", err)
	}

	if hdr.Magic != indexMagic {
		return fmt.Errorf("invalid cache index magic: %x", hdr.Magic)
	}

	ts := sqliteutil.WebKitToTime(hdr.CreateTime)
	if ts.IsZero() {
		ts = time.Now()
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Creation Time",
		DataType:      "chrome:cache:entry",
		Source:        "Chrome",
		SourceLong:    "Chrome Cache Index",
		Message:       fmt.Sprintf("Chrome cache: %d entries, %d bytes", hdr.NumEntries, hdr.NumBytes),
		Filename:      path,
		Extra: map[string]any{
			"version":     hdr.Version,
			"num_entries": hdr.NumEntries,
			"num_bytes":   hdr.NumBytes,
			"last_file":   hdr.LastFile,
		},
	})

	// Full entry parsing requires reading data_0 through data_3 files
	// and resolving cache addresses to file offsets.

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
