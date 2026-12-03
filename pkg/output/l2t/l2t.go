// Package l2t implements the log2timeline CSV output format (l2tcsv).
package l2t

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/go2timeline/go2timeline/pkg/event"
)

var headers = []string{
	"date", "time", "timezone", "MACB", "source", "sourcetype",
	"type", "user", "host", "short", "desc", "version",
	"filename", "inode", "notes", "format", "extra",
}

// Module is the l2t output module.
type Module struct {
	w *csv.Writer
}

// New creates a new l2t instance.
func New() *Module { return &Module{} }

// Name returns the output format name.
func (m *Module) Name() string { return "l2tcsv" }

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
	ts := e.Timestamp.UTC()

	inode := ""
	if e.INode != 0 {
		inode = strconv.FormatInt(e.INode, 10)
	}

	return m.w.Write([]string{
		ts.Format("01/02/2006"),
		ts.Format("15:04:05"),
		"UTC",
		macbFromDesc(e.TimestampDesc),
		e.Source,
		e.SourceLong,
		e.TimestampDesc,
		e.Username,
		e.Hostname,
		e.Message,
		e.Display,
		"2",
		e.Filename,
		inode,
		"",
		e.ParserName,
		"",
	})
}

// WriteFooter writes the output footer.
func (m *Module) WriteFooter() error {
	m.w.Flush()
	return m.w.Error()
}

// Close finalizes the output.
func (m *Module) Close() error { return nil }

func macbFromDesc(desc string) string {
	switch desc {
	case "Modification Time":
		return "M..."
	case "Access Time":
		return ".A.."
	case "Change Time", "Metadata Modification Time":
		return "..C."
	case "Creation Time":
		return "...B"
	default:
		return "...."
	}
}
