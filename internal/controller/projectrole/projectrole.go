// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package projectrole

import (
	"context"
	"fmt"
	"slices"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/projectrole/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const pageSize = 100

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.ProjectRole) (managed.ExternalObservation, error) {
	name := meta.GetExternalName(cr)
	editable := cr.Status.AtProvider.IsEditable
	if name == "" || meta.WasDeleted(cr) && editable != nil && !*editable {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetProjectRoleWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get project role %q", name), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get project role %q: %s without a project role body", name, resp.Status())
	}
	if remote.IsEditable == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get project role %q: %s without isEditable", name, resp.Status())
	}
	fp := &cr.Spec.ForProvider
	lateInitialized := fp.Description == nil && kit.Value(remote.Description) != ""
	if lateInitialized {
		fp.Description = remote.Description
	}
	cr.Status.AtProvider = v1alpha1.ProjectRoleObservation{ID: name, IsEditable: remote.IsEditable}
	cr.SetConditions(xpv2.Available())
	if !*remote.IsEditable {
		return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: lateInitialized}, nil
	}
	if _, err := e.resolve(ctx, fp.Permissions); err != nil {
		return managed.ExternalObservation{}, err
	}
	current, err := e.current(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	currentNames := names(current)
	if fp.Permissions == nil && currentNames != nil {
		fp.Permissions = currentNames
		lateInitialized = true
	}
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        upToDate(*fp, remote, currentNames),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func upToDate(fp v1alpha1.ProjectRoleParameters, remote *iriusrisk.ProjectRoleResponse, currentNames []string) bool {
	return remote.Name != nil && *remote.Name == fp.Name &&
		kit.Value(remote.Description) == kit.Value(fp.Description) &&
		slices.Equal(slices.Compact(slices.Sorted(slices.Values(fp.Permissions))), currentNames)
}

func names(permissions []iriusrisk.PermissionResponse) []string {
	var s []string
	for _, p := range permissions {
		s = append(s, *p.Name)
	}
	return slices.Compact(slices.Sorted(slices.Values(s)))
}

func toPage(action, status string, body *iriusrisk.PagedModelPermissionResponse) (kit.Page[iriusrisk.PermissionResponse], error) {
	if body == nil {
		return kit.Page[iriusrisk.PermissionResponse]{}, fmt.Errorf("cannot %s: %s without a permission page", action, status)
	}
	return kit.Page[iriusrisk.PermissionResponse]{Items: kit.Value(kit.Value(body.UnderscoreEmbedded).Items), Meta: body.Page, Status: status}, nil
}

func (e *external) resolve(ctx context.Context, wanted []string) (map[string]uuid.UUID, error) {
	action := "list project permissions"
	catalogue, err := kit.Walk(ctx, action, func(ctx context.Context, page int) (kit.Page[iriusrisk.PermissionResponse], error) {
		resp, err := e.client.GetProjectPermissionsWithResponse(ctx, &iriusrisk.GetProjectPermissionsParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		if err := kit.CheckStatus(action, resp); err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		return toPage(action, resp.Status(), resp.HALJSON200)
	})
	if err != nil {
		return nil, err
	}
	ids := map[string]uuid.UUID{}
	for _, p := range catalogue {
		ids[*p.Name] = *p.Id
	}
	for _, n := range wanted {
		if _, ok := ids[n]; !ok {
			return nil, fmt.Errorf("unknown project permission %q", n)
		}
	}
	return ids, nil
}

func (e *external) current(ctx context.Context, id uuid.UUID) ([]iriusrisk.PermissionResponse, error) {
	action := fmt.Sprintf("list permissions of project role %q", id)
	return kit.Walk(ctx, action, func(ctx context.Context, page int) (kit.Page[iriusrisk.PermissionResponse], error) {
		resp, err := e.client.GetPermissionsByProjectRoleIdWithResponse(ctx, id, &iriusrisk.GetPermissionsByProjectRoleIdParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		if err := kit.CheckStatus(action, resp); err != nil {
			return kit.Page[iriusrisk.PermissionResponse]{}, err
		}
		return toPage(action, resp.Status(), resp.HALJSON200)
	})
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.ProjectRole) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.CreateProjectRoleWithResponse(ctx, iriusrisk.CreateRoleRequest{Name: fp.Name, Description: fp.Description})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create project role %q", fp.Name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	created := resp.HALJSON200
	if created == nil || created.Id == nil || *created.Id == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create project role %q: %s without an id", fp.Name, resp.Status())
	}
	meta.SetExternalName(cr, created.Id.String())
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.ProjectRole) (managed.ExternalUpdate, error) {
	if !*cr.Status.AtProvider.IsEditable {
		return managed.ExternalUpdate{}, nil
	}
	name := meta.GetExternalName(cr)
	id := uuid.MustParse(name)
	fp := cr.Spec.ForProvider
	resp, err := e.client.UpdateProjectRoleWithResponse(ctx, id, iriusrisk.UpdateRoleRequest{Name: fp.Name, Description: kit.Value(fp.Description)})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update project role %q", name), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	ids, err := e.resolve(ctx, fp.Permissions)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	current, err := e.current(ctx, id)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	currentNames := names(current)
	var missing, extra []uuid.UUID
	for _, n := range fp.Permissions {
		if !slices.Contains(currentNames, n) {
			missing = append(missing, ids[n])
		}
	}
	for _, p := range current {
		if !slices.Contains(fp.Permissions, *p.Name) {
			extra = append(extra, *p.Id)
		}
	}
	if len(missing) > 0 {
		resp, err := e.client.AssignPermissionsToProjectRoleWithResponse(ctx, id, &iriusrisk.AssignPermissionsToProjectRoleParams{XIriusAsync: false}, iriusrisk.AssignPermissionToRoleRequest{Permissions: missing})
		if err != nil {
			return managed.ExternalUpdate{}, err
		}
		if err := kit.CheckStatus(fmt.Sprintf("assign permissions to project role %q", name), resp); err != nil {
			return managed.ExternalUpdate{}, err
		}
	}
	if len(extra) > 0 {
		resp, err := e.client.UnassignPermissionsToProjectRoleWithResponse(ctx, id, &iriusrisk.UnassignPermissionsToProjectRoleParams{Permission: extra, XIriusAsync: false})
		if err != nil {
			return managed.ExternalUpdate{}, err
		}
		return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("unassign permissions from project role %q", name), resp)
	}
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.ProjectRole) (managed.ExternalDelete, error) {
	if !*cr.Status.AtProvider.IsEditable {
		return managed.ExternalDelete{}, nil
	}
	name := meta.GetExternalName(cr)
	resp, err := e.client.DeleteProjectRoleWithResponse(ctx, uuid.MustParse(name))
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete project role %q", name), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
