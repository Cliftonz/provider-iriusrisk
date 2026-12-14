#!/usr/bin/env bats
# SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
#
# SPDX-License-Identifier: Apache-2.0

load helpers
bats_require_minimum_version 1.5.0

API=https://api.github.com/repos/iriusrisk/iriusrisk-api/contents/docs/v2
RAW=https://raw.githubusercontent.com/iriusrisk/iriusrisk-api/main/docs/v2

setup() {
  setup_stubs
}

stub_curl() {
  stub curl "case \"\${*: -1}\" in
    $API) echo '[{\"name\":\"2.0.0-beta.20\",\"type\":\"dir\"},{\"name\":\"2.10.0-beta.1\",\"type\":\"dir\"},{\"name\":\"2.7.0\",\"type\":\"dir\"},{\"name\":\"2.9.0\",\"type\":\"dir\"},{\"name\":\"2.10.0\",\"type\":\"dir\"},{\"name\":\"latest\",\"type\":\"dir\"},{\"name\":\"2.11.0\",\"type\":\"file\"},{\"name\":\"README.md\",\"type\":\"file\"}]' ;;
    $API/2.10.0) echo '[{\"name\":\"index.html\"}]' ;;
    $API/2.9.0) echo '[{\"name\":\"index.html\"},{\"name\":\"iriusrisk-api.yaml\"}]' ;;
    $API/2.7.0) echo '[{\"name\":\"iriusrisk-api.yaml\"}]' ;;
    $RAW/2.9.0/iriusrisk-api.yaml) $1 ;;
    *) exit 22 ;;
  esac"
}

@test "writes the newest released version that ships the spec and names it on stderr" {
  stub_curl "printf 'openapi: 3.1.0\n'"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -eq 0 ]
  [ "$output" = 2.9.0 ]
  [ "$(cat "$BATS_TEST_TMPDIR/spec.yaml")" = "openapi: 3.1.0" ]
  run ! grep -q "beta\|latest\|$API/2.7.0\|$API/2.11.0" "$CALLS"
}

@test "fails when the docs/v2 listing fails" {
  stub curl "exit 22"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -eq 22 ]
  [ ! -e "$BATS_TEST_TMPDIR/spec.yaml" ]
}

@test "fails when a version folder listing is not an array instead of falling back to an older version" {
  stub curl "case \"\${*: -1}\" in
    $API) echo '[{\"name\":\"2.9.0\",\"type\":\"dir\"},{\"name\":\"2.7.0\",\"type\":\"dir\"}]' ;;
    $API/2.9.0) echo '{\"message\":\"API rate limit exceeded\"}' ;;
    $API/2.7.0) echo '[{\"name\":\"iriusrisk-api.yaml\"}]' ;;
    *) echo 'openapi: 3.1.0' ;;
  esac"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -ne 0 ]
  [ ! -e "$BATS_TEST_TMPDIR/spec.yaml" ]
}

@test "fails when the download fails, leaving the existing file untouched and no temp file" {
  printf 'openapi: 3.1.0\n' > "$BATS_TEST_TMPDIR/spec.yaml"
  stub_curl "printf partial; exit 22"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -eq 22 ]
  [ "$(cat "$BATS_TEST_TMPDIR/spec.yaml")" = "openapi: 3.1.0" ]
  [ -z "$(compgen -G "$BATS_TEST_TMPDIR/spec.yaml.*")" ]
}

@test "fails when listing a version folder fails instead of falling back to an older version" {
  stub curl "case \"\${*: -1}\" in
    $API) echo '[{\"name\":\"2.9.0\",\"type\":\"dir\"},{\"name\":\"2.7.0\",\"type\":\"dir\"}]' ;;
    *) exit 22 ;;
  esac"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -eq 22 ]
  run ! grep -q "$API/2.7.0" "$CALLS"
  [ ! -e "$BATS_TEST_TMPDIR/spec.yaml" ]
}

@test "fails when no released version ships the spec" {
  stub curl "case \"\${*: -1}\" in
    $API) echo '[{\"name\":\"2.8.0\",\"type\":\"dir\"}]' ;;
    $API/2.8.0) echo '[{\"name\":\"index.html\"}]' ;;
  esac"
  run "$ROOT/hack/spec-fetch.sh" "$BATS_TEST_TMPDIR/spec.yaml"
  [ "$status" -eq 1 ]
  [ "$output" = "no docs/v2 version ships iriusrisk-api.yaml" ]
  [ ! -e "$BATS_TEST_TMPDIR/spec.yaml" ]
}
