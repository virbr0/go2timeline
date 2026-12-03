// Package bsm implements the bsm format parser.
//
//nolint:errcheck // BSM token parsing reads from in-memory bytes.Reader; short reads indicate corrupt tokens handled by the outer loop
package bsm

import (
	"bytes"
	"context"
	"encoding/binary"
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

const (
	tokenHeader32    = 0x14
	tokenHeader32Ex  = 0x15
	tokenHeader64    = 0x74
	tokenHeader64Ex  = 0x79
	tokenTrailer     = 0x13
	tokenData        = 0x21
	tokenIPC         = 0x22
	tokenPath        = 0x23
	tokenSubject32   = 0x24
	tokenSubject32Ex = 0x7a
	tokenSubject64   = 0x75
	tokenReturn32    = 0x27
	tokenText        = 0x28
	tokenOpaque      = 0x29
	tokenArg32       = 0x2d
	tokenArg64       = 0x71
	tokenAttr32      = 0x3e
	tokenAttr64      = 0x73
	tokenExecArgs    = 0x3c
	tokenExecEnv     = 0x3d
	tokenProcess32   = 0x26
	tokenProcess64   = 0x77
	tokenFileToken   = 0x11
	tokenOtherFile32 = 0x11
	tokenSequence    = 0x2f
	tokenSockInet32  = 0x80
	tokenSockInet128 = 0x81
)

type bsmRecord struct {
	timestamp time.Time
	eventType uint16
	modifier  uint16
	texts     []string
	paths     []string
	subject   string
	returnVal string
	args      []string
}

// Parser parses bsm format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "bsm" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "BSM (Basic Security Module) audit trail parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "audit") && !strings.HasSuffix(lower, ".log") {
		if len(header) >= 1 {
			return header[0] == tokenHeader32 || header[0] == tokenHeader32Ex ||
				header[0] == tokenHeader64 || header[0] == tokenHeader64Ex ||
				header[0] == tokenFileToken
		}
	}

	if len(header) >= 1 {
		return header[0] == tokenHeader32 || header[0] == tokenHeader64
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read bsm: %w", err)
	}

	buf := bytes.NewReader(data)

	for buf.Len() > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		rec, recErr := p.readRecord(buf)
		if recErr != nil {
			break
		}

		if rec == nil {
			continue
		}

		msg := p.buildMessage(rec)

		extra := map[string]any{
			"event_type": rec.eventType,
			"modifier":   rec.modifier,
		}
		if rec.subject != "" {
			extra["subject"] = rec.subject
		}

		if rec.returnVal != "" {
			extra["return_value"] = rec.returnVal
		}

		if len(rec.paths) > 0 {
			extra["paths"] = rec.paths
		}

		if len(rec.args) > 0 {
			extra["args"] = rec.args
		}

		emit(&event.Event{
			Timestamp:     rec.timestamp,
			TimestampDesc: "Content Modification Time",
			DataType:      "bsm:audit:entry",
			Source:        "LOG",
			SourceLong:    "BSM Audit Trail",
			Message:       msg,
			Filename:      path,
			Extra:         extra,
		})
	}

	return nil //nolint:nilerr // EOF/truncation break in binary stream — partial data is expected
}

