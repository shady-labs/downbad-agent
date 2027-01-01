#!/usr/bin/env bash
# Build reproducible community probe binaries and SHA256SUMS from the repo root.
set -euo pipefail
out=${1:-dist-probe}
case ${2:-windows} in
  windows) targets=(windows-amd64) ;;
  linux) targets=(linux-amd64 linux-arm64) ;;
  macos) targets=(darwin-amd64 darwin-arm64) ;;
  all) targets=(windows-amd64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64) ;;
  *) echo 'usage: build-probe.sh OUTPUT [windows|linux|macos|all]' >&2; exit 1 ;;
esac
pin=$(cat cmd/pninefive-probe/coordinator.pub)
[[ $pin =~ ^[a-zA-Z0-9_-]{43}$ ]]
releasePin=$(go run ./cmd/probe-release -public)
[[ $releasePin =~ ^[a-zA-Z0-9+/]{43}=$ ]]
mkdir -p "$out"
assets=()
for target in "${targets[@]}"; do
  asset=pninefive-probe-$target
  [[ $target != windows-* ]] || asset=$asset.exe
  assets+=("$asset")
  GOOS=${target%-*} GOARCH=${target#*-} CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags="-s -w -buildid= -X main.coordinatorKey=$pin -X main.probeReleaseKey=$releasePin" -o "$out/$asset" ./cmd/pninefive-probe
done
cd "$out"
if command -v sha256sum >/dev/null; then
  sha256sum "${assets[@]}" > SHA256SUMS
  sha256sum -c SHA256SUMS
else
  shasum -a 256 "${assets[@]}" > SHA256SUMS
  shasum -a 256 -c SHA256SUMS
fi
