package ui

import (
	"slices"
	"time"

	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/network/weather"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
	"github.com/zenpaw-labs/skypaw/utils/location_utils"
	"github.com/zenpaw-labs/skypaw/utils/notifications"

	tea "charm.land/bubbletea/v2"
)

func FetchForecast(location geocoding.LocationInfo, units cfg.UnitSystem, generation int) tea.Cmd {
	return func() tea.Msg {
		f, err := weather.GetForecast(location, units)
		if err != nil {
			return ErrMsg{Err: err, Stage: LoadingWeather, Generation: generation}
		}
		return ForecastMsg{Data: f, Location: location, Generation: generation}
	}
}

func NotifyBadWeather(c cfg.UserConfig, h weather.HourlyWeatherResponse, city string) tea.Cmd {
	if !c.BadWeatherNotification {
		return nil
	}
	h.Hourly.Time = slices.Clone(h.Hourly.Time)
	return func() tea.Msg {
		notifications.BadWeatherNotification(c, h, city)
		return nil
	}
}

func FetchLocationByName(location string, generation int) tea.Cmd {
	return func() tea.Msg {
		l, err := geocoding.SearchLocation(location)
		if err != nil {
			return ErrMsg{Err: err, Stage: LoadingLocation, Generation: generation}
		}
		return GeocodingMsg{Data: l, Generation: generation}
	}
}

func FetchLocation(config cfg.UserConfig, winDetect bool, generation int) tea.Cmd {
	return func() tea.Msg {
		l, err := location_utils.GetLocation(config, winDetect)
		if err != nil {
			return ErrMsg{Err: err, Stage: LoadingLocation, Generation: generation}
		}
		return GeocodingMsg{Data: l, Generation: generation}
	}
}

func SearchLocations(query string, search int) tea.Cmd {
	return func() tea.Msg {
		results, err := geocoding.SearchLocations(query, pickerResults)
		return pickerResultsMsg{search: search, results: results, err: err}
	}
}

func DoWeatherRefreshTick(c cfg.UserConfig) tea.Cmd {
	return tea.Tick(time.Duration(c.RefreshInterval)*time.Second, func(t time.Time) tea.Msg {
		return RefreshWeatherMsg(t)
	})
}

func DoTick() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}
