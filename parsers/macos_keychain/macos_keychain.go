// Package macos_keychain implements the macos_keychain format parser.
package macos_keychain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var keychainMagic = []byte("kych")

// Parser parses macos_keychain format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "macos_keychain" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Keychain metadata parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if len(header) >= 4 && bytes.Equal(header[:4], keychainMagic) {
		return true
	}

	lower := strings.ToLower(path)

	return strings.HasSuffix(lower, ".keychain-db") || strings.HasSuffix(lower, ".keychain")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	header := make([]byte, 4)
	if _, err := r.Read(header); err != nil {
		return fmt.Errorf("read header: %w", err)
	}

	if !bytes.Equal(header, keychainMagic) {
		return errors.New("not a macOS keychain file")
	}

	fileInfo, err := os.Stat(path)
	ts := time.Time{}

	var fileSize int64

	if err == nil {
		ts = fileInfo.ModTime()
		fileSize = fileInfo.Size()
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Modification Time",
		DataType:      "macos:keychain:entry",
		Source:        "FILE",
		SourceLong:    "macOS Keychain",
		Message:       fmt.Sprintf("Keychain file: %s (%d bytes)", path, fileSize),
		Filename:      path,
		Extra: map[string]any{
			"file_size": fileSize,
		},
	})

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)

// NOTE: Full keychain parsing requires understanding the CSSM/AppleDatabase
// binary format, which includes schema tables, record tables, and encrypted
// entries. This parser extracts file-level metadata only.
// For credential extraction, use dedicated keychain tools.
