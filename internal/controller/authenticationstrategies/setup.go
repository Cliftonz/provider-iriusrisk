// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package authenticationstrategies

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/Cliftonz/provider-iriusrisk/apis/authenticationstrategies/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return kit.Setup(mgr, o, v1alpha1.AuthenticationStrategiesGroupVersionKind, &v1alpha1.AuthenticationStrategies{}, &v1alpha1.AuthenticationStrategiesList{}, newExternal)
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return kit.SetupGated(mgr, o, v1alpha1.AuthenticationStrategiesGroupVersionKind, &v1alpha1.AuthenticationStrategies{}, &v1alpha1.AuthenticationStrategiesList{}, newExternal)
}

func newExternal(conn *clients.Connection) managed.TypedExternalClient[*v1alpha1.AuthenticationStrategies] {
	c, err := iriusrisk.NewClientWithResponses(conn.BaseURL, iriusrisk.WithHTTPClient(conn.HTTPClient))
	if err != nil {
		panic(err)
	}
	return &external{client: c}
}
