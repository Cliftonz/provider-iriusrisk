// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package securityclassification

import (
	"context"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/Cliftonz/provider-iriusrisk/apis/securityclassification/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.SecurityClassification) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetSecurityClassificationByIdWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get security classification %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get security classification %q: %s without a security classification body", id, resp.Status())
	}
	remote := resp.HALJSON200
	fp := &cr.Spec.ForProvider
	if remote.ReferenceId == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get security classification %q: %s without a referenceId", id, resp.Status())
	}
	if *remote.ReferenceId != fp.ReferenceID {
		return managed.ExternalObservation{}, fmt.Errorf("security classification %q has referenceId %q, want %q", id, *remote.ReferenceId, fp.ReferenceID)
	}
	lateInitialized := fp.Description == nil && kit.Value(remote.Description) != ""
	if lateInitialized {
		fp.Description = remote.Description
	}
	cr.Status.AtProvider = v1alpha1.SecurityClassificationObservation{ID: id.String()}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists: true,
		ResourceUpToDate: matches(fp.Name, remote.Name) &&
			kit.Value(fp.Description) == kit.Value(remote.Description) &&
			matches(fp.Confidentiality, remote.Confidentiality) &&
			matches(fp.Integrity, remote.Integrity) &&
			matches(fp.Availability, remote.Availability),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func matches[T comparable](want T, remote *T) bool {
	return remote != nil && *remote == want
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.SecurityClassification) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.CreateSecurityClassificationWithResponse(ctx, iriusrisk.CreateSecurityClassificationRequest{
		ReferenceId:     fp.ReferenceID,
		Name:            fp.Name,
		Description:     fp.Description,
		Confidentiality: fp.Confidentiality,
		Integrity:       fp.Integrity,
		Availability:    fp.Availability,
	})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create security classification %q", fp.ReferenceID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil || kit.Value(resp.HALJSON200.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create security classification %q: %s without a security classification id", fp.ReferenceID, resp.Status())
	}
	meta.SetExternalName(cr, resp.HALJSON200.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.SecurityClassification) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	fp := cr.Spec.ForProvider
	resp, err := e.client.UpdateSecurityClassificationWithResponse(ctx, id, iriusrisk.UpdateSecurityClassificationRequest{
		Name:            fp.Name,
		Description:     new(kit.Value(fp.Description)),
		Confidentiality: fp.Confidentiality,
		Integrity:       fp.Integrity,
		Availability:    fp.Availability,
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update security classification %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.SecurityClassification) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteSecurityClassificationWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete security classification %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
