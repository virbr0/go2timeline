// Package csv provides its declared functionality.
package csv

import (
	"encoding/csv"
	"io"
	"strconv"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
)

var headers = []string{
	"datetime", "timestamp_desc", "source", "source_long",
	"message", "parser", "display_name", "filename",
	"hostname", "username", "inode", "data_type",
}

// Module is the csv output module.
type Module struct {
	w *csv.Writer
}

// New creates a new csv instance.
func New() *Module { return &Module{} }

// Name returns the output format name.
func (m *Module) Name() string { return "csv" }

// Open initializes the output writer.
func (m *Module) Open(w io.Writer) error {
	m.w = csv.NewWriter(w)
	return nil
}

// WriteHeader writes the output header.
func (m *Module) WriteHeader() error {
	return m.w.Write(headers)
}

// WriteEvent writes a single event.
func (m *Module) WriteEvent(e *event.Event) error {
	inode := ""
	if e.INode != 0 {
		inode = strconv.FormatInt(e.INode, 10)
	}

	return m.w.Write([]string{
		e.Timestamp.Format(time.RFC3339),
		e.TimestampDesc,
		e.Source,
		e.SourceLong,
		e.Message,
		e.ParserName,
		e.Display,
		e.Filename,
		e.Hostname,
		e.Username,
		inode,
		e.DataType,
	})
}

// WriteFooter writes the output footer.
func (m *Module) WriteFooter() error {
	m.w.Flush()
	return m.w.Error()
}

// Close finalizes the output.
func (m *Module) Close() error { return nil }
