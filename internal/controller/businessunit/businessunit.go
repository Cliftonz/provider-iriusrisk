// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package businessunit

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/businessunit/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.BusinessUnit) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetBusinessUnitWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get business unit %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get business unit %q: %s without a business unit body", id, resp.Status())
	}
	fp := &cr.Spec.ForProvider
	lateInitialized := fp.Description == nil && kit.Value(remote.Description) != ""
	if lateInitialized {
		fp.Description = remote.Description
	}
	cr.Status.AtProvider = v1alpha1.BusinessUnitObservation{ID: id.String()}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        remote.Name != nil && fp.Name == *remote.Name && kit.Value(fp.Description) == kit.Value(remote.Description),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.BusinessUnit) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.CreateBusinessUnitWithResponse(ctx, iriusrisk.CreateBusinessUnitRequest{
		ReferenceId: fp.ReferenceID,
		Name:        fp.Name,
		Description: fp.Description,
	})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create business unit %q", fp.ReferenceID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil || resp.HALJSON200.Id == nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create business unit %q: %s without a business unit id", fp.ReferenceID, resp.Status())
	}
	meta.SetExternalName(cr, resp.HALJSON200.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.BusinessUnit) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	fp := cr.Spec.ForProvider
	resp, err := e.client.UpdateBusinessUnitWithResponse(ctx, id, iriusrisk.UpdateBusinessUnitRequest{
		Name:        fp.Name,
		Description: kit.Value(fp.Description),
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update business unit %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.BusinessUnit) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteBusinessUnitWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete business unit %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
