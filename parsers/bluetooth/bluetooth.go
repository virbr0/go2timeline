// Package bluetooth implements the bluetooth format parser.
package bluetooth

import (
	"context"
	"fmt"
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

// Parser parses bluetooth format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "bluetooth" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "macOS Bluetooth paired devices plist parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "bluetooth") && strings.HasSuffix(lower, ".plist")
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var data map[string]any
	if err := plutil.Decode(r, &data); err != nil {
		return err
	}

	for mac, v := range data {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		dev, ok := v.(map[string]any)
		if !ok {
			continue
		}

		name, _ := dev["Name"].(string)
		extra := map[string]any{
			"device_mac": mac,
			"name":       name,
		}

		if lastInquiry, ok := dev["LastInquiryUpdate"].(time.Time); ok {
			emit(&event.Event{
				Timestamp:     lastInquiry,
				TimestampDesc: "Last Inquiry Update",
				DataType:      "macos:bluetooth:entry",
				Source:        "PLIST",
				SourceLong:    "macOS Bluetooth Paired Devices",
				Message:       fmt.Sprintf("Bluetooth device inquiry: %s (%s)", name, mac),
				Filename:      path,
				Extra:         extra,
			})
		}

		if lastName, ok := dev["LastNameUpdate"].(time.Time); ok {
			emit(&event.Event{
				Timestamp:     lastName,
				TimestampDesc: "Last Name Update",
				DataType:      "macos:bluetooth:entry",
				Source:        "PLIST",
				SourceLong:    "macOS Bluetooth Paired Devices",
				Message:       fmt.Sprintf("Bluetooth device name update: %s (%s)", name, mac),
				Filename:      path,
				Extra:         extra,
			})
		}
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
