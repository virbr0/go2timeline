// Package engine orchestrates concurrent artifact extraction into a timeline store.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/virbr0/go2timeline/internal/preprocessor"
	"github.com/virbr0/go2timeline/pkg/event"
	"github.com/virbr0/go2timeline/pkg/parser"
	"github.com/virbr0/go2timeline/pkg/parser/registry"
	"github.com/virbr0/go2timeline/pkg/storage"
)

// Config controls the extraction pipeline.
type Config struct {
	SourcePath     string
	StoragePath    string
	Workers        int
	Parsers        []string
	BufferSize     int
	Recursive      bool
	PreferredTZ    string
	StatusInterval time.Duration
	Hostname       string
	Preprocess     bool
}

// Status tracks extraction progress counters.
type Status struct {
	FilesQueued    int64
	FilesProcessed int64
	EventsEmitted  int64
	Errors         int64
	StartTime      time.Time
}

// Engine orchestrates concurrent file parsing and event storage.
type Engine struct {
	cfg    Config
	store  storage.Writer
	status Status
	logger *slog.Logger
	kb     *preprocessor.KnowledgeBase
}

// New creates a new engine instance.
func New(cfg Config, store storage.Writer, logger *slog.Logger) *Engine {
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}

	if cfg.BufferSize <= 0 {
		cfg.BufferSize = 10000
	}

	if cfg.StatusInterval <= 0 {
		cfg.StatusInterval = 5 * time.Second
	}

	return &Engine{
		cfg:    cfg,
		store:  store,
		logger: logger,
	}
}

// Run executes the extraction pipeline.
func (e *Engine) Run(ctx context.Context) error {
	e.status.StartTime = time.Now()

	if e.cfg.Preprocess {
		pp := preprocessor.New(e.logger)
		e.kb = pp.Process(e.cfg.SourcePath)
	} else {
		e.kb = preprocessor.NewKnowledgeBase()
	}

	if e.cfg.PreferredTZ != "" {
		loc, err := time.LoadLocation(e.cfg.PreferredTZ)
		if err != nil {
			return fmt.Errorf("invalid timezone %q: %w", e.cfg.PreferredTZ, err)
		}

		e.kb.TimeZone = loc
		e.kb.TimeZoneName = e.cfg.PreferredTZ
	}

	if e.cfg.Hostname != "" {
		e.kb.Hostname = e.cfg.Hostname
	}

	parsers := e.selectParsers()
	if len(parsers) == 0 {
		return errors.New("no parsers available")
	}

	e.logger.Info("starting extraction",
		"source", e.cfg.SourcePath,
		"workers", e.cfg.Workers,
		"parsers", len(parsers),
		"hostname", e.kb.Hostname,
		"os", e.kb.Distribution,
		"timezone", e.kb.TimeZoneName,
		"users", len(e.kb.Users),
	)

	if err := e.store.Open(e.cfg.StoragePath); err != nil {
		return fmt.Errorf("open storage: %w", err)
	}

	parserNames := make([]string, 0, len(parsers))
	for _, p := range parsers {
		parserNames = append(parserNames, p.Name())
	}

	if err := e.store.WriteSessionStart(&storage.SessionInfo{
		Identifier:     fmt.Sprintf("go2timeline-%d", time.Now().Unix()),
		StartTime:      e.status.StartTime.Format(time.RFC3339),
		ProductName:    "go2timeline",
		ProductVersion: "0.1.0",
		SourcePath:     e.cfg.SourcePath,
		SourceHostname: e.kb.Hostname,
		ParserNames:    parserNames,
	}); err != nil {
		e.logger.Warn("failed to write session start", "error", err)
	}

	fileCh := make(chan string, e.cfg.BufferSize)
	eventCh := make(chan *event.Event, e.cfg.BufferSize)
	errCh := make(chan error, e.cfg.BufferSize)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var writerWg sync.WaitGroup

	writerWg.Go(func() {
		e.writeEvents(ctx, eventCh, errCh)
	})

	var workerWg sync.WaitGroup
	for range e.cfg.Workers {
		workerWg.Go(func() {
			e.worker(ctx, fileCh, eventCh, errCh, parsers)
		})
	}

	statusDone := make(chan struct{})
	go func() {
		defer close(statusDone)

		e.printStatus(ctx)
	}()

	e.enqueueFiles(ctx, fileCh)
	close(fileCh)

	workerWg.Wait()
	close(eventCh)

	writerWg.Wait()
	close(errCh)

	cancel()
	<-statusDone

	if err := e.store.WriteSessionEnd(&storage.SessionInfo{
		CompletionTime: time.Now().Format(time.RFC3339),
	}); err != nil {
		e.logger.Warn("failed to write session end", "error", err)
	}

	e.logger.Info("extraction complete",
		"files_processed", atomic.LoadInt64(&e.status.FilesProcessed),
		"events", atomic.LoadInt64(&e.status.EventsEmitted),
		"errors", atomic.LoadInt64(&e.status.Errors),
		"duration", time.Since(e.status.StartTime).Round(time.Millisecond),
	)

	return nil
}

