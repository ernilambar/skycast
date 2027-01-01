# skycast

A terminal weather app.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/skycast?label=release&color=blue)](https://github.com/ernilambar/skycast/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/ernilambar/skycast/ci.yml?branch=main&label=CI)](https://github.com/ernilambar/skycast/actions/workflows/ci.yml)
[![Supported platforms](https://img.shields.io/badge/platform-macOS-blue?logo=apple)](docs/install.md)
[![License](https://img.shields.io/github/license/ernilambar/skycast?label=license&color=blue)](LICENSE)

[Install](#install) · [Usage](#usage) · [Examples](#examples)

## Install

### Homebrew

```bash
brew install ernilambar/tap/skycast
```

Prebuilt binaries or from source: see [docs/install.md](docs/install.md).

## Usage

```bash
skycast [city] [flags]
```

| Option               | Description                                                          |
| -------------------- | -------------------------------------------------------------------- |
| `[city]`             | City name to fetch weather for (defaults to IP location)             |
| `-f, --forecast`     | Show 5-day forecast                                                  |
| `-u, --units <type>` | Temperature units: `metric` (C) or `imperial` (F). Default: `metric` |
| `-p, --plain`        | Output simple plain text without colors or icons                     |
| `-h, --help`         | Show help for skycast                                                |
| `-v, --version`      | Print version information                                            |

### Examples

```bash
skycast
skycast Tokyo
skycast "New York" --forecast --units imperial
skycast London --plain
```

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for local development, checks, and guidelines.

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
