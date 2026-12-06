package tui

import (
	"fmt"
	"time"

	"github.com/g1fttt/music-for-programming/player"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type trackModel struct {
	title  string
	paused bool

	currentPosition time.Duration
	totalLength     time.Duration

	progress progress.Model
	help     help.Model
	keys     trackKeyMap

	width, height int
}

func initialTrackModel() trackModel {
	progress := progress.New(progress.WithGradient(accentColor, selectionColor))
	progress.ShowPercentage = false

	return trackModel{
		progress: progress,
		help:     help.New(),
		keys:     newTrackKeyMap(),
	}
}

func (m trackModel) Init() tea.Cmd {
	return nil
}

func (m trackModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.progress.Width = calcByPercentage(m.width, 50)
		m.help.Width = m.width
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.Help) {
			m.help.ShowAll = !m.help.ShowAll
		}
	case progress.FrameMsg:
		updatedProgressModel, cmd := m.progress.Update(msg)
		m.progress = updatedProgressModel.(progress.Model)

		return m, cmd
	}

	return m, nil
}

func (m trackModel) View() string {
	titleView := customTitleStyle.Render(m.title)

	logo := `
[0;93m▄▄▄▄▄[0;37m [0;93m▄[0;96m▄[0;32m▄[0;37m   [0;93m▄▄[0;93;42m▓▒[0;93m▀[0;93;42m▓▀▓[0;93m▄[0;37m [0;93m▄[0;93;42m▓▀▒[0;93m▀█[0;93;42m▓▒[0;93m▄[0m
[0;93;42m█[0;93m▄[0;93;42m▀▓[0;93m▀[0;93;42m▓[0;37m [0;93;42m▓▒░[0;93m▄[0;37m [0;93;42m▓[0;32m██[0;93;42m░[0;37m [0;93;42m▒[0;32m██[0;93;42m░[0;37m [0;93;42m▓[0;32m██[0;93;42m░[0;37m  [0;93;42m▒[0;32m█[0;93;42m░[0m
[0;93;42m▓[0;32m██[0;93;42m░[0;37m [0;93;42m░[0;37m [0;93;42m░[0;32m▓█[0;93;42m▓[0;37m [0;93;42m▒[0;32m▓▓[0;93;42m░[0;32m▄[0;37m     [0;93;42m▓[0;32m██[0;93;42m░[0;37m  [0;93;42m░[0;32m██[0m
[0;93;42m▒[0;32m███[0;37m   [0;93;42m░[0;32m██[0;93;42m▒[0;37m [0;93;42m▒[0;32m███[0;37m      [0;93;42m▒[0;32m███[0;37m [0;32m▄█▀[0;37m [0m
[0;93;42m░[0;32m█▓▓[0;37m   [0;32m███[0;93;42m▒[0;37m [0;93;42m░[0;32m▓▓[0;93;42m░[0;37m      [0;93;42m░[0;32m███▀[0;37m    [0m
[0;32m▀▀█▓[0;37m   [0;93;42m░[0;32m██[0;93;42m░[0;37m [0;32m▀██▓[0;37m      [0;32m▀█▓█[0;37m     [0m
[0;37m       [0;32m▀▀[0;37m               [0;32m▀▀[0;37m     [0m
`

	textStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(textColor))

	activePlayStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(selectionColor))

	if m.paused {
		activePlayStyle = activePlayStyle.
			Foreground(lipgloss.Color(unfocusedColor))

		textStyle = textStyle.
			Foreground(lipgloss.Color(unfocusedColor))
	}

	formattedTime := fmt.Sprintf("%s %s %s",
		activePlayStyle.Render(formatDuration(m.currentPosition)),
		lipgloss.NewStyle().
			Foreground(lipgloss.Color(unfocusedColor2)).
			Render("/"),
		lipgloss.NewStyle().
			Foreground(lipgloss.Color(unfocusedColor)).
			Render(formatDuration(m.totalLength)),
	)

	rightInfo := lipgloss.JoinVertical(
		lipgloss.Left,
		formattedTime,
		textStyle.Render(fmt.Sprintf("Volume: %d%%", player.AppConfig.Player.Volume)),
	)

	progressView := lipgloss.JoinHorizontal(
		lipgloss.Top,
		m.progress.View(),
		" ",
		rightInfo,
	)

	progressView = lipgloss.JoinVertical(lipgloss.Center, logo, progressView)

	helpView := lipgloss.NewStyle().
		Padding(2, 2).
		Render(m.help.View(m.keys))

	availHeight := max(0, m.height-lipgloss.Height(titleView)-lipgloss.Height(helpView))

	// Center the whole thing
	progressView = lipgloss.Place(
		m.width, availHeight,
		lipgloss.Center,
		0.7,
		progressView,
	)

	return lipgloss.JoinVertical(lipgloss.Top, titleView, progressView, helpView)
}

func (m *trackModel) UpdatePosition(current, total time.Duration) tea.Cmd {
	m.currentPosition = current
	m.totalLength = total

	var percent float64

	if total > 0 {
		percent = current.Seconds() / total.Seconds()
	}

	return m.progress.SetPercent(percent)
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

type trackKeyMap struct {
	TogglePause key.Binding
	VolumeUp    key.Binding
	VolumeDown  key.Binding
	Quit        key.Binding
	Help        key.Binding
}

func newTrackKeyMap() trackKeyMap {
	return trackKeyMap{
		TogglePause: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "pause/play"),
		),
		VolumeUp: key.NewBinding(
			key.WithKeys("+"),
			key.WithHelp("+", "vol up"),
		),
		VolumeDown: key.NewBinding(
			key.WithKeys("-"),
			key.WithHelp("-", "vol down"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q"),
			key.WithHelp("q", "back"),
		),
		Help: key.NewBinding(key.WithKeys("?")),
	}
}

func (k trackKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.TogglePause, k.VolumeUp, k.VolumeDown, k.Quit}
}

func (k trackKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.TogglePause, k.VolumeUp, k.VolumeDown},
		{k.Quit},
	}
}
