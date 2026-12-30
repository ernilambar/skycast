package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// requestTimeout bounds each request, including reading the response body.
const requestTimeout = 10 * time.Second

var httpClient = &http.Client{Timeout: requestTimeout}

// Sentinel errors returned by the weather package. Callers can match them
// with errors.Is while the wrapped message stays user-friendly.
var (
	ErrGeocodingService  = errors.New("unable to reach the geocoding service")
	ErrIPLocationService = errors.New("unable to reach the IP location service")
	ErrWeatherService    = errors.New("unable to reach the weather service")
	ErrCityNotFound      = errors.New("city not found")
	ErrIPDetection       = errors.New("unable to detect location from IP address")
)

// Location is a resolved place with coordinates.
type Location struct {
	City      string
	Country   string
	Latitude  float64
	Longitude float64
}

// CurrentWeather holds the current conditions for a location.
type CurrentWeather struct {
	Temperature   float64
	FeelsLike     float64
	Humidity      float64
	Wind          float64
	Precipitation float64
	Code          int
	CloudCover    float64
	Time          string
	Sunrise       string
	Sunset        string
}

// DailyForecast holds one day of a multi-day forecast.
type DailyForecast struct {
	Date                     string
	Code                     int
	TempMax                  float64
	TempMin                  float64
	PrecipitationProbability float64
}

// Weather bundles current conditions with an optional daily forecast.
type Weather struct {
	Current CurrentWeather
	Daily   []DailyForecast
}

// GeocodeCity resolves a city name to coordinates.
func GeocodeCity(city string) (Location, error) {
	u := "https://geocoding-api.open-meteo.com/v1/search?" + url.Values{
		"name":  {city},
		"count": {"1"},
	}.Encode()

	res, err := httpClient.Get(u)
	if err != nil {
		return Location{}, ErrGeocodingService
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Location{}, ErrGeocodingService
	}

	var data struct {
		Results []struct {
			Name      string  `json:"name"`
			Country   string  `json:"country"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"results"`
	}

	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return Location{}, ErrGeocodingService
	}

	if len(data.Results) == 0 {
		return Location{}, fmt.Errorf("%w: %q", ErrCityNotFound, city)
	}

	result := data.Results[0]

	return Location{
		City:      result.Name,
		Country:   result.Country,
		Latitude:  result.Latitude,
		Longitude: result.Longitude,
	}, nil
}

// LocateByIP resolves the caller's location from their IP address, trying
// each provider in turn until one succeeds.
func LocateByIP() (Location, error) {
	providers := []func() (Location, error){locateByIPWhoIs, locateByGeoJS}

	var err error
	for _, provider := range providers {
		var location Location

		location, err = provider()
		if err == nil {
			return location, nil
		}
	}

	return Location{}, err
}

