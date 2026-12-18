<!--
SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors

SPDX-License-Identifier: Apache-2.0
-->

# provider-iriusrisk

A native Crossplane v2 provider for the IriusRisk API v2. It manages IriusRisk objects such as business units, roles, users, projects and tenant settings as Kubernetes managed resources.

This release, v0.1.0, ships thirteen kinds. Its HTTP client is generated from IriusRisk API v2 spec 2.8.0.

- It requires Crossplane v2 (`>=v2.0.0`).
- Managed resources are namespaced only.
- The package declares the `SafeStart` capability, and resources support management policies.

## SafeStart and activation

With `SafeStart`, the provider's managed resource definitions (MRDs) install inactive. The provider runtime stays at zero replicas until at least one MRD is activated, and then scales up. Activation is one-way; an activated MRD stays active.

The Crossplane Helm chart ships a default activation policy that activates every MRD. If you removed it, or want only some kinds, activate them with a `ManagedResourceActivationPolicy`:

```yaml
apiVersion: apiextensions.crossplane.io/v1alpha1
kind: ManagedResourceActivationPolicy
metadata:
  name: iriusrisk
spec:
  activate:
    - businessunits.businessunit.iriusrisk.m.clifton.quest
```

MRD names follow `<plural>.<kind>.iriusrisk.m.clifton.quest`.

## Install

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-iriusrisk
spec:
  package: ghcr.io/cliftonz/provider-iriusrisk:v0.1.0
```

The release workflow also publishes the package to `xpkg.upbound.io/cliftonz/provider-iriusrisk` when the Upbound repository is configured.

## Credentials and ProviderConfig

Store the credentials as one JSON document under a single key of a Secret:

| Key | Required | Meaning |
|---|---|---|
| `baseUrl` | yes | The tenant host, for example `https://<tenant>.iriusrisk.com`, or a self-hosted base with a path. Do not include `/api/v2`; the client adds it. |
| `apiToken` | yes | An IriusRisk API token. It is sent as the `api-token` header on every request. |

Only `scheme://host[:port][/path]` is accepted for `baseUrl`. A query string, fragment or userinfo is rejected.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: iriusrisk-credentials
  namespace: default
type: Opaque
stringData:
  credentials: |
    {"baseUrl": "<base_url>", "apiToken": "<api_token>"}
---
apiVersion: iriusrisk.m.clifton.quest/v1beta1
kind: ProviderConfig
metadata:
  name: default
  namespace: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: iriusrisk-credentials
      namespace: default
      key: credentials
```

`source` must be `Secret`. A `ProviderConfig` is namespaced and serves resources in its own namespace; its `secretRef.namespace` is required by the schema but always replaced with the `ProviderConfig`'s namespace. A cluster-scoped `ClusterProviderConfig` serves every namespace and uses `secretRef.namespace` as given. Both live in `iriusrisk.m.clifton.quest/v1beta1`.

Managed resources pick one with `spec.providerConfigRef`:

```yaml
spec:
  providerConfigRef:
    kind: ProviderConfig
    name: default
