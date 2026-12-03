//nolint:gosec,errcheck // benchmark test code: gosec(G304,G404,G115) uses temp files and deterministic random; errcheck errors are intentionally unchecked in benchmarks
package go2timeline_test

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/go2timeline/go2timeline/internal/engine"
	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
	"github.com/go2timeline/go2timeline/pkg/storage/sqlite"

	_ "github.com/go2timeline/go2timeline/parsers/bodyfile"
	_ "github.com/go2timeline/go2timeline/parsers/filestat"
	_ "github.com/go2timeline/go2timeline/parsers/jsonl"
	_ "github.com/go2timeline/go2timeline/parsers/syslog"
	_ "github.com/go2timeline/go2timeline/parsers/utmp"
)

func generateSyslog(path string, lines int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer w.Flush()

	hosts := []string{"web01", "db01", "app01", "cache01", "lb01"}
	programs := []string{"sshd", "sudo", "systemd", "cron", "nginx", "postgres", "kernel"}
	messages := []string{
		"Accepted publickey for admin from 192.168.1.%d port %d ssh2",
		"session opened for user admin by (uid=0)",
		"Started Session %d of user admin",
		"CMD (/usr/bin/logrotate /etc/logrotate.conf)",
		"GET /api/v1/status HTTP/1.1 200 %dms",
		"connection received: host=10.0.0.%d port=%d",
		"segfault at %x ip %x sp %x error 4",
	}

	rng := rand.New(rand.NewSource(42))
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range lines {
		ts := base.Add(time.Duration(i) * time.Second)
		host := hosts[rng.Intn(len(hosts))]
		prog := programs[rng.Intn(len(programs))]
		pid := rng.Intn(65535)
		msg := fmt.Sprintf(messages[rng.Intn(len(messages))], rng.Intn(255), rng.Intn(65535), rng.Intn(65535))
		fmt.Fprintf(w, "%s %s %s[%d]: %s\n", ts.Format("Jan  2 15:04:05"), host, prog, pid, msg)
	}

	return nil
}

func generateJSONL(path string, lines int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer w.Flush()

	levels := []string{"INFO", "WARN", "ERROR", "DEBUG"}
	services := []string{"auth-service", "api-gateway", "user-service", "billing", "notifications"}

	rng := rand.New(rand.NewSource(43))
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range lines {
		ts := base.Add(time.Duration(i) * 500 * time.Millisecond)
		level := levels[rng.Intn(len(levels))]
		svc := services[rng.Intn(len(services))]
		fmt.Fprintf(w, `{"timestamp":"%s","level":"%s","service":"%s","message":"Request processed in %dms","request_id":"%x","user_id":%d}`+"\n",
			ts.Format(time.RFC3339Nano), level, svc, rng.Intn(5000), rng.Int63(), rng.Intn(100000))
	}

	return nil
}

func generateBodyfile(path string, entries int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	defer w.Flush()

	dirs := []string{"/etc", "/home/user", "/var/log", "/usr/bin", "/tmp", "/root", "/opt"}
	exts := []string{".conf", ".log", ".txt", ".py", ".sh", ".dat", ""}

	rng := rand.New(rand.NewSource(44))
	baseTs := int64(1700000000)

	for i := range entries {
		dir := dirs[rng.Intn(len(dirs))]
		ext := exts[rng.Intn(len(exts))]
		name := fmt.Sprintf("%s/file_%05d%s", dir, i, ext)
		inode := rng.Int63n(999999)
		size := rng.Int63n(10000000)
		atime := baseTs + rng.Int63n(86400*365)
		mtime := baseTs + rng.Int63n(86400*365)
		ctime := baseTs + rng.Int63n(86400*365)
		crtime := baseTs + rng.Int63n(86400*365)
		fmt.Fprintf(w, "0|%s|%d|-rwxr-xr-x|1000|1000|%d|%d|%d|%d|%d\n",
			name, inode, size, atime, mtime, ctime, crtime)
	}

	return nil
}

