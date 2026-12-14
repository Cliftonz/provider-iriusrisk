// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package trustzone

import (
	"context"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/Cliftonz/provider-iriusrisk/apis/trustzone/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.TrustZone) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" || meta.WasDeleted(cr) && cr.Status.AtProvider.DefaultTrustZone {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetTrustZoneWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get trust zone %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get trust zone %q: %s without a trust zone body", id, resp.Status())
	}
	fp := &cr.Spec.ForProvider
	if remote.ReferenceId == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get trust zone %q: %s without a referenceId", id, resp.Status())
	}
	if *remote.ReferenceId != fp.ReferenceID {
		return managed.ExternalObservation{}, fmt.Errorf("trust zone %q has referenceId %q, want %q", id, *remote.ReferenceId, fp.ReferenceID)
	}
	lateInitialized := fp.Description == nil && kit.Value(remote.Description) != ""
	if lateInitialized {
		fp.Description = remote.Description
	}
	cr.Status.AtProvider = v1alpha1.TrustZoneObservation{ID: id.String(), DefaultTrustZone: kit.Value(remote.DefaultTrustZone)}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists: true,
		ResourceUpToDate: cr.Status.AtProvider.DefaultTrustZone || remote.Name != nil && fp.Name == *remote.Name &&
			kit.Value(fp.Description) == kit.Value(remote.Description) &&
			remote.TrustRating != nil && fp.TrustRating == *remote.TrustRating &&
			remote.SharedWithAllUsers != nil && fp.SharedWithAllUsers == *remote.SharedWithAllUsers,
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func requestBody(fp v1alpha1.TrustZoneParameters) iriusrisk.TrustZoneRequest {
	return iriusrisk.TrustZoneRequest{
		ReferenceId:        fp.ReferenceID,
		Name:               fp.Name,
		Description:        fp.Description,
		TrustRating:        fp.TrustRating,
		SharedWithAllUsers: fp.SharedWithAllUsers,
	}
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.TrustZone) (managed.ExternalCreation, error) {
	name := cr.Spec.ForProvider.Name
	resp, err := e.client.CreateTrustZoneWithResponse(ctx, requestBody(cr.Spec.ForProvider))
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create trust zone %q", name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil || kit.Value(resp.HALJSON200.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create trust zone %q: %s without a trust zone body", name, resp.Status())
	}
	meta.SetExternalName(cr, resp.HALJSON200.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.TrustZone) (managed.ExternalUpdate, error) {
	if cr.Status.AtProvider.DefaultTrustZone {
		return managed.ExternalUpdate{}, nil
	}
	id := uuid.MustParse(meta.GetExternalName(cr))
	body := requestBody(cr.Spec.ForProvider)
	body.Description = new(kit.Value(body.Description))
	resp, err := e.client.UpdateTrustZoneWithResponse(ctx, id, body)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update trust zone %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.TrustZone) (managed.ExternalDelete, error) {
	if cr.Status.AtProvider.DefaultTrustZone {
		return managed.ExternalDelete{}, nil
	}
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteByUuidWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete trust zone %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
