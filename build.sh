#!/bin/sh

set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT_DIR"

build() {
	output=$1
	os=$2
	arch=$3
	shift 3

	printf 'Building %s/%s -> %s\n' "$os" "$arch" "$output"
	env GOOS="$os" GOARCH="$arch" "$@" go build -o "$output" ./cmd/gonic
}

build gonic-linux-amd64 linux amd64
build gonic-linux-arm linux arm GOARM=7
build gonic-linux-arm64 linux arm64
build gonic-windows-amd64.exe windows amd64
build gonic-darwin-amd64 darwin amd64
build gonic-darwin-arm64 darwin arm64

printf 'Build complete.\n'
