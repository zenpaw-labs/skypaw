package ui

import (
	"time"

	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/network/weather"
)

type GeocodingMsg struct {
	Data geocoding.LocationInfo
}

type ForecastMsg struct {
	Data     weather.Forecast
	Location geocoding.LocationInfo
}

type ErrMsg struct {
	Err   error
	Stage int
}

type TickMsg time.Time

type RefreshWeatherMsg time.Time
