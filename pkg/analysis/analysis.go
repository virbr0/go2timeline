// Package analysis defines the interface for analysis plugins.
package analysis

import (
	"context"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Plugin analyzes a set of events and produces results.
type Plugin interface {
	Name() string
	Description() string
	Analyze(ctx context.Context, events []*event.Event) (*Result, error)
}

// Result holds the output of an analysis plugin.
type Result struct {
	PluginName string
	Summary    string
	Tags       map[string][]string
}
