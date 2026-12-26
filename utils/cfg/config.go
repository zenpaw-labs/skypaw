package cfg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"

	"charm.land/log/v2"

	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zenpaw-labs/skypaw/utils"
)

const (
	Metric   UnitSystem = "Metric"
	Imperial UnitSystem = "Imperial"
)

var hexRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

type UnitSystem string

const (
	ClockAnalog  ClockType = "Analog"
	ClockDigital ClockType = "Digital"
	ClockNone    ClockType = "None"
)

type ClockType string

const (
	MaxHoursBefore = 24
	MaxHoursAfter  = 48
)

type UserConfig struct {
	UserCity                      string            `json:"city"`
	PickedLocation                *PickedLocation   `json:"picked_location,omitempty"`
	OptionalLocationProvider      int               `json:"location_provider_id"`
	Units                         UnitSystem        `json:"units"`
	DiagramHoursBefore            int               `json:"diagram_hours_before"`
	DiagramHoursAfter             int               `json:"diagram_hours_after"`
	WindowsLocalLocationDetection bool              `json:"windows_local_location_detection"`
	UseWeatherCache               bool              `json:"use_weather_cache"`
	SingleLineOutput              bool              `json:"single_line_output"`
	HideDiagram                   bool              `json:"hide_diagram"`
	HideSideText                  bool              `json:"hide_side_text"`
	ShowHints                     bool              `json:"show_hints"`
	ShowVersion                   bool              `json:"show_version"`
	ColorfulTUI                   bool              `json:"colorful_tui"`
	BadWeatherNotification        bool              `json:"bad_weather_notification"`
	BadWeatherLookahead           int               `json:"bad_weather_lookahead"`
	BadWeatherTypes               []int             `json:"bad_weather_types"`
	BadWeatherCooldown            int               `json:"bad_weather_cooldown"`
	RefreshInterval               int               `json:"refresh_interval"`
	RequestTimeout                int               `json:"request_timeout"`
	WindUnit                      string            `json:"wind_unit"`
	DiagramHeight                 int               `json:"diagram_height"`
	DiagramWidth                  int               `json:"diagram_width"`
	DiagramThresholds             []float64         `json:"diagram_thresholds"`
	SideTextWidth                 int               `json:"side_text_width"`
	Clock                         ClockType         `json:"clock"`
	ClockDate                     bool              `json:"clock_date"`
	ClockSeconds                  bool              `json:"clock_seconds"`
	ClockSize                     int               `json:"clock_size"`
	ClockNumbers                  bool              `json:"clock_numbers"`
	ClockLabels                   []string          `json:"clock_labels"`
	ClockBigDigits                bool              `json:"clock_big_digits"`
	ClockDepth                    bool              `json:"clock_depth"`
	Calendar                      string            `json:"calendar"`
	MonthNames                    []string          `json:"month_names"`
	DayNames                      []string          `json:"day_names"`
	TimeFormat                    string            `json:"time_format"`
	DateFormat                    string            `json:"date_format"`
	ShortTimeFormat               string            `json:"short_time_format"`
	TemplateLeft                  []string          `json:"template_left"`
	TemplateRight                 []string          `json:"template_right"`
	TemplateBottom                []string          `json:"template_bottom"`
	SingleLineTemplate            string            `json:"single_line_template"`
	WeatherNames                  map[string]string `json:"weather_names"`
	UnitNames                     map[string]string `json:"unit_names"`
	WindArrows                    []string          `json:"wind_arrows"`
	Cat                           CatConfig         `json:"cat"`
	Scene                         SceneConfig       `json:"scene"`
	Holidays                      HolidaysConfig    `json:"holidays"`
	Garland                       GarlandConfig     `json:"garland"`
	Tree                          TreeConfig        `json:"tree"`
	Animation                     AnimationConfig   `json:"animation"`
	Keys                          KeysConfig        `json:"keys"`
	Messages                      MessagesConfig    `json:"messages"`
	Colors                        ColorsConfig      `json:"colors"`
	AlwaysRunDebugger             bool              `json:"always_run_debugger"`
}

