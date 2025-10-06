package bible

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/st4rk/bible-cli/internal/bible"
	"github.com/spf13/cobra"
)

// referenceRegexp is compiled once at the package level for efficiency.
var referenceRegexp = regexp.MustCompile(`(?i)^([\w\s]+?):(\d+)(?::(\d+)(?:-(\d+))?)?$`)

var (
	bib  bible.Bible
	meta bible.Metadata

	rootCmd = &cobra.Command{
		Use:   "bible [reference]",
		Short: "A fast, offline-first Bible CLI",
		Long: `Bible CLI is a command-line tool for reading and searching the Bible (KJV).

Provide a reference like "John:3:16" to get a specific verse, or use one of the available sub-commands.`,
		// This runs if no sub-command is provided.
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				cmd.Help()
				return
			}
			handleReference(bib, args)
		},
	}
)

// Execute is the main entry point for the CLI application.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		er(err)
	}
}

// This function runs before main() and is used for setup.
func init() {
	var err error
	bib, meta, err = bible.Load()
	if err != nil {
		er(fmt.Sprintf("error loading bible: %v", err))
	}
}

func er(msg interface{}) {
	fmt.Println("Error:", msg)
	os.Exit(1)
}

func handleReference(bib bible.Bible, args []string) {
	command := strings.Join(args, " ")
	matches := referenceRegexp.FindStringSubmatch(command)

	if matches == nil {
		er(fmt.Sprintf("invalid reference format: '%s'\nExpected format: Book:Chapter[:Verse[-Verse]] (e.g., Genesis:1:10 or Exodus:20)", command))
	}

	bookName := strings.TrimSpace(matches[1])
	chapterStr := matches[2]
	startVerseStr := matches[3]
	endVerseStr := matches[4]

	book, ok := bib.FindBook(bookName)
	if !ok {
		er(fmt.Sprintf("book '%s' not found", bookName))
	}

	chapterNum, _ := strconv.Atoi(chapterStr)
	chapter, ok := book.FindChapter(chapterNum)
	if !ok {
		er(fmt.Sprintf("chapter %d not found in '%s'", chapterNum, book.Name))
	}

	// Case 1: No verse specified, print the whole chapter
	if startVerseStr == "" {
		fmt.Printf("--- %s %d ---\n", book.Name, chapter.Chapter)
		for _, verse := range chapter.Verses {
			fmt.Printf("%d %s\n", verse.Verse, verse.Text)
		}
		return
	}

	// Case 2: A single verse or a range is specified
	startVerse, _ := strconv.Atoi(startVerseStr)
	endVerse := startVerse
	if endVerseStr != "" {
		endVerse, _ = strconv.Atoi(endVerseStr)
	}

	if startVerse > endVerse {
		er(fmt.Sprintf("invalid verse range %d-%d", startVerse, endVerse))
	}

	foundVerse := false
	for _, verse := range chapter.Verses {
		if verse.Verse >= startVerse && verse.Verse <= endVerse {
			fmt.Printf("%s %d:%d %s\n", book.Name, chapter.Chapter, verse.Verse, verse.Text)
			foundVerse = true
		}
	}

	if !foundVerse {
		if startVerse == endVerse {
			er(fmt.Sprintf("verse %d not found in %s %d", startVerse, book.Name, chapter.Chapter))
		} else {
			er(fmt.Sprintf("no verses found in range %d-%d for %s %d", startVerse, endVerse, book.Name, chapter.Chapter))
		}
	}
}
