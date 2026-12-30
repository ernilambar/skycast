package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/ernilambar/skycast/internal/spinner"
	"github.com/ernilambar/skycast/internal/weather"
)

// stubSpinner routes spinner output into a buffer and speeds up its refresh
// interval so tests are fast and quiet.
func stubSpinner(t *testing.T) *bytes.Buffer {
	t.Helper()

	buf := &bytes.Buffer{}
	original := newSpinner
	t.Cleanup(func() { newSpinner = original })

	newSpinner = func() *spinner.Spinner {
		sp := spinner.New()
		sp.SetOutput(buf)
		sp.SetInterval(time.Millisecond)
		return sp
	}

	return buf
}

// preserveWeatherSeams snapshots the weather function seams and restores them
// when the test finishes.
func preserveWeatherSeams(t *testing.T) {
	t.Helper()

	geocode, locate, fetch := geocodeCity, locateByIP, fetchWeather
	t.Cleanup(func() {
		geocodeCity, locateByIP, fetchWeather = geocode, locate, fetch
	})
}

func TestExecuteRejectsInvalidUnits(t *testing.T) {
	var out, errOut bytes.Buffer

	err := execute([]string{"--units", "kelvin", "Tokyo"}, &out, &errOut, "test")
	if err == nil {
		t.Fatal("execute() error = nil, want an invalid units error")
	}
	if !strings.Contains(err.Error(), "invalid units") {
		t.Errorf("execute() error = %v, want it to mention \"invalid units\"", err)
	}
	if !strings.Contains(errOut.String(), "invalid units") {
		t.Errorf("stderr = %q, want it to report the invalid units error", errOut.String())
	}
}

func TestExecuteRejectsTooManyArgs(t *testing.T) {
	var out, errOut bytes.Buffer

	if err := execute([]string{"Tokyo", "Paris"}, &out, &errOut, "test"); err == nil {
		t.Error("execute() error = nil, want an error for too many arguments")
	}
}

func TestExecuteRejectsUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer

	err := execute([]string{"--bogus"}, &out, &errOut, "test")
	if err == nil {
		t.Fatal("execute() error = nil, want an unknown flag error")
	}
	if !strings.Contains(errOut.String(), "unknown flag") {
		t.Errorf("stderr = %q, want it to report the unknown flag", errOut.String())
	}
}

func TestExecutePrintsHelpToStdout(t *testing.T) {
	var out, errOut bytes.Buffer

	if err := execute([]string{"--help"}, &out, &errOut, "test"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "Usage:") || !strings.Contains(got, "-h, --help") {
		t.Errorf("stdout = %q, want it to contain usage and the help flag", got)
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr = %q, want no output on --help", errOut.String())
	}
}

func TestExecutePrintsVersion(t *testing.T) {
	var out, errOut bytes.Buffer

	if err := execute([]string{"--version"}, &out, &errOut, "1.2.3"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if !strings.Contains(out.String(), "1.2.3") {
		t.Errorf("output = %q, want it to contain the version", out.String())
	}
}

func TestPrintErrorWritesRedMessage(t *testing.T) {
	var buf bytes.Buffer

	printError(&buf, errors.New("boom"))

	got := buf.String()
	if !strings.Contains(got, "Error: boom") {
		t.Errorf("printError() = %q, want it to contain the message", got)
	}
	if !strings.Contains(got, "\x1b[31m") {
		t.Errorf("printError() = %q, want it to color the message red", got)
	}
}

func TestRunRendersWeatherForCity(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(city string) (weather.Location, error) {
		if city != "Tokyo" {
			t.Errorf("GeocodeCity() city = %q, want %q", city, "Tokyo")
		}
		return weather.Location{City: "Tokyo", Country: "Japan", Latitude: 35.6, Longitude: 139.7}, nil
	}
	locateByIP = func() (weather.Location, error) {
		t.Error("LocateByIP() should not be called when a city is given")
		return weather.Location{}, nil
	}
	fetchWeather = func(latitude, longitude float64, units string, forecast bool) (weather.Weather, error) {
		if latitude != 35.6 || longitude != 139.7 {
			t.Errorf("FetchWeather() coordinates = (%v, %v), want (35.6, 139.7)", latitude, longitude)
		}
		if units != "metric" {
			t.Errorf("FetchWeather() units = %q, want %q", units, "metric")
		}
		if forecast {
			t.Error("FetchWeather() forecast = true, want false")
		}
		return weather.Weather{Current: sampleCurrentWeather()}, nil
	}

	var out bytes.Buffer
	if err := run(&out, "Tokyo", false, "metric", true); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Location: Tokyo, Japan") {
		t.Errorf("run() output = %q, want it to contain the location", got)
	}
}

func TestRunDetectsLocationWhenNoCityGiven(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		t.Error("GeocodeCity() should not be called when no city is given")
		return weather.Location{}, nil
	}
	locateByIP = func() (weather.Location, error) {
		return weather.Location{City: "Kathmandu", Country: "Nepal", Latitude: 27.7, Longitude: 85.3}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{Current: sampleCurrentWeather()}, nil
	}

	var out bytes.Buffer
	if err := run(&out, "", false, "metric", true); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "Location: Kathmandu, Nepal") {
		t.Errorf("run() output = %q, want it to contain the detected location", got)
	}
}

