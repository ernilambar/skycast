# skycast

A terminal weather app.

## Install

### Homebrew (recommended)

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install skycast
```

Upgrade later with:

```bash
brew upgrade skycast
```

### Prebuilt binary

Download the binary for your Mac from the [latest release](https://github.com/ernilambar/skycast/releases/latest):

```bash
curl -L -o skycast https://github.com/ernilambar/skycast/releases/latest/download/skycast-darwin-arm64 # Apple Silicon
# or: skycast-darwin-amd64 for Intel Macs
xattr -d com.apple.quarantine skycast 2>/dev/null || true
chmod +x skycast
sudo mv skycast /usr/local/bin/
```

### From source

Requires Go 1.22+.

```bash
git clone https://github.com/ernilambar/skycast.git
cd skycast
go build -o skycast .
sudo mv skycast /usr/local/bin/
```

## Usage

```bash
skycast [city] [options]
```

| Option | Description |
| --- | --- |
| `[city]` | City name to fetch weather for (defaults to IP location) |
| `-f, --forecast` | Show 5-day forecast |
| `-u, --units <type>` | Temperature units: `metric` (C) or `imperial` (F). Default: `metric` |
| `-p, --plain` | Output simple plain text without colors or icons |

### Examples

```bash
skycast
skycast Tokyo
skycast "New York" --forecast --units imperial
skycast London --plain
```

## Development

```bash
go build ./...    # compile all packages
go test ./...     # run tests
go vet ./...      # static analysis
gofmt -l .        # check formatting
```

### Manual Testing

```bash
go run . Tokyo --forecast
go run . "New York" --units imperial --plain
go run .
```

## License

[MIT](LICENSE) © [Nilambar Sharma](https://www.nilambar.net)