func locateByIPWhoIs() (Location, error) {
	res, err := httpClient.Get("https://ipwho.is/")
	if err != nil {
		return Location{}, ErrIPLocationService
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Location{}, ErrIPLocationService
	}

	var data struct {
		City      string  `json:"city"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Success   bool    `json:"success"`
	}

	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return Location{}, ErrIPLocationService
	}

	if !data.Success || data.Latitude == 0 {
		return Location{}, ErrIPDetection
	}

	return Location{
		City:      data.City,
		Country:   data.Country,
		Latitude:  data.Latitude,
		Longitude: data.Longitude,
	}, nil
}

func locateByGeoJS() (Location, error) {
	res, err := httpClient.Get("https://get.geojs.io/v1/ip/geo.json")
	if err != nil {
		return Location{}, ErrIPLocationService
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Location{}, ErrIPLocationService
	}

	// GeoJS returns coordinates as strings.
	var data struct {
		City      string `json:"city"`
		Country   string `json:"country"`
		Latitude  string `json:"latitude"`
		Longitude string `json:"longitude"`
	}

	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return Location{}, ErrIPLocationService
	}

	latitude, latErr := strconv.ParseFloat(data.Latitude, 64)
	longitude, lonErr := strconv.ParseFloat(data.Longitude, 64)
	// Without a city, the coordinates are only the center of the country.
	if latErr != nil || lonErr != nil || data.City == "" {
		return Location{}, ErrIPDetection
	}

	return Location{
		City:      data.City,
		Country:   data.Country,
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}

// FetchWeather fetches current conditions, and optionally a 5-day forecast, for a location.
func FetchWeather(latitude, longitude float64, units string, forecast bool) (Weather, error) {
	temperatureUnit := "celsius"
	windSpeedUnit := "kmh"

	if units == "imperial" {
		temperatureUnit = "fahrenheit"
		windSpeedUnit = "mph"
	}

	params := url.Values{
		"latitude":         {fmt.Sprintf("%g", latitude)},
		"longitude":        {fmt.Sprintf("%g", longitude)},
		"current":          {"temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,wind_speed_10m,cloud_cover,precipitation"},
		"temperature_unit": {temperatureUnit},
		"wind_speed_unit":  {windSpeedUnit},
		"timezone":         {"auto"},
	}
	if units == "imperial" {
		params.Set("precipitation_unit", "inch")
	}

	dailyFields := "sunrise,sunset"
	forecastDays := "1"

	if forecast {
		dailyFields = "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,sunrise,sunset"
		forecastDays = "5"
	}

	params.Set("daily", dailyFields)
	params.Set("forecast_days", forecastDays)

	res, err := httpClient.Get("https://api.open-meteo.com/v1/forecast?" + params.Encode())
	if err != nil {
		return Weather{}, ErrWeatherService
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Weather{}, ErrWeatherService
	}

	var data struct {
		Current struct {
			Time                string  `json:"time"`
			Temperature2m       float64 `json:"temperature_2m"`
			RelativeHumidity2m  float64 `json:"relative_humidity_2m"`
			ApparentTemperature float64 `json:"apparent_temperature"`
			WeatherCode         int     `json:"weather_code"`
			WindSpeed10m        float64 `json:"wind_speed_10m"`
			CloudCover          float64 `json:"cloud_cover"`
			Precipitation       float64 `json:"precipitation"`
		} `json:"current"`
		Daily struct {
			Time                        []string  `json:"time"`
			WeatherCode                 []int     `json:"weather_code"`
			Temperature2mMax            []float64 `json:"temperature_2m_max"`
			Temperature2mMin            []float64 `json:"temperature_2m_min"`
			PrecipitationProbabilityMax []float64 `json:"precipitation_probability_max"`
			Sunrise                     []string  `json:"sunrise"`
			Sunset                      []string  `json:"sunset"`
		} `json:"daily"`
	}

	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return Weather{}, ErrWeatherService
	}

	result := Weather{
		Current: CurrentWeather{
			Temperature:   data.Current.Temperature2m,
			FeelsLike:     data.Current.ApparentTemperature,
			Humidity:      data.Current.RelativeHumidity2m,
			Wind:          data.Current.WindSpeed10m,
			Precipitation: data.Current.Precipitation,
			Code:          data.Current.WeatherCode,
			CloudCover:    data.Current.CloudCover,
			Time:          data.Current.Time,
		},
	}

	if len(data.Daily.Sunrise) > 0 {
		result.Current.Sunrise = data.Daily.Sunrise[0]
	}
	if len(data.Daily.Sunset) > 0 {
		result.Current.Sunset = data.Daily.Sunset[0]
	}

	if forecast && len(data.Daily.Time) > 0 {
		days := len(data.Daily.Time)
		if len(data.Daily.WeatherCode) < days ||
			len(data.Daily.Temperature2mMax) < days ||
			len(data.Daily.Temperature2mMin) < days {
			return Weather{}, ErrWeatherService
		}

		result.Daily = make([]DailyForecast, days)
		for i, date := range data.Daily.Time {
			var precipitation float64
			if i < len(data.Daily.PrecipitationProbabilityMax) {
				precipitation = data.Daily.PrecipitationProbabilityMax[i]
			}

			result.Daily[i] = DailyForecast{
				Date:                     date,
				Code:                     data.Daily.WeatherCode[i],
				TempMax:                  data.Daily.Temperature2mMax[i],
				TempMin:                  data.Daily.Temperature2mMin[i],
				PrecipitationProbability: precipitation,
			}
		}
	}

	return result, nil
}
