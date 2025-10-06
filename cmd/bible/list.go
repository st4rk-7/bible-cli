package bible

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [book name...]",
	Short: "List all books or chapters in a book",
	Long: `Lists all available books in the Bible.
When a book name is provided, it lists all chapters within that book and their verse counts.`,
	Example: `  bible list
  bible list Genesis
  bible list "1 John"`,
	Args:  cobra.ArbitraryArgs,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Available books:")
			sort.Slice(bib, func(i, j int) bool {
				return bib[i].Name < bib[j].Name
			})
			for _, book := range bib {
				fmt.Println("-", book.Name)
			}
			return
		}

		bookName := strings.Join(args, " ")
		book, ok := bib.FindBook(bookName)
		if !ok {
			er(fmt.Sprintf("book '%s' not found", bookName))
		}

		fmt.Printf("--- Chapters in %s ---\n", book.Name)
		for _, chapter := range book.Chapters {
			fmt.Printf("  Chapter %d: %d verses\n", chapter.Chapter, len(chapter.Verses))
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
