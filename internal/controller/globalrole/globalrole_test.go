// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package globalrole

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/globalrole/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	roleName        = "Platform Admin"
	usersUpdateName = "ALL_USERS_UPDATE"
	roleID          = "8f1c2a3b-4d5e-4f60-8a7b-9c0d1e2f3a4b"
	usersUpdate     = "11111111-1111-4111-8111-111111111111"
	productCreate   = "22222222-2222-4222-8222-222222222222"
	projectsView    = "33333333-3333-4333-8333-333333333333"
	rolesPath       = "/api/v2/global-roles"
	rolePath        = rolesPath + "/" + roleID
	cataloguePath   = rolesPath + "/global-permissions"
	currentPath     = rolePath + "/global-permissions"
	bulkPath        = currentPath + "/bulk"
	firstPage       = "page=0&size=100"
	secondPage      = "page=1&size=100"
	editableRole    = `{"id":"` + roleID + `","name":"Platform Admin","description":"Runs the platform","isEditable":true,"totalUsersInRole":4}`
	builtInRole     = `{"id":"` + roleID + `","name":"Platform Admin","description":"Runs the platform","isEditable":false,"totalUsersInRole":4}`
)

var permissionIDs = map[string]string{
	usersUpdateName:  usersUpdate,
	"PRODUCT_CREATE": productCreate,
	"PROJECTS_VIEW":  projectsView,
}

type request struct {
	Method string
	Path   string
	Query  string
	Async  string
	Body   any
}

type reply struct {
	status int
	body   string
}

type fakeAPI struct {
	replies  map[string]reply
	received []request
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.GlobalRole] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Async: r.Header.Get("X-Irius-Async"), Body: body})
		key := r.Method + " " + r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		rep, ok := api.replies[key]
		if !ok {
			t.Errorf("unexpected request %s", key)
			rep = reply{status: http.StatusTeapot}
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func permissionPage(number, totalPages int, names ...string) string {
	items := make([]string, 0, len(names))
	for _, n := range names {
		items = append(items, fmt.Sprintf(`{"id":%q,"name":%q,"entity":"user"}`, permissionIDs[n], n))
	}
	return fmt.Sprintf(`{"_embedded":{"items":[%s]},"page":{"size":100,"number":%d,"totalElements":%d,"totalPages":%d}}`, strings.Join(items, ","), number, len(names), totalPages)
}

func ok(body string) reply {
	return reply{status: http.StatusOK, body: body}
}

func editableAPI(current ...string) *fakeAPI {
	return &fakeAPI{replies: map[string]reply{
		"GET " + rolePath:                         ok(editableRole),
		"GET " + cataloguePath + "?" + firstPage:  ok(permissionPage(0, 2, usersUpdateName, "PRODUCT_CREATE")),
		"GET " + cataloguePath + "?" + secondPage: ok(permissionPage(1, 2, "PROJECTS_VIEW")),
		"GET " + currentPath + "?" + firstPage:    ok(permissionPage(0, 1, current...)),
		"PUT " + rolePath:                         ok(editableRole),
		"POST " + bulkPath:                        ok(""),
		"DELETE " + bulkPath + "?permission=" + usersUpdate + "&permission=" + projectsView: ok(""),
	}}
}

func role(externalName string, permissions []string) *v1alpha1.GlobalRole {
	description := "Runs the platform"
	cr := &v1alpha1.GlobalRole{Spec: v1alpha1.GlobalRoleSpec{ForProvider: v1alpha1.GlobalRoleParameters{
		Name:        roleName,
		Description: &description,
		Permissions: permissions,
	}}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func editable(cr *v1alpha1.GlobalRole) *v1alpha1.GlobalRole {
	cr.Status.AtProvider = v1alpha1.GlobalRoleObservation{ID: roleID, IsEditable: true, TotalUsersInRole: 4}
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

var (
	getRole         = request{Method: http.MethodGet, Path: rolePath}
	getCatalogue    = request{Method: http.MethodGet, Path: cataloguePath, Query: firstPage}
	getCatalogueTwo = request{Method: http.MethodGet, Path: cataloguePath, Query: secondPage}
	getCurrent      = request{Method: http.MethodGet, Path: currentPath, Query: firstPage}
	putRole         = request{Method: http.MethodPut, Path: rolePath, Body: map[string]any{"name": roleName, "description": "Runs the platform"}}
)

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), role("", nil))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: {status: http.StatusNotFound, body: `{"status":404,"title":"Not Found"}`}}}
	got, err := connectTo(t, api).Observe(t.Context(), role(roleID, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, getRole)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: {status: http.StatusInternalServerError, body: `{"status":500,"title":"boom"}`}}}
	_, err := connectTo(t, api).Observe(t.Context(), role(roleID, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: {status: http.StatusNoContent}}}
	_, err := connectTo(t, api).Observe(t.Context(), role(roleID, nil))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}

