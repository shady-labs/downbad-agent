#!/usr/bin/env bash
# Run on Linux. Only the trusted master workflow can use publication intent.
set -euo pipefail
version=$(cat VERSION)
number='(0|[1-9][0-9]*)'
pattern="^v$number\\.$number\\.$number$"
[[ $version =~ $pattern ]] || { echo "Expected stable vX.Y.Z in VERSION" >&2; exit 1; }
publish=false
case "$GITHUB_EVENT_NAME" in
  pull_request|push)
    # A missing VERSION in the base commit bootstraps the baseline without a release.
    git cat-file -e "$BEFORE^{commit}"
    if git cat-file -e "$BEFORE:VERSION" 2>/dev/null; then
      old=$(git show "$BEFORE:VERSION")
      if [[ "$old" != "$version" ]]; then
        [[ $old =~ $pattern && $(printf '%s\n' "$old" "$version" | sort -V | tail -1) == "$version" ]] ||
          { echo "VERSION must increase" >&2; exit 1; }
        if [[ $GITHUB_EVENT_NAME == push ]]; then publish=true; fi
      fi
    fi
    ;;
  workflow_dispatch)
    if [[ ${DRY_RUN:-true} == false ]]; then publish=true; fi
    ;;
  *) exit 1 ;;
esac
printf 'version=%s\npublish=%s\n' "$version" "$publish"
