#!/usr/bin/env bash
set -euo pipefail
script="$PWD/scripts/release-plan.sh"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
cd "$dir"
git init -q
# Only these throwaway commits should ignore a contributor’s signing defaults.
git -c user.name=CI -c user.email=ci@example.invalid commit --no-gpg-sign --allow-empty -qm initial
export BEFORE=HEAD
check() {
  local result
  result=$(GITHUB_EVENT_NAME="$1" DRY_RUN="$2" bash "$script")
  [[ "$result" == "$(printf 'version=%s\npublish=%s' "$(cat VERSION)" "$3")" ]]
}
echo v1.1.9 > VERSION
check push false false
git add VERSION
git -c user.name=CI -c user.email=ci@example.invalid commit --no-gpg-sign -qm baseline
check push false false
echo v1.1.10 > VERSION
check pull_request false false
check push false true
check workflow_dispatch true false
check workflow_dispatch false true
for invalid in v1.1.8 v01.2.3 v2.0 v1.2.3-rc.1; do
  echo "$invalid" > VERSION
  if GITHUB_EVENT_NAME=push bash "$script" >/dev/null 2>&1; then exit 1; fi
done
