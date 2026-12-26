package cfg

import (
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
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

	ShowAuto   = "Auto"
	ShowAlways = "Always"
	ShowNever  = "Never"

	PlaceCornice = "Cornice"
	PlaceCat     = "Cat"

	StyleLamps   = "Lamps"
	StyleIcicles = "Icicles"
	StyleFir     = "Fir"

	LightsCombo      = "Combo"
	LightsSteady     = "Steady"
	LightsWaves      = "Waves"
	LightsSequential = "Sequential"
	LightsGlow       = "Glow"
	LightsChase      = "Chase"
	LightsFade       = "Fade"
	LightsTwinkle    = "Twinkle"

	WindAuto = "Auto"
	WindKmh  = "km/h"
	WindMs   = "m/s"
	WindMph  = "mph"
	WindKn   = "kn"
)

const dayLayout = "02-01"

var weatherCodes = []int{
	0, 1, 2, 3, 45, 48, 51, 53, 55, 56, 57, 61, 63, 65, 66, 67,
	71, 73, 75, 77, 80, 81, 82, 85, 86, 95, 96, 99,
}

type PickedLocation struct {
	City      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	Region    string  `json:"region"`
}

type CatConfig struct {
	Show            bool     `json:"show"`
	Size            int      `json:"size"`
	Fur             bool     `json:"fur"`
	TailLength      int      `json:"tail_length"`
	EarTwitch       bool     `json:"ear_twitch"`
	Sleep           string   `json:"sleep"`
	SleepTransition int      `json:"sleep_transition"`
	SleepFace       bool     `json:"sleep_face"`
	Snore           bool     `json:"snore"`
	SnoreLetters    []string `json:"snore_letters"`
}

type SceneConfig struct {
	TimeOfDay     string `json:"time_of_day"`
	SillHeight    int    `json:"sill_height"`
	SillTexture   bool   `json:"sill_texture"`
	Wallpaper     bool   `json:"wallpaper"`
	Cornice       bool   `json:"cornice"`
	Sun           bool   `json:"sun"`
	Moon          bool   `json:"moon"`
	Stars         bool   `json:"stars"`
	Clouds        bool   `json:"clouds"`
	Fog           bool   `json:"fog"`
	Landscape     bool   `json:"landscape"`
	Lightning     bool   `json:"lightning"`
	Precipitation int    `json:"precipitation"`
}

type HolidaysConfig struct {
	Enabled bool   `json:"enabled"`
	From    string `json:"from"`
	To      string `json:"to"`
	Snow    string `json:"snow"`
}

type LightsConfig struct {
	Animation string   `json:"animation"`
	Speed     int      `json:"speed"`
	Density   int      `json:"density"`
	Glow      bool     `json:"glow"`
	Colors    []string `json:"colors"`
}

type GarlandConfig struct {
	Show  string `json:"show"`
	Place string `json:"place"`
	Style string `json:"style"`
	LightsConfig
}

type TreeConfig struct {
	Show     string `json:"show"`
	Size     int    `json:"size"`
	Position int    `json:"position"`
	Star     bool   `json:"star"`
	Gifts    bool   `json:"gifts"`
	LightsConfig
}

type AnimationConfig struct {
	Enabled bool `json:"enabled"`
	FPS     int  `json:"fps"`
	Speed   int  `json:"speed"`
}

type KeysConfig struct {
	Quit     []string `json:"quit"`
	Refresh  []string `json:"refresh"`
	Diagram  []string `json:"diagram"`
	Hints    []string `json:"hints"`
	Location []string `json:"location"`
}

type MessagesConfig struct {
	HintQuit          string `json:"hint_quit"`
	HintRefresh       string `json:"hint_refresh"`
	HintDiagram       string `json:"hint_diagram"`
	HintHints         string `json:"hint_hints"`
	HintLocation      string `json:"hint_location"`
	HintSeparator     string `json:"hint_separator"`
	LoadingLocation   string `json:"loading_location"`
	LoadingWeather    string `json:"loading_weather"`
	Updated           string `json:"updated"`
	UpdateFailed      string `json:"update_failed"`
	OfflineForecast   string `json:"offline_forecast"`
	OfflineLastUpdate string `json:"offline_last_update"`
	Offline           string `json:"offline"`
	Timeout           string `json:"timeout"`
	Error             string `json:"error"`
	LocationError     string `json:"location_error"`
	WeatherError      string `json:"weather_error"`
	CityNotFound      string `json:"city_not_found"`
	ServerError       string `json:"server_error"`
	NoData            string `json:"no_data"`
	TemplateError     string `json:"template_error"`
	FeelsLike         string `json:"feels_like"`
	PickerTitle       string `json:"picker_title"`
	PickerPlaceholder string `json:"picker_placeholder"`
	PickerAuto        string `json:"picker_auto"`
	PickerSearching   string `json:"picker_searching"`
	PickerHint        string `json:"picker_hint"`
	NotificationTitle string `json:"notification_title"`
	NotificationText  string `json:"notification_text"`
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
		SnoreLetters:    []string{"z", "Z"},
	}
}

