// Package airport implements the airport format parser.
package airport

import (
	"context"
	"io"
	"strings"
	"time"

	plutil "github.com/go2timeline/go2timeline/parsers/plist"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses airport format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "airport" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS AirPort (Wi-Fi) known networks plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)

	return strings.Contains(lower, "airport.preferences.plist") ||
		(strings.Contains(lower, "airport") && strings.HasSuffix(lower, ".plist"))
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	networks, _ := extractNetworks(data)
	for _, net := range networks {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		m, ok := net.(map[string]any)
		if !ok {
			continue
		}

		ssid, _ := m["SSIDString"].(string)
		extra := map[string]any{"ssid": ssid}

		if secType, ok := m["SecurityType"].(string); ok {
			extra["security_type"] = secType
		}

		if lastConn, ok := m["lastConnected"].(time.Time); ok {
			emit(&event.Event{
				Timestamp:     lastConn,
				TimestampDesc: "Last Connected Time",
				DataType:      "macos:airport:entry",
				Source:        "PLIST",
				SourceLong:    "macOS AirPort Known Networks",
				Message:       "Connected to Wi-Fi network: " + ssid,
				Filename:      path,
				Extra:         extra,
			})
		}

		if lastAutoJoin, ok := m["lastAutoJoinAt"].(time.Time); ok {
			emit(&event.Event{
				Timestamp:     lastAutoJoin,
				TimestampDesc: "Last Auto Join Time",
				DataType:      "macos:airport:entry",
				Source:        "PLIST",
				SourceLong:    "macOS AirPort Known Networks",
				Message:       "Auto-joined Wi-Fi network: " + ssid,
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return nil
}

func extractNetworks(data map[string]any) ([]any, bool) {
	if arr, ok := data["KnownNetworks"].(map[string]any); ok {
		result := make([]any, 0, len(arr))
		for _, v := range arr {
			result = append(result, v)
		}

		return result, true
	}

	if arr, ok := data["RememberedNetworks"].([]any); ok {
		return arr, true
	}

	return nil, false
}

var _ parser.FileEntryParser = (*Parser)(nil)
