// Package main provides its declared functionality.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/go2timeline/go2timeline/internal/engine"
	"github.com/go2timeline/go2timeline/pkg/parser/registry"
	"github.com/go2timeline/go2timeline/pkg/storage/sqlite"
	"github.com/spf13/cobra"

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
	var (
		storagePath string
		workers     int
		parsers     []string
		recursive   bool
		logLevel    string
		hostname    string
		preprocess  bool
	)

	root := &cobra.Command{
		Use:   "go2timeline [source-path]",
		Short: "Go2Timeline — fast forensic timeline generation",
		Long: `Go2Timeline extracts timestamped events from forensic artifacts
and aggregates them into a timeline for analysis.

A Go reimplementation of Plaso (log2timeline), designed for speed.`,
		Version: version,
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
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

			sourcePath := args[0]

			info, err := os.Stat(sourcePath)
			if err != nil {
				return fmt.Errorf("source path: %w", err)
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
				Preprocess:  preprocess,
			}, store, logger)

			ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer cancel()

			if err := eng.Run(ctx); err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "\nTimeline written to %s\n", storagePath)

			return nil
		},
	}

	root.Flags().StringVarP(&storagePath, "storage", "o", "", "Output storage file (default: timeline.db)")
	root.Flags().IntVarP(&workers, "workers", "w", runtime.NumCPU(), "Number of worker goroutines")
	root.Flags().StringSliceVarP(&parsers, "parsers", "p", nil, "Parsers to enable (default: all)")
	root.Flags().BoolVarP(&recursive, "recursive", "r", true, "Recurse into subdirectories")
	root.Flags().StringVar(&logLevel, "log-level", "info", "Log level (debug, info, warn, error)")
	root.Flags().StringVar(&hostname, "hostname", "", "Override hostname for all events")
	root.Flags().BoolVar(&preprocess, "preprocess", true, "Auto-detect hostname/timezone/OS from artifacts")

	listCmd := &cobra.Command{
		Use:   "parsers",
		Short: "List available parsers",
		Run: func(_ *cobra.Command, _ []string) {
			for name, p := range registry.All() {
				fmt.Printf("  %-20s %s\n", name, p.Description())
			}
		},
	}
	root.AddCommand(listCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
