package ui

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"net"
	"slices"
	"strings"
	"text/template"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/guptarohit/asciigraph"
	"github.com/zenpaw-labs/skypaw/network"
	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/network/weather"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

//TODO: Interactive location picker

const (
	// Loading
	LoadingError     = -1
	LoadingCompleted = 0
	LoadingLocation  = 1
	LoadingWeather   = 2
	LoadingSunrise   = 3
	LoadingHourly    = 4
)

type Model struct {
	// Weather
	City             string
	Weather          weather.WeatherResponse
	SunriseAndSunset weather.SunriseAndSunsetResponse
	Hourly           weather.HourlyWeatherResponse
	Location         geocoding.LocationInfo

	// Status
	CurrentTime    time.Time
	CurrentWeekday time.Weekday
	CurrentMonth   time.Month
	IsLoading      int
	isOfflineMode  bool
	updatedAt      time.Time
	refreshing     int
	notice         string
	noticeUntil    time.Time
	Err            error
	spinner        spinner.Model
	frame          int
	elapsed        time.Duration
	sleep          float64
	sleepReady     bool

	// Window
	Width  int
	Height int

	// User config
	Config cfg.UserConfig

	// Other
	Version string

	tmplSingle *template.Template
	tmplLeft   *template.Template
	tmplRight  *template.Template
	tmplBottom *template.Template
}

func InitialModel(c cfg.UserConfig, version string) Model {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	network.SetTimeout(time.Duration(c.RequestTimeout) * time.Second)

	return Model{
		Config:      c,
		Version:     version,
		CurrentTime: time.Now(),
		IsLoading:   LoadingLocation,
		spinner:     s,
		tmplSingle:  loadTemplate(c.SingleLineTemplate, cfg.DefaultSingleLineTemplate, c.ColorfulTUI),
		tmplLeft:    loadBlock(c.TemplateLeft, cfg.DefaultTemplateLeft(), c.ColorfulTUI),
		tmplRight:   loadBlock(c.TemplateRight, cfg.DefaultTemplateRight(), c.ColorfulTUI),
		tmplBottom:  loadBlock(c.TemplateBottom, cfg.DefaultTemplateBottom(), c.ColorfulTUI),
	}
}

