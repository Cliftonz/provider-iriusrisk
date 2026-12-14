// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package globalrole

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/globalrole/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const pageSize = 100

type external struct {
	client *iriusrisk.ClientWithResponses
}

type response interface {
	StatusCode() int
	Status() string
	GetBody() []byte
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.GlobalRole) (managed.ExternalObservation, error) {
	name := meta.GetExternalName(cr)
	if name == "" {
		return managed.ExternalObservation{}, nil
	}
	if meta.WasDeleted(cr) && cr.Status.AtProvider.ID != "" && !cr.Status.AtProvider.IsEditable {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetGlobalRoleWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get global role %q", name), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get global role %q: %s without a global role body", name, resp.Status())
	}
	if remote.IsEditable == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get global role %q: %s without isEditable", name, resp.Status())
	}
	fp := &cr.Spec.ForProvider
	before := fp.DeepCopy()
	if fp.Description == nil && kit.Value(remote.Description) != "" {
		fp.Description = remote.Description
	}
	cr.Status.AtProvider = v1alpha1.GlobalRoleObservation{
		ID:               name,
		IsEditable:       *remote.IsEditable,
		TotalUsersInRole: kit.Value(remote.TotalUsersInRole),
	}
	cr.SetConditions(xpv2.Available())
	if !cr.Status.AtProvider.IsEditable {
		return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: !reflect.DeepEqual(before, fp)}, nil
	}
	desired, current, err := e.permissions(ctx, id, fp)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	return managed.ExternalObservation{
		ResourceExists: true,
		ResourceUpToDate: remote.Name != nil && fp.Name == *remote.Name &&
			kit.Value(fp.Description) == kit.Value(remote.Description) &&
			slices.Equal(slices.Sorted(maps.Keys(desired)), slices.Sorted(maps.Keys(current))),
		ResourceLateInitialized: !reflect.DeepEqual(before, fp),
	}, nil
}

func (e *external) permissions(ctx context.Context, id openapi_types.UUID, fp *v1alpha1.GlobalRoleParameters) (desired, current map[string]openapi_types.UUID, err error) {
	listCatalogue := "list global permissions"
	catalogue, err := kit.Walk(ctx, listCatalogue, func(ctx context.Context, page int) (kit.Page[iriusrisk.PermissionResponse], error) {
		resp, err := e.client.GetGlobalPermissionsWithResponse(ctx, &iriusrisk.GetGlobalPermissionsParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		return toPage(listCatalogue, resp, resp.HALJSON200)
	})
	if err != nil {
		return nil, nil, err
	}
	listCurrent := fmt.Sprintf("list permissions of global role %q", id)
	assigned, err := kit.Walk(ctx, listCurrent, func(ctx context.Context, page int) (kit.Page[iriusrisk.PermissionResponse], error) {
		resp, err := e.client.GetGlobalPermissionsByGlobalRoleIdWithResponse(ctx, id, &iriusrisk.GetGlobalPermissionsByGlobalRoleIdParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		return toPage(listCurrent, resp, resp.HALJSON200)
	})
	if err != nil {
		return nil, nil, err
	}
	current = byName(assigned)
	if fp.Permissions == nil {
		fp.Permissions = slices.Sorted(maps.Keys(current))
	}
	known := byName(catalogue)
	desired = map[string]openapi_types.UUID{}
	for _, n := range fp.Permissions {
		pid, ok := known[n]
		if !ok {
			return nil, nil, fmt.Errorf("unknown global permission %q", n)
		}
		desired[n] = pid
	}
	return desired, current, nil
}

func toPage(action string, resp response, body *iriusrisk.PagedModelPermissionResponse) (kit.Page[iriusrisk.PermissionResponse], error) {
	if err := kit.CheckStatus(action, resp); err != nil {
		return kit.Page[iriusrisk.PermissionResponse]{}, err
	}
	if body == nil {
		return kit.Page[iriusrisk.PermissionResponse]{}, fmt.Errorf("cannot %s: %s without a permission page", action, resp.Status())
	}
	return kit.Page[iriusrisk.PermissionResponse]{Items: kit.Value(kit.Value(body.UnderscoreEmbedded).Items), Meta: body.Page, Status: resp.Status()}, nil
}

func byName(permissions []iriusrisk.PermissionResponse) map[string]openapi_types.UUID {
	ids := map[string]openapi_types.UUID{}
	for _, p := range permissions {
		ids[kit.Value(p.Name)] = kit.Value(p.Id)
	}
	return ids
}

func absent(from, in map[string]openapi_types.UUID) []openapi_types.UUID {
	var ids []openapi_types.UUID
	for _, n := range slices.Sorted(maps.Keys(from)) {
		if _, ok := in[n]; !ok {
			ids = append(ids, from[n])
		}
	}
	return ids
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.GlobalRole) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.CreateGlobalRoleWithResponse(ctx, iriusrisk.CreateRoleRequest{Name: fp.Name, Description: fp.Description})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create global role %q", fp.Name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil || kit.Value(resp.HALJSON200.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create global role %q: %s without a global role id", fp.Name, resp.Status())
	}
	meta.SetExternalName(cr, resp.HALJSON200.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.GlobalRole) (managed.ExternalUpdate, error) {
	if !cr.Status.AtProvider.IsEditable {
		return managed.ExternalUpdate{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	fp := &cr.Spec.ForProvider
	resp, err := e.client.UpdateGlobalRoleWithResponse(ctx, id, iriusrisk.UpdateRoleRequest{Name: fp.Name, Description: kit.Value(fp.Description)})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update global role %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	desired, current, err := e.permissions(ctx, id, fp)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if missing := absent(desired, current); len(missing) > 0 {
		resp, err := e.client.AssignGlobalPermissionsToGlobalRoleWithResponse(ctx, id, &iriusrisk.AssignGlobalPermissionsToGlobalRoleParams{XIriusAsync: false}, iriusrisk.AssignPermissionToRoleRequest{Permissions: missing})
		if err != nil {
			return managed.ExternalUpdate{}, err
		}
		if err := kit.CheckStatus(fmt.Sprintf("assign permissions to global role %q", id), resp); err != nil {
			return managed.ExternalUpdate{}, err
		}
	}
	if extra := absent(current, desired); len(extra) > 0 {
		resp, err := e.client.UnassignGlobalPermissionsToGlobalRoleWithResponse(ctx, id, &iriusrisk.UnassignGlobalPermissionsToGlobalRoleParams{Permission: extra, XIriusAsync: false})
		if err != nil {
			return managed.ExternalUpdate{}, err
		}
		if err := kit.CheckStatus(fmt.Sprintf("unassign permissions from global role %q", id), resp); err != nil {
			return managed.ExternalUpdate{}, err
		}
	}
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.GlobalRole) (managed.ExternalDelete, error) {
	if !cr.Status.AtProvider.IsEditable {
		return managed.ExternalDelete{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	resp, err := e.client.DeleteGlobalRoleWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete global role %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
