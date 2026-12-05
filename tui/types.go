package tui

import "github.com/charmbracelet/lipgloss"

const (
	accentColor     = "#588157"
	selectionColor  = "#A3B18A"
	textColor       = "#DAD7CD"
	unfocusedColor  = "#454545"
	unfocusedColor2 = "#555555"

	invalidTrackIndex = -1
)

var (
	viewportStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder())
	titleStyle = lipgloss.NewStyle().
			Background(lipgloss.Color(accentColor)).
			Foreground(lipgloss.Color(textColor))
	selectedListTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(selectionColor)).
				Border(lipgloss.ThickBorder(), false, false, false, true).
				BorderForeground(lipgloss.Color(selectionColor)).
				PaddingLeft(1)

	customTitleStyle = titleStyle.MarginLeft(2)
)