func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.Config.UserCity != "" {
		cmds = append(cmds, FetchLocationByName(m.Config.UserCity))
	} else {
		cmds = append(cmds, FetchLocation(m.Config, m.Config.WindowsLocalLocationDetection))
	}
	cmds = append(cmds, DoTick())
	cmds = append(cmds, DoWeatherRefreshTick(m.Config))
	cmds = append(cmds, m.spinner.Tick)
	if !m.Config.SingleLineOutput && m.Config.Animation.Enabled {
		cmds = append(cmds, DoSceneTick(m.Config))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case GeocodingMsg:
		m.Location = msg.Data
		if m.IsLoading != LoadingCompleted {
			m.IsLoading = LoadingWeather
		}
		m.advanceRefresh(LoadingWeather)
		return m, FetchWeather(m.Location, m.Config.Units)

	case WeatherMsg:
		m.Weather = msg.Data
		m.Location = msg.LocationInfo
		if m.IsLoading != LoadingCompleted {
			m.IsLoading = LoadingHourly
		}
		m.advanceRefresh(LoadingHourly)
		return m, FetchHourlyWeather(m.Location, m.Config)

	case HourlyWeatherMsg:
		m.Hourly = msg.HourlyWeatherResponse

		if err := convertToLocalTime(&m.Hourly); err != nil {
			log.Error("Failed to convert hourly time", "err", err)
		}

		if m.IsLoading != LoadingCompleted {
			m.IsLoading = LoadingSunrise
		}
		m.advanceRefresh(LoadingSunrise)
		return m, FetchSunriseAndSunset(m.Location)

	case SunriseAndSunsetMsg:
		m.IsLoading = LoadingCompleted
		m.SunriseAndSunset = msg.SunriseAndSunsetResponse
		m.isOfflineMode = false
		m.Err = nil
		m.updatedAt = time.Now()
		m.finishRefresh(m.Config.Messages.Updated + " " + m.updatedAt.Format(m.Config.TimeFormat))

		if m.Config.UseWeatherCache {
			go weather.Save(m.Location, m.Weather, m.Hourly, m.SunriseAndSunset, m.Config.Units)
		}
		return m, nil

	case RefreshWeatherMsg:
		if m.IsLoading != LoadingCompleted || m.refreshing != 0 {
			return m, DoWeatherRefreshTick(m.Config)
		}

		return m, tea.Batch(
			FetchWeather(m.Location, m.Config.Units),
			FetchHourlyWeather(m.Location, m.Config),
			DoWeatherRefreshTick(m.Config),
		)

	case TickMsg:
		m.CurrentTime = time.Time(msg)
		return m, DoTick()

	case SceneTickMsg:
		m.elapsed += sceneInterval(m.Config) * time.Duration(m.Config.Animation.Speed) / 100
		m.frame = int(m.elapsed / sceneFrameInterval)
		if m.IsLoading == LoadingCompleted {
			m.updateSleep()
		}
		return m, DoSceneTick(m.Config)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		pressed := func(keys []string) bool {
			return slices.ContainsFunc(keys, func(k string) bool {
				return strings.EqualFold(k, msg.String())
			})
		}

		if msg.String() == "ctrl+c" || pressed(m.Config.Keys.Quit) {
			return m, tea.Quit
		}

		if pressed(m.Config.Keys.Refresh) {
			if m.refreshing != 0 {
				return m, nil
			}
			if m.IsLoading == LoadingCompleted {
				m.refreshing = LoadingWeather
				return m, FetchWeather(m.Location, m.Config.Units)
			}
			m.Err = nil

			if m.Location.City == "" && m.Location.Region == "" {
				m.IsLoading = LoadingLocation
				if m.Config.UserCity != "" {
					return m, FetchLocationByName(m.Config.UserCity)
				}
				return m, FetchLocation(m.Config, m.Config.WindowsLocalLocationDetection)
			}
			m.IsLoading = LoadingWeather
			return m, FetchWeather(m.Location, m.Config.Units)
		}

		if pressed(m.Config.Keys.Diagram) {
			m.Config.HideDiagram = !m.Config.HideDiagram
			cfg.SaveConfig(m.Config)
			return m, nil
		}

		if pressed(m.Config.Keys.Hints) {
			m.Config.ShowHints = !m.Config.ShowHints
			cfg.SaveConfig(m.Config)
		}

	case ErrMsg:
		if !m.updatedAt.IsZero() {
			log.Debug("Update failed, using saved forecast", "err", msg.Err)
			m.isOfflineMode = true
			m.finishRefresh(m.Config.Messages.UpdateFailed)
			return m, nil
		}

		m.IsLoading = LoadingError
		var netErr net.Error

		if errors.As(msg.Err, &netErr) {
			if m.tryRestoreFromCache() {
				return m, nil
			}

			t := m.Config.Messages.Offline
			if netErr.Timeout() {
				t = m.Config.Messages.Timeout
			}

			if m.Config.ColorfulTUI {
				t = lipgloss.NewStyle().Foreground(ColorOfflineOrTimeout).Render(t)
			}
			m.Err = fmt.Errorf("%s", t)
		} else {
			m.Err = msg.Err
		}

		log.Error(m.Err)
		return m, nil
	}
	return m, nil
}

const noticeDuration = 4 * time.Second

func (m *Model) advanceRefresh(stage int) {
	if m.refreshing != 0 {
		m.refreshing = stage
	}
}

func (m *Model) finishRefresh(notice string) {
	if m.refreshing == 0 {
		return
	}
	m.refreshing = 0
	m.notice = notice
	m.noticeUntil = time.Now().Add(noticeDuration)
}

