#!/usr/bin/env bash
# Local development helper. Run from anywhere: scripts/dev.sh <command> [args]
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

version="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
version="${version#v}"
ldflags="-X main.version=${version}"

usage() {
	cat <<EOF
Usage: scripts/dev.sh <command> [args]

Commands:
  build          Build ./skycast with version ${version}
  run [args]     Run from source (e.g. run Tokyo --forecast)
  check          gofmt, go vet, go build, go test (same as CI)
  install        Install to \$(go env GOPATH)/bin
  uninstall      Remove the go-installed binary, leaving any Homebrew copy
EOF
}

cmd="${1:-}"
[[ $# -gt 0 ]] && shift

case "$cmd" in
build)
	go build -trimpath -ldflags="$ldflags" -o skycast .
	./skycast --version
	;;
run)
	go run -ldflags="$ldflags" . "$@"
	;;
check)
	unformatted="$(gofmt -l .)"
	if [[ -n "$unformatted" ]]; then
		echo "Run gofmt on:"
		echo "$unformatted"
		exit 1
	fi
	go vet ./...
	go build ./...
	go test -race -cover ./...
	;;
install)
	go install -trimpath -ldflags="$ldflags" .
	;;
uninstall)
	bin="$(go env GOBIN)"
	[[ -n "$bin" ]] || bin="$(go env GOPATH)/bin"
	target="$bin/skycast"
	prefix="$(brew --prefix 2>/dev/null || true)"
	if [[ -L "$target" || ( -n "$prefix" && "$target" == "$prefix"/* ) ]]; then
		echo "refusing: $target is not a go-installed binary; use the owning package manager" >&2
		exit 1
	fi
	if [[ -e "$target" ]]; then
		rm -f "$target"
		echo "removed $target"
	else
		echo "not installed at $target"
	fi
	if other="$(command -v skycast)"; then
		echo "skycast now resolves to $other"
	fi
	;;
*)
	usage
	[[ -z "$cmd" || "$cmd" == "-h" || "$cmd" == "--help" ]] || exit 1
	;;
esac
