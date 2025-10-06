package tui

import "github.com/charmbracelet/lipgloss"

var (
	// General document styling
	docStyle = lipgloss.NewStyle().Padding(1, 2, 1, 2)

	// Style for the highlighted, selected list item
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170")).Bold(true)

	// Style for a regular list item
	itemStyle = lipgloss.NewStyle().PaddingLeft(4)

	// Style for the help text at the bottom
	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Padding(1, 0)
)