func (e *Engine) selectParsers() []parser.Parser {
	all := registry.All()
	if len(e.cfg.Parsers) == 0 {
		result := make([]parser.Parser, 0, len(all))
		for _, p := range all {
			result = append(result, p)
		}

		return result
	}

	result := make([]parser.Parser, 0, len(e.cfg.Parsers))

	for _, name := range e.cfg.Parsers {
		if p, ok := all[name]; ok {
			result = append(result, p)
		} else {
			e.logger.Warn("parser not found", "name", name)
		}
	}

	return result
}

func (e *Engine) enqueueFiles(ctx context.Context, fileCh chan<- string) {
	walkFn := func(path string, d os.DirEntry, err error) error {
		if err != nil {
			e.logger.Warn("walk error", "path", path, "error", err)
			return nil
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if d.IsDir() {
			if !e.cfg.Recursive && path != e.cfg.SourcePath {
				return filepath.SkipDir
			}

			return nil
		}

		if !d.Type().IsRegular() {
			return nil
		}

		atomic.AddInt64(&e.status.FilesQueued, 1)

		select {
		case fileCh <- path:
		case <-ctx.Done():
			return ctx.Err()
		}

		return nil
	}

	if err := filepath.WalkDir(e.cfg.SourcePath, walkFn); err != nil {
		e.logger.Warn("walk error", "error", err)
	}
}

func (e *Engine) worker(ctx context.Context, files <-chan string, events chan<- *event.Event, errs chan<- error, parsers []parser.Parser) {
	buf := make([]byte, 512)

	for path := range files {
		if ctx.Err() != nil {
			return
		}

		e.processFile(ctx, path, buf, events, errs, parsers)
		atomic.AddInt64(&e.status.FilesProcessed, 1)
	}
}

func (e *Engine) processFile(ctx context.Context, path string, buf []byte, events chan<- *event.Event, errs chan<- error, parsers []parser.Parser) {
	f, err := os.Open(path) //nolint:gosec // G304: forensic tool opens user-specified evidence files
	if err != nil {
		atomic.AddInt64(&e.status.Errors, 1)

		errs <- fmt.Errorf("open %s: %w", path, err)

		return
	}
	defer func() { _ = f.Close() }()

	n, _ := f.Read(buf)
	header := buf[:n]

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return
	}

	for _, p := range parsers {
		if fp, ok := p.(parser.FileEntryParser); ok {
			if !fp.CanParse(path, header) {
				continue
			}
		}

		emit := func(ev *event.Event) {
			e.enrichAndSend(ctx, ev, p.Name(), path, events)
		}

		if err := p.Parse(ctx, path, f, emit); err != nil {
			atomic.AddInt64(&e.status.Errors, 1)

			errs <- fmt.Errorf("parser %s on %s: %w", p.Name(), path, err)
		}

		if _, seekErr := f.Seek(0, io.SeekStart); seekErr != nil {
			break
		}
	}
}

