package ui

import (
	"time"

	"github.com/zenpaw-labs/skypaw/network/weather"
)

func getLocalHourIndex(times []string, now time.Time) int {
	for i, s := range times {
		t, err := time.ParseInLocation("2006-01-02T15:04", s, time.Local)
		if err != nil {
			continue
		}
		if passed := now.Sub(t); passed >= 0 && passed < time.Hour {
			return i
		}
	}
	return -1
}

func (m Model) cachedForecast() (weather.CurrentWeather, bool) {
	current := m.Weather.CurrentWeather
	hourly := m.Hourly.Hourly

	i := getLocalHourIndex(hourly.Time, m.CurrentTime)
	if i < 0 || i >= len(hourly.Temperature2m) {
		return current, false
	}

	current.Temperature2m = hourly.Temperature2m[i]
	if i+1 < len(hourly.Temperature2m) {
		start, _ := time.ParseInLocation("2006-01-02T15:04", hourly.Time[i], time.Local)
		part := m.CurrentTime.Sub(start).Hours()
		current.Temperature2m += (hourly.Temperature2m[i+1] - hourly.Temperature2m[i]) * part
	}
	if i < len(hourly.WeatherCode) {
		current.WeatherCode = hourly.WeatherCode[i]
	}
	if i < len(hourly.WindSpeed10m) && i < len(hourly.WindDirection10m) {
		current.WindSpeed10m = hourly.WindSpeed10m[i]
		current.WindDirection10m = hourly.WindDirection10m[i]
		current.WindDirectionArrow = weather.WindArrow(float64(current.WindDirection10m))
	}
	return current, true
}

func (m Model) currentWeather() weather.CurrentWeather {
	if m.isOfflineMode || m.fromCache {
		current, _ := m.cachedForecast()
		return current
	}
	return m.Weather.CurrentWeather
}
