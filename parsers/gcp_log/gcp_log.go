// Package gcp_log implements the gcp_log format parser.
package gcp_log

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

type logEntry struct {
	Timestamp   string `json:"timestamp"`
	ReceiveTime string `json:"receiveTimestamp"`
	Severity    string `json:"severity"`
	LogName     string `json:"logName"`
	TextPayload string `json:"textPayload"`
	InsertID    string `json:"insertId"`
	Resource    struct {
		Type   string            `json:"type"`
		Labels map[string]string `json:"labels"`
	} `json:"resource"`
	Labels       map[string]string `json:"labels"`
	JSONPayload  map[string]any    `json:"jsonPayload"`
	ProtoPayload struct {
		MethodName   string `json:"methodName"`
		ServiceName  string `json:"serviceName"`
		ResourceName string `json:"resourceName"`
	} `json:"protoPayload"`
	HTTPRequest struct {
		RequestMethod string `json:"requestMethod"`
		RequestURL    string `json:"requestUrl"`
		Status        int    `json:"status"`
		UserAgent     string `json:"userAgent"`
		RemoteIP      string `json:"remoteIp"`
	} `json:"httpRequest"`
}

// Parser parses gcp_log format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "gcp_log" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "GCP Cloud Logging JSON parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(_ string, header []byte) bool {
	if len(header) == 0 {
		return false
	}

	s := string(header)

	return strings.Contains(s, `"logName"`) && strings.Contains(s, `"projects/`)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(ctx context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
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

		p.parseLine(line, path, emit)
	}

	return scanner.Err()
}

func (p *Parser) parseLine(line, path string, emit func(*event.Event)) {
	var entry logEntry
	if err := json.Unmarshal([]byte(line), &entry); err != nil || entry.LogName == "" {
		return
	}

	tsStr := entry.Timestamp
	if tsStr == "" {
		tsStr = entry.ReceiveTime
	}

	ts, _ := time.Parse(time.RFC3339Nano, tsStr)
	if ts.IsZero() {
		return
	}

	emit(&event.Event{
		Timestamp:     ts,
		TimestampDesc: "Content Modification Time",
		DataType:      "gcp:log:entry",
		Source:        "GCP",
		SourceLong:    "GCP Cloud Logging",
		Message:       buildMessage(&entry),
		Filename:      path,
		Extra:         buildGCPExtra(&entry),
	})
}

func buildMessage(entry *logEntry) string {
	if entry.TextPayload != "" {
		return entry.TextPayload
	}

	if entry.ProtoPayload.MethodName != "" {
		return fmt.Sprintf("%s.%s on %s",
			entry.ProtoPayload.ServiceName, entry.ProtoPayload.MethodName,
			entry.ProtoPayload.ResourceName)
	}

	if entry.HTTPRequest.RequestURL != "" {
		return fmt.Sprintf("%s %s %d",
			entry.HTTPRequest.RequestMethod, entry.HTTPRequest.RequestURL,
			entry.HTTPRequest.Status)
	}

	if b, err := json.Marshal(entry.JSONPayload); err == nil {
		return string(b)
	}

	return ""
}

func buildGCPExtra(entry *logEntry) map[string]any {
	extra := map[string]any{
		"log_name":      entry.LogName,
		"severity":      entry.Severity,
		"insert_id":     entry.InsertID,
		"resource_type": entry.Resource.Type,
	}

	for k, v := range entry.Resource.Labels {
		extra["resource_"+k] = v
	}

	for k, v := range entry.Labels {
		extra["label_"+k] = v
	}

	if entry.HTTPRequest.RemoteIP != "" {
		extra["remote_ip"] = entry.HTTPRequest.RemoteIP
		extra["user_agent"] = entry.HTTPRequest.UserAgent
	}

	return extra
}

var _ parser.FileEntryParser = (*Parser)(nil)
