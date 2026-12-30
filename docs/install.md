# Install

## Homebrew

```bash
brew tap ernilambar/tap
brew trust ernilambar/tap
brew install skycast
```

Upgrade later with:

```bash
brew upgrade skycast
```

## Prebuilt binary

Download the binary for your Mac from the [latest release](https://github.com/ernilambar/skycast/releases/latest):

```bash
curl -L -o skycast https://github.com/ernilambar/skycast/releases/latest/download/skycast-darwin-arm64 # Apple Silicon
# or: skycast-darwin-amd64 for Intel Macs
xattr -d com.apple.quarantine skycast 2>/dev/null || true
chmod +x skycast
sudo mv skycast /usr/local/bin/
```

## From source

Requires Go 1.26+.

```bash
git clone https://github.com/ernilambar/skycast.git
cd skycast
go build -o skycast .
sudo mv skycast /usr/local/bin/
```
