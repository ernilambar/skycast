# skycast

A terminal weather app.

[![Latest release](https://img.shields.io/github/v/release/ernilambar/skycast?style=flat&logo=github&label=release&color=007ec6)](https://github.com/ernilambar/skycast/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/ernilambar/skycast/ci.yml?branch=main&style=flat&logo=github&label=CI)](https://github.com/ernilambar/skycast/actions/workflows/ci.yml)
[![macOS Apple Silicon and Intel](https://img.shields.io/badge/macOS-Apple%20Silicon%20%7C%20Intel-007ec6?style=flat&logo=apple)](#install)
[![License](https://img.shields.io/github/license/ernilambar/skycast?style=flat&label=License&color=007ec6)](LICENSE)

[Install](#install) · [Usage](#usage) · [Examples](#examples)

## Install

### Homebrew

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install skycast
```

Prebuilt binaries or from source: see [docs/install.md](docs/install.md).

## Usage

```bash
skycast [city] [flags]
```

| Option | Description |
| --- | --- |
| `[city]` | City name to fetch weather for (defaults to IP location) |
| `-f, --forecast` | Show 5-day forecast |
| `-u, --units <type>` | Temperature units: `metric` (C) or `imperial` (F). Default: `metric` |
| `-p, --plain` | Output simple plain text without colors or icons |
| `-h, --help` | Show help for skycast |
| `-v, --version` | Print version information |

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