func DefaultTemplateLeft() []string {
	return []string{
		`{{printf "📍 %s" .Location | theme "location"}}`,
		``,
		`{{.Temp | theme "temp"}}`,
		`{{if .FeelsLike}}{{printf "%s %s" .FeelsLikeLabel .FeelsLike | theme "temp"}}{{end}}`,
		`{{.Condition | theme "weather"}}`,
		`{{.WindDirection | theme "weather"}} {{.WindSpeed | theme "weather"}}`,
	}
}

func DefaultTemplateRight() []string {
	return []string{}
}

func DefaultTemplateBottom() []string {
	return []string{
		`{{if .Offline}}{{.OfflineNotice}}`,
		`{{end}}{{.Hints}}`,
	}
}

const DefaultSingleLineTemplate = `{{printf "📍 %s" .Location | theme "location"}}: {{.Temp | theme "temp"}}, {{.Condition | theme "weather"}}{{if .Offline}} {{"(offline)" | theme "offline"}}{{end}}`

func LoadConfig() UserConfig {
	cfg := DefaultConfig()
	file, err := utils.GetConfigFile()
	if err != nil {
		cfg = DefaultConfig()
		SaveConfig(cfg)
		log.Debug("Default config used and created successfully.", "config", cfg)
		return cfg
	}
	data, _ := os.ReadFile(file)
	broken := decodeConfig(data, &cfg)
	if broken != nil {
		log.Error("Config has a mistake, using default options", "err", broken)
	}
	cfg.Validate()
	if broken == nil {
		if updated, err := encodeConfig(cfg); err != nil || !bytes.Equal(updated, data) {
			SaveConfig(cfg)
		}
	}
	log.Debug("Config loaded successfully.", "config", cfg)
	return cfg
}

func UpdateConfig(change func(*UserConfig)) error {
	cfg := DefaultConfig()
	if file, err := utils.GetConfigFile(); err == nil {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if err := decodeConfig(data, &cfg); err != nil {
			return err
		}
		cfg.Validate()
	}
	change(&cfg)
	return SaveConfig(cfg)
}

func decodeConfig(data []byte, cfg *UserConfig) error {
	return decodeOptions(data, reflect.ValueOf(cfg).Elem(), "")
}

func decodeOptions(data []byte, target reflect.Value, prefix string) error {
	var options map[string]json.RawMessage
	if err := json.Unmarshal(data, &options); err != nil {
		return err
	}
	for i := range target.NumField() {
		field, value := target.Type().Field(i), target.Field(i)
		if field.Anonymous {
			if err := decodeOptions(data, value, prefix); err != nil {
				return err
			}
			continue
		}

		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		raw, ok := findOption(options, name)
		if !ok || string(raw) == "null" {
			continue
		}
		var err error
		if value.Kind() == reflect.Struct {
			err = decodeOptions(raw, value, prefix+name+".")
		} else {
			decoded := reflect.New(value.Type())
			if err = json.Unmarshal(raw, decoded.Interface()); err == nil {
				value.Set(decoded.Elem())
			}
		}
		if err != nil {
			log.Warn("Can't read the value, using default", "key", prefix+name, "err", err)
		}
	}
	return nil
}

func findOption(options map[string]json.RawMessage, name string) (json.RawMessage, bool) {
	if raw, ok := options[name]; ok {
		return raw, true
	}
	for key, raw := range options {
		if strings.EqualFold(key, name) {
			return raw, true
		}
	}
	return nil, false
}

func encodeConfig(cfg UserConfig) ([]byte, error) {
	return json.MarshalIndent(cfg, "", "    ")
}

