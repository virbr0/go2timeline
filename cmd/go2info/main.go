// Command go2info displays metadata about timeline storage files.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/virbr0/go2timeline/pkg/event"
	"github.com/virbr0/go2timeline/pkg/storage/sqlite"
)

var version = "0.1.0"

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Go2Info %s — inspect Go2Timeline storage files\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage: go2info [flags] <timeline.db>\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("go2info %s\n", version)
		return
	}

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	if err := run(flag.Arg(0)); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(dbPath string) error {
	store := sqlite.New()
	if err := store.Open(dbPath); err != nil {
		return fmt.Errorf("open storage: %w", err)
	}
	defer func() { _ = store.Close() }()

	count, err := store.Count()
	if err != nil {
		return fmt.Errorf("count events: %w", err)
	}

	fmt.Printf("Storage file: %s\n", dbPath)
	fmt.Printf("Total events: %d\n\n", count)

	info, err := store.GetSessionInfo()
	if err == nil {
		fmt.Println("Session Information:")
		fmt.Printf("  Identifier:    %s\n", info.Identifier)
		fmt.Printf("  Source:        %s\n", info.SourcePath)
		fmt.Printf("  Start time:    %s\n", info.StartTime)

		if info.CompletionTime != "" {
			fmt.Printf("  End time:      %s\n", info.CompletionTime)
		}

		fmt.Printf("  Product:       %s %s\n", info.ProductName, info.ProductVersion)

		if len(info.ParserNames) > 0 {
			fmt.Printf("  Parsers:       %s\n", strings.Join(info.ParserNames, ", "))
		}

		fmt.Println()
	}

	parserCounts := make(map[string]int64)
	dataTypeCounts := make(map[string]int64)

	if err := store.ReadEvents(context.Background(), func(e *event.Event) bool {
		parserCounts[e.ParserName]++
		dataTypeCounts[e.DataType]++

		return true
	}); err != nil {
		return fmt.Errorf("read events: %w", err)
	}

	if len(parserCounts) > 0 {
		fmt.Println("Events by parser:")

		for name, c := range parserCounts {
			fmt.Printf("  %-25s %d\n", name, c)
		}

		fmt.Println()
	}

	if len(dataTypeCounts) > 0 {
		fmt.Println("Events by data type:")

		for dt, c := range dataTypeCounts {
			fmt.Printf("  %-35s %d\n", dt, c)
		}
	}

	return nil
}
