// Package spotlight implements the spotlight format parser.
package spotlight

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"github.com/virbr0/go2timeline/pkg/event"
	"github.com/virbr0/go2timeline/pkg/parser"
	"github.com/virbr0/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses spotlight format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "spotlight" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Spotlight index database" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	base := strings.ToLower(filepath.Base(path))
	lower := strings.ToLower(path)

	return base == "store.db" && strings.Contains(lower, "spotlight")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, _ string, _ io.ReadSeeker, _ func(*event.Event)) error {
	return errors.New("spotlight store.db parsing not yet implemented")
}

var _ parser.FileEntryParser = (*Parser)(nil)
