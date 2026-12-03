// Package safari_plist implements the safari_plist format parser.
package safari_plist

import (
	"context"
	"fmt"
	"io"
	"strings"

	plutil "github.com/go2timeline/go2timeline/parsers/plist"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&HistoryParser{})
	registry.Register(&DownloadsParser{})
}

// --- Safari History Plist ---

// HistoryParser parses safari_plist history files.
type HistoryParser struct{}

// Name returns the parser name.
func (p *HistoryParser) Name() string { return "safari_history_plist" }

// Description returns a human-readable description.
func (p *HistoryParser) Description() string { return "Safari history plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *HistoryParser) CanParse(path string, _ []byte) bool {
	name := strings.ToLower(path)
	base := name[strings.LastIndex(name, "/")+1:]

	return base == "history.plist"
}

// Parse extracts events from the given file.
func (p *HistoryParser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	items, ok := data["WebHistoryDates"].([]any)
	if !ok {
		return nil
	}

	for _, item := range items {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m, ok := item.(map[string]any)
		if !ok {
			continue
		}

		url, _ := m[""].(string)
		if u, ok := m["URL"].(string); ok {
			url = u
		}

		title, _ := m["title"].(string)

		visitCount := 0
		if vc, ok := m["visitCount"].(uint64); ok {
			visitCount = int(min(vc, uint64(1<<31-1)))
		}

		var lastVisitSec float64
		if lv, ok := m["lastVisitedDate"].(string); ok {
			_, _ = fmt.Sscanf(lv, "%f", &lastVisitSec)
		} else if lv, ok := m["lastVisitedDate"].(float64); ok {
			lastVisitSec = lv
		}

		if lastVisitSec == 0 {
			continue
		}

		ts := plutil.TimeFromMacAbsolute(lastVisitSec)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Last Visited Time",
			DataType:      "safari:history:plist",
			Source:        "WEBHIST",
			SourceLong:    "Safari History (plist)",
			Message:       fmt.Sprintf("%s (%s)", title, url),
			Filename:      path,
			Extra: map[string]any{
				"url":         url,
				"title":       title,
				"visit_count": visitCount,
			},
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*HistoryParser)(nil)

// --- Safari Downloads Plist ---

// DownloadsParser parses safari_plist download records.
type DownloadsParser struct{}

// Name returns the parser name.
func (p *DownloadsParser) Name() string { return "safari_downloads_plist" }

// Description returns a human-readable description.
func (p *DownloadsParser) Description() string { return "Safari downloads plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *DownloadsParser) CanParse(path string, _ []byte) bool {
	name := strings.ToLower(path)
	base := name[strings.LastIndex(name, "/")+1:]

	return base == "downloads.plist"
}

// Parse extracts events from the given file.
func (p *DownloadsParser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	items, ok := data["DownloadHistory"].([]any)
	if !ok {
		return nil
	}

	for _, item := range items {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m, ok := item.(map[string]any)
		if !ok {
			continue
		}

		url, _ := m["DownloadEntryURL"].(string)
		extra := map[string]any{"url": url}

		if path, ok := m["DownloadEntryPath"].(string); ok {
			extra["download_path"] = path
		}

		if ident, ok := m["DownloadEntryIdentifier"].(string); ok {
			extra["identifier"] = ident
		}

		var addedSec float64
		if lv, ok := m["DownloadEntryDateAddedKey"].(float64); ok {
			addedSec = lv
		} else if lv, ok := m["DownloadEntryDateAddedKey"].(string); ok {
			_, _ = fmt.Sscanf(lv, "%f", &addedSec)
		}

		if addedSec == 0 {
			continue
		}

		ts := plutil.TimeFromMacAbsolute(addedSec)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Date Added",
			DataType:      "safari:downloads:plist",
			Source:        "WEBHIST",
			SourceLong:    "Safari Downloads (plist)",
			Message:       "Downloaded: " + url,
			Filename:      path,
			Extra:         extra,
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*DownloadsParser)(nil)
