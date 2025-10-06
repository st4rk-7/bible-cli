package bible

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/st4rk/bible-cli/internal/bible"
	"github.com/spf13/cobra"
)

var randomCmd = &cobra.Command{
	Use:   "random",
	Short: "Get a random popular verse",
	Long: `Displays a single, popular verse from the Bible.
The verses are chosen from a curated list of well-known verses that are meaningful on their own without needing surrounding context.`,
	Run: func(cmd *cobra.Command, args []string) {
		refs, err := bible.LoadPopularVerses()
		if err != nil {
			er(fmt.Sprintf("Error loading popular verses: %v", err))
		}
		if len(refs) == 0 {
			er("No popular verses found in the list.")
		}

		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		randomRef := refs[r.Intn(len(refs))]

		book, ok := bib.FindBook(randomRef.Book)
		if !ok {
			er(fmt.Sprintf("Could not find book '%s' from popular verses list.", randomRef.Book))
		}

		chapter, ok := book.FindChapter(randomRef.Chapter)
		if !ok {
			er(fmt.Sprintf("Could not find chapter %d in '%s' from popular verses list.", randomRef.Chapter, randomRef.Book))
		}

		verse, ok := chapter.FindVerse(randomRef.Verse)
		if !ok {
			er(fmt.Sprintf("Could not find verse %d in %s %d from popular verses list.", randomRef.Verse, randomRef.Book, randomRef.Chapter))
		}

		fmt.Printf("%s %d:%d\n%s\n", book.Name, chapter.Chapter, verse.Verse, verse.Text)
	},
}

func init() {
	rootCmd.AddCommand(randomCmd)
}

