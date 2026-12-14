// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package user

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/google/uuid"
	"sigs.k8s.io/controller-runtime/pkg/client"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/user/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const pageSize = 100

type external struct {
	kube   client.Client
	client *iriusrisk.ClientWithResponses
}

type response interface {
	StatusCode() int
	Status() string
	GetBody() []byte
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.User) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetUserWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get user %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get user %q: %s without a user body", id, resp.Status())
	}
	if remote.Enabled == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get user %q: %s without enabled", id, resp.Status())
	}
	roles, units, err := e.memberships(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	fp := &cr.Spec.ForProvider
	before := fp.DeepCopy()
	lateInitialize(fp, remote, roles, units)
	cr.Status.AtProvider.ID = id.String()
	cr.Status.AtProvider.Enabled = *remote.Enabled
	cr.Status.AtProvider.APITokenHint = kit.Value(kit.Value(remote.ApiToken).Hint)
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        upToDate(fp, remote, roles, units),
		ResourceLateInitialized: !reflect.DeepEqual(before, fp),
	}, nil
}

func lateInitialize(fp *v1alpha1.UserParameters, remote *iriusrisk.GetUserResponse, roles, units map[string]bool) {
	if fp.ShowOnboarding == nil {
		fp.ShowOnboarding = remote.ShowOnboarding
	}
	if fp.ShowLibraryNotifications == nil {
		fp.ShowLibraryNotifications = remote.ShowLibraryNotifications
	}
	if fp.GlobalRoles == nil {
		fp.GlobalRoles = slices.Sorted(maps.Keys(roles))
	}
	if fp.BusinessUnits == nil {
		fp.BusinessUnits = slices.Sorted(maps.Keys(units))
	}
}

func upToDate(fp *v1alpha1.UserParameters, remote *iriusrisk.GetUserResponse, roles, units map[string]bool) bool {
	return equal(&fp.Username, remote.Username) &&
		equal(&fp.FirstName, remote.FirstName) &&
		equal(&fp.LastName, remote.LastName) &&
		equal(&fp.Email, remote.Email) &&
		equal(&fp.PasswordExpired, remote.PasswordExpired) &&
		fp.Enabled == *remote.Enabled &&
		(fp.ShowOnboarding == nil || equal(fp.ShowOnboarding, remote.ShowOnboarding)) &&
		(fp.ShowLibraryNotifications == nil || equal(fp.ShowLibraryNotifications, remote.ShowLibraryNotifications)) &&
		maps.Equal(set(fp.GlobalRoles), roles) &&
		maps.Equal(set(fp.BusinessUnits), units)
}

func equal[T comparable](spec, remote *T) bool {
	return remote != nil && *spec == *remote
}

func set(ids []string) map[string]bool {
	s := map[string]bool{}
	for _, id := range ids {
		s[uuid.MustParse(id).String()] = true
	}
	return s
}

func missing(want, have map[string]bool) []uuid.UUID {
	var ids []uuid.UUID
	for _, id := range slices.Sorted(maps.Keys(want)) {
		if !have[id] {
			ids = append(ids, uuid.MustParse(id))
		}
	}
	return ids
}