func (m Model) statusLine(loadingText map[int]string) string {
	text := ""
	switch {
	case m.refreshing != 0:
		text = loadingText[m.refreshing]
	case m.CurrentTime.Before(m.noticeUntil):
		text = m.notice
	}
	if text == "" {
		return ""
	}
	if m.Config.ColorfulTUI {
		text = lipgloss.NewStyle().Foreground(ColorLoading).Render(text)
	}
	if m.refreshing != 0 {
		text = m.spinner.View() + " " + text
	}
	return text
}

func (m Model) hints() string {
	labels := m.Config.Messages
	hints := []struct {
		keys  []string
		label string
	}{
		{m.Config.Keys.Quit, labels.HintQuit},
		{m.Config.Keys.Refresh, labels.HintRefresh},
		{m.Config.Keys.Diagram, labels.HintDiagram},
		{m.Config.Keys.Hints, labels.HintHints},
	}
	var parts []string
	for _, h := range hints {
		if len(h.keys) > 0 && h.label != "" {
			parts = append(parts, strings.ToUpper(h.keys[0])+" "+h.label)
		}
	}
	return strings.Join(parts, " • ")
}

func (m Model) isDay() bool {
	switch m.Config.Scene.TimeOfDay {
	case cfg.TimeOfDayDay:
		return true
	case cfg.TimeOfDayNight:
		return false
	}

	sunrise := firstTime(m.SunriseAndSunset.Daily.Sunrise)
	sunset := firstTime(m.SunriseAndSunset.Daily.Sunset)
	if sunrise == sunset {
		return m.Weather.CurrentWeather.IsDay == 1
	}

	now := m.CurrentTime.Format("15:04")
	if sunset < sunrise {
		return now >= sunrise || now < sunset
	}
	return now >= sunrise && now < sunset
}

func (m Model) sleepTarget() float64 {
	awake := m.isDay()
	switch m.Config.Cat.Sleep {
	case cfg.SleepAlways:
		awake = false
	case cfg.SleepNever:
		awake = true
	}
	if awake {
		return 0
	}
	return 1
}

func (m *Model) updateSleep() {
	target := m.sleepTarget()
	if !m.sleepReady || m.Config.Cat.SleepTransition == 0 {
		m.sleep, m.sleepReady = target, true
		return
	}
	step := sceneInterval(m.Config).Seconds() / float64(m.Config.Cat.SleepTransition)
	if m.sleep < target {
		m.sleep = min(m.sleep+step, target)
	} else {
		m.sleep = max(m.sleep-step, target)
	}
}

func (m Model) sleepPose() float64 {
	k := m.sleep
	if !m.sleepReady {
		k = m.sleepTarget()
	}
	return k * k * (3 - 2*k)
}

func (m Model) View() tea.View {
	loadingText := map[int]string{
		LoadingLocation: m.Config.Messages.LoadingLocation,
		LoadingWeather:  m.Config.Messages.LoadingWeather,
		LoadingHourly:   m.Config.Messages.LoadingHourly,
		LoadingSunrise:  m.Config.Messages.LoadingSunrise,
	}
	var rendered string
	if m.Config.SingleLineOutput {
		rendered = m.renderSingleLine(loadingText)
	} else {
		rendered = m.renderFullScreen(loadingText)
	}

	v := tea.NewView(rendered)
	v.AltScreen = !m.Config.SingleLineOutput
	return v
}

func (m Model) renderFullScreen(loadingText map[int]string) string {
	if m.IsLoading == LoadingError || m.Err != nil {
		var content string
		if m.Config.ColorfulTUI {
			s := lipgloss.NewStyle().Foreground(ColorError)
			content = s.Render(m.Err.Error())
		} else {
			content = m.Err.Error()
		}
		return m.placeWithVersion(content)
	}

	if m.IsLoading != LoadingCompleted {
		text := loadingText[m.IsLoading]
		if m.Config.ColorfulTUI {
			text = lipgloss.NewStyle().Foreground(ColorLoading).Render(text)
		}
		return m.placeWithVersion(fmt.Sprintf("%s %s", m.spinner.View(), text))
	}

	return m.renderScreen(m.statusLine(loadingText))
}

