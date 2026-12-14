// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package projectrole

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/projectrole/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	roleID        = "52ce06fa-551a-11ed-bdc3-0242ac120002"
	threatID      = "11111111-1111-4111-8111-111111111111"
	countermeasID = "22222222-2222-4222-8222-222222222222"
	archViewID    = "33333333-3333-4333-8333-333333333333"
	rolesPath     = "/api/v2/project-roles"
	rolePath      = rolesPath + "/" + roleID
	cataloguePath = rolesPath + "/permissions"
	currentPath   = rolePath + "/permissions"
	bulkPath      = currentPath + "/bulk"
	firstPage     = "page=0&size=100"
	secondPage    = "page=1&size=100"
	roleName      = "Threat Modeler"
	threatUpdate  = "THREAT_UPDATE"
)

type request struct {
	Method string
	Path   string
	Query  string
	Async  string
	Body   map[string]any
}

type response struct {
	status int
	body   string
}

type fakeAPI struct {
	responses map[string]response
	received  []request
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.ProjectRole] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Async: r.Header.Get("X-Irius-Async"), Body: body})
		key := r.Method + " " + r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		resp, ok := api.responses[key]
		if !ok {
			t.Errorf("unexpected request %s", key)
			resp = response{status: http.StatusInternalServerError}
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(resp.status)
		_, _ = io.WriteString(w, resp.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func ptr[T any](v T) *T {
	return &v
}

func projectRole(externalName string, description *string, permissions []string) *v1alpha1.ProjectRole {
	cr := &v1alpha1.ProjectRole{Spec: v1alpha1.ProjectRoleSpec{ForProvider: v1alpha1.ProjectRoleParameters{
		Name:        roleName,
		Description: description,
		Permissions: permissions,
	}}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func observed(editable bool) *v1alpha1.ProjectRole {
	cr := projectRole(roleID, ptr("Models threats"), []string{threatUpdate})
	cr.Status.AtProvider = v1alpha1.ProjectRoleObservation{ID: roleID, IsEditable: &editable}
	return cr
}

func role(editable bool) response {
	e := "true"
	if !editable {
		e = "false"
	}
	return response{status: http.StatusOK, body: `{"id":"` + roleID + `","name":"Threat Modeler","description":"Models threats","isEditable":` + e + `}`}
}

func permissionPage(number, totalPages int, items ...string) response {
	return response{status: http.StatusOK, body: `{"_embedded":{"items":[` + strings.Join(items, ",") + `]},"page":{"size":100,"number":` + strconv.Itoa(number) + `,"totalPages":` + strconv.Itoa(totalPages) + `}}`}
}

func permission(id, name string) string {
	return `{"id":"` + id + `","name":"` + name + `","entity":"project"}`
}

var (
	threat         = permission(threatID, threatUpdate)
	countermeasure = permission(countermeasID, "COUNTERMEASURE_UPDATE")
	archView       = permission(archViewID, "ARCHITECTURE_VIEW")

	getRole        = request{Method: http.MethodGet, Path: rolePath}
	getCatalogue0  = request{Method: http.MethodGet, Path: cataloguePath, Query: firstPage}
	getCatalogue1  = request{Method: http.MethodGet, Path: cataloguePath, Query: secondPage}
	getCurrent     = request{Method: http.MethodGet, Path: currentPath, Query: firstPage}
	catalogueReads = []request{getCatalogue0, getCatalogue1}
)

func withCatalogue(responses map[string]response) map[string]response {
	responses["GET "+cataloguePath+"?"+firstPage] = permissionPage(0, 2, threat, countermeasure)
	responses["GET "+cataloguePath+"?"+secondPage] = permissionPage(1, 2, archView)
	return responses
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func concat(groups ...[]request) []request {
	var all []request
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole("", nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"GET " + rolePath: {status: http.StatusNotFound, body: `{"status":404}`}}}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"GET " + rolePath: {status: http.StatusInternalServerError, body: `{"status":500}`}}}
	_, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"GET " + rolePath: {status: http.StatusNoContent}}}
	_, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}

func TestObserveMatchingPermissionsAcrossCataloguePagesIsUpToDate(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat, archView),
	})}
	cr := projectRole(roleID, ptr("Models threats"), []string{"ARCHITECTURE_VIEW", threatUpdate})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.ProjectRoleObservation{ID: roleID, IsEditable: ptr(true)}); !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.Available().Reason {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, concat([]request{getRole}, catalogueReads, []request{getCurrent})...)
}

