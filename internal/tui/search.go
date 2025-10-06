package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// SearchResult holds the data for a single search result.
type SearchResult struct {
	Book    string
	Chapter int
	Verse   int
	Text    string
}

// model holds the state for the search results TUI.
type model struct {
	results []SearchResult
	cursor  int
	height  int
}

// NewSearchModel creates a new model for the search TUI.
func NewSearchModel(results []SearchResult) model {
	return model{results: results}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.results)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("Found %d results. (verse %d/%d)\n\n", len(m.results), m.cursor+1, len(m.results)))

	// Calculate the visible portion of the list
	// We leave space for the header and footer text
	const verticalMargin = 5
	visibleHeight := m.height - verticalMargin
	if visibleHeight < 1 { // Ensure visibleHeight is at least 1 to avoid panic
		visibleHeight = 1
	}

	// Adjust the start of the viewport to keep the cursor centered,
	// but don't scroll past the beginning or end of the list.
	start := m.cursor - visibleHeight/2
	if start < 0 {
		start = 0
	}
	end := start + visibleHeight
	if end > len(m.results) {
		end = len(m.results)
		start = end - visibleHeight
		if start < 0 {
			start = 0
		}
	}

	for i := start; i < end; i++ {
		res := m.results[i]
		cursor := " " // Default cursor
		if m.cursor == i {
			cursor = ">"
			b.WriteString(selectedItemStyle.Render(fmt.Sprintf("%s %s %d:%d", cursor, res.Book, res.Chapter, res.Verse)))
			b.WriteString(selectedItemStyle.Render("\n" + res.Text + "\n"))
		} else {
			b.WriteString(itemStyle.Render(fmt.Sprintf("  %s %d:%d\n", res.Book, res.Chapter, res.Verse)))
		}
	}

	b.WriteString(helpStyle.Render("Use up/down arrows to navigate. Press 'q' to quit."))
	return docStyle.Render(b.String())
}

// StartTea launches the Bubble Tea program for the search results.
func StartTea(results []SearchResult) {
	p := tea.NewProgram(NewSearchModel(results))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}