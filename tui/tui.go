package tui

import (
	"strconv"

	"github.com/g1fttt/mfp-cli/player"
	"github.com/mmcdole/gofeed"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func New(rssFeed *gofeed.Feed) *tea.Program {
	return tea.NewProgram(initialModel(rssFeed), tea.WithAltScreen())
}

type model struct {
	rssFeed *gofeed.Feed
	player  *player.Player

	trackList                list.Model
	trackListWidthPercentage int

	trackModel trackModel

	trackListViewport viewport.Model
	trackViewport     viewport.Model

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

		trackList: trackList,

		trackModel: trackModel,

		trackListViewport: viewport,
		trackViewport:     viewport,

		currentTrackIndex: invalidTrackIndex,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			m.currentTrackIndex = invalidTrackIndex

			m.trackListWidthPercentage = 100

			return m, tea.WindowSize()
		case "enter":
			if m.trackList.SettingFilter() {
				break
			}

			m.currentTrackIndex = m.trackList.GlobalIndex()

			item := m.rssFeed.Items[m.currentTrackIndex]
			enclosure := item.Enclosures[0]

			size, _ := strconv.Atoi(enclosure.Length)
			m.player.UpdateResource(enclosure.URL, int64(size))
			m.player.Play()

			m.trackListWidthPercentage = 50

			m.trackModel.title = item.Title
			// m.trackModel.duration = m.player.CurrentTrackDuration()

			return m, tea.WindowSize()
		case "shift+left":
			m.trackListWidthPercentage -= 10

			return m, tea.WindowSize()
		case "shift+right":
			m.trackListWidthPercentage += 10

			return m, tea.WindowSize()
		}
	case tea.WindowSizeMsg:
		m.processWindowSizeMsg(msg)
	}

	var trackListCmd tea.Cmd
	m.trackList, trackListCmd = m.trackList.Update(msg)

	updatedTrackModel, trackModelCmd := m.trackModel.Update(msg)
	m.trackModel = updatedTrackModel.(trackModel)

	return m, tea.Batch(trackListCmd, trackModelCmd)
}

func (m model) View() string {
	m.trackListViewport.SetContent(m.trackList.View())

	view := m.trackListViewport.View()

	if m.validTrackChosed() {
		m.trackViewport.SetContent(m.trackModel.View())

		view = lipgloss.JoinHorizontal(lipgloss.Center, view, m.trackViewport.View())
	}

	return view
}

func (m *model) processWindowSizeMsg(msg tea.WindowSizeMsg) {
	if m.validTrackChosed() {
		const trackListMinWidthPercentage = 40
		const trackListMaxWidthPercentage = 60

		m.trackListWidthPercentage = clamp(
			m.trackListWidthPercentage,
			trackListMinWidthPercentage,
			trackListMaxWidthPercentage,
		)
	} else {
		m.trackListWidthPercentage = 100
	}

	trackListWidth := calcByPercentage(msg.Width, m.trackListWidthPercentage)

	topBorderSize := viewportStyle.GetBorderTopSize()
	bottomBorderSize := viewportStyle.GetBorderBottomSize()

	m.trackList.SetSize(trackListWidth, msg.Height-topBorderSize-bottomBorderSize)

	m.trackListViewport.Width = trackListWidth
	m.trackListViewport.Height = msg.Height

	trackModelWidthPercentage := 100 - m.trackListWidthPercentage

	m.setTrackModelSize(msg.Width, msg.Height, trackModelWidthPercentage)
}

func (m *model) setTrackModelSize(width, height, widthPercentage int) {
	trackModelWidth := calcByPercentage(width, widthPercentage)

	m.trackViewport.Width = trackModelWidth
	m.trackViewport.Height = height

	// Used for internal calculations
	m.trackModel.width = trackModelWidth
	m.trackModel.height = height
}

func (m *model) validTrackChosed() bool {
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

func clamp(value, min_, max_ int) int {
	return min(max(value, min_), max_)
}