const (
	minSceneRows   = 11
	minWindowWidth = 34
	minPanelWidth  = 14
	panelMargin    = 3

	minWallClock       = 5
	minDeskClockScreen = 48
)

func (m Model) renderScreen(status string) string {
	if m.Width <= 0 || m.Height <= 0 {
		return ""
	}

	data := m.outputData()
	if m.Config.ShowHints {
		data.Hints = m.hints()
		if m.Config.ColorfulTUI {
			data.Hints = lipgloss.NewStyle().Foreground(ColorHints).Render(data.Hints)
		}
	}

	width, height := m.Width, m.Height

	narrow := false
	align := lipgloss.Left
	leftWidth := min((width-minWindowWidth)/2-panelMargin, m.Config.SideTextWidth)
	if leftWidth < minPanelWidth {
		narrow = true
		align = lipgloss.Center
		leftWidth = width - 2
	}
	sideText := func(tmpl *template.Template, maxWidth int, align lipgloss.Position) string {
		if m.Config.HideSideText {
			return ""
		}
		return block(tmpl, data, maxWidth, align)
	}
	left := sideText(m.tmplLeft, leftWidth, align)

	clockTime := m.CurrentTime.Format(m.Config.ClockFormat())
	now := colored(clockTime, ColorTime)
	date := ""
	if m.Config.ClockDate {
		date = colored(data.Date, ColorDate)
		now += "  " + date
	}

	clockRows := 0
	if m.Config.Clock == cfg.ClockAnalog {
		clockRows = minWallClock
		if date != "" {
			clockRows++
		}
		if left != "" {
			clockRows += 1 + lipgloss.Height(left)
		}
	}

	sillRow := func(footer int) float64 {
		row := float64(height) * float64(100-m.Config.Scene.SillHeight) / 100
		if m.Config.Clock == cfg.ClockDigital || narrow {
			row = min(row, float64(height-footer-3))
		}
		return row
	}

	if m.Config.Clock == cfg.ClockAnalog && (narrow || int(sillRow(0)) < clockRows) ||
		m.Config.Clock == cfg.ClockDigital && width < minDeskClockScreen {
		clockRows = 0
		if left != "" {
			now += "\n\n"
		}
		left = lipgloss.NewStyle().Align(align).Render(lipgloss.Wrap(now+left, leftWidth, ""))
	}

	var blocks []string
	footer, footerWidth := 0, 0
	addFooter := func(text string) {
		if text != "" {
			blocks = append(blocks, text)
			footer += lipgloss.Height(text) + 1
			footerWidth = max(footerWidth, lipgloss.Width(text))
		}
	}
	addFooter(block(m.tmplBottom, data, width-2, lipgloss.Center))
	var right string
	if narrow {
		addFooter(left)
		left = ""
		addFooter(sideText(m.tmplRight, width-2, lipgloss.Center))
	} else {
		right = sideText(m.tmplRight, min(leftWidth, width/5), lipgloss.Right)
	}

	sceneWidth := width
	if right != "" {
		sceneWidth -= lipgloss.Width(right) + panelMargin
	}
	catHeight := min(height*86/100, sceneWidth*36/100)
	catHeight = catHeight * m.Config.Cat.Size / 100
	if !m.Config.Cat.Show {
		catHeight = 0
	}
	beside := func() bool {
		return footerWidth+4 <= sceneWidth-catWidth(catHeight)
	}
	if !m.Config.HideDiagram {
		diagram := m.renderHourlyTemperature()
		rows := lipgloss.Height(diagram) + 1
		fits := height-footer-rows >= minSceneRows
		if fits && int(sillRow(footer+rows)) >= clockRows {
			addFooter(diagram)
		}
	}
	catBase := max(height-2-max(3, height/5)*m.Config.Cat.TailLength/100, height/2)
	footerSpace := sceneWidth - catWidth(catHeight)
	if !beside() {
		catBase = height - footer - 2
		footerSpace = sceneWidth
	}
	catHeight = min(catHeight, catBase)

	sill := sillRow(footer)
	clockSize := 0
	column := lipgloss.Width(left)
	if clockRows > 0 {
		limit := m.Config.ClockSize
		if limit == 0 {
			limit = 9
			if width >= 150 {
				limit = 11
			}
		}
		clockSize = min(minWallClock+int(sill)-clockRows, (leftWidth-1)/2, limit)
		if clockSize%2 == 0 {
			clockSize--
		}
	}

	var page *calendar
	pageRows := 0
	deskDate := ""
	if m.Config.ClockDate && (clockSize > 0 || m.Config.Clock == cfg.ClockDigital && width >= minDeskClockScreen) {
		for _, big := range [...]bool{true, false} {
			style := m.Config.Calendar
			if style == cfg.CalendarNone || style == cfg.CalendarSmall && big || style == cfg.CalendarBig && !big {
				continue
			}
			candidate := &calendar{now: m.CurrentTime, months: m.Config.MonthNames, big: big}
			h := candidate.height()
			if narrow || calendarWidth > leftWidth {
				continue
			}
			if clockSize > 0 {
				size := min(clockSize, minWallClock+int(sill)-clockRows-h+1)
				if size%2 == 0 {
					size--
				}
				if size < minWallClock || big && style == cfg.CalendarAuto && size < minWallClock+2 {
					continue
				}
				clockSize = size
			} else if rows := lipgloss.Height(left) + 1 + h; rows > int(sill) {
				continue
			}
			page, pageRows = candidate, h
			column = max(column, calendarWidth)
			break
		}
		if page == nil {
			deskDate = data.Date
		}
	}
	if clockSize > 0 {
		column = max(column, 2*clockSize+1)
	}

	current := m.currentWeather()
	layout := sceneLayout{
		window:    2,
		sill:      sill,
		catBase:   catBase,
		catHeight: catHeight,
		code:      current.WeatherCode,
		isDay:     m.isDay(),
		frame:     m.frame,
		sleep:     m.sleepPose(),
		textures:  m.Config.ColorfulTUI,
		cat:       m.Config.Cat,
		scene:     m.Config.Scene,
	}
	if column > 0 {
		layout.window = panelMargin + column + 3
	}
	if m.Config.Clock == cfg.ClockDigital && width >= minDeskClockScreen {
		layout.desk = &deskClock{
			time:  clockTime,
			date:  deskDate,
			flat:  !m.Config.ClockDepth,
			small: !m.Config.ClockBigDigits,
		}
	}
	c := newCanvas(sceneWidth, height)
	drawScene(c, layout)

	middle := panelMargin + column/2
	rows := clockSize + pageRows
	if clockSize > 0 && page == nil && date != "" {
		rows++
	}
	if left != "" {
		if rows > 0 {
			rows++
		}
		rows += lipgloss.Height(left)
	}
	columnTop := max((int(sill)-rows)/2, 0)

	y := height
	for _, text := range blocks {
		y -= lipgloss.Height(text) + 1
		w := lipgloss.Width(text)
		x := max((footerSpace-w)/2, 0)
		if free := panelMargin + column + 2; column > 0 && y < columnTop+rows && free+w <= sceneWidth {
			x = max(x, free)
		}
		c.card(x, y, text)
	}

	y = columnTop
	if clockSize > 0 {
		drawWallClock(c, middle, y, clockSize, m.CurrentTime, m.Config.ClockSeconds, m.Config.ClockNumbers)
		y += clockSize
		if page == nil && date != "" {
			c.card(middle-lipgloss.Width(date)/2, y, date)
			y++
		}
	}
	if page != nil {
		page.draw(c, middle-calendarWidth/2, y)
		y += pageRows
	}
	if clockSize > 0 || page != nil {
		y++
	}
	if left != "" {
		c.card(panelMargin, y, left)
	}
	if status != "" {
		c.card(max((footerSpace-lipgloss.Width(status))/2, 1), height-1, status)
	}
	if right != "" {
		full := newCanvas(width, height)
		for row := 0; row < height; row++ {
			copy(full.cells[row*width:], c.cells[row*sceneWidth:(row+1)*sceneWidth])
		}
		full.text(width-panelMargin-lipgloss.Width(right), max((height-lipgloss.Height(right))/2, 0), right)
		c = full
	}
	return c.render(m.Config.ColorfulTUI)
}

