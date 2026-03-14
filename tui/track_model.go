package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type trackModel struct {
	title    string
	progress progress.Model

	currentPosition time.Duration
	totalLength     time.Duration

	width, height int
}

func initialTrackModel() trackModel {
	progress := progress.New(progress.WithGradient(accentColor, selectionColor))
	progress.ShowPercentage = false

	return trackModel{
		progress: progress,
	}
}

func (m trackModel) Init() tea.Cmd {
	return nil
}

func (m trackModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.progress.Width = calcByPercentage(m.width, 50)
	case progress.FrameMsg:
		updatedProgressModel, cmd := m.progress.Update(msg)
		m.progress = updatedProgressModel.(progress.Model)

		return m, cmd
	}

	return m, nil
}

func (m trackModel) View() string {
	titleView := customTitleStyle.Render(m.title)

	formattedTime := fmt.Sprintf(
		"%s / %s", formatDuration(m.currentPosition), formatDuration(m.totalLength))

	// TODO: Add volume visualizer
	progressView := lipgloss.JoinHorizontal(
		lipgloss.Center,
		m.progress.View(),
		formattedTime,
	)

	progressView = lipgloss.Place(
		m.width, m.height,
		lipgloss.Center,
		lipgloss.Center,
		progressView,
	)

	return lipgloss.JoinVertical(lipgloss.Top, titleView, progressView)
}

func (m *trackModel) UpdatePosition(current, total time.Duration) {
	m.currentPosition = current
	m.totalLength = total

	percent := current.Seconds() / total.Seconds()
	m.progress.SetPercent(percent)
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
