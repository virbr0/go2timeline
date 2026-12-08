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