func TestObserveMatchingPermissionsAcrossCataloguePagesIsUpToDate(t *testing.T) {
	api := editableAPI(usersUpdateName, "PROJECTS_VIEW")
	cr := role(roleID, []string{"PROJECTS_VIEW", usersUpdateName})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.GlobalRoleObservation{ID: roleID, IsEditable: true, TotalUsersInRole: 4}); cr.Status.AtProvider != want {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, getRole, getCatalogue, getCatalogueTwo, getCurrent)
}

func TestObservePermissionMissingRemotelyIsDrift(t *testing.T) {
	api := editableAPI(usersUpdateName)
	got, err := connectTo(t, api).Observe(t.Context(), role(roleID, []string{usersUpdateName, "PRODUCT_CREATE"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveUnknownPermissionIsAnErrorWithoutWrites(t *testing.T) {
	api := editableAPI(usersUpdateName)
	_, err := connectTo(t, api).Observe(t.Context(), role(roleID, []string{usersUpdateName, "MADE_UP_PERMISSION"}))
	if err == nil || !strings.Contains(err.Error(), "MADE_UP_PERMISSION") {
		t.Errorf("error = %v, want an error naming MADE_UP_PERMISSION", err)
	}
	for _, r := range api.received {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected write %s %s", r.Method, r.Path)
		}
	}
}

func TestObserveOmittedFieldsLateInitializeFromRemote(t *testing.T) {
	api := editableAPI("PROJECTS_VIEW", usersUpdateName)
	cr := &v1alpha1.GlobalRole{Spec: v1alpha1.GlobalRoleSpec{ForProvider: v1alpha1.GlobalRoleParameters{Name: roleName}}}
	meta.SetExternalName(cr, roleID)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	fp := cr.Spec.ForProvider
	if got := fp.Description; got == nil || *got != "Runs the platform" {
		t.Errorf("description = %v, want late-initialised from remote", got)
	}
	if want := []string{usersUpdateName, "PROJECTS_VIEW"}; !reflect.DeepEqual(fp.Permissions, want) {
		t.Errorf("permissions = %v, want %v", fp.Permissions, want)
	}
}

func TestEmptyPermissionsRemoveEveryRemotePermission(t *testing.T) {
	api := editableAPI(usersUpdateName, "PROJECTS_VIEW")
	cr := role(roleID, []string{})
	ext := connectTo(t, api)
	got, err := ext.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.Permissions == nil || len(cr.Spec.ForProvider.Permissions) != 0 {
		t.Errorf("permissions = %#v, want to stay explicitly empty", cr.Spec.ForProvider.Permissions)
	}
	api.received = nil
	if _, err := ext.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, putRole, getCatalogue, getCatalogueTwo, getCurrent,
		request{Method: http.MethodDelete, Path: bulkPath, Query: "permission=" + usersUpdate + "&permission=" + projectsView, Async: "false"})
}

func TestNonEditableRoleIsNeverComparedOrWritten(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: ok(builtInRole)}}
	cr := role(roleID, []string{"MADE_UP_PERMISSION"})
	cr.Spec.ForProvider.Name = "Renamed"
	ext := connectTo(t, api)
	got, err := ext.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.GlobalRoleObservation{ID: roleID, TotalUsersInRole: 4}); cr.Status.AtProvider != want {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	if _, err := ext.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := ext.Delete(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, getRole)
}

func TestCreatePostsRoleAndSetsExternalName(t *testing.T) {
	cases := map[string]struct {
		description *string
		want        map[string]any
	}{
		"WithDescription":    {description: new("Runs the platform"), want: map[string]any{"name": roleName, "description": "Runs the platform"}},
		"WithoutDescription": {want: map[string]any{"name": roleName}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"POST " + rolesPath: ok(editableRole)}}
			cr := role("", []string{usersUpdateName})
			cr.Spec.ForProvider.Description = tc.description
			if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			if got := meta.GetExternalName(cr); got != roleID {
				t.Errorf("external-name = %q, want %q", got, roleID)
			}
			assertReceived(t, api, request{Method: http.MethodPost, Path: rolesPath, Body: tc.want})
		})
	}
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"POST " + rolesPath: {status: http.StatusNoContent}}}
	cr := role("", nil)
	_, err := connectTo(t, api).Create(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external-name = %q, want it unset", got)
	}
}

func TestUpdatePutsRoleThenAssignsMissingPermissions(t *testing.T) {
	api := editableAPI(usersUpdateName)
	cr := editable(role(roleID, []string{usersUpdateName, "PRODUCT_CREATE"}))
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, putRole, getCatalogue, getCatalogueTwo, getCurrent,
		request{Method: http.MethodPost, Path: bulkPath, Async: "false", Body: map[string]any{"permissions": []any{productCreate}}})
}