func generateWtmp(path string, records int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rng := rand.New(rand.NewSource(45))
	baseSec := int32(1700000000)
	users := []string{"root", "admin", "deploy", "www-data", "postgres"}

	for i := range records {
		var buf [384]byte

		typeVal := []int16{1, 2, 5, 6, 7, 7, 7, 8}[rng.Intn(8)]
		binary.LittleEndian.PutUint16(buf[0:2], uint16(typeVal))
		binary.LittleEndian.PutUint32(buf[4:8], uint32(rng.Int31n(65535)))

		terminal := fmt.Sprintf("pts/%d", rng.Intn(20))
		copy(buf[8:40], terminal)

		user := users[rng.Intn(len(users))]
		copy(buf[44:76], user)

		host := fmt.Sprintf("192.168.1.%d", rng.Intn(255))
		copy(buf[76:332], host)

		sec := baseSec + int32(i*60)
		binary.LittleEndian.PutUint32(buf[340:344], uint32(sec))
		binary.LittleEndian.PutUint32(buf[344:348], uint32(rng.Int31n(999999)))

		f.Write(buf[:])
	}

	return nil
}

func generateTestData(dir string, scale int) error {
	if err := generateSyslog(filepath.Join(dir, "syslog"), scale*10000); err != nil {
		return err
	}

	if err := generateJSONL(filepath.Join(dir, "app.jsonl"), scale*10000); err != nil {
		return err
	}

	if err := generateBodyfile(filepath.Join(dir, "disk.body"), scale*5000); err != nil {
		return err
	}

	if err := generateWtmp(filepath.Join(dir, "wtmp"), scale*1000); err != nil {
		return err
	}

	return nil
}

func runExtraction(b *testing.B, dataDir string, workers int) {
	b.Helper()

	logger := slog.New(slog.DiscardHandler)

	for i := range b.N {
		dbPath := filepath.Join(b.TempDir(), fmt.Sprintf("bench_%d.db", i))
		store := sqlite.New()
		eng := engine.New(engine.Config{
			SourcePath:     dataDir,
			StoragePath:    dbPath,
			Workers:        workers,
			Recursive:      false,
			StatusInterval: time.Hour,
		}, store, logger)

		if err := eng.Run(context.Background()); err != nil {
			b.Fatal(err)
		}

		status := eng.GetStatus()
		b.ReportMetric(float64(status.EventsEmitted), "events")

		store.Close()
	}
}

// BenchmarkExtraction_Small performs the BenchmarkExtraction_Small operation.
func BenchmarkExtraction_Small(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 1); err != nil {
		b.Fatal(err)
	}

	reportDataSize(b, dir)
	runExtraction(b, dir, runtime.NumCPU())
}

// BenchmarkExtraction_Medium performs the BenchmarkExtraction_Medium operation.
func BenchmarkExtraction_Medium(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 10); err != nil {
		b.Fatal(err)
	}

	reportDataSize(b, dir)
	runExtraction(b, dir, runtime.NumCPU())
}

// BenchmarkExtraction_Large performs the BenchmarkExtraction_Large operation.
func BenchmarkExtraction_Large(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 50); err != nil {
		b.Fatal(err)
	}

	reportDataSize(b, dir)
	runExtraction(b, dir, runtime.NumCPU())
}

// BenchmarkExtraction_Workers1 performs the BenchmarkExtraction_Workers1 operation.
func BenchmarkExtraction_Workers1(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 10); err != nil {
		b.Fatal(err)
	}

	runExtraction(b, dir, 1)
}

// BenchmarkExtraction_Workers4 performs the BenchmarkExtraction_Workers4 operation.
func BenchmarkExtraction_Workers4(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 10); err != nil {
		b.Fatal(err)
	}

	runExtraction(b, dir, 4)
}

// BenchmarkExtraction_Workers8 performs the BenchmarkExtraction_Workers8 operation.
func BenchmarkExtraction_Workers8(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 10); err != nil {
		b.Fatal(err)
	}

	runExtraction(b, dir, 8)
}

// BenchmarkExtraction_Workers16 performs the BenchmarkExtraction_Workers16 operation.
func BenchmarkExtraction_Workers16(b *testing.B) {
	dir := b.TempDir()
	if err := generateTestData(dir, 10); err != nil {
		b.Fatal(err)
	}

	runExtraction(b, dir, 16)
}

