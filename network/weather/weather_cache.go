package weather

import (
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/zenpaw-labs/skypaw/network/geocoding"
	"github.com/zenpaw-labs/skypaw/utils"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

type WeatherCache struct {
	Query         string                   `json:"query"`
	LastUpdatedAt time.Time                `json:"last_updated_at"`
	Location      geocoding.LocationInfo   `json:"location"`
	Weather       WeatherResponse          `json:"weather"`
	Hourly        HourlyWeatherResponse    `json:"hourly"`
	SunriseSunset SunriseAndSunsetResponse `json:"sunrise_sunset"`
	UnitSystem    cfg.UnitSystem           `json:"unit_system"`
}

func Load(cfg cfg.UserConfig) (*WeatherCache, error) {
	path := utils.GetWeatherCacheDir()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cache WeatherCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}

	if cfg.Units != cache.UnitSystem {
		convertUnits(&cache, cfg.Units)
	}
	return &cache, nil
}

func cacheQuery(city string) string {
	if city == "" {
		return "auto"
	}
	return "city:" + strings.ToLower(city)
}

func (c WeatherCache) IsFor(city string) bool {
	return c.Query == cacheQuery(city)
}

func (c WeatherCache) IsUsableFor(city string) bool {
	return city == "" || c.IsFor(city) || strings.EqualFold(c.Location.City, city)
}

func Save(city string, l geocoding.LocationInfo, w WeatherResponse, h HourlyWeatherResponse, s SunriseAndSunsetResponse, u cfg.UnitSystem) error {
	path := utils.GetWeatherCacheDir()
	cache := WeatherCache{
		Query:         cacheQuery(city),
		LastUpdatedAt: time.Now(),
		Location:      l,
		Weather:       w,
		Hourly:        h,
		SunriseSunset: s,
		UnitSystem:    u,
	}
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func convertUnits(cache *WeatherCache, currentSystem cfg.UnitSystem) {
	if cache == nil || cache.UnitSystem == currentSystem {
		return
	}

	toImperial := currentSystem == cfg.Imperial

	convert := func(val float64) float64 {
		if toImperial {
			return val*9/5 + 32
		}
		return (val - 32) * 5 / 9
	}
	cache.Weather.CurrentWeather.Temperature2m = convert(cache.Weather.CurrentWeather.Temperature2m)

	for i, temp := range cache.Hourly.Hourly.Temperature2m {
		cache.Hourly.Hourly.Temperature2m[i] = convert(temp)
	}

	const kmInMile = 1.609344
	windFactor := kmInMile
	if toImperial {
		windFactor = 1 / kmInMile
	}
	cache.Weather.CurrentWeather.WindSpeed10m *= windFactor
	for i := range cache.Hourly.Hourly.WindSpeed10m {
		cache.Hourly.Hourly.WindSpeed10m[i] *= windFactor
	}

	cache.UnitSystem = currentSystem
}