func TestObservePermissionMissingRemotelyIsDrift(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
	})}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{threatUpdate, "COUNTERMEASURE_UPDATE"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveUnknownPermissionIsAnErrorWithoutWrites(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
	})}
	_, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{threatUpdate, "NOT_A_PERMISSION"}))
	if err == nil || !strings.Contains(err.Error(), "NOT_A_PERMISSION") {
		t.Errorf("error = %v, want an error naming NOT_A_PERMISSION", err)
	}
	for _, r := range api.received {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected write %s %s", r.Method, r.Path)
		}
	}
}

func TestObserveOmittedFieldsLateInitialize(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat, archView),
	})}
	cr := projectRole(roleID, nil, nil)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.ProjectRoleParameters{Name: roleName, Description: ptr("Models threats"), Permissions: []string{"ARCHITECTURE_VIEW", threatUpdate}}); !reflect.DeepEqual(cr.Spec.ForProvider, want) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, want)
	}
}

func TestObserveEmptyPermissionsAgainstRemotePermissionsIsDrift(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
	})}
	cr := projectRole(roleID, ptr("Models threats"), []string{})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.Permissions == nil || len(cr.Spec.ForProvider.Permissions) != 0 {
		t.Errorf("permissions = %#v, want the explicit empty list kept", cr.Spec.ForProvider.Permissions)
	}
}

func TestObserveNotEditableIsUpToDateWithoutPermissionReads(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"GET " + rolePath: role(false)}}
	cr := projectRole(roleID, ptr("Models threats"), []string{"NOT_A_PERMISSION"})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.ProjectRoleObservation{ID: roleID, IsEditable: ptr(false)}); !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.Available().Reason {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, getRole)
}

func TestCreateSetsExternalName(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"POST " + rolesPath: role(true)}}
	cr := projectRole("", ptr("Models threats"), []string{threatUpdate})
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != roleID {
		t.Errorf("external name = %q, want %q", got, roleID)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: rolesPath, Body: map[string]any{"name": roleName, "description": "Models threats"}})
}

func TestCreateOmitsUnsetDescription(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"POST " + rolesPath: role(true)}}
	if _, err := connectTo(t, api).Create(t.Context(), projectRole("", nil, nil)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: rolesPath, Body: map[string]any{"name": roleName}})
}

func TestUpdateSendsPutThenBulkAssign(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"PUT " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
		"POST " + bulkPath:                     {status: http.StatusOK},
	})}
	cr := observed(true)
	cr.Spec.ForProvider.Permissions = []string{threatUpdate, "ARCHITECTURE_VIEW"}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, concat(
		[]request{{Method: http.MethodPut, Path: rolePath, Body: map[string]any{"name": roleName, "description": "Models threats"}}},
		catalogueReads,
		[]request{getCurrent, {Method: http.MethodPost, Path: bulkPath, Async: "false", Body: map[string]any{"permissions": []any{archViewID}}}},
	)...)
}

func TestUpdateEmptyPermissionsUnassignsAll(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"PUT " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat, countermeasure),
		"DELETE " + bulkPath + "?permission=" + threatID + "&permission=" + countermeasID: {status: http.StatusOK},
	})}
	cr := observed(true)
	cr.Spec.ForProvider.Description = nil
	cr.Spec.ForProvider.Permissions = []string{}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, concat(
		[]request{{Method: http.MethodPut, Path: rolePath, Body: map[string]any{"name": roleName, "description": ""}}},
		catalogueReads,
		[]request{getCurrent, {Method: http.MethodDelete, Path: bulkPath, Query: "permission=" + threatID + "&permission=" + countermeasID, Async: "false"}},
	)...)
}

func TestUpdateNotEditableMakesNoCalls(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Update(t.Context(), observed(false)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestDeleteNotEditableMakesNoCalls(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(false)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestDeleteSendsDelete(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"DELETE " + rolePath: {status: http.StatusNoContent}}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(true)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: rolePath})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"DELETE " + rolePath: {status: http.StatusNotFound, body: `{"status":404}`}}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(true)); err != nil {
		t.Errorf("error = %v, want nil", err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"DELETE " + rolePath: {status: http.StatusInternalServerError, body: `{"status":500}`}}}
	_, err := connectTo(t, api).Delete(t.Context(), observed(true))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveRoleWithoutPermissionsMatchesEmptyList(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: {status: http.StatusOK, body: `{"page":{"size":100,"number":0,"totalPages":0}}`},
	})}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveRoleWithoutIsEditableIsAnError(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{"GET " + rolePath: {status: http.StatusOK, body: `{"id":"` + roleID + `","name":"Threat Modeler"}`}}}
	_, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "200") {
		t.Errorf("error = %v, want an error naming HTTP 200", err)
	}
}