func block(tmpl *template.Template, data OutputData, maxWidth int, align lipgloss.Position) string {
	text := strings.Trim(execTemplate(tmpl, data), "\r\n")
	if strings.TrimSpace(text) == "" || maxWidth <= 0 {
		return ""
	}
	text = lipgloss.Wrap(text, maxWidth, "")
	return lipgloss.NewStyle().Align(align).Render(text)
}

func (m Model) placeWithVersion(content string) string {
	headerHeight := m.Height - 1
	if headerHeight < 0 {
		headerHeight = 0
	}

	header := lipgloss.Place(m.Width, headerHeight, lipgloss.Center, lipgloss.Center, content)
	footer := lipgloss.Place(m.Width, 1, lipgloss.Right, lipgloss.Bottom, m.renderVersion())

	return lipgloss.JoinVertical(lipgloss.Left, header, footer)
}

func (m Model) renderHourlyTemperature() string {
	if len(m.Hourly.Hourly.Temperature2m) == 0 {
		return ""
	}

	slicedTemps, slicedTimes := getDiagramSlices(
		m.Hourly.Hourly.Temperature2m,
		m.Hourly.Hourly.Time,
		getLocalHourIndex(m.Hourly.Hourly.Time, m.CurrentTime),
		m.Config.DiagramHoursBefore,
		m.Config.DiagramHoursAfter,
	)

	if len(slicedTemps) == 0 {
		return ""
	}

	height := m.Config.DiagramHeight

	width := min(m.Width/3, m.Config.DiagramWidth)
	if width < 10 {
		width = 10
	}

	xAxisFormatter := func(v float64) string {
		idx := int(math.Round(v))
		if idx >= 0 && idx < len(slicedTimes) {
			if t, err := time.Parse("2006-01-02T15:04", slicedTimes[idx]); err == nil {
				return t.Format("15:04")
			}
		}
		return ""
	}
	lo, hi := slicedTemps[0], slicedTemps[0]
	for _, t := range slicedTemps {
		lo = math.Min(lo, t)
		hi = math.Max(hi, t)
	}

	opts := []asciigraph.Option{
		asciigraph.Width(width),
		asciigraph.Height(height),
		asciigraph.XAxisRange(0, float64(len(slicedTemps)-1)),
		asciigraph.XAxisValueFormatter(xAxisFormatter),
		asciigraph.Precision(0),
		asciigraph.LowerBound(lo),
		asciigraph.UpperBound(hi),
	}

	var graph string
	if m.Config.ColorfulTUI {
		series, colors := colorizedSeries(slicedTemps, m.Config)
		opts = append(opts, asciigraph.SeriesColors(colors...))
		graph = asciigraph.PlotMany(series, opts...)
	} else {
		graph = asciigraph.Plot(slicedTemps, opts...)
	}

	return padLinesToEqualWidth(graph)
}

