// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package issuetrackerprofile

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-iriusrisk/apis/issuetrackerprofile/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return kit.Setup(mgr, o, v1alpha1.IssueTrackerProfileGroupVersionKind, &v1alpha1.IssueTrackerProfile{}, &v1alpha1.IssueTrackerProfileList{}, newExternal(mgr.GetClient()))
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return kit.SetupGated(mgr, o, v1alpha1.IssueTrackerProfileGroupVersionKind, &v1alpha1.IssueTrackerProfile{}, &v1alpha1.IssueTrackerProfileList{}, newExternal(mgr.GetClient()))
}

func newExternal(kube client.Client) kit.NewExternal[*v1alpha1.IssueTrackerProfile] {
	return func(conn *clients.Connection) managed.TypedExternalClient[*v1alpha1.IssueTrackerProfile] {
		c, err := iriusrisk.NewClientWithResponses(conn.BaseURL, iriusrisk.WithHTTPClient(conn.HTTPClient))
		if err != nil {
			panic(err)
		}
		return &external{kube: kube, client: c}
	}
}
