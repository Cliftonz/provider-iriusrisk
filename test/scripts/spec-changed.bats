#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
#
# SPDX-License-Identifier: Apache-2.0

setup() {
  ROOT=$(cd "$BATS_TEST_DIRNAME/../.." && pwd)
  cd "$BATS_TEST_TMPDIR"
}

spec() {
  printf "openapi: 3.0.3\ninfo:\n  title: IriusRisk API v2\n  version: '%s'\npaths: {%s}\n" "$1" "$2"
}

@test "reports unchanged when the fresh spec matches the pinned one" {
  spec 2.7.0 > pinned.yaml
  spec 2.7.0 > fresh.yaml
  run "$ROOT/hack/spec-changed.sh" pinned.yaml fresh.yaml
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=false\nold_version=2.7.0\nnew_version=2.7.0')" ]
}

@test "reports changed when the content differs under the same version" {
  spec 2.7.0 > pinned.yaml
  spec 2.7.0 '/api/v2/users: {}' > fresh.yaml
  run "$ROOT/hack/spec-changed.sh" pinned.yaml fresh.yaml
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=true\nold_version=2.7.0\nnew_version=2.7.0')" ]
}

@test "reports changed with both versions when the version moves" {
  spec 2.7.0 > pinned.yaml
  spec 2.8.0 > fresh.yaml
  run "$ROOT/hack/spec-changed.sh" pinned.yaml fresh.yaml
  [ "$status" -eq 0 ]
  [ "$output" = "$(printf 'changed=true\nold_version=2.7.0\nnew_version=2.8.0')" ]
}

@test "fails without reporting when an input is missing" {
  spec 2.7.0 > pinned.yaml
  run "$ROOT/hack/spec-changed.sh" pinned.yaml missing.yaml
  [ "$status" -ne 0 ]
  [[ "$output" != *changed=* ]]
}

@test "fails when a version cannot be read" {
  spec 2.7.0 > pinned.yaml
  printf 'info: [\n' > fresh.yaml
  run "$ROOT/hack/spec-changed.sh" pinned.yaml fresh.yaml
  [ "$status" -ne 0 ]
}
