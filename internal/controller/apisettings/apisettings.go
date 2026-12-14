// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package apisettings

import (
	"context"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-iriusrisk/apis/apisettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const externalName = "api"

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.ApiSettings) (managed.ExternalObservation, error) {
	if meta.WasDeleted(cr) {
		return managed.ExternalObservation{}, nil
	}
	lateInitialized := meta.GetExternalName(cr) != externalName
	meta.SetExternalName(cr, externalName)
	resp, err := e.client.GetApiSettingsWithResponse(ctx)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if err := kit.CheckStatus("get api settings", resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get api settings: unexpected %s without a body", resp.Status())
	}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: kit.Value(resp.HALJSON200.EnableApi) == cr.Spec.ForProvider.EnableApi, ResourceLateInitialized: lateInitialized}, nil
}

func (e *external) Create(context.Context, *v1alpha1.ApiSettings) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.ApiSettings) (managed.ExternalUpdate, error) {
	resp, err := e.client.PutApiSettingsWithResponse(ctx, iriusrisk.ApiSettingsRequest{EnableApi: cr.Spec.ForProvider.EnableApi})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus("update api settings", resp)
}

func (e *external) Delete(context.Context, *v1alpha1.ApiSettings) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
