// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package authenticationstrategies

import (
	"context"
	"fmt"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/authenticationstrategies/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const externalName = "authentication"

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.AuthenticationStrategies) (managed.ExternalObservation, error) {
	if meta.WasDeleted(cr) {
		return managed.ExternalObservation{}, nil
	}
	lateInitialized := meta.GetExternalName(cr) != externalName
	meta.SetExternalName(cr, externalName)
	resp, err := e.client.GetAuthStrategiesWithResponse(ctx)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if err := kit.CheckStatus("get authentication strategies", resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get authentication strategies: unexpected %s without an authentication strategies body", resp.Status())
	}
	remote := resp.HALJSON200
	fp := cr.Spec.ForProvider
	upToDate := remote.Db != nil && string(*remote.Db) == fp.Db &&
		remote.Ldap != nil && string(*remote.Ldap) == fp.Ldap &&
		remote.Saml != nil && string(*remote.Saml) == fp.Saml
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: upToDate, ResourceLateInitialized: lateInitialized}, nil
}

func (e *external) Create(context.Context, *v1alpha1.AuthenticationStrategies) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.AuthenticationStrategies) (managed.ExternalUpdate, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.UpdateAuthStrategiesWithResponse(ctx, iriusrisk.AuthStrategiesRequest{
		Db:   iriusrisk.AuthStrategiesRequestDb(fp.Db),
		Ldap: iriusrisk.AuthStrategiesRequestLdap(fp.Ldap),
		Saml: iriusrisk.AuthStrategiesRequestSaml(fp.Saml),
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus("update authentication strategies", resp)
}

func (e *external) Delete(context.Context, *v1alpha1.AuthenticationStrategies) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