func SaveConfig(cfg UserConfig) error {
	data, err := encodeConfig(cfg)
	if err != nil {
		return err
	}
	dir := utils.GetConfigDir()
	os.MkdirAll(dir, 0755)
	path := filepath.Join(dir, "config.json")
	return os.WriteFile(path, data, 0644)
}

func (c UserConfig) FormatTemp(celsius float64) string {
	if c.Units == Imperial {
		f := celsius*9/5 + 32
		return fmt.Sprintf("%.1f°F", f)
	}
	return fmt.Sprintf("%.1f°C", celsius)

}

func ParseUnitSystem(s string) UnitSystem {
	switch strings.ToLower(s) {
	case "imperial":
		return Imperial
	default:
		return Metric
	}
}

func DefaultConfig() UserConfig {
	return UserConfig{
		OptionalLocationProvider:      3,
		WindowsLocalLocationDetection: false,
		HideDiagram:                   false,
		HideSideText:                  false,
		Units:                         Metric,
		ShowHints:                     true,
		ShowVersion:                   false,
		ColorfulTUI:                   true,
		DiagramHoursBefore:            2,
		DiagramHoursAfter:             6,
		UseWeatherCache:               true,
		SingleLineOutput:              false,
		BadWeatherNotification:        true,
		BadWeatherLookahead:           6,
		BadWeatherTypes:               []int{56, 57, 61, 63, 65, 66, 67, 71, 73, 75, 77, 80, 81, 82, 85, 86, 95, 96, 99},
		BadWeatherCooldown:            3,
		RefreshInterval:               30,
		RequestTimeout:                10,
		WindUnit:                      WindAuto,
		DiagramHeight:                 3,
		DiagramWidth:                  30,
		DiagramThresholds:             []float64{0, 15, 25},
		SideTextWidth:                 30,
		Colors:                        DefaultColors(),
		Clock:                         ClockDigital,
		ClockDate:                     true,
		ClockSeconds:                  false,
		ClockSize:                     0,
		ClockNumbers:                  true,
		ClockLabels:                   []string{"12", "3", "6", "9"},
		ClockBigDigits:                true,
		ClockDepth:                    true,
		Calendar:                      CalendarAuto,
		MonthNames:                    []string{},
		DayNames:                      []string{},
		WeatherNames:                  map[string]string{},
		UnitNames:                     map[string]string{},
		WindArrows:                    []string{"↓", "↙", "←", "↖", "↑", "↗", "→", "↘"},
		Cat:                           DefaultCat(),
		Scene:                         DefaultScene(),
		Holidays:                      DefaultHolidays(),
		Garland:                       DefaultGarland(),
		Tree:                          DefaultTree(),
		Animation:                     DefaultAnimation(),
		Keys:                          DefaultKeys(),
		Messages:                      DefaultMessages(),
		TimeFormat:                    "15:04",
		DateFormat:                    "02.01.2006",
		ShortTimeFormat:               "15:04",
		TemplateLeft:                  DefaultTemplateLeft(),
		TemplateRight:                 DefaultTemplateRight(),
		TemplateBottom:                DefaultTemplateBottom(),
		SingleLineTemplate:            DefaultSingleLineTemplate,
	}
}

