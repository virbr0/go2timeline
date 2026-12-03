// Package spotlight implements the spotlight format parser.
package spotlight

import (
	"context"
	"io"
	"path/filepath"
	"strings"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses spotlight format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "spotlight" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Spotlight index database (skeleton)" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	base := strings.ToLower(filepath.Base(path))
	lower := strings.ToLower(path)

	return base == "store.db" && strings.Contains(lower, "spotlight")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, _ string, _ io.ReadSeeker, _ func(*event.Event)) error {
	// TODO: Implement Spotlight store.db binary format parsing.
	// The Spotlight store.db uses a proprietary binary format with
	// compressed property pages and B-tree indexes.
	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
