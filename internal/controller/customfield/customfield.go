// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"fmt"
	"reflect"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/Cliftonz/provider-iriusrisk/apis/customfield/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.CustomField) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetCustomFieldWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get custom field %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get custom field %q: %s without a custom field body", id, resp.Status())
	}
	if remote.Type == nil || remote.Type.Id == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get custom field %q: %s without a type id", id, resp.Status())
	}
	if remote.ReferenceId == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get custom field %q: %s without a referenceId", id, resp.Status())
	}
	if *remote.ReferenceId != cr.Spec.ForProvider.ReferenceID {
		return managed.ExternalObservation{}, fmt.Errorf("custom field %q has referenceId %q, but the spec has %q", id, *remote.ReferenceId, cr.Spec.ForProvider.ReferenceID)
	}
	typeID, err := e.resolveType(ctx, cr.Spec.ForProvider.Type)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	observed := observedParameters(remote, cr.Spec.ForProvider)
	lateInitialized := lateInitialize(&cr.Spec.ForProvider, observed)
	cr.Status.AtProvider = v1alpha1.CustomFieldObservation{
		ID:       id.String(),
		TypeID:   remote.Type.Id.String(),
		Provider: string(kit.Value(remote.Provider)),
		Usages:   remote.Usages,
	}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        upToDate(cr.Spec.ForProvider, observed) && *remote.Type.Id == typeID,
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func upToDate(fp, remote v1alpha1.CustomFieldParameters) bool {
	fp.Description, fp.DefaultValue, fp.RegexValidator = nonEmpty(fp.Description), nonEmpty(fp.DefaultValue), nonEmpty(fp.RegexValidator)
	return reflect.DeepEqual(fp, remote)
}

func nonEmpty(s *string) *string {
	if kit.Value(s) == "" {
		return nil
	}
	return s
}

func uuidString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	return new(id.String())
}

func observedParameters(remote *iriusrisk.GetCustomFieldResponse, fp v1alpha1.CustomFieldParameters) v1alpha1.CustomFieldParameters {
	p := v1alpha1.CustomFieldParameters{
		Name:           kit.Value(remote.Name),
		ReferenceID:    fp.ReferenceID,
		Entity:         string(kit.Value(remote.Entity)),
		Type:           fp.Type,
		Description:    nonEmpty(remote.Description),
		Required:       remote.Required,
		Visible:        remote.Visible,
		Editable:       remote.Editable,
		Exportable:     remote.Exportable,
		DefaultValue:   nonEmpty(remote.DefaultValue),
		MaxSize:        remote.MaxSize,
		RegexValidator: nonEmpty(remote.RegexValidator),
		After:          uuidString(remote.After),
	}
	if remote.Group != nil {
		p.GroupID = uuidString(remote.Group.Id)
	}
	return p
}

func lateInitialize(fp *v1alpha1.CustomFieldParameters, remote v1alpha1.CustomFieldParameters) bool {
	before := fp.DeepCopy()
	if fp.Description == nil {
		fp.Description = remote.Description
	}
	if fp.Required == nil {
		fp.Required = remote.Required
	}
	if fp.Visible == nil {
		fp.Visible = remote.Visible
	}
	if fp.Editable == nil {
		fp.Editable = remote.Editable
	}
	if fp.Exportable == nil {
		fp.Exportable = remote.Exportable
	}
	if fp.DefaultValue == nil {
		fp.DefaultValue = remote.DefaultValue
	}
	if fp.MaxSize == nil {
		fp.MaxSize = remote.MaxSize
	}
	if fp.RegexValidator == nil {
		fp.RegexValidator = remote.RegexValidator
	}
	if fp.GroupID == nil {
		fp.GroupID = remote.GroupID
	}
	if fp.After == nil {
		fp.After = remote.After
	}
	return !reflect.DeepEqual(before, fp)
}

func (e *external) resolveType(ctx context.Context, name string) (uuid.UUID, error) {
	matches, err := kit.Walk(ctx, "list custom field types", func(ctx context.Context, page int) (kit.Page[uuid.UUID], error) {
		resp, err := e.client.GetFilteredCustomFieldTypesWithResponse(ctx, &iriusrisk.GetFilteredCustomFieldTypesParams{Page: new(page), Size: new(100)})
		if err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		if err := kit.CheckStatus("list custom field types", resp); err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		body := resp.HALJSON200
		if body == nil {
			return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot list custom field types: %s without a custom field types body", resp.Status())
		}
		p := kit.Page[uuid.UUID]{Meta: body.Page, Status: resp.Status()}
		if body.UnderscoreEmbedded == nil {
			return p, nil
		}
		for _, t := range kit.Value(body.UnderscoreEmbedded.Items) {
			if kit.Value(t.Name) != name {
				continue
			}
			if t.Id == nil {
				return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot list custom field types: %s with custom field type %q without an id", resp.Status(), name)
			}
			p.Items = append(p.Items, *t.Id)
		}
		return p, nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	if len(matches) != 1 {
		return uuid.Nil, fmt.Errorf("custom field type %q matched %d types, want exactly one", name, len(matches))
	}
	return matches[0], nil
}

func uuidOrNil(s *string) uuid.UUID {
	if s == nil {
		return uuid.Nil
	}
	return uuid.MustParse(*s)
}

func uuidPointer(s *string) *uuid.UUID {
	if s == nil {
		return nil
	}
	return new(uuid.MustParse(*s))
}

func boolOr(b *bool, apiDefault bool) bool {
	if b == nil {
		return apiDefault
	}
	return *b
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.CustomField) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	typeID, err := e.resolveType(ctx, fp.Type)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	resp, err := e.client.CreateCustomFieldWithResponse(ctx, iriusrisk.CreateCustomFieldRequest{
		ReferenceId:    fp.ReferenceID,
		Name:           fp.Name,
		Entity:         iriusrisk.CustomFieldEntity(fp.Entity),
		TypeId:         typeID,
		Description:    fp.Description,
		Required:       fp.Required,
		Visible:        fp.Visible,
		Editable:       fp.Editable,
		Exportable:     fp.Exportable,
		DefaultValue:   fp.DefaultValue,
		MaxSize:        fp.MaxSize,
		RegexValidator: fp.RegexValidator,
		GroupId:        uuidPointer(fp.GroupID),
		After:          uuidPointer(fp.After),
	})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create custom field %q", fp.ReferenceID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	created := resp.HALJSON200
	if created == nil || kit.Value(created.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create custom field %q: %s without a created custom field id", fp.ReferenceID, resp.Status())
	}
	meta.SetExternalName(cr, created.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.CustomField) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	fp := cr.Spec.ForProvider
	typeID, err := e.resolveType(ctx, fp.Type)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	resp, err := e.client.UpdateCustomFieldWithResponse(ctx, id, iriusrisk.UpdateCustomFieldRequest{
		Name:           fp.Name,
		Entity:         iriusrisk.CustomFieldEntity(fp.Entity),
		TypeId:         typeID,
		Description:    kit.Value(fp.Description),
		Required:       boolOr(fp.Required, false),
		Visible:        boolOr(fp.Visible, true),
		Editable:       boolOr(fp.Editable, true),
		Exportable:     boolOr(fp.Exportable, true),
		DefaultValue:   kit.Value(fp.DefaultValue),
		MaxSize:        kit.Value(fp.MaxSize),
		RegexValidator: kit.Value(fp.RegexValidator),
		GroupId:        uuidOrNil(fp.GroupID),
		After:          uuidOrNil(fp.After),
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update custom field %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.CustomField) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteCustomFieldWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete custom field %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
