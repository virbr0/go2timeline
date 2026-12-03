// Package json provides JSON Lines (JSONL) output.
package json

import (
	"encoding/json"
	"io"
	"maps"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Module writes events as JSON Lines.
type Module struct {
	w   io.Writer
	enc *json.Encoder
}

// New creates a JSONL output module.
func New() *Module { return &Module{} }

// Name returns the output format name.
func (m *Module) Name() string { return "jsonl" }

// Open initializes the JSON encoder.
func (m *Module) Open(w io.Writer) error {
	m.w = w
	m.enc = json.NewEncoder(w)
	m.enc.SetEscapeHTML(false)

	return nil
}

// WriteHeader is a no-op for JSONL.
func (m *Module) WriteHeader() error { return nil }

// WriteEvent encodes a single event as a JSON object.
func (m *Module) WriteEvent(e *event.Event) error {
	record := map[string]any{
		"timestamp":      e.Timestamp.Format(time.RFC3339Nano),
		"timestamp_desc": e.TimestampDesc,
		"data_type":      e.DataType,
		"source":         e.Source,
		"source_long":    e.SourceLong,
		"message":        e.Message,
		"filename":       e.Filename,
		"hostname":       e.Hostname,
		"username":       e.Username,
		"parser":         e.ParserName,
	}
	if e.INode != 0 {
		record["inode"] = e.INode
	}

	maps.Copy(record, e.Extra)

	return m.enc.Encode(record)
}

// WriteFooter writes the output footer.
func (m *Module) WriteFooter() error { return nil }

// Close finalizes the output.
func (m *Module) Close() error { return nil }
