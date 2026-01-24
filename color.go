package main

import "github.com/charmbracelet/lipgloss"

var Color = struct {
	Highlight lipgloss.Color
	Border    lipgloss.Color
	Green     lipgloss.Color
	Secondary lipgloss.Color
}{
	Highlight: lipgloss.Color("#7D56F4"),
	Border:    lipgloss.Color("#5A5A5A"),
	Green:     lipgloss.Color("#04B575"),
	Secondary: lipgloss.Color("#6C6C6C"),
}
