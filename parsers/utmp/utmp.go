// Package utmp implements the utmp format parser.
package utmp

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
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
	utmpRecordSize = 384 // Linux utmp record size
	utLinesize     = 32
	utNamesize     = 32
	utHostsize     = 256
)

// Utmp record type constants.
const (
	Empty        = 0
	RunLvl       = 1
	BootTime     = 2
	NewTime      = 3
	OldTime      = 4
	InitProcess  = 5
	LoginProcess = 6
	UserProcess  = 7
	DeadProcess  = 8
)

type utmpEntry struct {
	Type    int16
	_       [2]byte
	Pid     int32
	Line    [utLinesize]byte
	ID      [4]byte
	User    [utNamesize]byte
	Host    [utHostsize]byte
	Exit    [4]byte
	Session int32
	Tv      [2]int32
	Addr    [4]int32
	_       [20]byte
}

// Parser parses utmp format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "utmp" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Linux utmp/wtmp/btmp login record parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)

	return strings.Contains(lower, "wtmp") || strings.Contains(lower, "btmp") ||
		strings.HasSuffix(lower, "/utmp") || strings.HasSuffix(lower, "/run/utmp")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var entry utmpEntry

	recNum := 0

	for {
		recNum++

		if recNum%1024 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}

		if readErr := binary.Read(r, binary.LittleEndian, &entry); readErr != nil {
			if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) {
				break
			}

			return readErr
		}

		if entry.Type == Empty {
			continue
		}

		user := cstring(entry.User[:])
		host := cstring(entry.Host[:])
		line := cstring(entry.Line[:])
		ts := time.Unix(int64(entry.Tv[0]), int64(entry.Tv[1])*1000).UTC()

		if ts.IsZero() || ts.Year() < 1970 {
			continue
		}

		typeName := utmpTypeName(entry.Type)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "linux:utmp:event",
			Source:        "LOG",
			SourceLong:    "UTMP Login Record",
			Message:       typeName + ": " + user + " " + line,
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

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)

func cstring(b []byte) string {
	if before, _, ok := bytes.Cut(b, []byte{0}); ok {
		return string(before)
	}

	return string(b)
}

func utmpTypeName(t int16) string {
	switch t {
	case Empty:
		return "EMPTY"
	case RunLvl:
		return "RUN_LEVEL"
	case BootTime:
		return "BOOT_TIME"
	case NewTime:
		return "NEW_TIME"
	case OldTime:
		return "OLD_TIME"
	case InitProcess:
		return "INIT_PROCESS"
	case LoginProcess:
		return "LOGIN_PROCESS"
	case UserProcess:
		return "USER_PROCESS"
	case DeadProcess:
		return "DEAD_PROCESS"
	default:
		return "UNKNOWN"
	}
}