func benchParser(b *testing.B, parserName, filename string, n int, gen func(string, int) error) {
	b.Helper()

	path := filepath.Join(b.TempDir(), filename)

	if err := gen(path, n); err != nil {
		b.Fatal(err)
	}

	info, _ := os.Stat(path) //nolint:gosec,errcheck // bench helper
	b.SetBytes(info.Size())

	p, _ := registry.Get(parserName)

	b.ResetTimer()

	for range b.N {
		f, _ := os.Open(path) //nolint:gosec // bench helper
		count := 0

		_ = p.Parse(context.Background(), path, f, func(_ *event.Event) { count++ })
		f.Close() //nolint:errcheck // bench helper
		b.ReportMetric(float64(count), "events")
	}
}

// BenchmarkParser_Syslog performs the BenchmarkParser_Syslog operation.
func BenchmarkParser_Syslog(b *testing.B) { benchParser(b, "syslog", "syslog", 100000, generateSyslog) }

// BenchmarkParser_JSONL performs the BenchmarkParser_JSONL operation.
func BenchmarkParser_JSONL(b *testing.B) { benchParser(b, "jsonl", "app.jsonl", 100000, generateJSONL) }

// BenchmarkParser_Bodyfile performs the BenchmarkParser_Bodyfile operation.
func BenchmarkParser_Bodyfile(b *testing.B) {
	benchParser(b, "bodyfile", "disk.body", 100000, generateBodyfile)
}

// BenchmarkParser_UTMP performs the BenchmarkParser_UTMP operation.
func BenchmarkParser_UTMP(b *testing.B) { benchParser(b, "utmp", "wtmp", 10000, generateWtmp) }

// BenchmarkStorage_Write performs the BenchmarkStorage_Write operation.
func BenchmarkStorage_Write(b *testing.B) {
	for i := range b.N {
		dbPath := filepath.Join(b.TempDir(), fmt.Sprintf("bench_%d.db", i))
		store := sqlite.New()
		store.Open(dbPath)
		store.BeginBatch()

		now := time.Now()
		for j := range 100000 {
			store.WriteEvent(context.Background(), &event.Event{
				Timestamp:     now.Add(time.Duration(j) * time.Second),
				TimestampDesc: "Modification Time",
				DataType:      "test:event",
				Source:        "TEST",
				SourceLong:    "Test Source",
				Message:       fmt.Sprintf("Event %d with some realistic message content here", j),
				Filename:      fmt.Sprintf("/var/log/test_%d.log", j%100),
				Hostname:      "testhost",
				Username:      "testuser",
				ParserName:    "bench",
			})
		}

		store.CommitBatch()
		b.ReportMetric(100000, "events")
		store.Close()
	}
}

// BenchmarkStorage_Read performs the BenchmarkStorage_Read operation.
func BenchmarkStorage_Read(b *testing.B) {
	dbPath := filepath.Join(b.TempDir(), "read_bench.db")
	store := sqlite.New()
	store.Open(dbPath)
	store.BeginBatch()

	now := time.Now()
	for j := range 100000 {
		store.WriteEvent(context.Background(), &event.Event{
			Timestamp:     now.Add(time.Duration(j) * time.Second),
			TimestampDesc: "Modification Time",
			DataType:      "test:event",
			Source:        "TEST",
			SourceLong:    "Test",
			Message:       "event",
			ParserName:    "bench",
		})
	}

	store.CommitBatch()

	b.ResetTimer()

	for range b.N {
		count := 0

		store.ReadEvents(context.Background(), func(_ *event.Event) bool {
			count++
			return true
		})
		b.ReportMetric(float64(count), "events")
	}

	store.Close()
}

func reportDataSize(b *testing.B, dir string) {
	b.Helper()

	var total int64

	filepath.Walk(dir, func(_ string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			total += info.Size()
		}

		return nil
	})
	b.ReportMetric(float64(total)/1024/1024, "MB_input")
}

// Silence logger for benchmarks.
func init() {
	_ = strings.NewReader
}
