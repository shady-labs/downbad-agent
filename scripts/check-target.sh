#!/bin/sh
# Optional preflight from a trusted checkout. Inspect local state only.
set -eu
stop() { printf '%s\n' "$2" >&2; exit "$1"; }
existing() { stop 3 'Existing agent or installation files. Check Infrastructure and the last report before continuing.'; }
[ "$#" = 1 ] && [ -n "$1" ] || stop 2 'Supply the expected hostname from a trusted source.'
host=$(uname -n) || stop 2 'Cannot verify hostname.'
[ "$host" = "$1" ] || stop 2 'Target mismatch. Stop and verify the session.'
short=${host%%.*}
case "$short" in ''|[!a-zA-Z0-9]*|*[!a-zA-Z0-9_-]*) stop 4 'Use manual enrollment for this hostname.' ;; esac
[ "${#short}" -le 64 ] || stop 4 'Use manual enrollment for this hostname.'
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) stop 4 'Unsupported machine architecture.' ;;
esac
[ -n "${HOME:-}" ] && [ -d "$HOME" ] && [ -x "$HOME" ] || stop 4 'Check the signed-in account.'
case "$(uname -s)" in
  Darwin)
    platform=macOS
    [ "$(id -u)" != 0 ] || stop 4 'Use the signed-in Mac account without sudo.'
    [ ! -e "$HOME/Library/Application Support/DownBadAgent" ] || existing
    [ ! -e "$HOME/Library/LaunchAgents/dev.shadylabs.downbad.plist" ] || existing
    launchctl print "gui/$(id -u)" >/dev/null 2>&1 || stop 4 'A signed-in Mac desktop is required.'
    if launchctl print "gui/$(id -u)/dev.shadylabs.downbad" >/dev/null 2>&1; then existing; fi
    ;;
  Linux)
    platform=Linux
    [ ! -e /opt/downbad-agent ] && [ ! -e /etc/systemd/system/downbad-agent.service ] || existing
    for path in "$HOME/.overline/services/checks" "$HOME/.overline/services/docker" "$HOME/.overline/updates"; do
      [ ! -e "$path" ] && [ ! -L "$path" ] || existing
    done
    command -v curl >/dev/null 2>&1 || stop 4 'Linux requires curl.'
    # Reject overrides before consulting the daemon. Do not print context URLs or configuration.
    [ -z "${DOCKER_HOST:-}" ] || stop 4 'Verify local Docker access without endpoint overrides.'
    socket=$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null) || stop 4 'Check Docker access.'
    case "$socket" in unix:///*) ;; *) stop 4 'Use a local Docker context on the intended host.' ;; esac
    found=$(docker container ls --all --filter 'name=^/overline-agent$' --format '{{.Names}}' 2>/dev/null) || stop 4 'Check access to local Docker.'
    [ -z "$found" ] || existing
    ;;
  *) stop 4 'Unsupported operating system.' ;;
esac
printf 'Hostname matched. %s %s. No standard agent detected. Check the workspace before installing.\n' "$platform" "$arch"
