#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
#
# SPDX-License-Identifier: Apache-2.0

set -euo pipefail

cd "$(dirname "$0")"
set -a
# shellcheck source=images.env
. images.env
set +a

CLUSTER="${E2E_CLUSTER:-iriusrisk-e2e}"

mkdir -p .out
if ! kind get clusters | grep -qx "$CLUSTER"; then
  kind create cluster --name "$CLUSTER" --image "$KIND_NODE_IMAGE" --config kind.yaml
fi

if [ "${E2E_TARGET:-kind}" = live ]; then
  set -- "$IRIUSRISK_BASE_URL" "$IRIUSRISK_API_TOKEN"
else
  set -- https://iriusrisk.invalid e2e
fi
jq -n --arg baseUrl "$1" --arg apiToken "$2" '{$baseUrl, $apiToken}' > .out/credentials.json
echo "wrote $(pwd)/.out/credentials.json"
