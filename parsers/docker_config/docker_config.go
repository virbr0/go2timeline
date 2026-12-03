// Package docker_config implements the docker_config format parser.
package docker_config

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

type containerConfig struct {
	Created time.Time `json:"Created"`
	Name    string    `json:"Name"`
	Image   string    `json:"Image"`
	State   struct {
		StartedAt  time.Time `json:"StartedAt"`
		FinishedAt time.Time `json:"FinishedAt"`
		Status     string    `json:"Status"`
		ExitCode   int       `json:"ExitCode"`
	} `json:"State"`
	Config struct {
		Hostname string   `json:"Hostname"`
		Cmd      []string `json:"Cmd"`
		Image    string   `json:"Image"`
	} `json:"Config"`
	ID string `json:"ID"`
}

// Parser parses docker_config format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "docker_config" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Docker container configuration (config.v2.json)" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	return filepath.Base(path) == "config.v2.json"
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	var cfg containerConfig
	if err := json.NewDecoder(r).Decode(&cfg); err != nil {
		return err
	}

	name := strings.TrimPrefix(cfg.Name, "/")
	cmd := strings.Join(cfg.Config.Cmd, " ")

	base := map[string]any{
		"container_name": name,
		"container_id":   cfg.ID,
		"image":          cfg.Image,
		"hostname":       cfg.Config.Hostname,
		"command":        cmd,
		"status":         cfg.State.Status,
		"exit_code":      cfg.State.ExitCode,
	}

	if !cfg.Created.IsZero() {
		emit(&event.Event{
			Timestamp:     cfg.Created,
			TimestampDesc: "Creation Time",
			DataType:      "docker:container:config",
			Source:        "Docker",
			SourceLong:    "Docker Container Configuration",
			Message:       "Container created: " + name + " (" + cfg.Image + ")",
			Hostname:      cfg.Config.Hostname,
			Filename:      path,
			Extra:         copyMap(base),
		})
	}

	if !cfg.State.StartedAt.IsZero() {
		emit(&event.Event{
			Timestamp:     cfg.State.StartedAt,
			TimestampDesc: "Start Time",
			DataType:      "docker:container:config",
			Source:        "Docker",
			SourceLong:    "Docker Container Configuration",
			Message:       "Container started: " + name,
			Hostname:      cfg.Config.Hostname,
			Filename:      path,
			Extra:         copyMap(base),
		})
	}

	if !cfg.State.FinishedAt.IsZero() && cfg.State.FinishedAt.Year() > 1 {
		emit(&event.Event{
			Timestamp:     cfg.State.FinishedAt,
			TimestampDesc: "End Time",
			DataType:      "docker:container:config",
			Source:        "Docker",
			SourceLong:    "Docker Container Configuration",
			Message:       fmt.Sprintf("Container finished: %s (exit %d)", name, cfg.State.ExitCode),
			Hostname:      cfg.Config.Hostname,
			Filename:      path,
			Extra:         copyMap(base),
		})
	}

	return nil
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	maps.Copy(out, m)

	return out
}

var _ parser.FileEntryParser = (*Parser)(nil)
