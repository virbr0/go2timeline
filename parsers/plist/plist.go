// Package plist implements the plist format parser.
package plist

import (
	"fmt"
	"io"
	"os"
	"time"

	"howett.net/plist"
)

var macEpoch = time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

// TimeFromMacAbsolute performs the TimeFromMacAbsolute operation.
func TimeFromMacAbsolute(secs float64) time.Time {
	return macEpoch.Add(time.Duration(secs * float64(time.Second)))
}

// Decode performs the Decode operation.
func Decode(r io.ReadSeeker, v any) error {
	decoder := plist.NewDecoder(r)
	return decoder.Decode(v)
}

// DecodeFile performs the DecodeFile operation.
func DecodeFile(path string, v any) error {
	f, err := os.Open(path) //nolint:gosec // G304: forensic tool opens evidence files by path
	if err != nil {
		return fmt.Errorf("open plist %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	return Decode(f, v)
}
