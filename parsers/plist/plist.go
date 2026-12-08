// Package plist implements the plist format parser.
package plist

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/micromdm/plist"
)

var macEpoch = time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

// TimeFromMacAbsolute converts a macOS Core Data timestamp to time.Time.
func TimeFromMacAbsolute(secs float64) time.Time {
	return macEpoch.Add(time.Duration(secs * float64(time.Second)))
}

// Decode reads a binary or XML plist from r into v.
func Decode(r io.ReadSeeker, v any) error {
	// Detect binary vs XML plist format via magic bytes.
	var magic [6]byte

	n, _ := r.Read(magic[:])
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}

	if n >= 6 && string(magic[:]) == "bplist" {
		return plist.NewBinaryDecoder(r).Decode(v)
	}

	return plist.NewXMLDecoder(r).Decode(v)
}

// DecodeFile opens and decodes a plist file at the given path.
func DecodeFile(path string, v any) error {
	f, err := os.Open(path) //nolint:gosec // G304: forensic tool opens evidence files by path
	if err != nil {
		return fmt.Errorf("open plist %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	return Decode(f, v)
}
