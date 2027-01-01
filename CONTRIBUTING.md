# Contributing

Thanks for helping improve skycast. Bug reports, feature ideas, and pull requests are welcome.

## Setup

Requires Go 1.26+. The toolchain pinned in `go.mod` (1.26.1) is downloaded automatically if missing.

```bash
git clone https://github.com/ernilambar/skycast.git
cd skycast
scripts/dev.sh build
```

## Running locally

```bash
scripts/dev.sh run Tokyo --forecast
scripts/dev.sh run "New York" --units imperial --plain
scripts/dev.sh run
```

Run `scripts/dev.sh` with no arguments to list all commands. `scripts/dev.sh build` writes the `./skycast` binary in the repo root.

## Before opening a pull request

All of these must pass:

```bash
scripts/dev.sh check        # gofmt, go vet, go build, go test -race -cover
```

CI runs the same checks plus a darwin cross-compile. Keep changes focused — one concern per PR.

## Project layout

| Path               | Responsibility                                           |
| ------------------ | -------------------------------------------------------- |
| `main.go`          | Orchestration: resolve location → fetch weather → render |
| `internal/weather` | HTTP calls and plain structs; no formatting              |
| `internal/render`  | All presentation: ANSI colors, icons, layout             |

## Guidelines

- Keep `internal/weather` free of presentation logic and `internal/render` free of network calls.
- Return sentinel errors from `internal/weather` (`ErrGeocodingService`, `ErrWeatherService`, …) and match them with `errors.Is`. User-facing messages must not leak internals.
- Add tests for behavior changes. Use the existing `stubTransport` helpers (`withMockResponse`, `withMockError`, `withMockResponsesByHost`); never make real network calls.
- Tests use the Go standard library only — no new test dependencies.
- Add an entry to `CHANGELOG.md` under a new version heading for user-visible changes.