func (m Model) renderVersion() string {
	versionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)
	return versionStyle.Render(m.Version)
}

func convertToLocalTime(resp *weather.HourlyWeatherResponse) error {
	layout := "2006-01-02T15:04"
	for i, timeStr := range resp.Hourly.Time {
		utcTime, err := time.ParseInLocation(layout, timeStr, time.UTC)
		if err != nil {
			return fmt.Errorf("failed to parse time %s at index %d: %w", timeStr, i, err)
		}

		resp.Hourly.Time[i] = utcTime.Local().Format(layout)
	}
	return nil
}

func getDiagramSlices(
	temps []float64,
	times []string,
	hourIndex int,
	hoursBefore int,
	hoursAfter int,
) ([]float64, []string) {
	totalLen := len(temps)

	if totalLen == 0 || hourIndex < 0 || hourIndex >= totalLen {
		return nil, nil
	}

	start := hourIndex - hoursBefore
	if start < 0 {
		start = 0
	}

	end := hourIndex + hoursAfter + 1
	if end > totalLen {
		end = totalLen
	}

	if start >= end {
		return nil, nil
	}

	slicedTemps := make([]float64, end-start)
	copy(slicedTemps, temps[start:end])

	slicedTimes := make([]string, end-start)
	copy(slicedTimes, times[start:end])

	return slicedTemps, slicedTimes
}