func (c *UserConfig) Validate() {
	example := DefaultConfig()

	c.Units = ParseUnitSystem(string(c.Units))

	if p := c.PickedLocation; p != nil && (c.UserCity == "" || p.City != c.UserCity || math.Abs(p.Latitude) > 90 || math.Abs(p.Longitude) > 180) {
		log.Warn("Picked location doesn't match the city, ignoring it", "city", c.UserCity)
		c.PickedLocation = nil
	}

	checkRange("location_provider_id", &c.OptionalLocationProvider, 1, 3, example.OptionalLocationProvider)
	checkRange("diagram_hours_after", &c.DiagramHoursAfter, 0, MaxHoursAfter, example.DiagramHoursAfter)
	checkRange("diagram_hours_before", &c.DiagramHoursBefore, 0, MaxHoursBefore, example.DiagramHoursBefore)

	v := reflect.ValueOf(&c.Colors).Elem()
	d := reflect.ValueOf(DefaultColors())
	for i := 0; i < v.NumField(); i++ {
		if !hexRe.MatchString(v.Field(i).String()) {
			log.Warn("Invalid color, using default", "key", v.Type().Field(i).Name)
			v.Field(i).SetString(d.Field(i).String())
		}
	}

	clocks := []ClockType{ClockAnalog, ClockDigital, ClockNone}
	known := slices.IndexFunc(clocks, func(t ClockType) bool {
		return strings.EqualFold(string(t), string(c.Clock))
	})
	if known >= 0 {
		c.Clock = clocks[known]
	} else {
		log.Warn("Unknown clock, using default", "clock", c.Clock)
		c.Clock = example.Clock
	}
	c.validateOptions(example)

	if !isTimeLayout(c.TimeFormat) {
		log.Warn("Invalid time format, using default", "format", c.TimeFormat)
		c.TimeFormat = example.TimeFormat
	}
	if !isTimeLayout(c.ShortTimeFormat) {
		log.Warn("Invalid time format, using default", "format", c.ShortTimeFormat)
		c.ShortTimeFormat = example.ShortTimeFormat
	}
	if !isTimeLayout(c.DateFormat) {
		log.Warn("Invalid date format, using default", "format", c.DateFormat)
		c.DateFormat = example.DateFormat
	}

	if c.TemplateLeft == nil {
		c.TemplateLeft = example.TemplateLeft
	}
	if c.TemplateRight == nil {
		c.TemplateRight = example.TemplateRight
	}
	if c.TemplateBottom == nil {
		c.TemplateBottom = example.TemplateBottom
	}
	if strings.TrimSpace(c.SingleLineTemplate) == "" {
		c.SingleLineTemplate = DefaultSingleLineTemplate
	}
}

func (c UserConfig) ClockFormat() string {
	before, after, hasMinutes := strings.Cut(c.TimeFormat, "04")
	t := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	hasSeconds := t.Format(c.TimeFormat) != t.Add(time.Second).Format(c.TimeFormat)
	if !c.ClockSeconds || hasSeconds || !hasMinutes {
		return c.TimeFormat
	}

	separator := ":"
	if strings.HasSuffix(before, ".") || strings.HasSuffix(before, "-") {
		separator = before[len(before)-1:]
	}
	return before + "04" + separator + "05" + after
}

var nameRe = regexp.MustCompile(`January|Monday|Jan[a-z]?|Mon[a-z]?`)

func (c UserConfig) FormatDate(t time.Time, layout string) string {
	var names []string
	layout = nameRe.ReplaceAllStringFunc(layout, func(token string) string {
		name := ""
		switch token {
		case "January", "Jan":
			name = c.MonthName(t)
		case "Monday", "Mon":
			name = c.DayName(t)
		default:
			return token
		}
		if len(token) == 3 {
			name = string([]rune(name)[:min(3, len([]rune(name)))])
		}
		names = append(names, name)
		return "\x00"
	})
	out := t.Format(layout)
	for _, name := range names {
		out = strings.Replace(out, "\x00", name, 1)
	}
	return out
}

func (c UserConfig) MonthName(t time.Time) string {
	if len(c.MonthNames) == 12 {
		return c.MonthNames[t.Month()-1]
	}
	return t.Month().String()
}

func (c UserConfig) DayName(t time.Time) string {
	if len(c.DayNames) == 7 {
		return c.DayNames[(t.Weekday()+6)%7]
	}
	return t.Weekday().String()
}

func (c UserConfig) UnitName(unit string) string {
	if name, ok := c.UnitNames[unit]; ok {
		return name
	}
	return unit
}

func isTimeLayout(layout string) bool {
	a := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	b := time.Date(2012, 11, 22, 19, 48, 57, 0, time.UTC)
	return a.Format(layout) != b.Format(layout)
}
