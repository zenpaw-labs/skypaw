package cfg

import (
	"slices"
	"strings"

	"charm.land/log/v2"
)

const (
	CalendarAuto  = "Auto"
	CalendarBig   = "Big"
	CalendarSmall = "Small"
	CalendarNone  = "None"

	SleepAuto   = "Auto"
	SleepAlways = "Always"
	SleepNever  = "Never"

	TimeOfDayAuto  = "Auto"
	TimeOfDayDay   = "Day"
	TimeOfDayNight = "Night"

	WindAuto = "Auto"
	WindKmh  = "km/h"
	WindMs   = "m/s"
	WindMph  = "mph"
	WindKn   = "kn"
)

var badWeatherTypes = []string{"Thunderstorm", "Rain", "Snow", "Freezing_drizzle", "Drizzle", "Fog"}

type CatConfig struct {
	Show            bool   `json:"show"`
	Size            int    `json:"size"`
	Fur             bool   `json:"fur"`
	TailLength      int    `json:"tail_length"`
	EarTwitch       bool   `json:"ear_twitch"`
	Sleep           string `json:"sleep"`
	SleepTransition int    `json:"sleep_transition"`
	SleepFace       bool   `json:"sleep_face"`
	Snore           bool   `json:"snore"`
}

type SceneConfig struct {
	TimeOfDay     string `json:"time_of_day"`
	SillHeight    int    `json:"sill_height"`
	SillTexture   bool   `json:"sill_texture"`
	Wallpaper     bool   `json:"wallpaper"`
	Sun           bool   `json:"sun"`
	Moon          bool   `json:"moon"`
	Stars         bool   `json:"stars"`
	Clouds        bool   `json:"clouds"`
	Fog           bool   `json:"fog"`
	Landscape     bool   `json:"landscape"`
	Lightning     bool   `json:"lightning"`
	Precipitation int    `json:"precipitation"`
}

type AnimationConfig struct {
	Enabled bool `json:"enabled"`
	FPS     int  `json:"fps"`
	Speed   int  `json:"speed"`
}

type KeysConfig struct {
	Quit    []string `json:"quit"`
	Refresh []string `json:"refresh"`
	Diagram []string `json:"diagram"`
	Hints   []string `json:"hints"`
}

type MessagesConfig struct {
	HintQuit          string `json:"hint_quit"`
	HintRefresh       string `json:"hint_refresh"`
	HintDiagram       string `json:"hint_diagram"`
	HintHints         string `json:"hint_hints"`
	LoadingLocation   string `json:"loading_location"`
	LoadingWeather    string `json:"loading_weather"`
	LoadingHourly     string `json:"loading_hourly"`
	LoadingSunrise    string `json:"loading_sunrise"`
	Updated           string `json:"updated"`
	UpdateFailed      string `json:"update_failed"`
	OfflineForecast   string `json:"offline_forecast"`
	OfflineLastUpdate string `json:"offline_last_update"`
	Offline           string `json:"offline"`
	Timeout           string `json:"timeout"`
}

func DefaultCat() CatConfig {
	return CatConfig{
		Show:            true,
		Size:            100,
		Fur:             true,
		TailLength:      100,
		EarTwitch:       true,
		Sleep:           SleepAuto,
		SleepTransition: 5,
		SleepFace:       true,
		Snore:           true,
	}
}

func DefaultScene() SceneConfig {
	return SceneConfig{
		TimeOfDay:     TimeOfDayAuto,
		SillHeight:    30,
		SillTexture:   true,
		Wallpaper:     true,
		Sun:           true,
		Moon:          true,
		Stars:         true,
		Clouds:        true,
		Fog:           true,
		Landscape:     true,
		Lightning:     true,
		Precipitation: 100,
	}
}

func DefaultAnimation() AnimationConfig {
	return AnimationConfig{Enabled: true, FPS: 10, Speed: 100}
}

func DefaultKeys() KeysConfig {
	return KeysConfig{
		Quit:    []string{"q"},
		Refresh: []string{"r"},
		Diagram: []string{"s"},
		Hints:   []string{"h"},
	}
}

func DefaultMessages() MessagesConfig {
	return MessagesConfig{
		HintQuit:          "quit",
		HintRefresh:       "refresh",
		HintDiagram:       "diagram",
		HintHints:         "hints",
		LoadingLocation:   "📍 Detecting location",
		LoadingWeather:    "⛅ Fetching weather",
		LoadingHourly:     "🕐 Loading hourly data",
		LoadingSunrise:    "🌇 Loading sunrise data",
		Updated:           "✓ Updated at",
		UpdateFailed:      "✗ Update failed, showing saved forecast",
		OfflineForecast:   "Offline mode • Forecast from",
		OfflineLastUpdate: "Offline mode • Last update at",
		Offline:           "You're offline.",
		Timeout:           "Network timeout.",
	}
}

