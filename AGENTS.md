# skycast

Terminal weather CLI written in Go using pflag. Fetches weather data from Open-Meteo API with IP-based geolocation fallback.

## Setup

```bash
git clone https://github.com/ernilambar/skycast.git
cd skycast
scripts/dev.sh build
```

Requires Go 1.26+.

## Commands

`scripts/dev.sh` wraps the common local tasks (run with no arguments to list them):

```bash
scripts/dev.sh build        # build ./skycast with a git-derived version
scripts/dev.sh run [args]   # run locally (e.g., `scripts/dev.sh run Tokyo --forecast`)
scripts/dev.sh check        # gofmt, go vet, go build, go test -race -cover
scripts/dev.sh install      # go install to $(go env GOPATH)/bin
```

Underlying commands, for reference:

```bash
go build ./...              # compile all packages
go run . [city]             # run locally (e.g., `go run . Tokyo --forecast`)
go test ./...               # run tests
go test -race -cover ./...  # run tests with the race detector and coverage
go vet ./...                # static analysis
gofmt -l .                  # check formatting (must return no output)
npx prettier@3 --write "**/*.md"  # format Markdown after edits
```

## Conventions

- **Separation of concerns**: `internal/weather` handles HTTP calls and returns plain structs only — no formatting. `internal/render` handles all presentation (ANSI colors, icons, layout).
- **Data flow**: `main.go` orchestrates: resolve location → fetch weather → render. The `run()` function ties these stages together and takes an `io.Writer` so output is testable.
- **Error handling**: Network errors return user-friendly messages (e.g., "unable to reach the weather service") without exposing internal details. The `weather` package exposes sentinel errors (`ErrGeocodingService`, `ErrWeatherService`, `ErrIPDetection`, …) so callers and tests match them with `errors.Is`.
- **Testing**: HTTP clients are mocked via a `stubTransport` that records every request — tests never make real network calls and can assert on the outgoing URL, host and query params. Use the `withMockResponse()`, `withMockError()` and `withMockResponsesByHost()` helpers. `main` uses package-level function seams (`geocodeCity`, `locateByIP`, `fetchWeather`, `newSpinner`) that tests override. Render functions take an `io.Writer`; the spinner accepts a custom output and interval.
- **No external test dependencies**: Tests use only the standard library (`testing`, `net/http`).

## Changelog

`CHANGELOG.md` is managed with [`flatlog`](https://github.com/ernilambar/flatlog) — never hand-edit its structure.

```bash
npx @nilambar/flatlog@3.4.0 bullet "Added: summary of the user-visible change"
npx @nilambar/flatlog@3.4.0 validate
```

Validation must pass with no errors before a task is complete. Rules: title `# Changelog`, newest-first SemVer headers (`## X.Y.Z - YYYY-MM-DD`), an optional topmost `## X.X.X - YYYY-MM-DD` unreleased block, and flat bullets starting with `Added:`, `Changed:` or `Fixed:` in that order. Bullet text after the prefix must start with a capital letter.

## Quality Gate

Before declaring a task complete, run `scripts/dev.sh check` or verify all of these pass individually (exit code 0):

```bash
go build ./...
go test -race -cover ./...
go vet ./...
gofmt -l .
npx prettier@3 --check "**/*.md"
```