func (e *Engine) enrichAndSend(ctx context.Context, ev *event.Event, parserName, path string, events chan<- *event.Event) {
	ev.ParserName = parserName
	if ev.Filename == "" {
		ev.Filename = path
	}

	if ev.PathSpec == nil {
		ev.PathSpec = &event.PathSpec{
			Type:     "OS",
			Location: path,
		}
	}

	if ev.Hostname == "" && e.kb.Hostname != "" {
		ev.Hostname = e.kb.Hostname
	}

	// Reinterpret timezone-less timestamps as the source timezone.
	// time.Parse returns UTC for formats without embedded TZ info;
	// this treats the wall-clock values as local to the source machine.
	if loc := e.kb.TimeZone; loc != nil && loc != time.UTC && !ev.Timestamp.IsZero() {
		if zone, _ := ev.Timestamp.Zone(); zone == "UTC" {
			t := ev.Timestamp
			ev.Timestamp = time.Date(
				t.Year(), t.Month(), t.Day(),
				t.Hour(), t.Minute(), t.Second(), t.Nanosecond(),
				loc,
			).UTC()
		}
	}

	select {
	case events <- ev:
		atomic.AddInt64(&e.status.EventsEmitted, 1)
	case <-ctx.Done():
	}
}

func (e *Engine) writeEvents(ctx context.Context, events <-chan *event.Event, errs chan<- error) {
	batcher, ok := e.store.(interface {
		BeginBatch() error
		CommitBatch() error
	})

	batchSize := 5000
	count := 0

	if ok {
		if err := batcher.BeginBatch(); err != nil {
			e.logger.Error("begin batch failed", "error", err)
		}
	}

	for ev := range events {
		if err := e.store.WriteEvent(ctx, ev); err != nil {
			atomic.AddInt64(&e.status.Errors, 1)

			errs <- fmt.Errorf("write event: %w", err)

			if ok {
				_ = batcher.CommitBatch()
				if err := batcher.BeginBatch(); err != nil {
					e.logger.Error("restart batch after write error", "error", err)
				}
			}

			continue
		}

		count++

		if ok && count%batchSize == 0 {
			if err := batcher.CommitBatch(); err != nil {
				e.logger.Error("commit batch failed", "error", err)
			}

			if err := batcher.BeginBatch(); err != nil {
				e.logger.Error("begin batch failed", "error", err)
			}
		}
	}

	if ok {
		if err := batcher.CommitBatch(); err != nil {
			e.logger.Error("final commit batch failed", "error", err)
		}
	}
}

func (e *Engine) printStatus(ctx context.Context) {
	ticker := time.NewTicker(e.cfg.StatusInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			queued := atomic.LoadInt64(&e.status.FilesQueued)
			processed := atomic.LoadInt64(&e.status.FilesProcessed)
			events := atomic.LoadInt64(&e.status.EventsEmitted)
			errors := atomic.LoadInt64(&e.status.Errors)
			elapsed := time.Since(e.status.StartTime).Round(time.Second)

			rate := float64(0)
			if elapsed.Seconds() > 0 {
				rate = float64(events) / elapsed.Seconds()
			}

			fmt.Fprintf(os.Stderr, "\r[%s] Files: %d/%d | Events: %d (%.0f/s) | Errors: %d",
				elapsed, processed, queued, events, rate, errors)
		}
	}
}

// GetStatus returns the current extraction status.
func (e *Engine) GetStatus() Status {
	return Status{
		FilesQueued:    atomic.LoadInt64(&e.status.FilesQueued),
		FilesProcessed: atomic.LoadInt64(&e.status.FilesProcessed),
		EventsEmitted:  atomic.LoadInt64(&e.status.EventsEmitted),
		Errors:         atomic.LoadInt64(&e.status.Errors),
		StartTime:      e.status.StartTime,
	}
}