func TestRunRendersForecastWhenDailyIsAvailable(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		return weather.Location{City: "Tokyo", Country: "Japan"}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{
			Current: sampleCurrentWeather(),
			Daily:   []weather.DailyForecast{{Date: "2026-08-01", Code: 3, TempMax: 30, TempMin: 20}},
		}, nil
	}

	var out bytes.Buffer
	if err := run(&out, "Tokyo", true, "metric", true); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got := out.String(); !strings.Contains(got, "5-Day Forecast:") {
		t.Errorf("run() output = %q, want it to contain the forecast", got)
	}
}

func TestRunSkipsForecastWhenDailyIsNil(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		return weather.Location{City: "Tokyo", Country: "Japan"}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{Current: sampleCurrentWeather()}, nil
	}

	var out bytes.Buffer
	if err := run(&out, "Tokyo", true, "metric", true); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	if got := out.String(); strings.Contains(got, "5-Day Forecast") {
		t.Errorf("run() output = %q, want it to skip an empty forecast", got)
	}
}

func TestRunReturnsErrorWhenGeocodingFails(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		return weather.Location{}, weather.ErrCityNotFound
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		t.Error("FetchWeather() should not be called when geocoding fails")
		return weather.Weather{}, nil
	}

	var out bytes.Buffer
	err := run(&out, "Nowhereville", false, "metric", true)
	if !errors.Is(err, weather.ErrCityNotFound) {
		t.Errorf("run() error = %v, want %v", err, weather.ErrCityNotFound)
	}
}

func TestRunReturnsErrorWhenWeatherFetchFails(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		return weather.Location{City: "Tokyo", Country: "Japan"}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{}, weather.ErrWeatherService
	}

	var out bytes.Buffer
	err := run(&out, "Tokyo", false, "metric", true)
	if !errors.Is(err, weather.ErrWeatherService) {
		t.Errorf("run() error = %v, want %v", err, weather.ErrWeatherService)
	}
}

func TestExecuteRunsWithValidUnits(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	geocodeCity = func(string) (weather.Location, error) {
		return weather.Location{City: "Tokyo", Country: "Japan"}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{Current: sampleCurrentWeather()}, nil
	}

	var out bytes.Buffer

	if err := execute([]string{"--plain", "Tokyo"}, &out, &out, "test"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "Location: Tokyo, Japan") {
		t.Errorf("output = %q, want it to contain the rendered location", got)
	}
}

func TestExecuteDetectsLocationWithoutCity(t *testing.T) {
	stubSpinner(t)
	preserveWeatherSeams(t)

	locateByIP = func() (weather.Location, error) {
		return weather.Location{City: "Kathmandu", Country: "Nepal"}, nil
	}
	fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
		return weather.Weather{Current: sampleCurrentWeather()}, nil
	}

	var out bytes.Buffer

	if err := execute([]string{"--plain"}, &out, &out, "test"); err != nil {
		t.Fatalf("execute() error = %v", err)
	}
	if got := out.String(); !strings.Contains(got, "Location: Kathmandu, Nepal") {
		t.Errorf("output = %q, want it to contain the detected location", got)
	}
}

func sampleCurrentWeather() weather.CurrentWeather {
	return weather.CurrentWeather{
		Temperature: 21,
		FeelsLike:   23,
		Humidity:    60,
		Wind:        5,
		Code:        3,
		CloudCover:  40,
		Time:        "2026-08-01T14:30",
		Sunrise:     "2026-08-01T05:45",
		Sunset:      "2026-08-01T19:10",
	}
}

func TestExecuteEscapeCodes(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		terminal    bool
		noColor     string
		wantColor   bool
		wantSpinner bool
	}{
		{"terminal", nil, true, "", true, true},
		{"terminal with NO_COLOR", nil, true, "1", false, true},
		{"terminal with --plain", []string{"--plain"}, true, "", false, false},
		{"redirected", nil, false, "", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spinnerOut := stubSpinner(t)
			preserveWeatherSeams(t)
			t.Setenv("NO_COLOR", tt.noColor)

			original := isTerminal
			t.Cleanup(func() { isTerminal = original })
			isTerminal = func(io.Writer) bool { return tt.terminal }

			geocodeCity = func(city string) (weather.Location, error) {
				if city == "Nowhereville" {
					return weather.Location{}, weather.ErrCityNotFound
				}
				return weather.Location{City: city}, nil
			}
			fetchWeather = func(float64, float64, string, bool) (weather.Weather, error) {
				return weather.Weather{Current: sampleCurrentWeather()}, nil
			}

			var out, errOut bytes.Buffer
			if err := execute(append(tt.args, "Tokyo"), &out, &errOut, "test"); err != nil {
				t.Fatalf("execute() error = %v", err)
			}
			if err := execute(append(tt.args, "Nowhereville"), &out, &errOut, "test"); err == nil {
				t.Fatal("execute() error = nil, want city not found")
			}

			if got := strings.Contains(out.String(), "\x1b"); got != tt.wantColor {
				t.Errorf("stdout has escape codes = %v, want %v", got, tt.wantColor)
			}
			if got := strings.Contains(errOut.String(), "\x1b"); got != tt.wantColor {
				t.Errorf("stderr has escape codes = %v, want %v", got, tt.wantColor)
			}
			if got := spinnerOut.Len() > 0; got != tt.wantSpinner {
				t.Errorf("spinner shown = %v, want %v", got, tt.wantSpinner)
			}
		})
	}
}
