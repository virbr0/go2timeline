// Package main provides its declared functionality.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/filter"
	"github.com/go2timeline/go2timeline/pkg/output"
	"github.com/go2timeline/go2timeline/pkg/output/adx"
	csvout "github.com/go2timeline/go2timeline/pkg/output/csv"
	jsonout "github.com/go2timeline/go2timeline/pkg/output/json"
	"github.com/go2timeline/go2timeline/pkg/output/l2t"
	"github.com/go2timeline/go2timeline/pkg/storage/sqlite"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

func main() {
	var (
		outputFormat string
		outputFile   string
		filterExpr   string
		startTime    string
		endTime      string
		dataTypes    []string
		parsers      []string
		contains     string
		limit        int64
	)

	root := &cobra.Command{
		Use:   "go2sort [timeline.db]",
		Short: "Go2Sort — read, filter, and output timeline events",
		Long: `Go2Sort reads events from a Go2Timeline storage file,
applies filters, and outputs them in various formats.

Equivalent to Plaso's psort tool.`,
		Version: version,
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runSort(args[0], outputFormat, outputFile, filterExpr, startTime, endTime, dataTypes, parsers, contains, limit)
		},
	}

	root.Flags().StringVarP(&outputFormat, "format", "f", "jsonl", "Output format (jsonl, csv, l2tcsv, adx)")
	root.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (default: stdout)")
	root.Flags().StringVar(&filterExpr, "filter", "", "Filter expression")
	root.Flags().StringVar(&startTime, "start", "", "Start time filter (RFC3339)")
	root.Flags().StringVar(&endTime, "end", "", "End time filter (RFC3339)")
	root.Flags().StringSliceVar(&dataTypes, "data-type", nil, "Filter by data types")
	root.Flags().StringSliceVar(&parsers, "parser", nil, "Filter by parser names")
	root.Flags().StringVar(&contains, "contains", "", "Free-text search in message/filename")
	root.Flags().Int64Var(&limit, "limit", 0, "Maximum events to output (0 = unlimited)")

	kustoCmd := &cobra.Command{
		Use:   "kusto-schema",
		Short: "Print Kusto/ADX table creation commands",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Println(adx.KustoCreateTable)
			fmt.Println()
			fmt.Println(adx.KustoMapping)
		},
	}
	root.AddCommand(kustoCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func runSort(dbPath, outputFormat, outputFile, filterExpr, startTime, endTime string, dataTypes, parsers []string, contains string, limit int64) error {
	store := sqlite.New()
	if err := store.Open(dbPath); err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer func() { _ = store.Close() }()

	f, err := buildFilter(filterExpr, startTime, endTime, dataTypes, parsers, contains)
	if err != nil {
		return err
	}

	w, cleanup, err := openOutput(outputFile)
	if err != nil {
		return err
	}
	defer cleanup()

	mod := getOutputModule(outputFormat)
	if err := mod.Open(w); err != nil {
		return err
	}

	if err := mod.WriteHeader(); err != nil {
		return err
	}

	var count int64

	if err := store.ReadEvents(context.Background(), func(e *event.Event) bool {
		if !f.Match(e) {
			return true
		}

		_ = mod.WriteEvent(e)

		count++

		return limit <= 0 || count < limit
	}); err != nil {
		return err
	}

	if err := mod.WriteFooter(); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Output %d events\n", count)

	return mod.Close()
}

func buildFilter(filterExpr, startTime, endTime string, dataTypes, parsers []string, contains string) (*filter.Filter, error) {
	f := &filter.Filter{
		DataTypes:  dataTypes,
		Parsers:    parsers,
		Contains:   contains,
		Expression: filterExpr,
	}

	if startTime != "" {
		t, err := parseTime(startTime)
		if err != nil {
			return nil, fmt.Errorf("invalid start time: %w", err)
		}

		f.StartTime = &t
	}

	if endTime != "" {
		t, err := parseTime(endTime)
		if err != nil {
			return nil, fmt.Errorf("invalid end time: %w", err)
		}

		f.EndTime = &t
	}

	return f, nil
}

func openOutput(path string) (io.Writer, func(), error) {
	if path == "" || path == "-" {
		return os.Stdout, func() {}, nil
	}

	file, err := os.Create(path) //nolint:gosec // G304: user-specified output path
	if err != nil {
		return nil, nil, err
	}

	return file, func() { _ = file.Close() }, nil
}

func getOutputModule(name string) output.Module {
	switch strings.ToLower(name) {
	case "csv":
		return csvout.New()
	case "l2tcsv", "l2t":
		return l2t.New()
	case "adx":
		return adx.New()
	default:
		return jsonout.New()
	}
}

func parseTime(s string) (time.Time, error) {
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("cannot parse %q as time", s)
}
