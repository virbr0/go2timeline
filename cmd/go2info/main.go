// Package main provides its declared functionality.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/go2timeline/go2timeline/pkg/event"
	"github.com/go2timeline/go2timeline/pkg/storage/sqlite"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

func main() {
	root := &cobra.Command{
		Use:   "go2info [timeline.db]",
		Short: "Go2Info — inspect Go2Timeline storage files",
		Long: `Go2Info displays information about a Go2Timeline storage file,
including session metadata, event counts, and parser statistics.

Equivalent to Plaso's pinfo tool.`,
		Version: version,
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			store := sqlite.New()
			if err := store.Open(args[0]); err != nil {
				return fmt.Errorf("open storage: %w", err)
			}
			defer func() { _ = store.Close() }()

			count, err := store.Count()
			if err != nil {
				return fmt.Errorf("count events: %w", err)
			}

			fmt.Printf("Storage file: %s\n", args[0])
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
		},
	}

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
