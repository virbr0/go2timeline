// Package asl implements the asl format parser.
package asl

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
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

var aslMagic = []byte("ASL DB\x00\x00")

const (
	aslHeaderSize = 80
	recordMinSize = 104
)

var levelNames = map[uint16]string{
	0: "Emergency",
	1: "Alert",
	2: "Critical",
	3: "Error",
	4: "Warning",
	5: "Notice",
	6: "Info",
	7: "Debug",
}

type aslHeader struct {
	Magic       [8]byte
	Version     uint32
	_           [4]byte
	FirstOffset uint64
	Timestamp   uint64
	CacheSize   uint32
	LastOffset  uint64
	_           [36]byte
}

// Parser parses asl format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "asl" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Apple System Log (ASL) database parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if len(header) >= 8 && bytes.Equal(header[:8], aslMagic) {
		return true
	}

	lower := strings.ToLower(path)

	return strings.HasSuffix(lower, ".asl")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read asl: %w", err)
	}

	if len(data) < aslHeaderSize {
		return errors.New("file too small for ASL header")
	}

	if !bytes.Equal(data[:8], aslMagic) {
		return errors.New("not an ASL database")
	}

	var hdr aslHeader
	if err := binary.Read(bytes.NewReader(data), binary.BigEndian, &hdr); err != nil {
		return fmt.Errorf("read ASL header: %w", err)
	}

	offset := hdr.FirstOffset
	seen := make(map[uint64]bool)

	for offset > 0 && offset < uint64(len(data)) {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if seen[offset] {
			break
		}

		seen[offset] = true

		if offset+recordMinSize > uint64(len(data)) {
			break
		}

		rec := data[offset:]

		nextOffset := binary.BigEndian.Uint64(rec[8:16])
		recordID := binary.BigEndian.Uint64(rec[16:24])
		timestampSec := binary.BigEndian.Uint64(rec[24:32])
		timestampNsec := binary.BigEndian.Uint32(rec[32:36])
		level := binary.BigEndian.Uint16(rec[36:38])
		_ = binary.BigEndian.Uint16(rec[38:40]) // flags
		pid := binary.BigEndian.Uint32(rec[40:44])
		uid := binary.BigEndian.Uint32(rec[44:48])
		gid := binary.BigEndian.Uint32(rec[48:52])
		_ = binary.BigEndian.Uint32(rec[52:56]) // read_uid
		_ = binary.BigEndian.Uint32(rec[56:60]) // read_gid

		hostRef := binary.BigEndian.Uint64(rec[60:68])
		senderRef := binary.BigEndian.Uint64(rec[68:76])
		facilityRef := binary.BigEndian.Uint64(rec[76:84])
		messageRef := binary.BigEndian.Uint64(rec[84:92])

		host := p.resolveString(data, hostRef)
		sender := p.resolveString(data, senderRef)
		facility := p.resolveString(data, facilityRef)
		message := p.resolveString(data, messageRef)

		ts := time.Unix(int64(timestampSec), int64(timestampNsec)).UTC() //nolint:gosec // G115: Unix timestamps fit in int64

		levelName := levelNames[level]
		if levelName == "" {
			levelName = fmt.Sprintf("Level%d", level)
		}

		extra := map[string]any{
			"record_id": recordID,
			"level":     levelName,
			"pid":       pid,
			"uid":       uid,
			"gid":       gid,
		}
		if sender != "" {
			extra["sender"] = sender
		}

		if facility != "" {
			extra["facility"] = facility
		}

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "macos:asl:entry",
			Source:        "LOG",
			SourceLong:    "Apple System Log",
			Message:       message,
			Hostname:      host,
			Filename:      path,
			Extra:         extra,
		})

		offset = nextOffset
	}

	return nil
}

func (p *Parser) resolveString(data []byte, ref uint64) string {
	if ref == 0 {
		return ""
	}

	if ref&0x8000000000000000 != 0 {
		length := (ref >> 56) & 0x7f
		if length == 0 || length > 7 {
			return ""
		}

		b := make([]byte, 8)
		binary.BigEndian.PutUint64(b, ref)
		s := string(b[1 : 1+length])

		return strings.TrimRight(s, "\x00")
	}

	offset := ref
	if offset+2 > uint64(len(data)) {
		return ""
	}

	strLen := binary.BigEndian.Uint16(data[offset : offset+2])
	start := offset + 2

	end := start + uint64(strLen)
	if end > uint64(len(data)) {
		return ""
	}

	return strings.TrimRight(string(data[start:end]), "\x00")
}

var _ parser.FileEntryParser = (*Parser)(nil)
