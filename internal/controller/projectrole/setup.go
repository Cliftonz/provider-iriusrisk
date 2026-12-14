// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package projectrole

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/Cliftonz/provider-iriusrisk/apis/projectrole/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return kit.Setup(mgr, o, v1alpha1.ProjectRoleGroupVersionKind, &v1alpha1.ProjectRole{}, &v1alpha1.ProjectRoleList{}, newExternal)
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return kit.SetupGated(mgr, o, v1alpha1.ProjectRoleGroupVersionKind, &v1alpha1.ProjectRole{}, &v1alpha1.ProjectRoleList{}, newExternal)
}

func newExternal(c *clients.Connection) managed.TypedExternalClient[*v1alpha1.ProjectRole] {
	client, err := iriusrisk.NewClientWithResponses(c.BaseURL, iriusrisk.WithHTTPClient(c.HTTPClient))
	if err != nil {
		panic(err)
	}
	return &external{client: client}
}
