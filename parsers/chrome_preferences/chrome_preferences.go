// Package chrome_preferences implements the chrome_preferences format parser.
package chrome_preferences

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses chrome_preferences format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "chrome_preferences" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Chrome/Chromium Preferences JSON parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	base := filepath.Base(path)
	if base != "Preferences" && base != "Secure Preferences" {
		return false
	}

	if len(header) > 0 {
		return header[0] == '{'
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	var prefs map[string]any
	if err := json.Unmarshal(data, &prefs); err != nil {
		return err
	}

	profile, _ := prefs["profile"].(map[string]any)
	if profile == nil {
		return nil
	}

	p.emitProfileCreation(profile, path, emit)
	p.emitAccounts(prefs, path, emit)
	p.emitExtensions(prefs, path, emit)

	return nil
}

func (p *Parser) emitAccounts(prefs map[string]any, path string, emit func(*event.Event)) {
	accounts, ok := prefs["account_info"].([]any)
	if !ok {
		return
	}

	for _, a := range accounts {
		acct, ok := a.(map[string]any)
		if !ok {
			continue
		}

		email, _ := acct["email"].(string)
		if email != "" {
			emit(&event.Event{
				Timestamp:     time.Time{},
				TimestampDesc: "Not a time",
				DataType:      "chrome:preferences:entry",
				Source:        "Chrome",
				SourceLong:    "Chrome Preferences",
				Message:       "Account configured: " + email,
				Username:      email,
				Filename:      path,
			})
		}
	}
}

func (p *Parser) emitExtensions(prefs map[string]any, path string, emit func(*event.Event)) {
	extensions, _ := prefs["extensions"].(map[string]any)
	if extensions == nil {
		return
	}

	settings, _ := extensions["settings"].(map[string]any)
	for extID, extData := range settings {
		ext, ok := extData.(map[string]any)
		if !ok {
			continue
		}

		manifest, _ := ext["manifest"].(map[string]any)
		name, _ := manifest["name"].(string)
		version, _ := manifest["version"].(string)
		installTimeStr, _ := ext["install_time"].(string)

		if installTimeStr == "" {
			continue
		}

		microseconds, err := strconv.ParseInt(installTimeStr, 10, 64)
		if err != nil {
			continue
		}

		ts := webkitToTime(microseconds)
		if ts.IsZero() {
			continue
		}

		msg := fmt.Sprintf("Extension installed: %s (%s) v%s", name, extID, version)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Creation Time",
			DataType:      "chrome:preferences:entry",
			Source:        "Chrome",
			SourceLong:    "Chrome Preferences",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"extension_id":      extID,
				"extension_name":    name,
				"extension_version": version,
			},
		})
	}
}

var webkitEpoch = time.Date(1601, 1, 1, 0, 0, 0, 0, time.UTC)

func webkitToTime(microseconds int64) time.Time {
	if microseconds <= 0 {
		return time.Time{}
	}

	return webkitEpoch.Add(time.Duration(microseconds) * time.Microsecond)
}

func (p *Parser) emitProfileCreation(profile map[string]any, path string, emit func(*event.Event)) {
	creationTimeStr, ok := profile["creation_time"].(string)
	if !ok {
		return
	}

	microseconds, err := strconv.ParseInt(creationTimeStr, 10, 64)
	if err != nil {
		return
	}

	ts := webkitToTime(microseconds)
	if ts.IsZero() {
		return
	}

	version, _ := profile["created_by_version"].(string)
	name, _ := profile["name"].(string)

	msg := "Chrome profile created"
	if name != "" {
		msg += ": " + name
	}

	if version != "" {
		msg += " (v" + version + ")"
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Creation Time",
		DataType:      "chrome:preferences:entry",
		Source:        "Chrome",
		SourceLong:    "Chrome Preferences",
		Message:       msg,
		Filename:      path,
		Extra: map[string]any{
			"profile_name":   name,
			"chrome_version": version,
		},
	})
}

var _ parser.FileEntryParser = (*Parser)(nil)
