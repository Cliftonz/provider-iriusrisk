<!--
SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors

SPDX-License-Identifier: Apache-2.0
-->

# Decisions

- No IriusRisk instance is available to the kind harness, so it deploys nothing besides Crossplane and the provider. `up.sh` only creates the cluster and writes credentials for an instance that does not exist, under the reserved `.invalid` domain.
- In kind mode `e2e.sh` deletes the chart's default activation policy and proves the safe-start runtime stays at zero replicas until `mrap.yaml` activates the BusinessUnit MRD, because the chart default would activate every MRD and hide scale-to-zero, and activation is a one-way latch so nothing scales back down.
- In kind mode `e2e.sh` applies the `ProviderConfig` and `ClusterProviderConfig` through `setup.sh` and waits for the `ProviderConfig` to carry the `in-use.crossplane.io` finalizer, which its reconciler adds without contacting IriusRisk. No example runs, since every managed resource needs an instance.
- Live mode (`E2E_TARGET=live`) takes an API token credential from `IRIUSRISK_*` variables and runs uptest once per example file. The live workflow runs only when both repository secrets exist.
- `E2E_PACKAGE` makes `e2e.sh` install a published package with `runtimeconfig.yaml` instead of building and deploying a local xpkg.
- The release check installs the published package and verifies the `ProviderConfig` reconciles.
- The kind node image is pinned by digest in `images.env`.
