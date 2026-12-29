#!/bin/sh
# Served by /install.sh with the build inputs embedded. Run the dashboard command.
# Verify the host helper independently of the running container. The private
# scratch directory and the release key come from this signed installer.
setup_host_updates() (
  unset OVERLINE_CODE OVERLINE_TOKEN OVERLINE_CHECKS token
  tag='@AGENT_VERSION@'
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) exit 1 ;;
  esac
  binary="downbad-agent-linux-$arch"
  cd "$scratch" || exit 1
  for asset in SHA256SUMS SHA256SUMS.sig "$binary"; do
    curl -qfsSL --proto '=https' --proto-redir '=https' --max-time 90 --max-filesize 67108864 \
      "https://github.com/shady-labs/downbad-agent/releases/download/$tag/$asset" -o "$asset" || exit 1
  done
  cat >public.pem <<'DOWNBAD_PUBLIC'
-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEANGtk7y4nPrziWr48Qk5ur/PPiY+gLv2p1xixeSMsLLs=
-----END PUBLIC KEY-----
DOWNBAD_PUBLIC
  base64 -d <SHA256SUMS.sig >signature || exit 1
  printf 'downbad-agent\n%s\n' "$tag" >message || exit 1
  cat SHA256SUMS >>message || exit 1
  openssl pkeyutl -verify -pubin -inkey public.pem -rawin -in message -sigfile signature >/dev/null || exit 1
  expected=$(awk -v file="$binary" '$2==file {print $1}' SHA256SUMS) || exit 1
  [ "$expected" = "$(sha256sum "$binary" | cut -d ' ' -f1)" ] && [ "${#expected}" = 64 ] || exit 1
  chmod 700 "$binary" || exit 1
  "./$binary" updates setup
)

install_overline() {
  set -eu
  umask 077
  : "${OVERLINE_URL:?Copy the command from Infrastructure}" "${OVERLINE_CODE:?Missing install code}"
  case "$OVERLINE_URL" in
    https://*|http://localhost:*|http://127.0.0.1:*|http://\[::1\]:*) ;;
    *) echo 'Open pninefive over HTTPS to install the agent.' >&2; exit 1 ;;
  esac
  [ "$(uname -s)" = Linux ] || { echo 'Run this on your Linux server.' >&2; exit 1; }
  docker info >/dev/null || { echo 'Check Docker access and try again.' >&2; exit 1; }
  if docker container inspect overline-agent >/dev/null 2>&1; then
    echo 'An overline-agent container already exists. Check docker logs overline-agent.' >&2
    exit 1
  fi

  scratch=$(mktemp -d)
  trap 'rm -rf "$scratch"' EXIT
  build="$scratch/build"
  mkdir "$build"
  disk="$HOME/.overline-disk"
  mkdir -p "$disk"
  if [ -L "$disk" ] || [ -n "$(ls -A "$disk")" ]; then
    echo "$disk must be an empty directory." >&2
    exit 1
  fi
  config="$HOME/.overline/services"
  mkdir -p "$config"
  chmod 755 "$config"
  if [ -e "$config/interfaces" ] || [ -L "$config/interfaces" ]; then
    echo 'Review and move ~/.overline/services/interfaces before installing. Restore it only for the intended workspace.' >&2
    exit 1
  fi
  if [ -z "${OVERLINE_CHECKS:-}" ] && [ -s "$config/checks" ]; then
    echo 'Existing private checks found. Review and move ~/.overline/services/checks before installing.' >&2
    exit 1
  fi
  if [ "${OVERLINE_DOCKER:-0}" != 1 ] && [ -f "$config/docker" ]; then
    echo 'Existing Docker snapshot found. Remove the overline-docker cron job and snapshot or enable Docker monitoring.' >&2
    exit 1
  fi
  if [ -n "${OVERLINE_CHECKS:-}" ]; then
    printf '%s' "$OVERLINE_CHECKS" | base64 -d > "$scratch/checks"
    if [ -e "$config/checks" ] && ! cmp -s "$config/checks" "$scratch/checks"; then
      echo 'Existing checks differ. Back up ~/.overline/services/checks before replacing it.' >&2
      exit 1
    fi
    install -m 644 "$scratch/checks" "$config/checks"
  fi
  if [ "${OVERLINE_DOCKER:-0}" = 1 ]; then
    command -v crontab >/dev/null || { echo 'Install and enable cron for Docker monitoring.' >&2; exit 1; }
    cat > "$HOME/.overline/snapshot" <<'SNAPSHOT'
#!/bin/sh
set -eu
cd "$HOME/.overline/services"
tmp=$(mktemp ./snapshot.XXXXXX)
diagnostic=$(mktemp ./error.XXXXXX)
trap 'rm -f "$tmp" "$diagnostic"' EXIT
if ! docker ps -a --format '{{.Names}}\t{{.State}}\t{{.Status}}' > "$tmp" 2>"$diagnostic"; then
  issue=unavailable
  if grep -qi 'permission denied' "$diagnostic"; then issue=permission; fi
  printf '%s\n' "$issue" > "$tmp"
  chmod 644 "$tmp"
  mv "$tmp" docker.issue
  exit 1
fi
chmod 644 "$tmp"
mv "$tmp" docker
rm -f docker.issue
SNAPSHOT
    sh "$HOME/.overline/snapshot"
  fi
  # BUILD_INPUTS
  echo 'Building the pninefive agent…'
  image=$(docker build -q -t overline-agent:local "$build")
  token=$(printf 'Authorization: Bearer %s\n' "$OVERLINE_CODE" |
    curl -qfsS --max-time 30 -X POST -H @- "$OVERLINE_URL/v1/agent/claim") || {
      echo 'Claim not confirmed. Check Infrastructure and the local service. Only recover an expired unclaimed server after confirming its identity.' >&2
      exit 1
    }
  unset OVERLINE_CODE
  case "$token" in ova_*) ;; *) echo 'Invalid enrollment response.' >&2; exit 1 ;; esac
  [ "${#token}" -eq 47 ] || exit 1
  OVERLINE_TOKEN="$token" docker run -d --name overline-agent --restart unless-stopped \
    --network host --read-only --cap-drop ALL --env OVERLINE_URL --env OVERLINE_TOKEN \
    --mount "type=bind,src=$config,dst=/overline,readonly" \
    -e OVERLINE_DISK_PATH=/disk --mount "type=bind,src=$disk,dst=/disk,readonly" "$image" || {
      echo 'Claim succeeded but Docker did not start. Check the existing container and Infrastructure. Do not enroll again.' >&2
      exit 1
    }
  if [ "${OVERLINE_DOCKER:-0}" = 1 ]; then
    if ! LC_ALL=C crontab -l > "$scratch/cron" 2>"$scratch/error"; then
      grep -qi 'no crontab' "$scratch/error" || { cat "$scratch/error" >&2; exit 1; }
    fi
    if ! grep -q '# overline-docker$' "$scratch/cron"; then
      echo '* * * * * sh "$HOME/.overline/snapshot" # overline-docker' >> "$scratch/cron"
      crontab "$scratch/cron"
    fi
  fi
  if [ "${DOWNBAD_AUTO_UPDATE:-1}" != 0 ]; then
    if setup_host_updates; then
      echo 'Stable updates scheduled. Manage automatic updates in Infrastructure.'
    else
      echo 'Monitoring is installed. Use Enable updates in Infrastructure to finish scheduling updates.' >&2
    fi
  fi
  echo 'Agent started. Check Infrastructure for the first report or run docker logs overline-agent.'
}
install_overline
