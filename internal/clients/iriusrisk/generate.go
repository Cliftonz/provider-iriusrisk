// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build generate

package iriusrisk

//go:generate go tool oapi-codegen -config config.yaml ../../../openapi/iriusrisk-v2.yaml
