package ui

import (
	"fmt"
	"time"

	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/network/weather"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
	"github.com/zenpaw-labs/skypaw/utils/location_utils"
	"github.com/zenpaw-labs/skypaw/utils/notifications"

	tea "charm.land/bubbletea/v2"
)

func FetchWeather(location geocoding.LocationInfo, units cfg.UnitSystem) tea.Cmd {
	return func() tea.Msg {
		res, info, err := weather.GetCurrentWeatherByLocationInfo(location, units)
		if err != nil {
			return ErrMsg{fmt.Errorf("weather error: %w", err)}
		}
		return WeatherMsg{Data: res, LocationInfo: info}
	}
}

func FetchSunriseAndSunset(l geocoding.LocationInfo) tea.Cmd {
	return func() tea.Msg {
		s, err := weather.GetSunriseAndSunset(l)
		if err != nil {
			return ErrMsg{fmt.Errorf("sunrise/sunset error: %w", err)}
		}
		return SunriseAndSunsetMsg{s}
	}
}

func FetchHourlyWeather(l geocoding.LocationInfo, u cfg.UserConfig) tea.Cmd {
	return func() tea.Msg {
		h, err := weather.GetHourlyWeather(l, u)
		if err != nil {
			return ErrMsg{fmt.Errorf("hourly weather error: %w", err)}
		}
		if u.BadWeatherNotification {
			notifications.BadWeatherNotification(u, h, l.City)
		}
		return HourlyWeatherMsg{h}
	}
}

func FetchLocationByName(location string) tea.Cmd {
	return func() tea.Msg {
		l, err := geocoding.SearchLocation(location)
		if err != nil {
			return ErrMsg{fmt.Errorf("location error: %w", err)}
		}
		return GeocodingMsg{Data: l}
	}
}

func FetchLocation(config cfg.UserConfig, winDetect bool) tea.Cmd {
	return func() tea.Msg {
		l, err := location_utils.GetLocation(config, winDetect)
		if err != nil {
			return ErrMsg{fmt.Errorf("location error: %w", err)}
		}
		return GeocodingMsg{l}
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
