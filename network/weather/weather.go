package weather

import (
	"fmt"
	"math"
	"strconv"

	"charm.land/log/v2"
	"github.com/zenpaw-labs/skypaw/network"
	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

const (
	weatherUrl = "weather_url"
	hourLayout = "2006-01-02T15:04"
)

var (
	weatherCodes = map[int]string{
		0:  "Clear Sky",
		1:  "Mainly Clear",
		2:  "Partly Cloudy",
		3:  "Overcast",
		45: "Fog",
		48: "Depositing rime fog",
		51: "Drizzle: Light intensity",
		53: "Drizzle: Moderate intensity",
		55: "Drizzle: Dense intensity ",
		56: "Freezing Drizzle: Light intensity",
		57: "Freezing Drizzle: Dense intensity",
		61: "Rain: Slight intensity",
		63: "Rain: Moderate intensity",
		65: "Rain: Heavy intensity",
		66: "Freezing Rain: Light intensity",
		67: "Freezing Rain: Heavy intensity",
		71: "Snowfall: Slight intensity",
		73: "Snowfall: Moderate intensity",
		75: "Snowfall: Heavy intensity",
		77: "Snow Grains",
		80: "Rain Shower: Slight intensity",
		81: "Rain Shower: Moderate intensity",
		82: "Rain Shower: Violent intensity",
		85: "Snow Shower: Slight intensity",
		86: "Snow Shower: Heavy intensity",
		95: "Thunderstorm: Slight or moderate",
		96: "Thunderstorm with slight hail",
		99: "Thunderstorm with heavy hail",
	}
)

type WeatherResponse struct {
	Latitude             float64        `json:"latitude"`
	Longitude            float64        `json:"longitude"`
	GenerationTimeMs     float64        `json:"generationtime_ms"`
	Timezone             string         `json:"timezone"`
	TimezoneAbbreviation string         `json:"timezone_abbreviation"`
	Elevation            float64        `json:"elevation"`
	CurrentWeather       CurrentWeather `json:"current"`
}

type CurrentWeather struct {
	Time                string   `json:"time"`
	Interval            int      `json:"interval"`
	Temperature2m       float64  `json:"temperature_2m"`
	WeatherCode         int      `json:"weather_code"`
	WindSpeed10m        float64  `json:"wind_speed_10m"`
	WindDirection10m    int      `json:"wind_direction_10m"`
	IsDay               int      `json:"is_day"`
	ApparentTemperature *float64 `json:"apparent_temperature"`
	RelativeHumidity2m  *float64 `json:"relative_humidity_2m"`
	SurfacePressure     *float64 `json:"surface_pressure"`
	WindDirectionArrow  string
}

type HourlyWeatherResponse struct {
	/*
		OpenMeteo API used.
		Learn more: https://open-meteo.com/en/docs#hourly_weather_variables
	*/
	Hourly struct {
		Time                []string   `json:"time"`
		Temperature2m       []float64  `json:"temperature_2m"`
		WeatherCode         []int      `json:"weather_code"`
		WindSpeed10m        []float64  `json:"wind_speed_10m"`
		WindDirection10m    []int      `json:"wind_direction_10m"`
		ApparentTemperature []*float64 `json:"apparent_temperature"`
		RelativeHumidity2m  []*float64 `json:"relative_humidity_2m"`
		SurfacePressure     []*float64 `json:"surface_pressure"`
	} `json:"hourly"`
}

type SunriseAndSunsetResponse struct {
	/*
		Struct generated for according to response from OpenMeteo daily weather
		Learn more: https://open-meteo.com/en/docs#daily_weather_variables
	*/
	Latitude             float64    `json:"latitude"`
	Longitude            float64    `json:"longitude"`
	GenerationtimeMS     float64    `json:"generationtime_ms"`
	UTCOffsetSeconds     int64      `json:"utc_offset_seconds"`
	Timezone             string     `json:"timezone"`
	TimezoneAbbreviation string     `json:"timezone_abbreviation"`
	Elevation            int64      `json:"elevation"`
	DailyUnits           DailyUnits `json:"daily_units"`
	Daily                Daily      `json:"daily"`
}

type Daily struct {
	Time    []string `json:"time"`
	Sunrise []string `json:"sunrise"`
	Sunset  []string `json:"sunset"`
}

type DailyUnits struct {
	Time    string `json:"time"`
	Sunrise string `json:"sunrise"`
	Sunset  string `json:"sunset"`
}

type Forecast struct {
	Current WeatherResponse
	Hourly  HourlyWeatherResponse
	Sun     SunriseAndSunsetResponse
}

type WeatherProvider interface {
	URL(location geocoding.LocationInfo, unitSystem cfg.UnitSystem) string
	Parse(body []byte) (Forecast, error)
}

func GetForecast(location geocoding.LocationInfo, unitSystem cfg.UnitSystem) (Forecast, error) {
	return executeForecast(OpenMeteoProvider{}, location, unitSystem)
}

func executeForecast(provider WeatherProvider, location geocoding.LocationInfo, unitSystem cfg.UnitSystem) (Forecast, error) {
	fullUrl := provider.URL(location, unitSystem)
	log.Debug("Weather URL", weatherUrl, fullUrl)

	body, err := network.Get(fullUrl)
	if err != nil {
		return Forecast{}, err
	}
	forecast, err := provider.Parse(body)
	if err != nil {
		return Forecast{}, fmt.Errorf("%w: %w", network.ErrNoData, err)
	}
	return forecast, nil
}

func GetCurrentWeatherName(weatherCode int, custom map[string]string) string {
	if name := custom[strconv.Itoa(weatherCode)]; name != "" {
		return name
	}
	return weatherCodes[weatherCode]
}

func WindIndex(deg float64) int {
	return int(math.Round(deg/45)) % 8
}

func WindArrow(deg float64) string {
	arrows := []string{"↓", "↙", "←", "↖", "↑", "↗", "→", "↘"}
	return arrows[WindIndex(deg)]
}
