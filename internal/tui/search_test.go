package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSearchModel_Update(t *testing.T) {
	// Setup a model with some mock data for our tests
	results := []SearchResult{
		{Book: "Genesis", Chapter: 1, Verse: 1, Text: "In the beginning..."},
		{Book: "John", Chapter: 3, Verse: 16, Text: "For God so loved..."},
		{Book: "Psalm", Chapter: 23, Verse: 1, Text: "The Lord is my shepherd..."},
	}

	t.Run("down arrow moves cursor", func(t *testing.T) {
		m := NewSearchModel(results)
		if m.cursor != 0 {
			t.Fatalf("initial cursor position should be 0, got %d", m.cursor)
		}

		// Send a 'down' key message to the Update function
		updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})

		// Assert that the cursor has moved to the next item
		newCursor := updatedModel.(model).cursor
		if newCursor != 1 {
			t.Errorf("cursor should have moved to 1, but got %d", newCursor)
		}
	})

	t.Run("up arrow does not move cursor past the top", func(t *testing.T) {
		m := NewSearchModel(results) // Starts with cursor at 0

		// Send an 'up' key message
		updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})

		// Assert that the cursor has not changed
		newCursor := updatedModel.(model).cursor
		if newCursor != 0 {
			t.Errorf("cursor should have remained at 0, but got %d", newCursor)
		}
	})

	t.Run("q quits the program", func(t *testing.T) {
		m := NewSearchModel(results)

		// Send a 'q' key message
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})

		// Assert that the returned command is the 'Quit' command
		if cmd == nil || cmd() != tea.Quit() {
			t.Error("expected the tea.Quit command to be returned, but it wasn't")
		}
	})
}