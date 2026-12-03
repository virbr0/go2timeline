// Package event defines the core event types used throughout go2timeline.
package event

import (
	"time"
)

// Event represents a single timestamped forensic event.
type Event struct {
	Extra         map[string]any
	PathSpec      *PathSpec
	Timestamp     time.Time
	TimestampDesc string
	DataType      string
	Source        string
	SourceLong    string
	Message       string
	Filename      string
	Hostname      string
	Username      string
	Display       string
	UUID          string
	ParserName    string
	INode         int64
}

// PathSpec describes the location of a forensic artifact.
type PathSpec struct {
	Type       string
	Location   string
	ParentPath string
}

// Stream provides channels for streaming events, errors, and completion.
type Stream struct {
	Events chan *Event
	Errors chan error
	Done   chan struct{}
}

// NewStream creates a buffered event stream.
func NewStream(bufSize int) *Stream {
	return &Stream{
		Events: make(chan *Event, bufSize),
		Errors: make(chan error, bufSize),
		Done:   make(chan struct{}),
	}
}