func TestDelete(t *testing.T) {
	cases := map[string]struct {
		reply   reply
		wantErr bool
	}{
		"Deleted":     {reply: reply{status: http.StatusNoContent}},
		"NotFound":    {reply: reply{status: http.StatusNotFound, body: `{"status":404,"title":"Not Found"}`}},
		"ServerError": {reply: reply{status: http.StatusInternalServerError, body: `{"status":500,"title":"boom"}`}, wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"DELETE " + rolePath: tc.reply}}
			_, err := connectTo(t, api).Delete(t.Context(), editable(role(roleID, nil)))
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %t", err, tc.wantErr)
			}
			assertReceived(t, api, request{Method: http.MethodDelete, Path: rolePath})
		})
	}
}

func TestObserveRoleWithoutIsEditableIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: ok(`{"id":"` + roleID + `","name":"Platform Admin","description":"Runs the platform","totalUsersInRole":4}`)}}
	_, err := connectTo(t, api).Observe(t.Context(), role(roleID, nil))
	if err == nil || !strings.Contains(err.Error(), "200") {
		t.Errorf("error = %v, want an error naming HTTP 200", err)
	}
	assertReceived(t, api, getRole)
}

func TestObserveEmptyRemoteDescriptionMatchesOmittedDescription(t *testing.T) {
	api := editableAPI(usersUpdateName)
	api.replies["GET "+rolePath] = ok(`{"id":"` + roleID + `","name":"Platform Admin","description":"","isEditable":true,"totalUsersInRole":4}`)
	cr := role(roleID, []string{usersUpdateName})
	cr.Spec.ForProvider.Description = nil
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.Description != nil {
		t.Errorf("description = %q, want to stay omitted", *cr.Spec.ForProvider.Description)
	}
}

func TestObserveRoleWithoutNameIsDrift(t *testing.T) {
	api := editableAPI(usersUpdateName)
	api.replies["GET "+rolePath] = ok(`{"id":"` + roleID + `","description":"Runs the platform","isEditable":true,"totalUsersInRole":4}`)
	got, err := connectTo(t, api).Observe(t.Context(), role(roleID, []string{usersUpdateName}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObservePermissionPageWithoutPageMetadataIsAnError(t *testing.T) {
	items := `"_embedded":{"items":[{"id":"` + usersUpdate + `","name":"ALL_USERS_UPDATE"}]}`
	cases := map[string]string{
		"NoPage":       `{` + items + `}`,
		"NoNumber":     `{` + items + `,"page":{"size":100,"totalElements":1,"totalPages":1}}`,
		"NoTotalPages": `{` + items + `,"page":{"size":100,"number":0,"totalElements":1}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			api := editableAPI(usersUpdateName)
			api.replies["GET "+cataloguePath+"?"+firstPage] = ok(body)
			_, err := connectTo(t, api).Observe(t.Context(), role(roleID, []string{usersUpdateName}))
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
		})
	}
}

func TestObserveEmptySpecDescriptionMatchesAbsentRemoteDescription(t *testing.T) {
	api := editableAPI(usersUpdateName)
	api.replies["GET "+rolePath] = ok(`{"id":"` + roleID + `","name":"Platform Admin","isEditable":true,"totalUsersInRole":4}`)
	cr := role(roleID, []string{usersUpdateName})
	cr.Spec.ForProvider.Description = new("")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveEmptyPermissionsMatchRolePageWithoutItems(t *testing.T) {
	api := editableAPI()
	api.replies["GET "+currentPath+"?"+firstPage] = ok(`{"page":{"size":100,"number":0,"totalElements":0,"totalPages":0}}`)
	got, err := connectTo(t, api).Observe(t.Context(), role(roleID, []string{}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestCreateWithoutUsableIDIsAnError(t *testing.T) {
	cases := map[string]string{
		"Missing": `{}`,
		"NilUUID": `{"id":"00000000-0000-0000-0000-000000000000","name":"Platform Admin"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"POST " + rolesPath: ok(body)}}
			cr := role("", nil)
			_, err := connectTo(t, api).Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
			if got := meta.GetExternalName(cr); got != "" {
				t.Errorf("external-name = %q, want it unset", got)
			}
		})
	}
}

func TestUnreachableServerIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	ext := newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
	calls := map[string]func() error{
		"Observe": func() error { _, err := ext.Observe(t.Context(), role(roleID, nil)); return err },
		"Create":  func() error { _, err := ext.Create(t.Context(), role("", nil)); return err },
		"Update":  func() error { _, err := ext.Update(t.Context(), editable(role(roleID, nil))); return err },
		"Delete":  func() error { _, err := ext.Delete(t.Context(), editable(role(roleID, nil))); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); err == nil {
				t.Errorf("%s error = nil, want the connection failure", name)
			}
		})
	}
}

func TestObserveDeletingBuiltInRoleDoesNotExistWithoutRequest(t *testing.T) {
	api := &fakeAPI{}
	cr := role(roleID, nil)
	cr.Status.AtProvider = v1alpha1.GlobalRoleObservation{ID: roleID, TotalUsersInRole: 4}
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveDeletingNeverObservedRoleReadsTheRole(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + rolePath: ok(builtInRole)}}
	cr := role(roleID, nil)
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	assertReceived(t, api, getRole)
}
