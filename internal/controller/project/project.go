// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/project/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.Project) (managed.ExternalObservation, error) {
	name := meta.GetExternalName(cr)
	if name == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetProjectByIdWithResponse(ctx, id, &iriusrisk.GetProjectByIdParams{})
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get project %q", name), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get project %q: %s without a project body", name, resp.Status())
	}
	values := kit.Value(kit.Value(remote.CustomFields).CustomFieldValues)
	fieldIDs := map[string]string{}
	if len(cr.Spec.ForProvider.CustomFields) > 0 || len(values) > 0 {
		if fieldIDs, err = e.customFieldIDs(ctx); err != nil {
			return managed.ExternalObservation{}, err
		}
	}
	if _, err := customFieldValues(fieldIDs, cr.Spec.ForProvider.CustomFields); err != nil {
		return managed.ExternalObservation{}, err
	}
	observed, err := observedParameters(remote, values, fieldIDs)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	lateInitialized := lateInitialize(&cr.Spec.ForProvider, observed)
	workflowState := kit.Value(remote.WorkflowState)
	var readOnly *bool
	if remote.ReadOnly.IsSpecified() && !remote.ReadOnly.IsNull() {
		readOnly = new(remote.ReadOnly.MustGet())
	}
	cr.Status.AtProvider = v1alpha1.ProjectObservation{
		ID:                  name,
		WorkflowState:       v1alpha1.WorkflowState{Name: kit.Value(workflowState.Name), ReferenceID: kit.Value(workflowState.ReferenceId)},
		IsThreatModelLocked: remote.IsThreatModelLocked,
		IsArchived:          remote.IsArchived,
		State:               string(kit.Value(remote.State)),
		Operation:           string(kit.Value(remote.Operation)),
		IsBlueprint:         remote.IsBlueprint,
		ReadOnly:            readOnly,
		ModelUpdated:        kit.Value(remote.ModelUpdated),
	}
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        remote.Name != nil && remote.ReferenceId != nil && upToDate(cr.Spec.ForProvider, observed),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func (e *external) customFieldIDs(ctx context.Context) (map[string]string, error) {
	const action = "list project custom fields"
	filter := "'entity'='project'"
	fields, err := kit.Walk(ctx, action, func(ctx context.Context, page int) (kit.Page[iriusrisk.CustomFieldResponseItem], error) {
		resp, err := e.client.GetFilteredCustomFieldsWithResponse(ctx, &iriusrisk.GetFilteredCustomFieldsParams{Filter: &filter, Page: &page, Size: new(100)})
		if err != nil {
			return kit.Page[iriusrisk.CustomFieldResponseItem]{}, err
		}
		if err := kit.CheckStatus(action, resp); err != nil {
			return kit.Page[iriusrisk.CustomFieldResponseItem]{}, err
		}
		body := resp.HALJSON200
		if body == nil {
			return kit.Page[iriusrisk.CustomFieldResponseItem]{}, fmt.Errorf("cannot %s: %s without a custom field page", action, resp.Status())
		}
		items := kit.Value(kit.Value(body.UnderscoreEmbedded).Items)
		for _, f := range items {
			if f.ReferenceId == nil || f.Id == nil {
				return kit.Page[iriusrisk.CustomFieldResponseItem]{}, fmt.Errorf("cannot %s: %s with a custom field lacking referenceId or id", action, resp.Status())
			}
		}
		return kit.Page[iriusrisk.CustomFieldResponseItem]{Items: items, Meta: body.Page, Status: resp.Status()}, nil
	})
	if err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, f := range fields {
		ids[*f.ReferenceId] = f.Id.String()
	}
	return ids, nil
}

func customFieldValues(ids, fields map[string]string) (map[string]any, error) {
	values := map[string]any{}
	for referenceID, value := range fields {
		id, ok := ids[referenceID]
		if !ok {
			return nil, fmt.Errorf("unknown project custom field %q", referenceID)
		}
		values[id] = value
	}
	return values, nil
}

func observedParameters(remote *iriusrisk.ProjectResponse, values map[string]any, fieldIDs map[string]string) (v1alpha1.ProjectParameters, error) {
	p := v1alpha1.ProjectParameters{
		Name:        kit.Value(remote.Name),
		ReferenceID: kit.Value(remote.ReferenceId),
		Description: remote.Description,
	}
	if tags := strings.Fields(kit.Value(remote.Tags)); len(tags) > 0 {
		p.Tags = tags
	}
	customFields := map[string]string{}
	for referenceID, id := range fieldIDs {
		switch value := values[id].(type) {
		case nil:
		case string:
			if value != "" {
				customFields[referenceID] = value
			}
		case float64:
			customFields[referenceID] = strconv.FormatFloat(value, 'f', -1, 64)
		case bool:
			customFields[referenceID] = strconv.FormatBool(value)
		default:
			return v1alpha1.ProjectParameters{}, fmt.Errorf("project custom field %q has a value that is not a string, number or boolean", referenceID)
		}
	}
	if len(customFields) > 0 {
		p.CustomFields = customFields
	}
	return p, nil
}

func lateInitialize(fp *v1alpha1.ProjectParameters, remote v1alpha1.ProjectParameters) bool {
	before := fp.DeepCopy()
	if fp.Description == nil && kit.Value(remote.Description) != "" {
		fp.Description = remote.Description
	}
	if fp.Tags == nil {
		fp.Tags = remote.Tags
	}
	if fp.CustomFields == nil {
		fp.CustomFields = remote.CustomFields
	}
	return !reflect.DeepEqual(before, fp)
}

func upToDate(fp, remote v1alpha1.ProjectParameters) bool {
	return fp.Name == remote.Name &&
		fp.ReferenceID == remote.ReferenceID &&
		kit.Value(fp.Description) == kit.Value(remote.Description) &&
		slices.Equal(tagSet(fp.Tags), tagSet(remote.Tags)) &&
		maps.Equal(fp.CustomFields, remote.CustomFields)
}

func tagSet(tags []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(tags)))
}

func (e *external) requestBody(ctx context.Context, fp v1alpha1.ProjectParameters) (iriusrisk.CreateProjectRequest, error) {
	fieldIDs := map[string]string{}
	if len(fp.CustomFields) > 0 {
		var err error
		if fieldIDs, err = e.customFieldIDs(ctx); err != nil {
			return iriusrisk.CreateProjectRequest{}, err
		}
	}
	values, err := customFieldValues(fieldIDs, fp.CustomFields)
	if err != nil {
		return iriusrisk.CreateProjectRequest{}, err
	}
	return iriusrisk.CreateProjectRequest{
		Name:         fp.Name,
		ReferenceId:  fp.ReferenceID,
		Description:  kit.Value(fp.Description),
		Tags:         strings.Join(fp.Tags, " "),
		CustomFields: iriusrisk.CustomFieldsValuesRequest{CustomFieldValues: &values},
	}, nil
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.Project) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	body, err := e.requestBody(ctx, fp)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	resp, err := e.client.CreateProjectWithResponse(ctx, body)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create project %q", fp.Name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	created := resp.HALJSON200
	if created == nil || kit.Value(created.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create project %q: %s without a project id", fp.Name, resp.Status())
	}
	meta.SetExternalName(cr, created.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.Project) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	body, err := e.requestBody(ctx, cr.Spec.ForProvider)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	resp, err := e.client.UpdatedProjectWithResponse(ctx, id, iriusrisk.UpdateProjectRequest(body))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update project %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.Project) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteProjectByIdWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete project %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
