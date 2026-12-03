// Package filter provides event filtering by time, type, parser, and text.
package filter

import (
	"slices"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Filter specifies criteria for matching events.
type Filter struct {
	StartTime  *time.Time
	EndTime    *time.Time
	DataTypes  []string
	Parsers    []string
	Sources    []string
	Contains   string
	Expression string
}

// Match reports whether the event satisfies all filter criteria.
func (f *Filter) Match(e *event.Event) bool {
	if f == nil {
		return true
	}

	return f.matchTime(e) && f.matchFields(e) && f.matchText(e)
}

func (f *Filter) matchTime(e *event.Event) bool {
	if f.StartTime != nil && e.Timestamp.Before(*f.StartTime) {
		return false
	}

	if f.EndTime != nil && e.Timestamp.After(*f.EndTime) {
		return false
	}

	return true
}

func (f *Filter) matchFields(e *event.Event) bool {
	if len(f.DataTypes) > 0 && !slices.Contains(f.DataTypes, e.DataType) {
		return false
	}

	if len(f.Parsers) > 0 && !slices.Contains(f.Parsers, e.ParserName) {
		return false
	}

	if len(f.Sources) > 0 && !slices.Contains(f.Sources, e.Source) {
		return false
	}

	return true
}

func (f *Filter) matchText(e *event.Event) bool {
	if f.Contains == "" {
		return true
	}

	lower := strings.ToLower(f.Contains)

	return strings.Contains(strings.ToLower(e.Message), lower) ||
		strings.Contains(strings.ToLower(e.Filename), lower) ||
		strings.Contains(strings.ToLower(e.Display), lower)
}
