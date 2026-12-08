// Package sqliteutil provides shared helpers for parsers that read SQLite evidence files.
package sqliteutil

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3" // register sqlite3 driver
)

// OpenFromPath opens a SQLite file read-only with journaling disabled.
func OpenFromPath(path string) (*sql.DB, error) {
	return sql.Open("sqlite3", fmt.Sprintf("file:%s?mode=ro&_journal_mode=OFF", path))
}

// IsSQLite returns true if header starts with the SQLite magic bytes.
func IsSQLite(header []byte) bool {
	magic := []byte("SQLite format 3\000")
	if len(header) < len(magic) {
		return false
	}

	for i, b := range magic {
		if header[i] != b {
			return false
		}
	}

	return true
}

// TableExists checks sqlite_master for the named table.
func TableExists(db *sql.DB, table string) bool {
	var name string

	err := db.QueryRowContext(context.Background(), "SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)

	return err == nil
}

var webkitEpoch = time.Date(1601, 1, 1, 0, 0, 0, 0, time.UTC)

// WebKitToTime converts Chrome/WebKit microseconds-since-1601 to time.Time.
func WebKitToTime(microseconds int64) time.Time {
	if microseconds <= 0 {
		return time.Time{}
	}

	return webkitEpoch.Add(time.Duration(microseconds) * time.Microsecond)
}

var macAbsoluteEpoch = time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

// MacAbsoluteToTime converts macOS CFAbsoluteTime (seconds since 2001-01-01) to time.Time.
func MacAbsoluteToTime(seconds float64) time.Time {
	if seconds <= 0 {
		return time.Time{}
	}

	sec := int64(seconds)
	nsec := int64((seconds - float64(sec)) * 1e9)

	return macAbsoluteEpoch.Add(time.Duration(sec)*time.Second + time.Duration(nsec)*time.Nanosecond)
}

// PRTimeToTime converts Mozilla PRTime (microseconds since Unix epoch) to time.Time.
func PRTimeToTime(prtime int64) time.Time {
	if prtime <= 0 {
		return time.Time{}
	}

	return time.UnixMicro(prtime)
}
