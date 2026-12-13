package ui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const (
	pickerDelay     = 300 * time.Millisecond
	pickerMinQuery  = 2
	pickerResults   = 10
	pickerMaxRows   = 8
	pickerMaxWidth  = 50
	pickerFrameCols = 4
	pickerFrameRows = 7
)

type locationPicker struct {
	open     bool
	input    textinput.Model
	search   int
	pending  bool
	results  []geocoding.LocationInfo
	selected int
	err      error
}

type pickerSearchMsg struct {
	search int
}

type pickerResultsMsg struct {
	search  int
	results []geocoding.LocationInfo
	err     error
}

func (p locationPicker) query() string {
	return strings.TrimSpace(p.input.Value())
}

func (p locationPicker) searchable() bool {
	return len([]rune(p.query())) >= pickerMinQuery
}

func (p *locationPicker) startSearch(delay time.Duration) tea.Cmd {
	p.search++
	p.results = nil
	p.selected = 0
	p.err = nil
	p.pending = p.searchable()
	if !p.pending {
		return nil
	}
	search := p.search
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return pickerSearchMsg{search: search}
	})
}

func (m Model) pickerWidth() int {
	return max(min(m.Width-pickerFrameCols, pickerMaxWidth), 1)
}

func (m *Model) resizePicker() {
	if !m.picker.open {
		return
	}
	m.picker.input.SetWidth(max(m.pickerWidth()-lipgloss.Width(m.picker.input.Prompt)-1, 1))
	m.picker.input.SetCursor(m.picker.input.Position())
}

func (m *Model) openPicker() tea.Cmd {
	input := textinput.New()
	input.Placeholder = m.Config.Messages.PickerPlaceholder
	styles := input.Styles()
	styles.Focused = textinput.StyleState{}
	if m.Config.ColorfulTUI {
		styles.Focused.Prompt = lipgloss.NewStyle().Foreground(ColorLocation)
		styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(ColorHints)
	}
	input.SetStyles(styles)

	m.picker = locationPicker{open: true, input: input, search: m.picker.search + 1}
	m.resizePicker()
	return m.picker.input.Focus()
}

func (m *Model) closePicker() {
	m.picker = locationPicker{search: m.picker.search + 1}
}

func (m *Model) updatePicker(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case pickerSearchMsg:
		if msg.search != m.picker.search {
			return nil
		}
		return SearchLocations(m.picker.query(), msg.search)

	case pickerResultsMsg:
		if msg.search == m.picker.search {
			m.picker.pending = false
			m.picker.results = msg.results
			m.picker.err = msg.err
		}
		return nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.closePicker()
			return nil
		case "up":
			m.picker.selected = max(m.picker.selected-1, 0)
			return nil
		case "down":
			m.picker.selected = max(min(m.picker.selected+1, len(m.picker.results)-1), 0)
			return nil
		case "enter":
			return m.confirmPicker()
		}
	}

	before := m.picker.query()
	var cmd tea.Cmd
	m.picker.input, cmd = m.picker.input.Update(msg)
	if m.picker.query() == before {
		return cmd
	}
	return tea.Batch(cmd, m.picker.startSearch(pickerDelay))
}

func (m *Model) confirmPicker() tea.Cmd {
	switch {
	case m.picker.query() == "":
		return m.changeLocation(nil)
	case m.picker.err != nil:
		return m.picker.startSearch(0)
	case m.picker.selected < len(m.picker.results):
		return m.changeLocation(&m.picker.results[m.picker.selected])
	}
	return nil
}

func (m *Model) changeLocation(location *geocoding.LocationInfo) tea.Cmd {
	m.closePicker()

	m.Config.UserCity = ""
	m.Config.PickedLocation = nil
	m.target = geocoding.LocationInfo{}
	m.targetReady = false
	if location != nil {
		picked := cfg.PickedLocation(*location)
		m.Config.UserCity = location.City
		m.Config.PickedLocation = &picked
		m.target = *location
		m.targetReady = true
	}
	m.saveOption(func(c *cfg.UserConfig) {
		c.UserCity = m.Config.UserCity
		c.PickedLocation = m.Config.PickedLocation
	})

	m.generation++
	m.IsLoading = LoadingLocation
	m.refreshing = 0
	m.notice = ""
	m.updatedAt = time.Time{}
	m.isOfflineMode = false
	m.fromCache = false
	cmd := m.startUpdate()
	return tea.Batch(cmd, m.startSpinner())
}

func placeName(l geocoding.LocationInfo) string {
	parts := []string{l.City}
	if l.Region != "" && l.Region != l.City {
		parts = append(parts, l.Region)
	}
	if l.Country != "" {
		parts = append(parts, l.Country)
	}
	return strings.Join(parts, ", ")
}

func (m Model) pickerList(rows int) string {
	texts := m.Config.Messages
	item := func(text string, selected bool) string {
		style := lipgloss.NewStyle().Inline(true).MaxWidth(m.pickerWidth())
		if !selected {
			return style.Render("  " + text)
		}
		if m.Config.ColorfulTUI {
			style = style.Foreground(ColorLocation).Bold(true)
		}
		return style.Render("› " + text)
	}

	switch {
	case m.picker.query() == "":
		return item(texts.PickerAuto, true)
	case m.picker.pending:
		return texts.PickerSearching
	case m.picker.err != nil:
		return m.describeError(m.picker.err, LoadingLocation)
	case !m.picker.searchable():
		return ""
	case len(m.picker.results) == 0:
		return texts.CityNotFound + " " + m.picker.query()
	}

	first := max(m.picker.selected-rows+1, 0)
	last := min(first+rows, len(m.picker.results))
	var lines []string
	for i := first; i < last; i++ {
		lines = append(lines, item(placeName(m.picker.results[i]), i == m.picker.selected))
	}
	return strings.Join(lines, "\n")
}

func (m Model) overlayPicker(background string) string {
	if m.Width <= 0 || m.Height <= 0 {
		return ""
	}
	picker := m.renderPicker()
	width, height := lipgloss.Size(picker)
	c := newCanvas(m.Width, m.Height)
	c.text(0, 0, background)
	c.card((m.Width-width)/2, max((m.Height-height)/2, 0), picker)
	return c.render(true)
}

func (m Model) renderPicker() string {
	width := m.pickerWidth()
	title := lipgloss.Wrap(m.Config.Messages.PickerTitle, width, "")
	hint := lipgloss.Wrap(m.Config.Messages.PickerHint, width, "")
	rows := m.Height - pickerFrameRows - lipgloss.Height(title) - lipgloss.Height(hint)
	if rows < 1 {
		rows = max(min(m.Height-2, pickerMaxRows), 1)
		return lipgloss.JoinVertical(lipgloss.Left, m.picker.input.View(), m.pickerList(rows))
	}
	rows = min(rows, pickerMaxRows)

	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(width + pickerFrameCols)
	if m.Config.ColorfulTUI {
		title = lipgloss.NewStyle().Foreground(ColorLocation).Render(title)
		hint = lipgloss.NewStyle().Foreground(ColorHints).Render(hint)
		box = box.BorderForeground(ColorWindow)
	}
	list := lipgloss.NewStyle().Width(width).Height(rows).MaxHeight(rows).Render(m.pickerList(rows))
	content := lipgloss.JoinVertical(lipgloss.Left, title, "", m.picker.input.View(), "", list, "", hint)
	return box.Render(content)
}