//nolint:gosec,gocyclo,funlen // G104: binary token reads; complexity from BSM token type dispatch
func (p *Parser) readRecord(buf *bytes.Reader) (*bsmRecord, error) {
	tokenType, err := buf.ReadByte()
	if err != nil {
		return nil, err
	}

	if tokenType == tokenFileToken {
		p.skipFileToken(buf)
		return nil, nil
	}

	if tokenType != tokenHeader32 && tokenType != tokenHeader32Ex &&
		tokenType != tokenHeader64 && tokenType != tokenHeader64Ex {
		return nil, fmt.Errorf("expected header token, got 0x%02x", tokenType)
	}

	rec := &bsmRecord{}

	var recordSize uint32
	if err := binary.Read(buf, binary.BigEndian, &recordSize); err != nil {
		return nil, err
	}

	var version uint8
	if err := binary.Read(buf, binary.BigEndian, &version); err != nil {
		return nil, err
	}

	if err := binary.Read(buf, binary.BigEndian, &rec.eventType); err != nil {
		return nil, err
	}

	if err := binary.Read(buf, binary.BigEndian, &rec.modifier); err != nil {
		return nil, err
	}

	if tokenType == tokenHeader32Ex || tokenType == tokenHeader64Ex {
		var addrType uint32
		binary.Read(buf, binary.BigEndian, &addrType)

		switch addrType {
		case 4:
			skip := make([]byte, 4)
			buf.Read(skip)
		case 16:
			skip := make([]byte, 16)
			buf.Read(skip)
		}
	}

	var sec, nsec uint32
	if err := binary.Read(buf, binary.BigEndian, &sec); err != nil {
		return nil, err
	}

	if err := binary.Read(buf, binary.BigEndian, &nsec); err != nil {
		return nil, err
	}

	rec.timestamp = time.Unix(int64(sec), int64(nsec)).UTC()

	for buf.Len() > 0 {
		tt, readErr := buf.ReadByte()
		if readErr != nil {
			break
		}

		if tt == tokenTrailer {
			skip := make([]byte, 6)
			buf.Read(skip)

			break
		}

		switch tt {
		case tokenText:
			s, err := p.readCountedString16(buf)
			if err == nil {
				rec.texts = append(rec.texts, s)
			}

		case tokenPath:
			s, err := p.readCountedString16(buf)
			if err == nil {
				rec.paths = append(rec.paths, s)
			}

		case tokenReturn32:
			var (
				errNum uint8
				retVal uint32
			)

			binary.Read(buf, binary.BigEndian, &errNum)
			binary.Read(buf, binary.BigEndian, &retVal)
			rec.returnVal = fmt.Sprintf("errno=%d retval=%d", errNum, retVal)

		case tokenSubject32:
			var (
				auid, euid, egid, ruid, rgid, pid, sid uint32
				tid                                    [8]byte
			)

			binary.Read(buf, binary.BigEndian, &auid)
			binary.Read(buf, binary.BigEndian, &euid)
			binary.Read(buf, binary.BigEndian, &egid)
			binary.Read(buf, binary.BigEndian, &ruid)
			binary.Read(buf, binary.BigEndian, &rgid)
			binary.Read(buf, binary.BigEndian, &pid)
			binary.Read(buf, binary.BigEndian, &sid)
			buf.Read(tid[:])

			rec.subject = fmt.Sprintf("auid=%d euid=%d pid=%d", auid, euid, pid)

		case tokenSubject32Ex:
			var auid, euid, egid, ruid, rgid, pid, sid uint32
			binary.Read(buf, binary.BigEndian, &auid)
			binary.Read(buf, binary.BigEndian, &euid)
			binary.Read(buf, binary.BigEndian, &egid)
			binary.Read(buf, binary.BigEndian, &ruid)
			binary.Read(buf, binary.BigEndian, &rgid)
			binary.Read(buf, binary.BigEndian, &pid)
			binary.Read(buf, binary.BigEndian, &sid)

			var addrType uint32
			binary.Read(buf, binary.BigEndian, &addrType)

			switch addrType {
			case 4:
				skip := make([]byte, 4)
				buf.Read(skip)
			case 16:
				skip := make([]byte, 16)
				buf.Read(skip)
			}

			var port uint32
			binary.Read(buf, binary.BigEndian, &port)

			rec.subject = fmt.Sprintf("auid=%d euid=%d pid=%d", auid, euid, pid)

		case tokenArg32:
			var (
				argNum uint8
				argVal uint32
			)

			binary.Read(buf, binary.BigEndian, &argNum)
			binary.Read(buf, binary.BigEndian, &argVal)
			s, _ := p.readCountedString16(buf)
			rec.args = append(rec.args, fmt.Sprintf("%s=%d", s, argVal))

		case tokenArg64:
			var (
				argNum uint8
				argVal uint64
			)

			binary.Read(buf, binary.BigEndian, &argNum)
			binary.Read(buf, binary.BigEndian, &argVal)
			s, _ := p.readCountedString16(buf)
			rec.args = append(rec.args, fmt.Sprintf("%s=%d", s, argVal))

		case tokenAttr32:
			skip := make([]byte, 24)
			buf.Read(skip)

		case tokenAttr64:
			skip := make([]byte, 28)
			buf.Read(skip)

		case tokenSubject64, tokenProcess64:
			skip := make([]byte, 40)
			buf.Read(skip)

		case tokenProcess32:
			skip := make([]byte, 36)
			buf.Read(skip)

		case tokenExecArgs, tokenExecEnv:
			var count uint32
			binary.Read(buf, binary.BigEndian, &count)

			if count > 1000 {
				count = 1000
			}

			for range count {
				s, err := p.readNullTerminated(buf)
				if err != nil {
					break
				}

				if tt == tokenExecArgs {
					rec.args = append(rec.args, s)
				}
			}

		case tokenSequence:
			skip := make([]byte, 4)
			buf.Read(skip)

		case tokenSockInet32:
			skip := make([]byte, 8)
			buf.Read(skip)

		case tokenSockInet128:
			skip := make([]byte, 20)
			buf.Read(skip)

		case tokenIPC:
			skip := make([]byte, 5)
			buf.Read(skip)

		case tokenData:
			var printType, dataType uint8
			binary.Read(buf, binary.BigEndian, &printType)
			binary.Read(buf, binary.BigEndian, &dataType)

			var size uint16
			binary.Read(buf, binary.BigEndian, &size)

			if size > 0 && size < 65535 {
				skip := make([]byte, size)
				buf.Read(skip)
			}

		case tokenOpaque:
			var size uint16
			binary.Read(buf, binary.BigEndian, &size)

			if size > 0 && size < 65535 {
				skip := make([]byte, size)
				buf.Read(skip)
			}

		default:
			return rec, nil
		}
	}

	return rec, nil //nolint:nilerr // EOF break in token stream — return partial record
}

