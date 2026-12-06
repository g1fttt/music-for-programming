package tui

import (
	"strconv"
	"time"

	"github.com/g1fttt/music-for-programming/player"
	"github.com/g1fttt/music-for-programming/utils"

	"github.com/mmcdole/gofeed"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	trackListMinWidthPercent = 40
	trackListMaxWidthPercent = 60

	trackListStartingWidthPercent = 100
)

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func New(rssFeed *gofeed.Feed) *tea.Program {
	return tea.NewProgram(initialModel(rssFeed), tea.WithAltScreen())
}

type model struct {
	rssFeed *gofeed.Feed
	player  *player.Player

	trackList             list.Model
	trackListWidthPercent int
	trackListViewport     viewport.Model

	trackModel    trackModel
	trackViewport viewport.Model

	currentTrackIndex int
}

func initialModel(rssFeed *gofeed.Feed) model {
	trackListItems := make([]list.Item, rssFeed.Len())

	for i, item := range rssFeed.Items {
		trackListItems[i] = trackListItem(item.Title)
	}

	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.Styles.SelectedTitle = selectedListTitleStyle

	trackList := list.New(trackListItems, d, 0, 0)
	trackList.Title = rssFeed.Title
	trackList.Styles.Title = titleStyle
	trackList.InfiniteScrolling = true
	trackList.DisableQuitKeybindings()

	trackModel := initialTrackModel()

	viewport := viewport.New(0, 0)
	viewport.Style = viewportStyle

	return model{
		rssFeed: rssFeed,
		player:  player.New(),

		trackList:             trackList,
		trackListWidthPercent: trackListStartingWidthPercent,
		trackListViewport:     viewport,

		trackModel:    trackModel,
		trackViewport: viewport,

		currentTrackIndex: invalidTrackIndex,
	}
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.trackList.SettingFilter() {
			break
		}

		switch msg.String() {
		case "+":
			m.player.UpdateVolume(0.5)
		case "-":
			m.player.UpdateVolume(-0.5)
		case "q":
			m.currentTrackIndex = invalidTrackIndex
			m.trackListWidthPercent = trackListStartingWidthPercent

			m.player.Stop()

			return m, tea.WindowSize()
		case " ":
			m.player.TogglePaused()
			m.trackModel.paused = m.player.IsPaused()
		case "enter":
			if m.trackList.SelectedItem() == nil {
				break
			}

			m.currentTrackIndex = m.trackList.GlobalIndex()

			item := m.rssFeed.Items[m.currentTrackIndex]
			enclosure := item.Enclosures[0]

			size, _ := strconv.Atoi(enclosure.Length)
			m.player.UpdateResource(enclosure.URL, int64(size))
			m.player.Play()

			m.trackListWidthPercent = trackListStartingWidthPercent / 2

			m.trackModel.title = item.Title

			return m, tea.WindowSize()
		case "shift+left":
			m.trackListWidthPercent -= 10

			return m, tea.WindowSize()
		case "shift+right":
			m.trackListWidthPercent += 10

			return m, tea.WindowSize()
		}
	case tea.WindowSizeMsg:
		m.processWindowSizeMsg(msg)
	case tickMsg:
		cmd := m.trackModel.UpdatePosition(m.player.Position(), m.player.Length())

		return m, tea.Batch(cmd, tick())
	}

	var trackListCmd tea.Cmd
	m.trackList, trackListCmd = m.trackList.Update(msg)

	m.trackModel.volume = m.player.Volume()

	updatedTrackModel, trackModelCmd := m.trackModel.Update(msg)
	m.trackModel = updatedTrackModel.(trackModel)

	return m, tea.Batch(trackListCmd, trackModelCmd)
}

func (m model) View() string {
	m.trackListViewport.SetContent(m.trackList.View())

	view := m.trackListViewport.View()

	if m.validTrackChosen() {
		m.trackViewport.SetContent(m.trackModel.View())

		view = lipgloss.JoinHorizontal(lipgloss.Center, view, m.trackViewport.View())
	}

	return view
}

func (m *model) processWindowSizeMsg(msg tea.WindowSizeMsg) {
	if m.validTrackChosen() {
		m.trackListWidthPercent = utils.Clamp(
			m.trackListWidthPercent,
			trackListMinWidthPercent,
			trackListMaxWidthPercent,
		)
	} else {
		m.trackListWidthPercent = trackListStartingWidthPercent
	}

	trackListWidth := calcByPercentage(msg.Width, m.trackListWidthPercent)

	topBorderSize := viewportStyle.GetBorderTopSize()
	bottomBorderSize := viewportStyle.GetBorderBottomSize()

	m.trackList.SetSize(trackListWidth, msg.Height-topBorderSize-bottomBorderSize)

	m.trackListViewport.Width = trackListWidth
	m.trackListViewport.Height = msg.Height

	trackModelWidthPercent := 100 - m.trackListWidthPercent

	m.setTrackModelSize(msg.Width, msg.Height, trackModelWidthPercent)
}

func (m *model) setTrackModelSize(width, height, widthPercentage int) {
	trackModelWidth := calcByPercentage(width, widthPercentage)

	m.trackViewport.Width = trackModelWidth
	m.trackViewport.Height = height

	// Used for internal calculations
	m.trackModel.width = trackModelWidth
	m.trackModel.height = height
}

func (m *model) validTrackChosen() bool {
	return m.currentTrackIndex != invalidTrackIndex
}

type trackListItem string

func (t trackListItem) Title() string       { return string(t) }
func (t trackListItem) Description() string { return "" }
func (t trackListItem) FilterValue() string { return t.Title() }

func calcByPercentage(value, percentage int) int {
	// Don't let the value to be rounded
	temp := float32(value) / 100.0 * float32(percentage)

	return int(temp)
}
