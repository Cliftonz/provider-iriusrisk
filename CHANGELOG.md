<!--
SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors

SPDX-License-Identifier: Apache-2.0
-->

# Changelog

## [v0.1.0] - Initial release

- Add a native Crossplane v2 provider for the IriusRisk API v2, with namespaced managed resources, SafeStart, and management policies
- Add `BusinessUnit`, `GlobalRole`, `ProjectRole`, `User`, `TrustZone`, `SecurityClassification`, `CustomField`, `Project`, and `IssueTrackerProfile` managed resources
- Add `ApiSettings`, `AuthenticationStrategies`, `FeatureSettings`, and `EmailSettings` managed resources that adopt the tenant's singleton settings
- Add `ProviderConfig` and `ClusterProviderConfig`, reading `baseUrl` and `apiToken` from a Secret and sending the token as the `api-token` header
- Resolve `User` global roles and business units by reference to `GlobalRole` and `BusinessUnit` resources
- Generate the API client from the vendored IriusRisk API v2 OpenAPI spec 2.8.0
- Publish the provider package to `ghcr.io/cliftonz/provider-iriusrisk`

[v0.1.0]: https://github.com/Cliftonz/provider-iriusrisk/releases/tag/v0.1.0
