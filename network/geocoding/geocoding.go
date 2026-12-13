package geocoding

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/zenpaw-labs/skypaw/network"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
)

var ErrNotFound = errors.New("city is not found")

//goland:noinspection GoNameStartsWithPackageName
type GeocodingResponse struct {
	Results        []LocationInfo `json:"results"`
	GenerationTime float64        `json:"generationtime_ms"`
}

type LocationInfo struct {
	City      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Country   string  `json:"country"`
	Region    string  `json:"admin1"`
}

type BigDataResponse struct {
	/*
		Response from https://api.bigdatacloud.net/data/
	*/
	City                 string `json:"city"`
	Locality             string `json:"locality"`
	CountryName          string `json:"countryName"`
	PrincipalSubdivision string `json:"principalSubdivision"`
}

type LocationProvider interface {
	URL() string
	Parse(body []byte) (LocationInfo, error)
}

type IpWhoProvider struct{}

func (p IpWhoProvider) Parse(body []byte) (LocationInfo, error) {
	var response struct {
		Country   string  `json:"country"`
		Region    string  `json:"region"`
		City      string  `json:"city"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return LocationInfo{}, err
	}
	return LocationInfo{
		Latitude:  response.Latitude,
		Longitude: response.Longitude,
		City:      response.City,
		Country:   response.Country,
		Region:    response.Region,
	}, nil
}

func (p IpWhoProvider) URL() string {
	return network.DetectLocationByIpWho
}

type GeoJSProvider struct{}

func (p GeoJSProvider) URL() string {
	return network.DetectLocationByGeoJS
}

func (p GeoJSProvider) Parse(body []byte) (LocationInfo, error) {
	var response struct {
		Country   string      `json:"country"`
		Region    string      `json:"region"`
		City      string      `json:"city"`
		Latitude  json.Number `json:"latitude"`
		Longitude json.Number `json:"longitude"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return LocationInfo{}, err
	}
	lat, err := response.Latitude.Float64()
	if err != nil {
		return LocationInfo{}, err
	}
	lon, err := response.Longitude.Float64()
	if err != nil {
		return LocationInfo{}, err
	}
	return LocationInfo{
		Latitude:  lat,
		Longitude: lon,
		City:      response.City,
		Country:   response.Country,
		Region:    response.Region,
	}, nil
}

type IPInfoProvider struct{}

func (p IPInfoProvider) Parse(body []byte) (LocationInfo, error) {
	var response struct {
		/*
			The struct data is under https://ipinfo.io/json response.
		*/
		City    string `json:"city"`
		Region  string `json:"region"`
		Country string `json:"country"`
		LOC     string `json:"loc"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return LocationInfo{}, err
	}

	l := strings.Split(response.LOC, ",")
	if len(l) < 2 {
		return LocationInfo{}, network.ErrNoData
	}

	lat, _ := strconv.ParseFloat(l[0], 64)
	lon, _ := strconv.ParseFloat(l[1], 64)

	return LocationInfo{
		Latitude:  lat,
		Longitude: lon,
		City:      response.City,
		Country:   response.Country,
		Region:    response.Region,
	}, nil
}

func (p IPInfoProvider) URL() string {
	return network.DetectLocationByNetworkIpInfo
}

func FillLocationInfoFromCoords(l *LocationInfo) {
	// Used for PowerShell to fill geodata
	v := url.Values{}
	v.Add("latitude", strconv.FormatFloat(l.Latitude, 'f', -1, 64))
	v.Add("longitude", strconv.FormatFloat(l.Longitude, 'f', -1, 64))
	fullUrl := network.ReverseGeocodingApi + "reverse-geocode-client?" + v.Encode()
	locData := BigDataResponse{}
	if err := network.GetJSON(fullUrl, &locData); err != nil {
		return
	}

	if locData.Locality != "" {
		l.City = locData.Locality
	} else {
		l.City = locData.City
	}
	l.Country = locData.CountryName
	l.Region = locData.PrincipalSubdivision
}

func LocationDetectByNetwork(config cfg.UserConfig) (LocationInfo, error) {
	log.Info("Detecting location by network with provider:", "provider_id", config.OptionalLocationProvider)
	var provider LocationProvider

	switch config.OptionalLocationProvider {
	case 1:
		provider = IpWhoProvider{}
	case 2:
		provider = GeoJSProvider{}
	default:
		provider = IPInfoProvider{}
	}
	return executeDetection(provider)
}

func executeDetection(provider LocationProvider) (LocationInfo, error) {
	b, err := network.Get(provider.URL())
	if err != nil {
		return LocationInfo{}, err
	}
	location, err := provider.Parse(b)
	if err != nil {
		return LocationInfo{}, fmt.Errorf("%w: %w", network.ErrNoData, err)
	}
	if location.Latitude == 0 && location.Longitude == 0 {
		return LocationInfo{}, fmt.Errorf("%w: %s", network.ErrNoData, provider.URL())
	}
	return location, nil
}

func SearchLocation(name string) (LocationInfo, error) {
	results, err := SearchLocations(name, 1)
	if err != nil {
		return LocationInfo{}, err
	}
	if len(results) == 0 {
		return LocationInfo{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	return results[0], nil
}

func SearchLocations(name string, count int) ([]LocationInfo, error) {
	/*
		Request generated according to Geocoding API of OpenMeteo.
		Docs of Geocoding API: https://open-meteo.com/en/docs/geocoding-api
	*/
	var (
		geoData GeocodingResponse
	)

	params := url.Values{}
	params.Add("name", name)
	params.Add("count", strconv.Itoa(count))
	fullUrl := network.GeocodingEndpointApi + "search?" + params.Encode()

	if err := network.GetJSON(fullUrl, &geoData); err != nil {
		return nil, err
	}
	return geoData.Results, nil
}