func (c *UserConfig) validateOptions(example UserConfig) {
	checkRange("bad_weather_lookahead", &c.BadWeatherLookahead, 0, 48, example.BadWeatherLookahead)
	checkRange("bad_weather_cooldown", &c.BadWeatherCooldown, 0, 48, example.BadWeatherCooldown)
	checkRange("refresh_interval", &c.RefreshInterval, 10, 86400, example.RefreshInterval)
	checkRange("request_timeout", &c.RequestTimeout, 1, 120, example.RequestTimeout)
	checkRange("diagram_height", &c.DiagramHeight, 2, 12, example.DiagramHeight)
	checkRange("diagram_width", &c.DiagramWidth, 10, 100, example.DiagramWidth)
	checkRange("side_text_width", &c.SideTextWidth, 14, 80, example.SideTextWidth)
	if c.ClockSize != 0 {
		checkRange("clock_size", &c.ClockSize, 5, 25, example.ClockSize)
	}
	checkRange("cat.size", &c.Cat.Size, 30, 100, example.Cat.Size)
	checkRange("cat.tail_length", &c.Cat.TailLength, 0, 200, example.Cat.TailLength)
	checkRange("cat.sleep_transition", &c.Cat.SleepTransition, 0, 300, example.Cat.SleepTransition)
	checkRange("scene.sill_height", &c.Scene.SillHeight, 15, 60, example.Scene.SillHeight)
	checkRange("scene.precipitation", &c.Scene.Precipitation, 0, 200, example.Scene.Precipitation)
	checkRange("animation.fps", &c.Animation.FPS, 1, 10, example.Animation.FPS)
	checkRange("animation.speed", &c.Animation.Speed, 10, 400, example.Animation.Speed)

	checkOption("calendar", &c.Calendar, example.Calendar, CalendarAuto, CalendarBig, CalendarSmall, CalendarNone)
	checkOption("wind_unit", &c.WindUnit, example.WindUnit, WindAuto, WindKmh, WindMs, WindMph, WindKn)
	checkOption("cat.sleep", &c.Cat.Sleep, example.Cat.Sleep, SleepAuto, SleepAlways, SleepNever)
	checkOption("scene.time_of_day", &c.Scene.TimeOfDay, example.Scene.TimeOfDay, TimeOfDayAuto, TimeOfDayDay, TimeOfDayNight)

	if len(c.DiagramThresholds) != 3 || !slices.IsSorted(c.DiagramThresholds) {
		log.Warn("Three ascending numbers are expected, using default", "key", "diagram_thresholds", "value", c.DiagramThresholds)
		c.DiagramThresholds = example.DiagramThresholds
	}
	if len(c.MonthNames) != 0 && len(c.MonthNames) != 12 {
		log.Warn("12 names are expected, using default", "key", "month_names")
		c.MonthNames = nil
	}
	if c.MonthNames == nil {
		c.MonthNames = example.MonthNames
	}
	if c.WeatherNames == nil {
		c.WeatherNames = example.WeatherNames
	}
	c.validateBadWeatherTypes(example)

	keys := []struct{ value, fallback *[]string }{
		{&c.Keys.Quit, &example.Keys.Quit},
		{&c.Keys.Refresh, &example.Keys.Refresh},
		{&c.Keys.Diagram, &example.Keys.Diagram},
		{&c.Keys.Hints, &example.Keys.Hints},
	}
	for _, k := range keys {
		if *k.value == nil {
			*k.value = *k.fallback
		}
	}
}

func (c *UserConfig) validateBadWeatherTypes(example UserConfig) {
	if c.BadWeatherTypes == nil {
		c.BadWeatherTypes = example.BadWeatherTypes
	}
	types := []string{}
	for _, t := range c.BadWeatherTypes {
		checkOption("bad_weather_types", &t, "", badWeatherTypes...)
		if t != "" && !slices.Contains(types, t) {
			types = append(types, t)
		}
	}
	c.BadWeatherTypes = types
}

func checkRange(key string, value *int, low, high, fallback int) {
	if *value < low || *value > high {
		log.Warn("Value is out of range, using default", "key", key, "value", *value, "min", low, "max", high)
		*value = fallback
	}
}

func checkOption(key string, value *string, fallback string, options ...string) {
	for _, o := range options {
		if strings.EqualFold(o, *value) {
			*value = o
			return
		}
	}
	log.Warn("Unknown value, using default", "key", key, "value", *value)
	*value = fallback
}
