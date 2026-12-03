// Package cups_ipp implements the cups_ipp format parser.
package cups_ipp

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

const (
	tagEndOfAttrs       = 0x03
	tagOperationAttrs   = 0x01
	tagJobAttrs         = 0x02
	tagPrinterAttrs     = 0x04
	tagUnsupportedAttrs = 0x05

	valueTagInteger     = 0x21
	valueTagBoolean     = 0x22
	valueTagEnum        = 0x23
	valueTagDateTime    = 0x31
	valueTagTextNoLang  = 0x41
	valueTagNameNoLang  = 0x42
	valueTagKeyword     = 0x44
	valueTagURI         = 0x45
	valueTagCharset     = 0x47
	valueTagNatLanguage = 0x48
)

// Parser parses cups_ipp format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "cups_ipp" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "CUPS IPP (Internet Printing Protocol) parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.Contains(strings.ToLower(path), "/cups/") {
		if len(header) >= 4 {
			major := header[0]

			minor := header[1]
			if (major == 1 && (minor == 0 || minor == 1)) || (major == 2 && minor <= 1) {
				return true
			}
		}
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read ipp: %w", err)
	}

	if len(data) < 8 {
		return errors.New("file too small for IPP")
	}

	buf := bytes.NewReader(data)
	skipIPPHeader(buf)

	attrs, err := parseIPPAttributes(ctx, buf)
	if err != nil {
		return err
	}

	emitIPPEvents(attrs, path, emit)

	return nil
}

func skipIPPHeader(buf *bytes.Reader) {
	var (
		major, minor uint8
		statusCode   uint16
		requestID    uint32
	)

	_ = binary.Read(buf, binary.BigEndian, &major)
	_ = binary.Read(buf, binary.BigEndian, &minor)
	_ = binary.Read(buf, binary.BigEndian, &statusCode)
	_ = binary.Read(buf, binary.BigEndian, &requestID)
}

func parseIPPAttributes(ctx context.Context, buf *bytes.Reader) (map[string]any, error) {
	attrs := make(map[string]any)

	for buf.Len() > 0 {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if !readNextAttribute(buf, attrs) {
			break
		}
	}

	return attrs, nil
}

func readNextAttribute(buf *bytes.Reader, attrs map[string]any) bool {
	tag, err := buf.ReadByte()
	if err != nil || tag == tagEndOfAttrs {
		return false
	}

	if tag <= 0x0f {
		return true
	}

	name, value, ok := readAttribute(buf, tag)
	if !ok {
		return false
	}

	if name != "" {
		attrs[name] = value
	}

	return true
}

func readAttribute(buf *bytes.Reader, tag byte) (string, any, bool) {
	var nameLen uint16
	if err := binary.Read(buf, binary.BigEndian, &nameLen); err != nil {
		return "", nil, false
	}

	nameBytes := make([]byte, nameLen)
	if _, err := io.ReadFull(buf, nameBytes); err != nil {
		return "", nil, false
	}

	var valueLen uint16
	if err := binary.Read(buf, binary.BigEndian, &valueLen); err != nil {
		return "", nil, false
	}

	valueBytes := make([]byte, valueLen)
	if _, err := io.ReadFull(buf, valueBytes); err != nil {
		return "", nil, false
	}

	return string(nameBytes), decodeValue(tag, valueBytes), true
}

func decodeValue(tag byte, valueBytes []byte) any {
	switch tag {
	case valueTagInteger, valueTagEnum:
		if len(valueBytes) == 4 {
			return binary.BigEndian.Uint32(valueBytes)
		}
	case valueTagBoolean:
		if len(valueBytes) == 1 {
			return valueBytes[0] != 0
		}
	case valueTagTextNoLang, valueTagNameNoLang, valueTagKeyword, valueTagURI,
		valueTagCharset, valueTagNatLanguage:
		return string(valueBytes)
	}

	return fmt.Sprintf("<%d bytes>", len(valueBytes))
}

func emitIPPEvents(attrs map[string]any, path string, emit func(*event.Event)) {
	jobName, _ := attrs["job-name"].(string)
	userName, _ := attrs["job-originating-user-name"].(string)
	printerURI, _ := attrs["printer-uri"].(string)

	if jobName == "" && userName == "" && printerURI == "" {
		return
	}

	msg := fmt.Sprintf("Print job: %s by %s to %s", jobName, userName, printerURI)

	type tsEntry struct {
		key  string
		desc string
	}

	timestamps := []tsEntry{
		{"time-at-creation", "Creation Time"},
		{"time-at-processing", "Start Time"},
		{"time-at-completed", "End Time"},
	}

	emitted := false

	for _, ts := range timestamps {
		if val, ok := attrs[ts.key]; ok {
			if sec, ok := val.(uint32); ok && sec > 0 {
				extra := map[string]any{}
				maps.Copy(extra, attrs)

				emit(&event.Event{
					Timestamp:     time.Unix(int64(sec), 0).UTC(),
					TimestampDesc: ts.desc,
					DataType:      "cups:ipp:event",
					Source:        "LOG",
					SourceLong:    "CUPS IPP",
					Message:       msg,
					Username:      userName,
					Filename:      path,
					Extra:         extra,
				})

				emitted = true
			}
		}
	}

	if !emitted {
		extra := map[string]any{}
		maps.Copy(extra, attrs)

		emit(&event.Event{
			Timestamp:     time.Time{},
			TimestampDesc: "Unknown",
			DataType:      "cups:ipp:event",
			Source:        "LOG",
			SourceLong:    "CUPS IPP",
			Message:       msg,
			Username:      userName,
			Filename:      path,
			Extra:         extra,
		})
	}
}

var _ parser.FileEntryParser = (*Parser)(nil)