```

## Kinds

Each kind has its own API group, `<kind>.iriusrisk.m.clifton.quest`, at version `v1alpha1`.

| Kind | API group | Manages | Example |
|---|---|---|---|
| `BusinessUnit` | `businessunit.iriusrisk.m.clifton.quest` | Business units | [businessunit.yaml](examples/namespaced/businessunit/v1alpha1/businessunit.yaml) |
| `GlobalRole` | `globalrole.iriusrisk.m.clifton.quest` | Global roles and their permissions | [globalrole.yaml](examples/namespaced/globalrole/v1alpha1/globalrole.yaml) |
| `ProjectRole` | `projectrole.iriusrisk.m.clifton.quest` | Project roles and their permissions | [projectrole.yaml](examples/namespaced/projectrole/v1alpha1/projectrole.yaml) |
| `User` | `user.iriusrisk.m.clifton.quest` | Users, their global roles and business units | [user.yaml](examples/namespaced/user/v1alpha1/user.yaml) |
| `TrustZone` | `trustzone.iriusrisk.m.clifton.quest` | Trust zones | [trustzone.yaml](examples/namespaced/trustzone/v1alpha1/trustzone.yaml) |
| `SecurityClassification` | `securityclassification.iriusrisk.m.clifton.quest` | Security classifications | [securityclassification.yaml](examples/namespaced/securityclassification/v1alpha1/securityclassification.yaml) |
| `CustomField` | `customfield.iriusrisk.m.clifton.quest` | Custom fields | [customfield.yaml](examples/namespaced/customfield/v1alpha1/customfield.yaml) |
| `Project` | `project.iriusrisk.m.clifton.quest` | Projects, their tags and custom field values | [project.yaml](examples/namespaced/project/v1alpha1/project.yaml) |
| `IssueTrackerProfile` | `issuetrackerprofile.iriusrisk.m.clifton.quest` | Azure DevOps, Jira, ServiceNow and Rally issue tracker profiles | [issuetrackerprofile.yaml](examples/namespaced/issuetrackerprofile/v1alpha1/issuetrackerprofile.yaml) |
| `ApiSettings` | `apisettings.iriusrisk.m.clifton.quest` | The tenant's API settings | [apisettings.yaml](examples/namespaced/apisettings/v1alpha1/apisettings.yaml) |
| `AuthenticationStrategies` | `authenticationstrategies.iriusrisk.m.clifton.quest` | Which of database, LDAP and SAML login are active | [authenticationstrategies.yaml](examples/namespaced/authenticationstrategies/v1alpha1/authenticationstrategies.yaml) |
| `FeatureSettings` | `featuresettings.iriusrisk.m.clifton.quest` | The tenant's feature settings | [featuresettings.yaml](examples/namespaced/featuresettings/v1alpha1/featuresettings.yaml) |
| `EmailSettings` | `emailsettings.iriusrisk.m.clifton.quest` | Email delivery settings | [emailsettings.yaml](examples/namespaced/emailsettings/v1alpha1/emailsettings.yaml) |

`User`, `IssueTrackerProfile` and `EmailSettings` take passwords and tokens through `*SecretRef` fields that point at a Secret in the resource's namespace. The provider stores a SHA-256 hash of each applied value in `status.atProvider`, and a changed hash counts as drift, except for the `User` password, which is set once on create.

There are no data sources. To read an existing object without changing it, create the matching kind with `managementPolicies: ["Observe"]`.

### Singletons

`ApiSettings`, `AuthenticationStrategies`, `FeatureSettings` and `EmailSettings` map to settings objects that each tenant has exactly one of. The provider never creates them. A resource adopts the existing settings and updates them to match its spec. Deleting the resource is a no-op; the settings stay on the tenant as they were last written.

## External names

For every kind except the singletons, the external name is the IriusRisk UUID of the object. The provider sets it from the create response. To adopt an existing object, set the `crossplane.io/external-name` annotation to its UUID.

The singletons use fixed external names: `api`, `authentication`, `features` and `email`.

## Development

- `go test ./...` runs the unit tests. The CRD validation tests need the `envtest` build tag and run with `go test -tags envtest ./...` when `KUBEBUILDER_ASSETS` points at the envtest binaries. `make test-envtest` downloads those binaries and runs the suite on Linux, macOS or WSL.
- `make generate` regenerates the API client, CRDs, deepcopy, method sets and resolvers. `make check-diff` fails if generation leaves a diff.
- The `crossplane/build` makelib refuses a Windows host. Run `make` targets and the kind end to end test on Linux, macOS or WSL. See [test/harness/README.md](test/harness/README.md) for the end to end test.
- The vendored OpenAPI file is `openapi/iriusrisk-v2.yaml`. A scheduled workflow opens a pull request when IriusRisk publishes a newer spec version.
- Design and behaviour are specified in [SPEC.md](SPEC.md). Decisions are logged in [docs/decisions.md](docs/decisions.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
