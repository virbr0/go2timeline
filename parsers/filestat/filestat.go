// Package filestat implements the filestat format parser.
package filestat

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"syscall"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

// Parser parses filestat format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "filestat" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "File system metadata (stat) parser" }

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, _ io.ReadSeeker, emit func(*event.Event)) error {
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}

	base := &event.Event{
		DataType:   "fs:stat",
		Source:     "FILE",
		SourceLong: "File Stat",
		Filename:   path,
		Message:    fmt.Sprintf("File: %s Size: %d", path, info.Size()),
		Extra: map[string]any{
			"file_size":    info.Size(),
			"file_mode":    info.Mode().String(),
			"is_directory": info.IsDir(),
		},
	}

	inode := extractInode(info)
	if inode > 0 {
		base.INode = inode
	}

	emit(withTimestamp(base, info.ModTime(), "Modification Time"))

	if atime, ok := extractAtime(info); ok {
		emit(withTimestamp(base, atime, "Access Time"))
	}

	if ctime, ok := extractCtime(info); ok {
		emit(withTimestamp(base, ctime, "Metadata Modification Time"))
	}

	return nil
}

func withTimestamp(base *event.Event, ts time.Time, desc string) *event.Event {
	e := *base
	e.Timestamp = ts
	e.TimestampDesc = desc

	extra := make(map[string]any, len(base.Extra))
	maps.Copy(extra, base.Extra)

	e.Extra = extra

	return &e
}

func extractInode(info fs.FileInfo) int64 {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return int64(stat.Ino) //nolint:gosec // G115: inode numbers fit in int64
	}

	return 0
}

func extractAtime(info fs.FileInfo) (time.Time, bool) {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(stat.Atim.Sec, stat.Atim.Nsec), true
	}

	return time.Time{}, false
}

func extractCtime(info fs.FileInfo) (time.Time, bool) {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(stat.Ctim.Sec, stat.Ctim.Nsec), true
	}

	return time.Time{}, false
}