func TestObserveRemoteEmptyDescriptionIsNotLateInitializedAndMatchesUnset(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      {status: http.StatusOK, body: `{"id":"` + roleID + `","name":"Threat Modeler","description":"","isEditable":true}`},
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
	})}
	cr := projectRole(roleID, nil, []string{threatUpdate})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.Description != nil {
		t.Errorf("description = %q, want it left unset", *cr.Spec.ForProvider.Description)
	}
}

func TestObserveRoleWithoutNameIsDrift(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      {status: http.StatusOK, body: `{"id":"` + roleID + `","description":"Models threats","isEditable":true}`},
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
	})}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{threatUpdate}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestCreateResponseWithoutIDIsAnError(t *testing.T) {
	for name, body := range map[string]string{"missing": `{}`, "nil": `{"id":"00000000-0000-0000-0000-000000000000"}`} {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{responses: map[string]response{"POST " + rolesPath: {status: http.StatusOK, body: body}}}
			cr := projectRole("", nil, nil)
			_, err := connectTo(t, api).Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
			if got := meta.GetExternalName(cr); got != "" {
				t.Errorf("external name = %q, want none", got)
			}
		})
	}
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.ProjectRole] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Observe(t.Context(), projectRole(roleID, nil, nil)); err == nil {
		t.Error("error = nil, want a connection error")
	}
}

func TestCreateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Create(t.Context(), projectRole("", nil, nil)); err == nil {
		t.Error("error = nil, want a connection error")
	}
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Update(t.Context(), observed(true)); err == nil {
		t.Error("error = nil, want a connection error")
	}
}

func TestDeleteUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Delete(t.Context(), observed(true)); err == nil {
		t.Error("error = nil, want a connection error")
	}
}

func TestObservePermissionPageWithoutPagingIsAnError(t *testing.T) {
	cases := map[string]map[string]response{
		"catalogue without page": {
			"GET " + rolePath:                        role(true),
			"GET " + cataloguePath + "?" + firstPage: {status: http.StatusOK, body: `{"_embedded":{"items":[` + threat + `]}}`},
		},
		"current without totalPages": withCatalogue(map[string]response{
			"GET " + rolePath:                      role(true),
			"GET " + currentPath + "?" + firstPage: {status: http.StatusOK, body: `{"_embedded":{"items":[` + threat + `]},"page":{"size":100,"number":0}}`},
		}),
	}
	for name, responses := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := connectTo(t, &fakeAPI{responses: responses}).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{threatUpdate}))
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
		})
	}
}

func TestObserveEmptyAndAbsentDescriptionsMatch(t *testing.T) {
	for name, tc := range map[string]struct {
		spec   *string
		remote string
	}{
		"empty spec, absent remote": {spec: ptr(""), remote: ``},
		"nil spec, absent remote":   {spec: nil, remote: ``},
		"empty spec, empty remote":  {spec: ptr(""), remote: `"description":"",`},
	} {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{responses: withCatalogue(map[string]response{
				"GET " + rolePath:                      {status: http.StatusOK, body: `{"id":"` + roleID + `","name":"Threat Modeler",` + tc.remote + `"isEditable":true}`},
				"GET " + currentPath + "?" + firstPage: permissionPage(0, 1, threat),
			})}
			got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, tc.spec, []string{threatUpdate}))
			if err != nil {
				t.Fatal(err)
			}
			if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
				t.Errorf("observation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestObserveEmptyPermissionsMatchEmptyRemoteSet(t *testing.T) {
	api := &fakeAPI{responses: withCatalogue(map[string]response{
		"GET " + rolePath:                      role(true),
		"GET " + currentPath + "?" + firstPage: permissionPage(0, 1),
	})}
	got, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{}))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveDeletingBuiltInRoleDoesNotExistWithoutRequest(t *testing.T) {
	api := &fakeAPI{}
	cr := observed(false)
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

func TestObservePermissionPageWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{responses: map[string]response{
		"GET " + rolePath:                        role(true),
		"GET " + cataloguePath + "?" + firstPage: {status: http.StatusNoContent},
	}}
	_, err := connectTo(t, api).Observe(t.Context(), projectRole(roleID, ptr("Models threats"), []string{threatUpdate}))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}
