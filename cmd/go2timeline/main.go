package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/go2timeline/go2timeline/internal/engine"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
	"github.com/go2timeline/go2timeline/pkg/storage/sqlite"

	_ "github.com/go2timeline/go2timeline/parsers/airport"
	_ "github.com/go2timeline/go2timeline/parsers/apache_access"
	_ "github.com/go2timeline/go2timeline/parsers/apache_error"
	_ "github.com/go2timeline/go2timeline/parsers/apple_account"
	_ "github.com/go2timeline/go2timeline/parsers/apt_history"
	_ "github.com/go2timeline/go2timeline/parsers/asl"
	_ "github.com/go2timeline/go2timeline/parsers/azure_activity"
	_ "github.com/go2timeline/go2timeline/parsers/azure_appgw"
	_ "github.com/go2timeline/go2timeline/parsers/bash_history"
	_ "github.com/go2timeline/go2timeline/parsers/bluetooth"
	_ "github.com/go2timeline/go2timeline/parsers/bodyfile"
	_ "github.com/go2timeline/go2timeline/parsers/bsm"
	_ "github.com/go2timeline/go2timeline/parsers/chrome_autofill"
	_ "github.com/go2timeline/go2timeline/parsers/chrome_cache"
	_ "github.com/go2timeline/go2timeline/parsers/chrome_cookies"
	_ "github.com/go2timeline/go2timeline/parsers/chrome_history"
	_ "github.com/go2timeline/go2timeline/parsers/chrome_preferences"
	_ "github.com/go2timeline/go2timeline/parsers/cloudtrail"
	_ "github.com/go2timeline/go2timeline/parsers/cri"
	_ "github.com/go2timeline/go2timeline/parsers/cups_ipp"
	_ "github.com/go2timeline/go2timeline/parsers/docker_config"
	_ "github.com/go2timeline/go2timeline/parsers/docker_layer"
	_ "github.com/go2timeline/go2timeline/parsers/docker_logs"
	_ "github.com/go2timeline/go2timeline/parsers/dpkg"
	_ "github.com/go2timeline/go2timeline/parsers/esxi"
	_ "github.com/go2timeline/go2timeline/parsers/evtx"
	_ "github.com/go2timeline/go2timeline/parsers/filestat"
	_ "github.com/go2timeline/go2timeline/parsers/firefox_cache"
	_ "github.com/go2timeline/go2timeline/parsers/firefox_cookies"
	_ "github.com/go2timeline/go2timeline/parsers/firefox_downloads"
	_ "github.com/go2timeline/go2timeline/parsers/firefox_history"
	_ "github.com/go2timeline/go2timeline/parsers/fish_history"
	_ "github.com/go2timeline/go2timeline/parsers/fseventsd"
	_ "github.com/go2timeline/go2timeline/parsers/gcp_log"
	_ "github.com/go2timeline/go2timeline/parsers/install_history"
	_ "github.com/go2timeline/go2timeline/parsers/jsonl"
	_ "github.com/go2timeline/go2timeline/parsers/locate"
	_ "github.com/go2timeline/go2timeline/parsers/ls_quarantine"
	_ "github.com/go2timeline/go2timeline/parsers/m365_audit"
	_ "github.com/go2timeline/go2timeline/parsers/macos_appfirewall"
	_ "github.com/go2timeline/go2timeline/parsers/macos_appusage"
	_ "github.com/go2timeline/go2timeline/parsers/macos_background_items"
	_ "github.com/go2timeline/go2timeline/parsers/macos_document_versions"
	_ "github.com/go2timeline/go2timeline/parsers/macos_keychain"
	_ "github.com/go2timeline/go2timeline/parsers/macos_knowledgec"
	_ "github.com/go2timeline/go2timeline/parsers/macos_launchd"
	_ "github.com/go2timeline/go2timeline/parsers/macos_login_items"
	_ "github.com/go2timeline/go2timeline/parsers/macos_notes"
	_ "github.com/go2timeline/go2timeline/parsers/macos_notification_center"
	_ "github.com/go2timeline/go2timeline/parsers/macos_securityd"
	_ "github.com/go2timeline/go2timeline/parsers/macos_tcc"
	_ "github.com/go2timeline/go2timeline/parsers/macos_wifi"
	_ "github.com/go2timeline/go2timeline/parsers/opera"
	_ "github.com/go2timeline/go2timeline/parsers/popcontest"
	_ "github.com/go2timeline/go2timeline/parsers/postgresql"
	_ "github.com/go2timeline/go2timeline/parsers/safari"
	_ "github.com/go2timeline/go2timeline/parsers/safari_plist"
	_ "github.com/go2timeline/go2timeline/parsers/selinux"
	_ "github.com/go2timeline/go2timeline/parsers/snort"
	_ "github.com/go2timeline/go2timeline/parsers/spotlight"
	_ "github.com/go2timeline/go2timeline/parsers/syslog"
	_ "github.com/go2timeline/go2timeline/parsers/systemd_journal"
	_ "github.com/go2timeline/go2timeline/parsers/time_machine"
	_ "github.com/go2timeline/go2timeline/parsers/utmp"
	_ "github.com/go2timeline/go2timeline/parsers/utmpx"
	_ "github.com/go2timeline/go2timeline/parsers/viminfo"
	_ "github.com/go2timeline/go2timeline/parsers/vsftpd"
	_ "github.com/go2timeline/go2timeline/parsers/zeitgeist"
	_ "github.com/go2timeline/go2timeline/parsers/zsh_history"
)

var version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "parsers" {
		for name, p := range registry.All() {
			fmt.Printf("  %-20s %s\n", name, p.Description())
		}
		return
	}

	var (
		storagePath string
		workers     int
		parsersFlag string
		recursive   bool
		logLevel    string
		hostname    string
		timezone    string
		preprocess  bool
		showVersion bool
	)

	flag.StringVar(&storagePath, "o", "", "Output storage file (default: timeline.db)")
	flag.IntVar(&workers, "w", runtime.NumCPU(), "Number of worker goroutines")
	flag.StringVar(&parsersFlag, "p", "", "Comma-separated parsers to enable (default: all)")
	flag.BoolVar(&recursive, "r", true, "Recurse into subdirectories")
	flag.StringVar(&logLevel, "log-level", "info", "Log level (debug, info, warn, error)")
	flag.StringVar(&hostname, "hostname", "", "Override hostname for all events")
	flag.StringVar(&timezone, "timezone", "", "Source timezone (e.g. Asia/Hong_Kong, America/New_York)")
	flag.BoolVar(&preprocess, "preprocess", true, "Auto-detect hostname/timezone/OS from artifacts")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Go2Timeline %s — fast forensic timeline generation\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: go2timeline [flags] <source-path>\n")
		fmt.Fprintf(os.Stderr, "       go2timeline parsers          List available parsers\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("go2timeline %s\n", version)
		return
	}

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	var parsers []string
	if parsersFlag != "" {
		parsers = strings.Split(parsersFlag, ",")
	}

	level := slog.LevelInfo
	switch logLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	sourcePath := flag.Arg(0)

	info, err := os.Stat(sourcePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: source path: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		recursive = false
	}

	if storagePath == "" {
		storagePath = "timeline.db"
	}

	store := sqlite.New()
	eng := engine.New(engine.Config{
		SourcePath:  sourcePath,
		StoragePath: storagePath,
		Workers:     workers,
		Parsers:     parsers,
		Recursive:   recursive,
		Hostname:    hostname,
		PreferredTZ: timezone,
		Preprocess:  preprocess,
	}, store, logger)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := eng.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "\nTimeline written to %s\n", storagePath)
}
