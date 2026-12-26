package notifications

import (
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/log/v2"
	"github.com/gen2brain/beeep"
	"github.com/zenpaw-labs/skypaw/network/weather"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

// TODO: Tray worker

var (
	// cooldown
	state   notifyState
	stateMu sync.Mutex
)

type notifyState struct {
	lastHour time.Time
	lastCode int
	lastSent time.Time
}

func BadWeatherNotification(config cfg.UserConfig, wtr weather.HourlyWeatherResponse, city string) {
	next := time.Now().Truncate(time.Hour).Add(time.Hour)
	limit := next.Add(time.Duration(config.BadWeatherLookahead) * time.Hour)

	for i, code := range wtr.Hourly.WeatherCode {
		t, err := time.ParseInLocation("2006-01-02T15:04", wtr.Hourly.Time[i], time.UTC)
		if err != nil || t.Before(next) {
			continue
		}
		if t.After(limit) {
			break
		}

		if slices.Contains(config.BadWeatherTypes, code) {
			if shouldNotify(t, code, time.Duration(config.BadWeatherCooldown)*time.Hour) {
				log.Debug("Bad Weather Notification", "weather_code", code)
				err := beeep.Alert(
					config.Messages.NotificationTitle,
					notificationText(config, code, city, t.In(time.Local)),
					"",
				)
				if err != nil {
					log.Error("Failed to send 'Bad Weather Notice'", "error", err, "weather_code", code)
				} else {
					markNotified(t, code)
				}
			}
			break
		}
	}
}

func notificationText(config cfg.UserConfig, code int, city string, t time.Time) string {
	return strings.NewReplacer(
		"{weather}", weather.GetCurrentWeatherName(code, config.WeatherNames),
		"{city}", city,
		"{time}", t.Format(config.ShortTimeFormat),
	).Replace(config.Messages.NotificationText)
}

func shouldNotify(t time.Time, code int, cooldown time.Duration) bool {
	stateMu.Lock()
	defer stateMu.Unlock()

	if t.Equal(state.lastHour) && code == state.lastCode {
		return false
	}
	/*
		There are conditions, that can dodge cooldown

		if slices.Contains(thunderCodes, code) && !slices.Contains(thunderCodes, state.lastCode) {
			return true
		}
	*/
	return time.Since(state.lastSent) >= cooldown
}

func markNotified(t time.Time, code int) {
	stateMu.Lock()
	defer stateMu.Unlock()
	state = notifyState{lastHour: t, lastCode: code, lastSent: time.Now()}
}
