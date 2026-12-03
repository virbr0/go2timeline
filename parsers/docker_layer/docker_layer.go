// Package docker_layer implements the docker_layer format parser.
package docker_layer

import (
	"context"
	"encoding/json"
	"io"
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

type layerConfig struct {
	Created   string `json:"created"`
	CreatedBy string `json:"created_by"`
	Author    string `json:"author"`
	Comment   string `json:"comment"`
}

type imageManifest struct {
	Created      string        `json:"created"`
	Author       string        `json:"author"`
	Architecture string        `json:"architecture"`
	OS           string        `json:"os"`
	History      []layerConfig `json:"history"`
}

// Parser parses docker_layer format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "docker_layer" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Docker image layer configuration" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	if filepath.Base(path) == "json" {
		return true
	}

	if len(header) > 10 && header[0] == '{' {
		s := string(header)
		return strings.Contains(s, `"created"`) && strings.Contains(s, `"created_by"`)
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	var manifest imageManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		var single layerConfig
		if err2 := json.Unmarshal(data, &single); err2 != nil {
			return err
		}

		emitLayer(path, single, 0, emit)

		return nil
	}

	for i, layer := range manifest.History {
		if layer.Created == "" {
			layer.Created = manifest.Created
		}

		if layer.Author == "" {
			layer.Author = manifest.Author
		}

		emitLayer(path, layer, i, emit)
	}

	if len(manifest.History) == 0 && manifest.Created != "" {
		ts, _ := time.Parse(time.RFC3339Nano, manifest.Created)
		if !ts.IsZero() {
			emit(&event.Event{
				Timestamp:     ts,
				TimestampDesc: "Creation Time",
				DataType:      "docker:layer:config",
				Source:        "Docker",
				SourceLong:    "Docker Image Layer",
				Message:       "Docker image created",
				Filename:      path,
				Extra: map[string]any{
					"author":       manifest.Author,
					"architecture": manifest.Architecture,
					"os":           manifest.OS,
				},
			})
		}
	}

	return nil
}

func emitLayer(path string, layer layerConfig, index int, emit func(*event.Event)) {
	ts, _ := time.Parse(time.RFC3339Nano, layer.Created)
	if ts.IsZero() {
		return
	}

	cmd := layer.CreatedBy
	if len(cmd) > 200 {
		cmd = cmd[:200] + "..."
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Creation Time",
		DataType:      "docker:layer:config",
		Source:        "Docker",
		SourceLong:    "Docker Image Layer",
		Message:       cmd,
		Filename:      path,
		Extra: map[string]any{
			"layer_index": index,
			"author":      layer.Author,
			"comment":     layer.Comment,
			"created_by":  layer.CreatedBy,
		},
	})
}

var _ parser.FileEntryParser = (*Parser)(nil)
