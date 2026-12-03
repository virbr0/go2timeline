// Package azure_activity implements the azure_activity format parser.
package azure_activity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

type activityRecord struct {
	Time            string `json:"time"`
	OperationName   string `json:"operationName"`
	Category        string `json:"category"`
	ResultType      string `json:"resultType"`
	ResultSignature string `json:"resultSignature"`
	CallerIPAddress string `json:"callerIpAddress"`
	Level           string `json:"level"`
	ResourceID      string `json:"resourceId"`
	CorrelationID   string `json:"correlationId"`
	Identity        any    `json:"identity"`
	Properties      any    `json:"properties"`
}

type wrapper struct {
	Records []activityRecord `json:"records"`
}

// Parser parses azure_activity format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "azure_activity" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Azure Activity Log JSON parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if (strings.Contains(lower, "activity") || strings.Contains(lower, "audit")) &&
		strings.HasSuffix(lower, ".json") {
		if len(header) > 10 {
			s := string(header)
			return strings.Contains(s, `"operationName"`)
		}
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	records, err := decodeRecords(r)
	if err != nil {
		return err
	}

	for _, rec := range records {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		ts, _ := time.Parse(time.RFC3339Nano, rec.Time)
		if ts.IsZero() {
			continue
		}

		msg := fmt.Sprintf("%s [%s]", rec.OperationName, rec.ResultType)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "azure:activity:entry",
			Source:        "Azure",
			SourceLong:    "Azure Activity Log",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"operation_name": rec.OperationName,
				"category":       rec.Category,
				"result_type":    rec.ResultType,
				"caller_ip":      rec.CallerIPAddress,
				"level":          rec.Level,
				"resource_id":    rec.ResourceID,
				"correlation_id": rec.CorrelationID,
			},
		})
	}

	return nil
}

func decodeRecords(r io.ReadSeeker) ([]activityRecord, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	var w wrapper
	if err := json.Unmarshal(data, &w); err == nil && len(w.Records) > 0 {
		return w.Records, nil
	}

	var arr []activityRecord
	if err := json.Unmarshal(data, &arr); err == nil {
		return arr, nil
	}

	var single activityRecord
	if err := json.Unmarshal(data, &single); err == nil && single.OperationName != "" {
		return []activityRecord{single}, nil
	}

	return nil, errors.New("unrecognized Azure activity log format")
}

var _ parser.FileEntryParser = (*Parser)(nil)
