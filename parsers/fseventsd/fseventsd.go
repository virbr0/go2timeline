// Package fseventsd implements the fseventsd format parser.
package fseventsd

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var (
	magic1SLD = []byte("1SLD")
	magic2SLD = []byte("2SLD")
)

const (
	flagCreated        = 0x00000100
	flagRemoved        = 0x00000200
	flagInodeMetaMod   = 0x00000400
	flagRenamed        = 0x00000800
	flagModified       = 0x00001000
	flagExchange       = 0x00002000
	flagFinderInfoMod  = 0x00004000
	flagOwnerChanged   = 0x00008000
	flagXattrModified  = 0x00010000
	flagIsFile         = 0x00100000
	flagIsDir          = 0x00200000
	flagIsSymlink      = 0x00400000
	flagIsHardlink     = 0x00800000
	flagIsLastHardlink = 0x01000000
	flagMount          = 0x00000020
	flagUnmount        = 0x00000080
)

// Parser parses fseventsd format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "fseventsd" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS FSEvents (.fseventsd) parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	dir := filepath.Dir(path)
	if strings.HasSuffix(dir, ".fseventsd") || strings.Contains(dir, ".fseventsd/") {
		return true
	}

	if len(header) >= 4 {
		return bytes.Equal(header[:4], magic1SLD) || bytes.Equal(header[:4], magic2SLD)
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read fseventsd: %w", err)
	}

	decompressed, err := tryDecompress(data)
	if err == nil && len(decompressed) > 0 {
		data = decompressed
	}

	if len(data) < 4 {
		return errors.New("file too small")
	}

	var version int

	switch {
	case bytes.Equal(data[:4], magic1SLD):
		version = 1
	case bytes.Equal(data[:4], magic2SLD):
		version = 2
	default:
		return errors.New("not an FSEvents file")
	}

	buf := bytes.NewReader(data)

	var headerPad [8]byte

	_, _ = buf.Read(headerPad[:])

	return p.parseRecords(ctx, buf, version, path, emit)
}

func (p *Parser) parseRecords(ctx context.Context, buf *bytes.Reader, version int, path string, emit func(*event.Event)) error {
	for buf.Len() > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		fsPath, readErr := readNullTerminated(buf)
		if readErr != nil || fsPath == "" {
			break
		}

		var eventID uint64
		if err := binary.Read(buf, binary.LittleEndian, &eventID); err != nil {
			break
		}

		var flags uint32
		if err := binary.Read(buf, binary.LittleEndian, &flags); err != nil {
			break
		}

		extra := map[string]any{
			"event_id": eventID,
			"flags":    flags,
			"version":  version,
		}

		if version == 2 {
			if !readV2Fields(buf, extra) {
				break
			}
		}

		flagDescs := describeFSFlags(flags)
		extra["flag_descriptions"] = flagDescs
		extra["item_type"] = classifyItem(flags)

		msg := fmt.Sprintf("FSEvent: %s [%s] %s", fsPath, extra["item_type"], flagDescs)

		emit(&event.Event{
			TimestampDesc: "Event Recorded",
			DataType:      "macos:fseventsd:entry",
			Source:        "FILE",
			SourceLong:    "macOS FSEvents",
			Message:       msg,
			Filename:      path,
			Display:       fsPath,
			Extra:         extra,
		})
	}

	return nil //nolint:nilerr // EOF/truncation break in binary stream — partial data is expected
}

func readV2Fields(buf *bytes.Reader, extra map[string]any) bool {
	var nodeID uint64
	if err := binary.Read(buf, binary.LittleEndian, &nodeID); err != nil {
		return false
	}

	var documentID uint64
	if err := binary.Read(buf, binary.LittleEndian, &documentID); err != nil {
		return false
	}

	extra["node_id"] = nodeID
	extra["document_id"] = documentID

	return true
}

func classifyItem(flags uint32) string {
	switch {
	case flags&flagIsFile != 0:
		return "file"
	case flags&flagIsDir != 0:
		return "directory"
	case flags&flagIsSymlink != 0:
		return "symlink"
	default:
		return "unknown"
	}
}

func tryDecompress(data []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { _ = gz.Close() }()

	return io.ReadAll(gz)
}

func readNullTerminated(buf *bytes.Reader) (string, error) {
	var result []byte

	for {
		b, err := buf.ReadByte()
		if err != nil {
			return string(result), err
		}

		if b == 0 {
			return string(result), nil
		}

		result = append(result, b)
		if len(result) > 65535 {
			return string(result), nil
		}
	}
}

func describeFSFlags(flags uint32) string {
	var parts []string

	type flagDef struct {
		mask uint32
		name string
	}

	defs := []flagDef{
		{flagCreated, "Created"},
		{flagRemoved, "Removed"},
		{flagInodeMetaMod, "InodeMetaMod"},
		{flagRenamed, "Renamed"},
		{flagModified, "Modified"},
		{flagExchange, "Exchange"},
		{flagFinderInfoMod, "FinderInfoMod"},
		{flagOwnerChanged, "OwnerChanged"},
		{flagXattrModified, "XattrModified"},
		{flagMount, "Mount"},
		{flagUnmount, "Unmount"},
	}
	for _, d := range defs {
		if flags&d.mask != 0 {
			parts = append(parts, d.name)
		}
	}

	if len(parts) == 0 {
		return "None"
	}

	return strings.Join(parts, ",")
}

var _ parser.FileEntryParser = (*Parser)(nil)
