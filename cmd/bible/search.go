package bible

import (
	"fmt"
	"strings"

	"github.com/st4rk/bible-cli/internal/tui"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <term>",
	Short: "Search for verses containing a specific term",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		searchTerm := strings.Join(args, " ")
		lowerSearchTerm := strings.ToLower(searchTerm)

		var results []tui.SearchResult
		for _, book := range bib {
			for _, chapter := range book.Chapters {
				for _, verse := range chapter.Verses {
					if strings.Contains(strings.ToLower(verse.Text), lowerSearchTerm) {
						results = append(results, tui.SearchResult{
							Book:    book.Name,
							Chapter: chapter.Chapter,
							Verse:   verse.Verse,
							Text:    verse.Text,
						})
					}
				}
			}
		}

		if len(results) == 0 {
			fmt.Println("No results found.")
		} else {
			tui.StartTea(results)
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
