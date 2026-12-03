// Package m365_audit implements the m365_audit format parser.
package m365_audit

import (
	"bufio"
	"context"
	"encoding/json"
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

type auditRecord struct {
	CreationTime   string `json:"CreationTime"`
	Operation      string `json:"Operation"`
	UserID         string `json:"UserId"`
	ClientIP       string `json:"ClientIP"`
	Workload       string `json:"Workload"`
	ResultStatus   string `json:"ResultStatus"`
	ObjectID       string `json:"ObjectId"`
	ItemType       string `json:"ItemType"`
	ID             string `json:"Id"`
	RecordType     int    `json:"RecordType"`
	OrganizationID string `json:"OrganizationId"`
}

// Parser parses m365_audit format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "m365_audit" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Microsoft 365 Unified Audit Log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(_ string, header []byte) bool {
	if len(header) == 0 {
		return false
	}

	s := string(header)

	return strings.Contains(s, `"CreationTime"`) && strings.Contains(s, `"Workload"`)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	var records []auditRecord
	if err := json.Unmarshal(data, &records); err == nil && len(records) > 0 {
		for _, rec := range records {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			emitRecord(path, rec, emit)
		}

		return nil
	}

	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var rec auditRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}

		emitRecord(path, rec, emit)
	}

	return scanner.Err()
}

func emitRecord(path string, rec auditRecord, emit func(*event.Event)) {
	var ts time.Time

	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05.0000000",
		"2006-01-02T15:04:05.0000000Z",
	} {
		if t, err := time.Parse(layout, rec.CreationTime); err == nil {
			ts = t
			break
		}
	}

	if ts.IsZero() {
		return
	}

	msg := fmt.Sprintf("%s: %s", rec.Workload, rec.Operation)
	if rec.ObjectID != "" {
		msg += " on " + rec.ObjectID
	}

	if rec.ResultStatus != "" {
		msg += " [" + rec.ResultStatus + "]"
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Content Modification Time",
		DataType:      "m365:audit:entry",
		Source:        "M365",
		SourceLong:    "Microsoft 365 Unified Audit Log",
		Message:       msg,
		Username:      rec.UserID,
		Filename:      path,
		Extra: map[string]any{
			"operation":       rec.Operation,
			"workload":        rec.Workload,
			"result_status":   rec.ResultStatus,
			"object_id":       rec.ObjectID,
			"client_ip":       rec.ClientIP,
			"record_type":     rec.RecordType,
			"item_type":       rec.ItemType,
			"record_id":       rec.ID,
			"organization_id": rec.OrganizationID,
		},
	})
}

var _ parser.FileEntryParser = (*Parser)(nil)
