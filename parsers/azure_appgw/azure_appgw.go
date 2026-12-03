// Package azure_appgw implements the azure_appgw format parser.
package azure_appgw

import (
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

type appgwRecord struct {
	Time          string `json:"time"`
	OperationName string `json:"operationName"`
	Category      string `json:"category"`
	Properties    struct {
		InstanceID    string  `json:"instanceId"`
		ClientIP      string  `json:"clientIp"`
		ClientPort    int     `json:"clientPort"`
		HTTPMethod    string  `json:"httpMethod"`
		RequestURI    string  `json:"requestUri"`
		UserAgent     string  `json:"userAgent"`
		HTTPStatus    int     `json:"httpStatus"`
		HTTPVersion   string  `json:"httpVersion"`
		Host          string  `json:"host"`
		ServerRouted  string  `json:"serverRouted"`
		TimeTaken     float64 `json:"timeTaken"`
		SslEnabled    string  `json:"sslEnabled"`
		ReceivedBytes int64   `json:"receivedBytes"`
		SentBytes     int64   `json:"sentBytes"`
	} `json:"properties"`
	ResourceID string `json:"resourceId"`
}

type wrapper struct {
	Records []appgwRecord `json:"records"`
}

// Parser parses azure_appgw format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "azure_appgw" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Azure Application Gateway access log parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	lower := strings.ToLower(path)
	if strings.Contains(lower, "applicationgateway") || strings.Contains(lower, "appgw") {
		return strings.HasSuffix(lower, ".json")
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
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}

	for _, rec := range w.Records {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		ts, _ := time.Parse(time.RFC3339Nano, rec.Time)
		if ts.IsZero() {
			continue
		}

		props := rec.Properties
		msg := fmt.Sprintf("%s %s %d (%.1fms)",
			props.HTTPMethod, props.RequestURI, props.HTTPStatus, props.TimeTaken*1000)

		emit(&event.Event{
			Timestamp:     ts,
			TimestampDesc: "Content Modification Time",
			DataType:      "azure:appgw:entry",
			Source:        "Azure",
			SourceLong:    "Azure Application Gateway Access Log",
			Message:       msg,
			Filename:      path,
			Extra: map[string]any{
				"client_ip":      props.ClientIP,
				"client_port":    props.ClientPort,
				"http_method":    props.HTTPMethod,
				"request_uri":    props.RequestURI,
				"http_status":    props.HTTPStatus,
				"user_agent":     props.UserAgent,
				"host":           props.Host,
				"server_routed":  props.ServerRouted,
				"time_taken":     props.TimeTaken,
				"received_bytes": props.ReceivedBytes,
				"sent_bytes":     props.SentBytes,
				"resource_id":    rec.ResourceID,
			},
		})
	}

	return nil
}

var _ parser.FileEntryParser = (*Parser)(nil)
