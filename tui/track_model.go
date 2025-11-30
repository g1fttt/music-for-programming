package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type trackModel struct {
	title    string
	progress progress.Model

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
	case tea.KeyMsg:
		switch msg.String() {
		case "]":
			return m, m.progress.IncrPercent(0.1)
		case "[":
			return m, m.progress.DecrPercent(0.1)
		}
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

	progressView := lipgloss.JoinHorizontal(
		lipgloss.Center,
		m.progress.View(),
		fmt.Sprintf("%.2f", 0.0),
	)
	progressView = lipgloss.Place(
		m.width, m.height,
		lipgloss.Center,
		lipgloss.Center,
		progressView,
	)

	return lipgloss.JoinVertical(lipgloss.Top, titleView, progressView)
}