func (p *Parser) readCountedString16(buf *bytes.Reader) (string, error) {
	var length uint16
	if err := binary.Read(buf, binary.BigEndian, &length); err != nil {
		return "", err
	}

	if length == 0 || length > 32768 {
		return "", nil
	}

	b := make([]byte, length)
	if _, err := io.ReadFull(buf, b); err != nil {
		return "", err
	}

	return strings.TrimRight(string(b), "\x00"), nil
}

func (p *Parser) readNullTerminated(buf *bytes.Reader) (string, error) {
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

//nolint:gosec // G104: binary token reads from bytes.Reader — truncation is tolerated
func (p *Parser) skipFileToken(buf *bytes.Reader) {
	var sec, usec uint32
	binary.Read(buf, binary.BigEndian, &sec)
	binary.Read(buf, binary.BigEndian, &usec)

	var nameLen uint16
	binary.Read(buf, binary.BigEndian, &nameLen)

	if nameLen > 0 && nameLen < 32768 {
		skip := make([]byte, nameLen)
		buf.Read(skip)
	}
}

func (p *Parser) buildMessage(rec *bsmRecord) string {
	parts := []string{fmt.Sprintf("Event %d", rec.eventType)}
	if len(rec.texts) > 0 {
		parts = append(parts, strings.Join(rec.texts, " "))
	}

	if len(rec.paths) > 0 {
		parts = append(parts, strings.Join(rec.paths, " "))
	}

	if rec.subject != "" {
		parts = append(parts, rec.subject)
	}

	return strings.Join(parts, "; ")
}

var _ parser.FileEntryParser = (*Parser)(nil)