func padLinesToEqualWidth(s string) string {
	lines := strings.Split(s, "\n")
	maxWidth := 0

	for _, line := range lines {
		if w := lipgloss.Width(line); w > maxWidth {
			maxWidth = w
		}
	}

	for i, line := range lines {
		w := lipgloss.Width(line)
		if w < maxWidth {
			lines[i] = line + strings.Repeat(" ", maxWidth-w)
		}
	}

	return strings.Join(lines, "\n")
}

func ansiColor(c color.Color) asciigraph.AnsiColor {
	r, g, b, _ := c.RGBA()
	level := func(v uint32) uint32 {
		v /= 257
		switch {
		case v < 48:
			return 0
		case v < 115:
			return 1
		default:
			return (v - 35) / 40
		}
	}
	return asciigraph.AnsiColor(16 + 36*level(r) + 6*level(g) + level(b))
}

func colorizedSeries(temps []float64, c cfg.UserConfig) ([][]float64, []asciigraph.AnsiColor) {
	bands := []color.Color{ColorDiagramFreezing, ColorDiagramCold, ColorDiagramWarm, ColorDiagramHot}

	cats := make([]int, len(temps))
	for i, t := range temps {
		if c.Units == cfg.Imperial {
			t = (t - 32) * 5 / 9
		}
		for cats[i] < len(c.DiagramThresholds) && t >= c.DiagramThresholds[cats[i]] {
			cats[i]++
		}
	}

	var series [][]float64
	var colors []asciigraph.AnsiColor

	for k, band := range bands {
		s := make([]float64, len(temps))
		used := false
		for i, t := range temps {
			in := cats[i] == k ||
				(i > 0 && cats[i-1] == k) ||
				(i < len(temps)-1 && cats[i+1] == k)
			if in {
				s[i] = t
				used = true
			} else {
				s[i] = math.NaN()
			}
		}
		if used {
			series = append(series, s)
			colors = append(colors, ansiColor(band))
		}
	}
	return series, colors
}

func (m *Model) tryRestoreFromCache() bool {
	if !m.Config.UseWeatherCache {
		return false
	}

	data, err := weather.Load(m.Config)
	if err != nil {
		log.Error("Failed to load weather cache", "err", err)
		return false
	}
	m.updatedAt = data.LastUpdatedAt
	m.Location = data.Location
	m.Weather = data.Weather
	m.Hourly = data.Hourly
	m.SunriseAndSunset = data.SunriseSunset

	m.IsLoading = LoadingCompleted
	m.isOfflineMode = true
	m.Err = nil
	return true
}

func (m Model) renderSingleLine(loadingText map[int]string) string {
	if m.IsLoading == LoadingError || m.Err != nil {
		errStr := m.Err.Error()
		if m.Config.ColorfulTUI {
			errStr = lipgloss.NewStyle().Foreground(ColorError).Render(errStr)
		}
		return fmt.Sprintf("❌ Error: %s", errStr)
	}

	if m.IsLoading != LoadingCompleted {
		text := loadingText[m.IsLoading]
		if m.Config.ColorfulTUI {
			text = lipgloss.NewStyle().Foreground(ColorLoading).Render(text)
		}
		return fmt.Sprintf("%s %s", m.spinner.View(), text)
	}

	out := execTemplate(m.tmplSingle, m.outputData())
	out = strings.ReplaceAll(out, "\r", "")
	return strings.ReplaceAll(out, "\n", " ")
}
