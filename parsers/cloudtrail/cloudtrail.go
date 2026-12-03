// Package cloudtrail implements the cloudtrail format parser.
package cloudtrail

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

type record struct {
	EventTime         string       `json:"eventTime"`
	EventName         string       `json:"eventName"`
	EventSource       string       `json:"eventSource"`
	AWSRegion         string       `json:"awsRegion"`
	SourceIPAddress   string       `json:"sourceIPAddress"`
	UserAgent         string       `json:"userAgent"`
	EventID           string       `json:"eventID"`
	EventType         string       `json:"eventType"`
	ErrorCode         string       `json:"errorCode"`
	ErrorMessage      string       `json:"errorMessage"`
	UserIdentity      userID       `json:"userIdentity"`
	RequestParameters any          `json:"requestParameters"`
	ResponseElements  any          `json:"responseElements"`
	Resources         []ctResource `json:"resources"`
}

type userID struct {
	Type        string `json:"type"`
	ARN         string `json:"arn"`
	AccountID   string `json:"accountId"`
	PrincipalID string `json:"principalId"`
	UserName    string `json:"userName"`
}

type ctResource struct {
	ARN  string `json:"ARN"`
	Type string `json:"type"`
}

type wrapper struct {
	Records []record `json:"Records"`
}

// Parser parses cloudtrail format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "cloudtrail" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "AWS CloudTrail JSON log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, header []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "cloudtrail") && (strings.HasSuffix(lower, ".json") || strings.HasSuffix(lower, ".jsonl")) {
		return true
	}

	if len(header) > 20 {
		s := string(header)
		return strings.Contains(s, `"Records"`) && strings.Contains(s, `"eventVersion"`)
	}

	return false
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	var w wrapper
	if err := json.Unmarshal(data, &w); err == nil && len(w.Records) > 0 {
		for _, rec := range w.Records {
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

		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}

		emitRecord(path, rec, emit)
	}

	return scanner.Err()
}

func emitRecord(path string, rec record, emit func(*event.Event)) {
	ts, _ := time.Parse(time.RFC3339Nano, rec.EventTime)
	if ts.IsZero() {
		ts, _ = time.Parse("2006-01-02T15:04:05Z", rec.EventTime)
	}

	if ts.IsZero() {
		return
	}

	msg := fmt.Sprintf("%s %s", rec.EventSource, rec.EventName)
	if rec.ErrorCode != "" {
		msg += " [" + rec.ErrorCode + "]"
	}

	user := rec.UserIdentity.ARN
	if user == "" {
		user = rec.UserIdentity.UserName
	}

	extra := map[string]any{
		"event_id":      rec.EventID,
		"event_type":    rec.EventType,
		"event_source":  rec.EventSource,
		"event_name":    rec.EventName,
		"aws_region":    rec.AWSRegion,
		"source_ip":     rec.SourceIPAddress,
		"user_agent":    rec.UserAgent,
		"user_identity": rec.UserIdentity.Type,
		"user_arn":      rec.UserIdentity.ARN,
		"account_id":    rec.UserIdentity.AccountID,
		"error_code":    rec.ErrorCode,
		"error_message": rec.ErrorMessage,
	}
	if len(rec.Resources) > 0 {
		arns := make([]string, 0, len(rec.Resources))
		for _, res := range rec.Resources {
			arns = append(arns, res.ARN)
		}

		extra["resource_arns"] = arns
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Content Modification Time",
		DataType:      "aws:cloudtrail:entry",
		Source:        "CloudTrail",
		SourceLong:    "AWS CloudTrail Log",
		Message:       msg,
		Username:      user,
		Filename:      path,
		Extra:         extra,
	})
}

var _ parser.FileEntryParser = (*Parser)(nil)
