// Package adx provides ADX (Azure Data Explorer) JSONL output with Kusto schema.
package adx

import (
	"encoding/json"
	"io"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
)

// Record is a single ADX-formatted event row.
type Record struct {
	Timestamp     string `json:"Timestamp"`
	TimestampDesc string `json:"TimestampDesc"`
	Hostname      string `json:"Hostname"`
	Source        string `json:"Source"`
	SourceLong    string `json:"SourceLong"`
	DataType      string `json:"DataType"`
	Message       string `json:"Message"`
	Filename      string `json:"Filename"`
	Username      string `json:"Username"`
	Parser        string `json:"Parser"`
	INode         int64  `json:"INode,omitempty"`
	Display       string `json:"Display,omitempty"`
	Extra         string `json:"Extra,omitempty"`
}

// Module writes events as ADX-ingestable JSONL.
type Module struct {
	w   io.Writer
	enc *json.Encoder
}

// New creates an ADX output module.
func New() *Module { return &Module{} }

// Name returns the output format name.
func (m *Module) Name() string { return "adx" }

// Open initializes the JSON encoder on the given writer.
func (m *Module) Open(w io.Writer) error {
	m.w = w
	m.enc = json.NewEncoder(w)
	m.enc.SetEscapeHTML(false)

	return nil
}

// WriteHeader is a no-op for JSONL output.
func (m *Module) WriteHeader() error { return nil }

// WriteEvent encodes a single event as an ADX JSON record.
func (m *Module) WriteEvent(e *event.Event) error {
	var extra string

	if len(e.Extra) > 0 {
		b, _ := json.Marshal(e.Extra)
		extra = string(b)
	}

	return m.enc.Encode(&Record{
		Timestamp:     e.Timestamp.Format(time.RFC3339Nano),
		TimestampDesc: e.TimestampDesc,
		Hostname:      e.Hostname,
		Source:        e.Source,
		SourceLong:    e.SourceLong,
		DataType:      e.DataType,
		Message:       e.Message,
		Filename:      e.Filename,
		Username:      e.Username,
		Parser:        e.ParserName,
		INode:         e.INode,
		Display:       e.Display,
		Extra:         extra,
	})
}

// WriteFooter is a no-op for JSONL output.
func (m *Module) WriteFooter() error { return nil }

// Close is a no-op for JSONL output.
func (m *Module) Close() error { return nil }

// KustoCreateTable is the Kusto command to create the Timeline table.
const KustoCreateTable = `.create table Timeline (
    Timestamp: datetime,
    TimestampDesc: string,
    Hostname: string,
    Source: string,
    SourceLong: string,
    DataType: string,
    Message: string,
    Filename: string,
    Username: string,
    Parser: string,
    INode: long,
    Display: string,
    Extra: dynamic
)`

// KustoMapping is the Kusto command to create the JSON ingestion mapping.
const KustoMapping = `.create table Timeline ingestion json mapping 'TimelineMapping'
'['
'  {"column":"Timestamp",     "path":"$.Timestamp",     "datatype":"datetime"},'
'  {"column":"TimestampDesc", "path":"$.TimestampDesc", "datatype":"string"},'
'  {"column":"Hostname",      "path":"$.Hostname",      "datatype":"string"},'
'  {"column":"Source",        "path":"$.Source",        "datatype":"string"},'
'  {"column":"SourceLong",    "path":"$.SourceLong",    "datatype":"string"},'
'  {"column":"DataType",      "path":"$.DataType",      "datatype":"string"},'
'  {"column":"Message",       "path":"$.Message",       "datatype":"string"},'
'  {"column":"Filename",      "path":"$.Filename",      "datatype":"string"},'
'  {"column":"Username",      "path":"$.Username",      "datatype":"string"},'
'  {"column":"Parser",        "path":"$.Parser",        "datatype":"string"},'
'  {"column":"INode",         "path":"$.INode",         "datatype":"long"},'
'  {"column":"Display",       "path":"$.Display",       "datatype":"string"},'
'  {"column":"Extra",         "path":"$.Extra",         "datatype":"dynamic"}'
']'`
