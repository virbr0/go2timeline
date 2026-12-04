// Package sqlite implements timeline event storage backed by SQLite.
package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/storage"

	_ "github.com/mattn/go-sqlite3" // register sqlite3 driver
)

// Store is the SQLite-backed timeline storage.
type Store struct {
	db      *sql.DB
	path    string
	tx      *sql.Tx
	stmt    *sql.Stmt
	jsonBuf bytes.Buffer
	enc     *json.Encoder
}

// New creates a new sqlite instance.
func New() *Store {
	s := &Store{}
	s.enc = json.NewEncoder(&s.jsonBuf)
	s.enc.SetEscapeHTML(false)

	return s
}

// Open opens the SQLite database at the given path.
func (s *Store) Open(path string) error {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	s.db = db
	s.path = path

	return s.createTables()
}

func (s *Store) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp INTEGER NOT NULL,
		timestamp_desc TEXT NOT NULL,
		data_type TEXT NOT NULL,
		source TEXT NOT NULL,
		source_long TEXT NOT NULL,
		message TEXT NOT NULL,
		filename TEXT,
		hostname TEXT,
		username TEXT,
		inode INTEGER,
		display TEXT,
		extra TEXT,
		uuid TEXT,
		parser_name TEXT,
		pathspec TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
	CREATE INDEX IF NOT EXISTS idx_events_data_type ON events(data_type);
	CREATE INDEX IF NOT EXISTS idx_events_parser ON events(parser_name);

	CREATE TABLE IF NOT EXISTS session_info (
		key TEXT PRIMARY KEY,
		value TEXT
	);
	`
	_, err := s.db.ExecContext(context.Background(), schema)

	return err
}

// BeginBatch starts a new batch transaction.
func (s *Store) BeginBatch() error {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}

	s.tx = tx

	s.stmt, err = tx.PrepareContext(context.Background(), `INSERT INTO events
		(timestamp, timestamp_desc, data_type, source, source_long, message,
		 filename, hostname, username, inode, display, extra, uuid, parser_name, pathspec)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	return nil
}

// CommitBatch commits the current batch transaction.
// Returns nil if no transaction is active.
func (s *Store) CommitBatch() error {
	if s.stmt != nil {
		_ = s.stmt.Close()
		s.stmt = nil
	}

	if s.tx == nil {
		return nil
	}

	err := s.tx.Commit()
	s.tx = nil

	return err
}

func (s *Store) marshalJSON(v any) string {
	s.jsonBuf.Reset()
	_ = s.enc.Encode(v)

	b := s.jsonBuf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}

	return string(b)
}

// WriteEvent writes a single event to storage.
func (s *Store) WriteEvent(_ context.Context, e *event.Event) error {
	var extraStr, pathspecStr string
	if len(e.Extra) > 0 {
		extraStr = s.marshalJSON(e.Extra)
	}

	if e.PathSpec != nil {
		pathspecStr = s.marshalJSON(e.PathSpec)
	}

	stmt := s.stmt
	if stmt == nil {
		var err error

		stmt, err = s.db.PrepareContext(context.Background(), `INSERT INTO events
			(timestamp, timestamp_desc, data_type, source, source_long, message,
			 filename, hostname, username, inode, display, extra, uuid, parser_name, pathspec)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer func() { _ = stmt.Close() }()
	}

	_, err := stmt.ExecContext(context.Background(),
		e.Timestamp.UnixMicro(),
		e.TimestampDesc,
		e.DataType,
		e.Source,
		e.SourceLong,
		e.Message,
		e.Filename,
		e.Hostname,
		e.Username,
		e.INode,
		e.Display,
		extraStr,
		e.UUID,
		e.ParserName,
		pathspecStr,
	)

	return err
}

// WriteSessionStart records session start metadata.
func (s *Store) WriteSessionStart(info *storage.SessionInfo) error {
	return s.writeSessionInfo(info, "start")
}

// WriteSessionEnd records session end metadata.
func (s *Store) WriteSessionEnd(info *storage.SessionInfo) error {
	return s.writeSessionInfo(info, "end")
}

func (s *Store) writeSessionInfo(info *storage.SessionInfo, phase string) error {
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(context.Background(),
		"INSERT OR REPLACE INTO session_info (key, value) VALUES (?, ?)",
		fmt.Sprintf("session_%s_%s", phase, time.Now().Format(time.RFC3339)),
		string(data),
	)

	return err
}

// ReadEvents iterates over stored events.
func (s *Store) ReadEvents(_ context.Context, emit func(*event.Event) bool) error {
	rows, err := s.db.QueryContext(context.Background(), `SELECT timestamp, timestamp_desc, data_type, source, source_long,
		message, filename, hostname, username, inode, display, extra, uuid, parser_name, pathspec
		FROM events ORDER BY timestamp ASC`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			ts                                                            int64
			tsDesc, dataType, source, sourceLong, message                 string
			filename, hostname, username, display, extraStr, uuid, parser sql.NullString
			pathspecStr                                                   sql.NullString
			inode                                                         sql.NullInt64
		)

		err := rows.Scan(&ts, &tsDesc, &dataType, &source, &sourceLong, &message,
			&filename, &hostname, &username, &inode, &display, &extraStr, &uuid, &parser, &pathspecStr)
		if err != nil {
			return err
		}

		e := &event.Event{
			Timestamp:     time.UnixMicro(ts),
			TimestampDesc: tsDesc,
			DataType:      dataType,
			Source:        source,
			SourceLong:    sourceLong,
			Message:       message,
			Filename:      filename.String,
			Hostname:      hostname.String,
			Username:      username.String,
			INode:         inode.Int64,
			Display:       display.String,
			UUID:          uuid.String,
			ParserName:    parser.String,
		}

		if extraStr.Valid && extraStr.String != "" {
			_ = json.Unmarshal([]byte(extraStr.String), &e.Extra)
		}

		if pathspecStr.Valid && pathspecStr.String != "" {
			e.PathSpec = &event.PathSpec{}
			_ = json.Unmarshal([]byte(pathspecStr.String), e.PathSpec)
		}

		if !emit(e) {
			break
		}
	}

	return rows.Err()
}

// GetSessionInfo returns the stored session metadata.
func (s *Store) GetSessionInfo() (*storage.SessionInfo, error) {
	rows, err := s.db.QueryContext(context.Background(), "SELECT key, value FROM session_info ORDER BY key DESC LIMIT 1")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	if rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}

		info := &storage.SessionInfo{}
		if err := json.Unmarshal([]byte(value), info); err != nil {
			return nil, err
		}

		return info, rows.Err()
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nil, errors.New("no session info found")
}

// Count returns the total number of stored events.
func (s *Store) Count() (int64, error) {
	var count int64

	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM events").Scan(&count)

	return count, err
}

// Close closes the database connection.
func (s *Store) Close() error {
	if s.stmt != nil {
		_ = s.stmt.Close()
	}

	if s.tx != nil {
		_ = s.tx.Rollback()
	}

	if s.db != nil {
		return s.db.Close()
	}

	return nil
}
