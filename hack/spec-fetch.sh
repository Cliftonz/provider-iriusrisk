#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
#
# SPDX-License-Identifier: Apache-2.0

# usage: spec-fetch.sh OUT
set -euo pipefail

api=https://api.github.com/repos/iriusrisk/iriusrisk-api/contents/docs/v2
raw=https://raw.githubusercontent.com/iriusrisk/iriusrisk-api/main/docs/v2

tmp=$(mktemp "$1.XXXXXX")
trap 'rm -f "$tmp"' EXIT
versions=$(curl -fsSL "$api" | jq -r '.[] | select(.type == "dir") | .name | select(test("^[0-9]+[.][0-9]+[.][0-9]+$"))' | sort -rV)
for version in $versions; do
  shipped=$(curl -fsSL "$api/$version" | jq 'any(.[]; .name == "iriusrisk-api.yaml")')
  if [ "$shipped" = true ]; then
    echo "$version" >&2
    curl -fsSL "$raw/$version/iriusrisk-api.yaml" > "$tmp"
    mv "$tmp" "$1"
    exit 0
  fi
done
echo "no docs/v2 version ships iriusrisk-api.yaml" >&2
exit 1
