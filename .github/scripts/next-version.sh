#!/usr/bin/env bash
# Prints the next version tag for HEAD, or nothing if no release is needed.
#
# Patch release by default. Minor release if the required Go version in go.mod
# changed or a commit message contains the line "Release: minor".
# Major releases need a new module path (/v2) and are therefore manual.
set -euo pipefail

latest=$(git tag --list 'v*' --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sed -n 1p || true)
if [[ -z "$latest" ]]; then
  echo "No version tag found" >&2
  exit 1
fi

# HEAD is already released, or older than the latest release (re-run job).
if git merge-base --is-ancestor HEAD "$latest"; then
  echo "HEAD is already contained in $latest" >&2
  exit 0
fi

# Only files that affect users of the Go module lead to a release.
if git diff --quiet "$latest" HEAD -- '*.go' go.mod go.sum ':(exclude)*_test.go'; then
  echo "No relevant changes since $latest" >&2
  exit 0
fi

go_version() { git show "$1:go.mod" | awk '$1 == "go" { print $2; exit }'; }

IFS=. read -r major minor patch <<<"${latest#v}"
messages=$(git log --format=%B "$latest..HEAD")
if [[ "$(go_version "$latest")" != "$(go_version HEAD)" ]] ||
  grep -qE '^Release: minor[[:space:]]*$' <<<"$messages"; then
  echo "v$major.$((minor + 1)).0"
else
  echo "v$major.$minor.$((patch + 1))"
fi
