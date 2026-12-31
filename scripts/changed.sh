#!/usr/bin/env bash
# Print which halves changed since the base commit, as api=true|false and app=true|false.
# An unknown base, or a change to CI itself, runs everything that exists.
set -euo pipefail

base="${1:-}"
if [ -z "$base" ] || ! git cat-file -e "$base^{commit}" 2>/dev/null; then
  files="ALL"
else
  files="$(git diff --name-only "$base"...HEAD)"
fi

half() { # name, marker file, path pattern
  local changed=false
  if [ -f "$2" ] && { [ "$files" = ALL ] || grep -qE "^($3|\.github/workflows/ci\.yml$|scripts/changed\.sh$)" <<<"$files"; }; then
    changed=true
  fi
  echo "$1=$changed"
}

half api api/go.mod "api/"
# The app is built against the API contract.
half app app/pubspec.yaml "app/|api/openapi\.json$"
