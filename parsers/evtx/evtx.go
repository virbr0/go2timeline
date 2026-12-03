// Package evtx implements the evtx format parser.
package evtx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var evtxMagic = []byte("ElfFile\x00")

// Parser parses evtx format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "evtx" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Windows Event Log (EVTX) parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if strings.HasSuffix(strings.ToLower(path), ".evtx") {
		return true
	}

	if len(header) >= 8 {
		for i := range 8 {
			if header[i] != evtxMagic[i] {
				return false
			}
		}

		return true
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, _ string, r io.ReadSeeker, emit func(*event.Event)) error {
	header := make([]byte, 8)
	if _, err := r.Read(header); err != nil {
		return fmt.Errorf("read header: %w", err)
	}

	for i := range 8 {
		if header[i] != evtxMagic[i] {
			return errors.New("not an EVTX file")
		}
	}

	// TODO: Implement full EVTX binary XML parsing.
	// EVTX uses BinXML encoding with chunk-based records.
	// For now, this validates the file format and serves as a parser skeleton.
	// A full implementation needs: chunk header parsing, BinXML template expansion,
	// and event record extraction.
	_ = ctx
	_ = emit

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
