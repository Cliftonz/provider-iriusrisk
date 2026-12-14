<!--
SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors

SPDX-License-Identifier: Apache-2.0
-->

# IriusRisk test harness

A kind cluster named `iriusrisk-e2e` that end to end tests run against. Crossplane and the provider are installed into it by `e2e.sh`. By default no IriusRisk instance is involved: the run proves the package installs with its runtime scaled to zero, that activating the BusinessUnit MRD through `mrap.yaml` scales the runtime up, and that the `ProviderConfig` reconciles. Live mode runs the examples against a real instance.

## Run

Requires Docker, kind, kubectl and jq; run under bash (WSL Ubuntu or Linux).

```sh
test/harness/up.sh     # create cluster if missing, write credentials
test/harness/e2e.sh    # install Crossplane and the locally built provider, check the ProviderConfig
E2E_PACKAGE=xpkg.upbound.io/cliftonz/provider-iriusrisk:v0.1.0 test/harness/e2e.sh   # same, with a published package
test/harness/down.sh   # delete the cluster
```

`up.sh` writes `test/harness/.out/credentials.json`, the ProviderConfig secret, with the keys `baseUrl` and `apiToken`. In kind mode they name an instance that does not exist.

## Live mode

```sh
E2E_TARGET=live IRIUSRISK_BASE_URL=https://my-instance.iriusrisk.com IRIUSRISK_API_TOKEN=... test/harness/up.sh
E2E_TARGET=live test/harness/e2e.sh
```

`e2e.sh` then runs uptest on every example under `examples/namespaced` that is not marked `upjet.upbound.io/manual-intervention`, instead of the `ProviderConfig` check. The `Live End to End Testing` workflow does the same when the repository secrets `IRIUSRISK_BASE_URL` and `IRIUSRISK_API_TOKEN` are both set, and skips with a notice otherwise.
