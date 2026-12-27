#!/usr/bin/env bash
set -euo pipefail
out=${1:-dist-probe}
pin=$(cat cmd/pninefive-probe/coordinator.pub)
[[ $pin =~ ^[a-zA-Z0-9_-]{43}$ ]]
releasePin=$(go run ./cmd/probe-release -public)
[[ $releasePin =~ ^[a-zA-Z0-9+/]{43}=$ ]]
mkdir -p "$out"
asset=pninefive-probe-windows-amd64.exe
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid= -X main.coordinatorKey=$pin -X main.probeReleaseKey=$releasePin" -o "$out/$asset" ./cmd/pninefive-probe
cd "$out"
if command -v sha256sum >/dev/null; then
  sha256sum "$asset" > SHA256SUMS
  sha256sum -c SHA256SUMS
else
  shasum -a 256 "$asset" > SHA256SUMS
  shasum -a 256 -c SHA256SUMS
fi