func DefaultScene() SceneConfig {
	return SceneConfig{
		TimeOfDay:     TimeOfDayAuto,
		SillHeight:    30,
		SillTexture:   true,
		Wallpaper:     true,
		Cornice:       true,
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

func DefaultHolidays() HolidaysConfig {
	return HolidaysConfig{Enabled: true, From: "01-12", To: "14-01", Snow: ShowAuto}
}

func (h HolidaysConfig) Active(now time.Time) bool {
	from, _ := time.Parse(dayLayout, h.From)
	to, _ := time.Parse(dayLayout, h.To)
	today := time.Date(from.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if from.After(to) {
		return !today.Before(from) || !today.After(to)
	}
	return !today.Before(from) && !today.After(to)
}

func (h HolidaysConfig) Shows(show string, now time.Time) bool {
	return h.Enabled && (show == ShowAlways || show == ShowAuto && h.Active(now))
}

func DefaultLights() LightsConfig {
	return LightsConfig{
		Animation: LightsCombo,
		Speed:     100,
		Density:   100,
		Glow:      true,
		Colors:    []string{"#FF3B30", "#FFC61A", "#2FD158", "#2E8BFF", "#FF4FD8"},
	}
}

func DefaultGarland() GarlandConfig {
	return GarlandConfig{
		Show:         ShowAuto,
		Place:        PlaceCornice,
		Style:        StyleLamps,
		LightsConfig: DefaultLights(),
	}
}

func DefaultTree() TreeConfig {
	return TreeConfig{
		Show:         ShowAuto,
		Size:         100,
		Position:     50,
		Star:         true,
		Gifts:        true,
		LightsConfig: DefaultLights(),
	}
}

func DefaultAnimation() AnimationConfig {
	return AnimationConfig{Enabled: true, FPS: 10, Speed: 100}
}

func DefaultKeys() KeysConfig {
	return KeysConfig{
		Quit:     []string{"q"},
		Refresh:  []string{"r"},
		Diagram:  []string{"s"},
		Hints:    []string{"h"},
		Location: []string{"l"},
	}
}

func DefaultMessages() MessagesConfig {
	return MessagesConfig{
		HintQuit:          "quit",
		HintRefresh:       "refresh",
		HintDiagram:       "diagram",
		HintHints:         "hints",
		HintLocation:      "location",
		HintSeparator:     " • ",
		LoadingLocation:   "📍 Detecting location",
		LoadingWeather:    "⛅ Fetching weather and forecast",
		Updated:           "✓ Updated at",
		UpdateFailed:      "✗ Update failed, showing saved forecast",
		OfflineForecast:   "Offline mode • Forecast from",
		OfflineLastUpdate: "Offline mode • Last update at",
		Offline:           "You're offline.",
		Timeout:           "Network timeout.",
		Error:             "❌ Error:",
		LocationError:     "Location error:",
		WeatherError:      "Weather error:",
		CityNotFound:      "City is not found:",
		ServerError:       "Server answered",
		NoData:            "Server returned no data",
		TemplateError:     "Template error:",
		FeelsLike:         "Feels like",
		PickerTitle:       "📍 Choose a location",
		PickerPlaceholder: "Name of a city",
		PickerAuto:        "Detect automatically",
		PickerSearching:   "Searching...",
		PickerHint:        "↑/↓ select • Enter confirm • Esc cancel",
		NotificationTitle: "Bad Weather Notice",
		NotificationText:  "{weather} is expected in {city} at {time}",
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
	checkOption("garland.show", &c.Garland.Show, example.Garland.Show, ShowAuto, ShowAlways, ShowNever)
	checkOption("garland.place", &c.Garland.Place, example.Garland.Place, PlaceCornice, PlaceCat)
	checkOption("garland.style", &c.Garland.Style, example.Garland.Style, StyleLamps, StyleIcicles, StyleFir)
	checkLights("garland", &c.Garland.LightsConfig, example.Garland.LightsConfig)
	checkOption("tree.show", &c.Tree.Show, example.Tree.Show, ShowAuto, ShowAlways, ShowNever)
	checkRange("tree.size", &c.Tree.Size, 30, 100, example.Tree.Size)
	checkRange("tree.position", &c.Tree.Position, 0, 100, example.Tree.Position)
	checkLights("tree", &c.Tree.LightsConfig, example.Tree.LightsConfig)
	checkOption("holidays.snow", &c.Holidays.Snow, example.Holidays.Snow, ShowAuto, ShowAlways, ShowNever)
	checkDay("holidays.from", &c.Holidays.From, example.Holidays.From)
	checkDay("holidays.to", &c.Holidays.To, example.Holidays.To)

	if len(c.DiagramThresholds) != 3 || !slices.IsSorted(c.DiagramThresholds) {
		log.Warn("Three ascending numbers are expected, using default", "key", "diagram_thresholds", "value", c.DiagramThresholds)
		c.DiagramThresholds = example.DiagramThresholds
	}
	checkNames("month_names", &c.MonthNames, 12, 0, example.MonthNames)
	checkNames("day_names", &c.DayNames, 7, 0, example.DayNames)
	checkNames("wind_arrows", &c.WindArrows, 8, 0, example.WindArrows)
	checkNames("clock_labels", &c.ClockLabels, 4, 4, example.ClockLabels)
	checkNames("cat.snore_letters", &c.Cat.SnoreLetters, 2, 1, example.Cat.SnoreLetters)
	if c.UnitNames == nil {
		c.UnitNames = example.UnitNames
	}
	if c.WeatherNames == nil {
		c.WeatherNames = example.WeatherNames
	}
	checkCodes("bad_weather_types", &c.BadWeatherTypes, example.BadWeatherTypes)

	keys := []struct{ value, fallback *[]string }{
		{&c.Keys.Quit, &example.Keys.Quit},
		{&c.Keys.Refresh, &example.Keys.Refresh},
		{&c.Keys.Diagram, &example.Keys.Diagram},
		{&c.Keys.Hints, &example.Keys.Hints},
		{&c.Keys.Location, &example.Keys.Location},
	}
	for _, k := range keys {
		if *k.value == nil {
			*k.value = *k.fallback
		}
	}
}

func checkCodes(key string, value *[]int, fallback []int) {
	unknown := func(code int) bool { return !slices.Contains(weatherCodes, code) }
	if *value == nil || slices.ContainsFunc(*value, unknown) {
		log.Warn("A list of weather codes is expected, using default", "key", key, "value", *value)
		*value = fallback
	}
}

func checkRange(key string, value *int, low, high, fallback int) {
	if *value < low || *value > high {
		log.Warn("Value is out of range, using default", "key", key, "value", *value, "min", low, "max", high)
		*value = fallback
	}
}

func checkNames(key string, value *[]string, count, maxWidth int, fallback []string) {
	if len(*value) == 0 {
		*value = fallback
		return
	}
	tooWide := func(s string) bool { return maxWidth > 0 && lipgloss.Width(s) > maxWidth }
	if len(*value) != count || slices.ContainsFunc(*value, tooWide) {
		log.Warn("Wrong list, using default", "key", key, "value", *value, "count", count)
		*value = fallback
	}
}

func checkDay(key string, value *string, fallback string) {
	if _, err := time.Parse(dayLayout, *value); err != nil {
		log.Warn("A day and a month are expected, using default", "key", key, "value", *value)
		*value = fallback
	}
}

func checkLights(key string, value *LightsConfig, fallback LightsConfig) {
	checkOption(key+".animation", &value.Animation, fallback.Animation, LightsCombo, LightsSteady, LightsWaves, LightsSequential, LightsGlow, LightsChase, LightsFade, LightsTwinkle)
	checkRange(key+".speed", &value.Speed, 10, 400, fallback.Speed)
	checkRange(key+".density", &value.Density, 50, 200, fallback.Density)

	invalid := func(s string) bool { return !hexRe.MatchString(s) }
	if len(value.Colors) == 0 || slices.ContainsFunc(value.Colors, invalid) {
		log.Warn("A list of colors is expected, using default", "key", key+".colors", "value", value.Colors)
		value.Colors = fallback.Colors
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
