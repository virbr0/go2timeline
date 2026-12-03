// Package utmpx implements the utmpx format parser.
package utmpx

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

const utmpxRecordSize = 628

// Utmpx record type constants.
const (
	Empty        = 0
	RunLvl       = 1
	BootTime     = 2
	OldTime      = 3
	NewTime      = 4
	InitProcess  = 5
	LoginProcess = 6
	UserProcess  = 7
	DeadProcess  = 8
	Accounting   = 9
	Signature    = 10
	ShutdownTime = 11
)

type utmpxEntry struct {
	User [256]byte
	ID   [4]byte
	Line [32]byte
	Pid  int32
	Type int16
	_    [2]byte
	Sec  int32
	Usec int32
	Host [256]byte
	_    [64]byte
}

// Parser parses utmpx format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "utmpx" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "BSD/macOS utmpx login record parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "utmpx") {
		return true
	}

	if len(header) >= utmpxRecordSize {
		return true
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read utmpx: %w", err)
	}

	if len(data) < utmpxRecordSize {
		return nil
	}

	reader := bytes.NewReader(data)

	for reader.Len() >= utmpxRecordSize {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var entry utmpxEntry
		if readErr := binary.Read(reader, binary.LittleEndian, &entry); readErr != nil {
			break
		}

		if entry.Type == Empty || entry.Type == Signature {
			continue
		}

		user := cstring(entry.User[:])
		host := cstring(entry.Host[:])
		line := cstring(entry.Line[:])
		ts := time.Unix(int64(entry.Sec), int64(entry.Usec)*1000).UTC()

		if ts.IsZero() || ts.Year() < 1970 {
			continue
		}

		typeName := utmpxTypeName(entry.Type)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "bsd:utmpx:event",
			Source:        "LOG",
			SourceLong:    "UTMPX Login Record",
			Message:       fmt.Sprintf("%s: %s %s", typeName, user, line),
			Hostname:      host,
			Username:      user,
			Filename:      path,
			Extra: map[string]any{
				"type":      typeName,
				"type_code": entry.Type,
				"terminal":  line,
				"pid":       entry.Pid,
			},
		})
	}

	return nil //nolint:nilerr // EOF break in binary record stream — partial parse is expected
}

var _ parser.FileEntryParser = (*Parser)(nil)

func cstring(b []byte) string {
	if before, _, ok := bytes.Cut(b, []byte{0}); ok {
		return string(before)
	}

	return string(b)
}

func utmpxTypeName(t int16) string {
	switch t {
	case Empty:
		return "EMPTY"
	case RunLvl:
		return "RUN_LEVEL"
	case BootTime:
		return "BOOT_TIME"
	case OldTime:
		return "OLD_TIME"
	case NewTime:
		return "NEW_TIME"
	case InitProcess:
		return "INIT_PROCESS"
	case LoginProcess:
		return "LOGIN_PROCESS"
	case UserProcess:
		return "USER_PROCESS"
	case DeadProcess:
		return "DEAD_PROCESS"
	case Accounting:
		return "ACCOUNTING"
	case Signature:
		return "SIGNATURE"
	case ShutdownTime:
		return "SHUTDOWN_TIME"
	default:
		return "UNKNOWN"
	}
}
