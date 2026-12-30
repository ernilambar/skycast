package main

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/pflag"

	"github.com/ernilambar/skycast/internal/render"
	"github.com/ernilambar/skycast/internal/spinner"
	"github.com/ernilambar/skycast/internal/weather"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

// Package-level seams so tests can substitute the network calls, spinner and
// terminal detection.
// This mirrors the httpClient override pattern used in internal/weather.
var (
	geocodeCity  = weather.GeocodeCity
	locateByIP   = weather.LocateByIP
	fetchWeather = weather.FetchWeather
	newSpinner   = spinner.New
	isTerminal   = isCharDevice
)

const usageText = `A terminal weather app

Usage:
  skycast [city] [flags]

Flags:
`

func main() {
	if err := execute(os.Args[1:], os.Stdout, os.Stderr, version); err != nil {
		os.Exit(1)
	}
}

func execute(args []string, stdout, stderr io.Writer, version string) error {
	var (
		forecast bool
		units    string
		plain    bool
		showVer  bool
		showHelp bool
	)

	fs := pflag.NewFlagSet("skycast", pflag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVarP(&forecast, "forecast", "f", false, "Show 5-day forecast")
	fs.StringVarP(&units, "units", "u", "metric", "Temperature units: metric (C) or imperial (F)")
	fs.BoolVarP(&plain, "plain", "p", false, "Output simple plain text without colors or icons")
	fs.BoolVarP(&showVer, "version", "v", false, "Print version information")
	fs.BoolVarP(&showHelp, "help", "h", false, "Show help for skycast")
	fs.Usage = func() { printUsage(stderr, fs) }

	err := fs.Parse(args)

	if !supportsColor(stdout) {
		stdout = render.StripColor(stdout)
	}
	if plain || !supportsColor(stderr) {
		stderr = render.StripColor(stderr)
	}

	if err != nil {
		printError(stderr, err)
		return err
	}

	if showHelp {
		printUsage(stdout, fs)
		return nil
	}

	if showVer {
		fmt.Fprintln(stdout, version)
		return nil
	}

	if fs.NArg() > 1 {
		err := fmt.Errorf("accepts at most 1 arg(s), received %d", fs.NArg())
		printError(stderr, err)
		return err
	}

	if units != "metric" && units != "imperial" {
		err := fmt.Errorf(`invalid units "%s": must be "metric" or "imperial"`, units)
		printError(stderr, err)
		return err
	}

	if err := run(stdout, fs.Arg(0), forecast, units, plain); err != nil {
		printError(stderr, err)
		return err
	}

	return nil
}

func printUsage(w io.Writer, fs *pflag.FlagSet) {
	fmt.Fprint(w, usageText)
	fmt.Fprint(w, fs.FlagUsages())
}

func run(out io.Writer, city string, forecast bool, units string, plain bool) error {
	sp := newSpinner()
	if plain || !isTerminal(os.Stderr) {
		sp.SetOutput(io.Discard)
	}

	if city != "" {
		sp.Start(fmt.Sprintf("Looking up %s...", city))
	} else {
		sp.Start("Detecting your location...")
	}

	var location weather.Location
	var err error

	if city != "" {
		location, err = geocodeCity(city)
	} else {
		location, err = locateByIP()
	}

	if err != nil {
		sp.Stop()
		return err
	}

	sp.SetText("Fetching weather data...")

	w, err := fetchWeather(location.Latitude, location.Longitude, units, forecast)

	sp.Stop()

	if err != nil {
		return err
	}

	render.CurrentWeather(out, location, w.Current, units, plain)

	if forecast && w.Daily != nil {
		render.Forecast(out, w.Daily, units, plain)
	}

	return nil
}

func printError(w io.Writer, err error) {
	fmt.Fprintln(w, render.Red("Error: "+err.Error()))
}

// supportsColor reports whether w is a terminal and NO_COLOR is unset.
func supportsColor(w io.Writer) bool {
	return os.Getenv("NO_COLOR") == "" && isTerminal(w)
}

func isCharDevice(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}

	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
