// Package firefox_cache implements the firefox_cache format parser.
package firefox_cache

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
)

func init() {
	registry.Register(&Parser{})
}

var hexRe = regexp.MustCompile(`^[0-9A-Fa-f]{40}$`)

type cacheMetadata struct {
	Version      uint32
	FetchCount   uint32
	LastFetched  uint32
	LastModified uint32
	Frecency     uint32
	Expiration   uint32
	KeyLength    uint32
}

// Parser parses firefox_cache format files.
type Parser struct{}

// Name returns the parser name.
func (p *Parser) Name() string { return "firefox_cache2" }

// Description returns a human-readable description.
func (p *Parser) Description() string { return "Firefox cache2 entry metadata parser" }

// CanParse checks if this parser can handle the given file.
func (p *Parser) CanParse(path string, _ []byte) bool {
	if strings.Contains(path, "cache2/entries") || strings.Contains(path, "cache2\\entries") {
		return true
	}

	base := path
	if idx := strings.LastIndexAny(base, "/\\"); idx >= 0 {
		base = base[idx+1:]
	}

	return hexRe.MatchString(base)
}

// Parse extracts events from the given file.
func (p *Parser) Parse(_ context.Context, path string, r io.ReadSeeker, emit func(*event.Event)) error {
	meta, key, err := readCacheMetadata(r)
	if err != nil || meta == nil {
		return err
	}

	url := key
	if _, after, ok := strings.CutLast(key, ":"); ok {
		url = after
	}

	emitCacheEvents(meta, key, url, path, emit)

	return nil
}

func readCacheMetadata(r io.ReadSeeker) (*cacheMetadata, string, error) {
	size, err := r.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, "", err
	}

	if size < 36 {
		return nil, "", nil
	}

	if _, err := r.Seek(size-4, io.SeekStart); err != nil {
		return nil, "", err
	}

	var metaOffset uint32
	if err := binary.Read(r, binary.BigEndian, &metaOffset); err != nil {
		return nil, "", err
	}

	metaStart := size - int64(metaOffset) - 4
	if metaStart < 0 || metaStart >= size-4 {
		return nil, "", nil
	}

	if _, err := r.Seek(metaStart, io.SeekStart); err != nil {
		return nil, "", err
	}

	var meta cacheMetadata
	if err := binary.Read(r, binary.BigEndian, &meta); err != nil {
		return nil, "", err
	}

	if meta.Version > 3 || meta.KeyLength == 0 || meta.KeyLength > 8192 {
		return nil, "", nil
	}

	keyBuf := make([]byte, meta.KeyLength)
	if _, err := io.ReadFull(r, keyBuf); err != nil {
		return nil, "", err
	}

	return &meta, strings.TrimRight(string(keyBuf), "\x00"), nil
}

func emitCacheEvents(meta *cacheMetadata, key, url, path string, emit func(*event.Event)) {
	if meta.LastFetched > 0 {
		emit(&event.Event{
			Timestamp:     time.Unix(int64(meta.LastFetched), 0).UTC(),
			TimestampDesc: "Last Visited Time",
			DataType:      "firefox:cache:entry",
			Source:        "Firefox",
			SourceLong:    "Firefox Cache2 Entry",
			Message:       fmt.Sprintf("Cached: %s (fetched %d times)", url, meta.FetchCount),
			Filename:      path,
			Extra: map[string]any{
				"url":         url,
				"fetch_count": meta.FetchCount,
				"frecency":    meta.Frecency,
				"cache_key":   key,
			},
		})
	}

	if meta.LastModified > 0 && meta.LastModified != meta.LastFetched {
		emit(&event.Event{
			Timestamp:     time.Unix(int64(meta.LastModified), 0).UTC(),
			TimestampDesc: "Modification Time",
			DataType:      "firefox:cache:entry",
			Source:        "Firefox",
			SourceLong:    "Firefox Cache2 Entry",
			Message:       "Cache modified: " + url,
			Filename:      path,
			Extra: map[string]any{
				"url":       url,
				"cache_key": key,
			},
		})
	}

	if meta.Expiration > 0 {
		emit(&event.Event{
			Timestamp:     time.Unix(int64(meta.Expiration), 0).UTC(),
			TimestampDesc: "Expiration Time",
			DataType:      "firefox:cache:entry",
			Source:        "Firefox",
			SourceLong:    "Firefox Cache2 Entry",
			Message:       "Cache expires: " + url,
			Filename:      path,
			Extra: map[string]any{
				"url":       url,
				"cache_key": key,
			},
		})
	}
}

var _ parser.FileEntryParser = (*Parser)(nil)
