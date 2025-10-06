package bible

import (
	"encoding/json"
	"fmt"
	_ "embed"
	"strings"
)

//go:embed bible-kjv.json
var bibleJSON []byte

//go:embed popular-verses.json
var popularVersesJSON []byte

// Verse represents a single verse in the Bible.
type Verse struct {
	Verse int    `json:"verse"`
	Text  string `json:"text"`
}

// Chapter represents a single chapter, containing multiple verses.
type Chapter struct {
	Chapter int     `json:"chapter"`
	Verses  []Verse `json:"verses"`
}

// Book represents a single book of the Bible, containing multiple chapters.
type Book struct {
	Name     string    `json:"book"`
	Chapters []Chapter `json:"chapters"`
}

// Bible represents the entire collection of books.
type Bible []Book

// Metadata holds information about the Bible translation.
type Metadata struct {
	Name        string `json:"name"`
	ShortName   string `json:"shortname"`
	Copyright   string `json:"copyright_statement"`
}

type FlatVerse struct {
	BookName string `json:"book_name"`
	Chapter  int    `json:"chapter"`
	Verse    int    `json:"verse"`
	Text     string `json:"text"`
}

type BibleData struct {
	Metadata Metadata    `json:"metadata"`
	Verses   []FlatVerse `json:"verses"`
}

// Load parses the embedded bible data and transforms it into a usable structure.
func Load() (Bible, Metadata, error) {
	var data BibleData
	err := json.Unmarshal(bibleJSON, &data)
	if err != nil {
		return nil, Metadata{}, fmt.Errorf("could not parse bible data: %w", err)
	}

	// Transform the flat verse list into a nested structure.
	var bible Bible
	bookMap := make(map[string]*Book)
	chapterMap := make(map[string]*Chapter)

	for _, v := range data.Verses {
		if _, ok := bookMap[v.BookName]; !ok {
			bible = append(bible, Book{Name: v.BookName})
			bookMap[v.BookName] = &bible[len(bible)-1]
		}
		book := bookMap[v.BookName]

		chapterKey := fmt.Sprintf("%s-%d", v.BookName, v.Chapter)
		if _, ok := chapterMap[chapterKey]; !ok {
			book.Chapters = append(book.Chapters, Chapter{Chapter: v.Chapter})
			chapterMap[chapterKey] = &book.Chapters[len(book.Chapters)-1]
		}
		chapter := chapterMap[chapterKey]

		cleanedText := strings.TrimSpace(strings.TrimPrefix(v.Text, "\u00b6"))
		chapter.Verses = append(chapter.Verses, Verse{Verse: v.Verse, Text: cleanedText})
	}

	return bible, data.Metadata, nil
}

// FindBook searches for a book by name (case-insensitive).
func (b Bible) FindBook(name string) (*Book, bool) {
	for i, book := range b {
		if strings.EqualFold(book.Name, name) {
			return &b[i], true
		}
	}
	return nil, false
}

// VerseReference defines the location of a specific verse.
type VerseReference struct {
	Book    string `json:"book"`
	Chapter int    `json:"chapter"`
	Verse   int    `json:"verse"`
}

// LoadPopularVerses parses the embedded list of popular verse references.
func LoadPopularVerses() ([]VerseReference, error) {
	var refs []VerseReference
	err := json.Unmarshal(popularVersesJSON, &refs)
	if err != nil {
		return nil, fmt.Errorf("could not parse popular-verses.json: %w", err)
	}
	return refs, nil
}

// FindVerse searches for a specific verse within a chapter.
func (c *Chapter) FindVerse(verseNum int) (*Verse, bool) {
	for i, verse := range c.Verses {
		if verse.Verse == verseNum {
			return &c.Verses[i], true
		}
	}
	return nil, false
}

// FindChapter searches for a chapter by number within a book.
func (b *Book) FindChapter(chapterNum int) (*Chapter, bool) {
	for i, chapter := range b.Chapters {
		if chapter.Chapter == chapterNum {
			return &b.Chapters[i], true
		}
	}
	return nil, false
}