func (e *external) memberships(ctx context.Context, id uuid.UUID) (roles, units map[string]bool, err error) {
	action := fmt.Sprintf("list global roles of user %q", id)
	roleIDs, err := kit.Walk(ctx, action, func(ctx context.Context, page int) (kit.Page[uuid.UUID], error) {
		resp, err := e.client.GetUserGlobalRolesWithResponse(ctx, id, &iriusrisk.GetUserGlobalRolesParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		if err := kit.CheckStatus(action, resp); err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		if resp.HALJSON200 == nil {
			return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot %s: %s without a global role page", action, resp.Status())
		}
		var ids []uuid.UUID
		for _, r := range kit.Value(kit.Value(resp.HALJSON200.UnderscoreEmbedded).Items) {
			if r.Id == nil {
				return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot %s: %s with a global role without an id", action, resp.Status())
			}
			ids = append(ids, *r.Id)
		}
		return kit.Page[uuid.UUID]{Items: ids, Meta: resp.HALJSON200.Page, Status: resp.Status()}, nil
	})
	if err != nil {
		return nil, nil, err
	}
	action = fmt.Sprintf("list business units of user %q", id)
	unitIDs, err := kit.Walk(ctx, action, func(ctx context.Context, page int) (kit.Page[uuid.UUID], error) {
		resp, err := e.client.GetUserBusinessUnitsWithResponse(ctx, id, &iriusrisk.GetUserBusinessUnitsParams{Page: &page, Size: new(pageSize)})
		if err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		if err := kit.CheckStatus(action, resp); err != nil {
			return kit.Page[uuid.UUID]{}, err
		}
		if resp.HALJSON200 == nil {
			return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot %s: %s without a business unit page", action, resp.Status())
		}
		var ids []uuid.UUID
		for _, u := range kit.Value(kit.Value(resp.HALJSON200.UnderscoreEmbedded).Items) {
			if u.Id == nil {
				return kit.Page[uuid.UUID]{}, fmt.Errorf("cannot %s: %s with a business unit without an id", action, resp.Status())
			}
			ids = append(ids, *u.Id)
		}
		return kit.Page[uuid.UUID]{Items: ids, Meta: resp.HALJSON200.Page, Status: resp.Status()}, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return members(roleIDs), members(unitIDs), nil
}

func members(ids []uuid.UUID) map[string]bool {
	s := map[string]bool{}
	for _, id := range ids {
		s[id.String()] = true
	}
	return s
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.User) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	password, err := kit.SecretValue(ctx, e.kube, cr.GetNamespace(), fp.PasswordSecretRef)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	resp, err := e.client.CreateUserWithResponse(ctx, iriusrisk.CreateUserRequest{
		Username:        fp.Username,
		FirstName:       fp.FirstName,
		LastName:        fp.LastName,
		Email:           fp.Email,
		Password:        string(password),
		PasswordExpired: fp.PasswordExpired,
	})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create user %q", fp.Username), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil || kit.Value(resp.HALJSON200.Id) == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create user %q: %s without a user id", fp.Username, resp.Status())
	}
	id := *resp.HALJSON200.Id
	meta.SetExternalName(cr, id.String())
	cr.Status.AtProvider.PasswordHash = kit.Hash(password)
	if !fp.Enabled {
		return managed.ExternalCreation{}, e.setEnabled(ctx, id, false)
	}
	return managed.ExternalCreation{}, nil
}

func (e *external) setEnabled(ctx context.Context, id uuid.UUID, enabled bool) error {
	var resp response
	var err error
	action := "disable"
	if enabled {
		action = "enable"
		resp, err = e.client.EnableUserWithResponse(ctx, id)
	} else {
		resp, err = e.client.DisableUserWithResponse(ctx, id)
	}
	if err != nil {
		return err
	}
	return kit.CheckStatus(fmt.Sprintf("%s user %q", action, id), resp)
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.User) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	fp := cr.Spec.ForProvider
	resp, err := e.client.UpdateUserWithResponse(ctx, id, iriusrisk.UpdateUserRequest{
		FirstName:                fp.FirstName,
		LastName:                 fp.LastName,
		Email:                    fp.Email,
		PasswordExpired:          fp.PasswordExpired,
		ShowOnboarding:           fp.ShowOnboarding,
		ShowLibraryNotifications: fp.ShowLibraryNotifications,
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update user %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	if fp.Enabled != cr.Status.AtProvider.Enabled {
		if err := e.setEnabled(ctx, id, fp.Enabled); err != nil {
			return managed.ExternalUpdate{}, err
		}
	}
	roles, units, err := e.memberships(ctx, id)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	steps := []struct {
		action string
		ids    []uuid.UUID
		call   func(member uuid.UUID) (response, error)
	}{
		{"add user %q to global role %q", missing(set(fp.GlobalRoles), roles), func(m uuid.UUID) (response, error) {
			return e.client.AddUserToGlobalRoleWithResponse(ctx, id, m)
		}},
		{"remove user %q from global role %q", missing(roles, set(fp.GlobalRoles)), func(m uuid.UUID) (response, error) {
			return e.client.DeleteUserGlobalRoleWithResponse(ctx, id, m)
		}},
		{"add user %q to business unit %q", missing(set(fp.BusinessUnits), units), func(m uuid.UUID) (response, error) {
			return e.client.AddUserBusinessUnitWithResponse(ctx, id, m)
		}},
		{"remove user %q from business unit %q", missing(units, set(fp.BusinessUnits)), func(m uuid.UUID) (response, error) {
			return e.client.DeleteBusinessUnitsUsersWithResponse(ctx, id, m)
		}},
	}
	for _, step := range steps {
		for _, m := range step.ids {
			resp, err := step.call(m)
			if err != nil {
				return managed.ExternalUpdate{}, err
			}
			if err := kit.CheckStatus(fmt.Sprintf(step.action, id, m), resp); err != nil {
				return managed.ExternalUpdate{}, err
			}
		}
	}
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.User) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteUserWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete user %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
