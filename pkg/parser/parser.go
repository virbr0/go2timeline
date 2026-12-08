// Package parser defines the interfaces for forensic artifact parsers.
package parser

import (
	"context"
	"io"

	"github.com/virbr0/go2timeline/pkg/event"
)

// Parser is the base interface for all forensic parsers.
type Parser interface {
	Name() string
	Description() string
	Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error
}

// FileEntryParser extends Parser with file-matching capability.
type FileEntryParser interface {
	Parser
	CanParse(path string, header []byte) bool
}

// PluginParser extends Parser with format identification.
type PluginParser interface {
	Parser
	FormatName() string
}
