package ui

import (
	"fmt"
	"image/color"
	"strings"
	"text/template"
	"time"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/zenpaw-labs/skypaw/network/weather"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

type OutputData struct {
	City           string
	Region         string
	Location       string
	Temp           string
	TempValue      float64
	FeelsLike      string
	FeelsLikeValue float64
	FeelsLikeLabel string
	Humidity       string
	Pressure       string
	Condition      string
	Sunrise        string
	Sunset         string
	WindSpeed      string
	WindDirection  string
	WindDegrees    string
	Time           string
	TimeSec        string
	Date           string
	DateLong       string
	Weekday        string
	Offline        bool
	OfflineNotice  string
	Hints          string
}

func themeColor(name string) (color.Color, bool) {
	switch name {
	case "location":
		return ColorLocation, true
	case "temp":
		return ColorTemp, true
	case "weather":
		return ColorWeatherName, true
	case "time":
		return ColorTime, true
	case "date":
		return ColorDate, true
	case "hints":
		return ColorHints, true
	case "error":
		return ColorError, true
	case "loading":
		return ColorLoading, true
	case "offline":
		return ColorOfflineOrTimeout, true
	}
	return nil, false
}

func buildTemplate(src string, colorful bool) (*template.Template, error) {
	funcs := template.FuncMap{
		"color": func(c, s string) string {
			if !colorful {
				return s
			}
			return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(s)
		},
		"theme": func(name, s string) string {
			c, ok := themeColor(name)
			if !colorful || !ok {
				return s
			}
			return lipgloss.NewStyle().Foreground(c).Render(s)
		},
		"bold": func(s string) string {
			if !colorful {
				return s
			}
			return lipgloss.NewStyle().Bold(true).Render(s)
		},
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"round": func(f float64) string { return fmt.Sprintf("%.0f", f) },
	}
	return template.New("output").Funcs(funcs).Parse(src)
}

func loadTemplate(src, fallback string, colorful bool) *template.Template {
	t, err := buildTemplate(src, colorful)
	if err == nil {
		return t
	}
	log.Error("Invalid template in config, using default", "err", err)

	t, err = buildTemplate(fallback, colorful)
	if err != nil {
		log.Error("Default template is broken", "err", err)
		return nil
	}
	return t
}

func loadBlock(lines, fallback []string, colorful bool) *template.Template {
	return loadTemplate(strings.Join(lines, "\n"), strings.Join(fallback, "\n"), colorful)
}

func (m Model) outputData() OutputData {
	loc := m.Location.City
	switch {
	case m.Location.Region != "" && m.Location.City != "":
		loc = m.Location.Region + ", " + m.Location.City
	case m.Location.Region != "":
		loc = m.Location.Region
	}

	unit := "°C"
	if m.Config.Units == cfg.Imperial {
		unit = "°F"
	}

	current := m.currentWeather()
	t := current.Temperature2m
	wind, windUnit := convertWind(current.WindSpeed10m, m.Config)

	var offlineNotice string
	if m.isOfflineMode {
		source := m.Config.Messages.OfflineLastUpdate
		if _, ok := m.cachedForecast(); ok {
			source = m.Config.Messages.OfflineForecast
		}
		offlineNotice = fmt.Sprintf("%s %s", source, m.formatMoment(m.updatedAt))
		if m.Config.ColorfulTUI {
			offlineNotice = lipgloss.NewStyle().Foreground(ColorOfflineOrTimeout).Render(offlineNotice)
		}
	}

	var feelsLike, humidity, pressure string
	var feelsLikeValue float64
	if v := current.ApparentTemperature; v != nil {
		feelsLikeValue = *v
		feelsLike = fmt.Sprintf("%.1f%s", *v, m.Config.UnitName(unit))
	}
	if v := current.RelativeHumidity2m; v != nil {
		humidity = fmt.Sprintf("%.0f%%", *v)
	}
	if v := current.SurfacePressure; v != nil {
		pressure = fmt.Sprintf("%.0f %s", *v, m.Config.UnitName("hPa"))
	}

	return OutputData{
		City:           m.Location.City,
		Region:         m.Location.Region,
		Location:       loc,
		Temp:           fmt.Sprintf("%.1f%s", t, m.Config.UnitName(unit)),
		TempValue:      t,
		FeelsLike:      feelsLike,
		FeelsLikeValue: feelsLikeValue,
		FeelsLikeLabel: m.Config.Messages.FeelsLike,
		Humidity:       humidity,
		Pressure:       pressure,
		Condition:      weather.GetCurrentWeatherName(current.WeatherCode, m.Config.WeatherNames),
		Sunrise:        m.shortTime(m.SunriseAndSunset.Daily.Sunrise),
		Sunset:         m.shortTime(m.SunriseAndSunset.Daily.Sunset),
		Time:           m.CurrentTime.Format(m.Config.TimeFormat),
		TimeSec:        m.CurrentTime.Format("15:04:05"),
		Date:           m.Config.FormatDate(m.CurrentTime, m.Config.DateFormat),
		DateLong:       m.Config.FormatDate(m.CurrentTime, "Monday, January 2"),
		Weekday:        m.Config.DayName(m.CurrentTime),
		Offline:        m.isOfflineMode,
		OfflineNotice:  offlineNotice,
		WindSpeed:      fmt.Sprintf("%.1f %s", wind, m.Config.UnitName(windUnit)),
		WindDirection:  m.Config.WindArrows[weather.WindIndex(float64(current.WindDirection10m))],
		WindDegrees:    fmt.Sprintf("%d", current.WindDirection10m),
	}
}

func (m Model) formatMoment(t time.Time) string {
	return fmt.Sprintf("%s (%s)", t.Format(m.Config.TimeFormat), m.Config.FormatDate(t, m.Config.DateFormat))
}

func (m Model) shortTime(list []string) string {
	t, err := time.Parse("15:04", firstTime(list))
	if err != nil {
		return ""
	}
	return t.Format(m.Config.ShortTimeFormat)
}

func convertWind(speed float64, c cfg.UserConfig) (float64, string) {
	source := cfg.WindKmh
	if c.Units == cfg.Imperial {
		source = cfg.WindMph
	}
	if c.WindUnit == cfg.WindAuto || c.WindUnit == source {
		return speed, source
	}
	kmh := map[string]float64{cfg.WindKmh: 1, cfg.WindMs: 3.6, cfg.WindMph: 1.609344, cfg.WindKn: 1.852}
	return speed * kmh[source] / kmh[c.WindUnit], c.WindUnit
}

func firstTime(list []string) string {
	if len(list) == 0 {
		return ""
	}
	t, err := time.Parse("2006-01-02T15:04", list[0])
	if err != nil {
		return ""
	}
	return t.Format("15:04")
}

func (m Model) execTemplate(tmpl *template.Template, data OutputData) string {
	if tmpl == nil {
		return m.Config.Messages.TemplateError
	}
	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		log.Error("Template execute failed", "err", err)
		return m.Config.Messages.TemplateError + " " + err.Error()
	}
	return sb.String()
}
