// Package output defines the interface for timeline output modules.
package output

import (
	"io"

	"github.com/virbr0/go2timeline/pkg/event"
)

// Module formats and writes events to an output stream.
type Module interface {
	Name() string
	Open(w io.Writer) error
	WriteHeader() error
	WriteEvent(e *event.Event) error
	WriteFooter() error
	Close() error
}
