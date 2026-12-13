package weather

import (
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zenpaw-labs/skypaw/network"
	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

type OpenMeteoProvider struct{}

func (p OpenMeteoProvider) URL(location geocoding.LocationInfo, unitSystem cfg.UnitSystem) string {
	/*
		Requests generated for according to API Scheme of current weather by OpenMeteo
		Docs of current weather API: https://open-meteo.com/en/docs#current_weather
		Docs of Daily weather (including sunset & sunrise): https://open-meteo.com/en/docs#daily_weather_variables
	*/
	rq := []string{"temperature_2m", "is_day", "weather_code", "wind_speed_10m", "wind_direction_10m", "apparent_temperature", "relative_humidity_2m", "surface_pressure"}
	h := []string{"temperature_2m", "weather_code", "wind_speed_10m", "wind_direction_10m", "apparent_temperature", "relative_humidity_2m", "surface_pressure"}
	values := url.Values{}
	values.Add("latitude", strconv.FormatFloat(location.Latitude, 'f', -1, 64))
	values.Add("longitude", strconv.FormatFloat(location.Longitude, 'f', -1, 64))
	values.Add("current", strings.Join(rq, ","))
	values.Add("hourly", strings.Join(h, ","))
	values.Add("daily", "sunrise,sunset")
	values.Add("timezone", "auto")
	values.Add("past_days", "1")
	values.Add("forecast_days", "3")
	if unitSystem == cfg.Imperial {
		values.Set("temperature_unit", "fahrenheit")
		values.Set("wind_speed_unit", "mph")
	} else {
		values.Set("temperature_unit", "celsius")
		values.Set("wind_speed_unit", "kmh")
	}
	return network.WeatherEndpointApi + "forecast?" + values.Encode()
}

func (p OpenMeteoProvider) Parse(body []byte) (Forecast, error) {
	var response struct {
		WeatherResponse
		HourlyWeatherResponse
		UTCOffsetSeconds int64 `json:"utc_offset_seconds"`
		Daily            Daily `json:"daily"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return Forecast{}, err
	}
	if response.CurrentWeather.Time == "" || len(response.Hourly.Time) == 0 {
		return Forecast{}, network.ErrNoData
	}

	offset := time.Duration(response.UTCOffsetSeconds) * time.Second
	for i, local := range response.Hourly.Time {
		t, err := time.Parse(hourLayout, local)
		if err != nil {
			return Forecast{}, err
		}
		response.Hourly.Time[i] = t.Add(-offset).Format(hourLayout)
	}

	today, _, _ := strings.Cut(response.CurrentWeather.Time, "T")
	daily := response.Daily
	if i := slices.Index(daily.Time, today); i > 0 && len(daily.Sunrise) > i && len(daily.Sunset) > i {
		daily = Daily{Time: daily.Time[i:], Sunrise: daily.Sunrise[i:], Sunset: daily.Sunset[i:]}
	}

	response.CurrentWeather.WindDirectionArrow = WindArrow(float64(response.CurrentWeather.WindDirection10m))
	return Forecast{
		Current: response.WeatherResponse,
		Hourly:  response.HourlyWeatherResponse,
		Sun: SunriseAndSunsetResponse{
			Latitude:             response.Latitude,
			Longitude:            response.Longitude,
			UTCOffsetSeconds:     response.UTCOffsetSeconds,
			Timezone:             response.Timezone,
			TimezoneAbbreviation: response.TimezoneAbbreviation,
			Daily:                daily,
		},
	}, nil
}
