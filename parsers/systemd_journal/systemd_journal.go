// Package systemd_journal implements the systemd_journal format parser.
package systemd_journal

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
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

var journalMagic = []byte("LPKSHHRH")

const (
	headerSize       = 264
	objectHeaderSize = 16

	objectTypeUnused    = 0
	objectTypeData      = 1
	objectTypeField     = 2
	objectTypeEntry     = 3
	objectTypeDataHash  = 4
	objectTypeFieldHash = 5
	objectTypeEntrySeq  = 6
	objectTypeTag       = 7
)

type journalHeader struct {
	Signature            [8]byte
	CompatibleFlags      uint32
	IncompatibleFlags    uint32
	State                uint8
	_                    [7]byte
	FileID               [16]byte
	MachineID            [16]byte
	BootID               [16]byte
	SeqnumID             [16]byte
	HeaderSize           uint64
	ArenaSize            uint64
	DataHashTableOffset  uint64
	DataHashTableSize    uint64
	FieldHashTableOffset uint64
	FieldHashTableSize   uint64
	TailObjectOffset     uint64
	NObjects             uint64
	NEntries             uint64
}

type objectHeader struct {
	Type  uint8
	Flags uint8
	_     [6]byte
	Size  uint64
}

type entryObjectHeader struct {
	Seqnum        uint64
	RealtimeUSec  uint64
	MonotonicUSec uint64
	BootID        [16]byte
	XorHash       uint64
	NItems        uint64
}

type entryItem struct {
	ObjectOffset uint64
	Hash         uint64
}

// Parser parses systemd_journal format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "systemd_journal" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Systemd journal binary log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if len(header) >= 8 && bytes.Equal(header[:8], journalMagic) {
		return true
	}

	lower := strings.ToLower(path)

	return strings.HasSuffix(lower, ".journal")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read journal: %w", err)
	}

	if len(data) < headerSize {
		return errors.New("file too small for journal header")
	}

	if !bytes.Equal(data[:8], journalMagic) {
		return errors.New("not a systemd journal file")
	}

	var hdr journalHeader
	if err := binary.Read(bytes.NewReader(data), binary.LittleEndian, &hdr); err != nil {
		return fmt.Errorf("read journal header: %w", err)
	}

	incompatCompressed := hdr.IncompatibleFlags & 0x01
	incompatCompressedLZ4 := hdr.IncompatibleFlags & 0x04
	_ = incompatCompressed
	_ = incompatCompressedLZ4

	if hdr.HeaderSize > uint64(len(data)) {
		return fmt.Errorf("header size %d exceeds data length %d", hdr.HeaderSize, len(data))
	}

	actualHeaderSize := max(int(hdr.HeaderSize), headerSize) //nolint:gosec // G115: bounds checked above

	return p.walkObjects(ctx, data, uint64(actualHeaderSize), path, emit)
}

func (p *Parser) walkObjects(ctx context.Context, data []byte, startOffset uint64, path string, emit func(*event.Event)) error {
	dataObjects := make(map[uint64][]byte)

	offset := startOffset
	for offset+objectHeaderSize < uint64(len(data)) {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var oh objectHeader
		if readErr := binary.Read(bytes.NewReader(data[offset:]), binary.LittleEndian, &oh); readErr != nil {
			break
		}

		if oh.Size < objectHeaderSize || offset+oh.Size > uint64(len(data)) {
			break
		}

		if oh.Type == objectTypeData && oh.Size > objectHeaderSize {
			payload := data[offset+objectHeaderSize : offset+oh.Size]
			if len(payload) > 8 {
				dataObjects[offset] = payload[8:]
			}
		}

		if oh.Type == objectTypeEntry {
			p.parseEntry(data, offset, oh.Size, dataObjects, path, emit)
		}

		offset += oh.Size
		if offset%8 != 0 {
			offset += 8 - (offset % 8)
		}
	}

	return nil //nolint:nilerr // EOF break in binary object stream — partial parse is expected
}

func (p *Parser) parseEntry(data []byte, offset, _ uint64, dataObjects map[uint64][]byte, path string, emit func(*event.Event)) {
	entryHdrSize := uint64(48)
	if offset+objectHeaderSize+entryHdrSize > uint64(len(data)) {
		return
	}

	buf := data[offset+objectHeaderSize:]
	if uint64(len(buf)) < entryHdrSize {
		return
	}

	var ehdr entryObjectHeader
	if err := binary.Read(bytes.NewReader(buf), binary.LittleEndian, &ehdr); err != nil {
		return
	}

	fields := readEntryItems(buf, entryHdrSize, ehdr.NItems, dataObjects)

	ts := resolveTimestamp(ehdr.RealtimeUSec, fields)
	if ts.Year() < 1990 || ts.Year() > 2100 {
		return
	}

	reporter := fields["SYSLOG_IDENTIFIER"]
	if reporter == "" {
		reporter = fields["_COMM"]
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Content Modification Time",
		DataType:      "linux:systemd_journal:entry",
		Source:        "LOG",
		SourceLong:    "Systemd Journal",
		Message:       reporter + ": " + fields["MESSAGE"],
		Hostname:      fields["_HOSTNAME"],
		Username:      fields["_UID"],
		Filename:      path,
		Extra:         buildExtra(fields),
	})
}

func readEntryItems(buf []byte, itemsStart, nItemsRaw uint64, dataObjects map[uint64][]byte) map[string]string {
	fields := make(map[string]string)
	nItems := min(nItemsRaw, 500)

	for i := range nItems {
		itemOffset := itemsStart + i*16
		if itemOffset+16 > uint64(len(buf)) {
			break
		}

		var item entryItem
		if err := binary.Read(bytes.NewReader(buf[itemOffset:]), binary.LittleEndian, &item); err != nil {
			break
		}

		if payload, ok := dataObjects[item.ObjectOffset]; ok {
			if idx := bytes.IndexByte(payload, '='); idx > 0 {
				fields[string(payload[:idx])] = string(bytes.TrimRight(payload[idx+1:], "\x00"))
			}
		}
	}

	return fields
}

func resolveTimestamp(realtimeUSec uint64, fields map[string]string) time.Time {
	ts := time.UnixMicro(int64(realtimeUSec)).UTC() //nolint:gosec // G115: microsecond timestamps fit in int64

	if tsStr, ok := fields["__REALTIME_TIMESTAMP"]; ok {
		if usec, err := strconv.ParseInt(tsStr, 10, 64); err == nil {
			ts = time.UnixMicro(usec).UTC()
		}
	}

	return ts
}

func buildExtra(fields map[string]string) map[string]any {
	extra := map[string]any{}

	optionalFields := []struct {
		src, dst string
	}{
		{"_COMM", "command"},
		{"_PID", "pid"},
		{"SYSLOG_IDENTIFIER", "syslog_identifier"},
		{"_SYSTEMD_UNIT", "systemd_unit"},
		{"PRIORITY", "priority"},
		{"_UID", "uid"},
		{"_GID", "gid"},
		{"_TRANSPORT", "transport"},
	}

	for _, f := range optionalFields {
		if v, ok := fields[f.src]; ok && v != "" {
			extra[f.dst] = v
		}
	}

	return extra
}

var _ parser.FileEntryParser = (*Parser)(nil)
