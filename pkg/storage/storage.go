// Package storage defines the storage interfaces for timeline data.
package storage

import (
	"context"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Writer writes events and session metadata to storage.
type Writer interface {
	Open(path string) error
	WriteEvent(ctx context.Context, e *event.Event) error
	WriteSessionStart(info *SessionInfo) error
	WriteSessionEnd(info *SessionInfo) error
	Close() error
}

// Reader reads events and session metadata from storage.
type Reader interface {
	Open(path string) error
	ReadEvents(ctx context.Context, emit func(*event.Event) bool) error
	GetSessionInfo() (*SessionInfo, error)
	Count() (int64, error)
	Close() error
}

// SessionInfo holds metadata about an extraction session.
type SessionInfo struct {
	Identifier        string
	StartTime         string
	CompletionTime    string
	ProductName       string
	ProductVersion    string
	ParserNames       []string
	SourceHostname    string
	SourcePath        string
	EnabledParsers    []string
	PreferredTimeZone string
}
