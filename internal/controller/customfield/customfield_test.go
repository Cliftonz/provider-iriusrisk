// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package customfield

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/customfield/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	fieldID     = "1f704e33-3b9e-4815-819e-573b9cf2d47b"
	typeID      = "9fc28008-434f-4b6a-8bce-76679922b923"
	otherTypeID = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	groupID     = "5d4c3b2a-1f0e-4d9c-8b7a-6f5e4d3c2b1a"
	afterID     = "19b65485-4370-454d-9c91-eaad7f4d7a4b"
	nilUUID     = "00000000-0000-0000-0000-000000000000"
	fieldPath   = "/api/v2/custom-fields/" + fieldID
	fieldsPath  = "/api/v2/custom-fields"
	typesPath   = "/api/v2/custom-fields/types"
	remoteBody  = `{"id":"` + fieldID + `","name":"Data Owner","referenceId":"data-owner","entity":"project",` +
		`"type":{"id":"` + typeID + `","name":"Text","multiSelectable":false},"description":"Who owns the data",` +
		`"required":false,"visible":true,"editable":true,"exportable":true,"defaultValue":"nobody","maxSize":255,` +
		`"regexValidator":".*","group":{"id":"` + groupID + `","name":"Ownership"},"provider":"custom","after":"` + afterID + `","usages":5}`
	problem = `{"status":500,"title":"Internal Server Error","detail":"boom"}`
)

type client = managed.TypedExternalClient[*v1alpha1.CustomField]

type request struct {
	Method string
	Path   string
	Query  string
	Body   map[string]any
}

type reply struct {
	status int
	body   string
}

type fakeAPI struct {
	routes   map[string]reply
	received []request
}

func route(method, path, query string) string {
	return method + " " + path + "?" + query
}

func pageQuery(page int) string {
	return fmt.Sprintf("page=%d&size=100", page)
}

func typesPage(number, totalPages int, idEqualsName ...string) string {
	items := make([]string, len(idEqualsName))
	for i, t := range idEqualsName {
		id, name, _ := strings.Cut(t, "=")
		items[i] = `{"id":"` + id + `","name":"` + name + `"}`
	}
	return fmt.Sprintf(`{"_embedded":{"items":[%s]},"page":{"size":100,"number":%d,"totalElements":%d,"totalPages":%d}}`, strings.Join(items, ","), number, len(idEqualsName), totalPages)
}

func singleTypesPage() reply {
	return reply{http.StatusOK, typesPage(0, 1, otherTypeID+"=Date", typeID+"=Text")}
}

func without(body string, fragments ...string) string {
	for _, f := range fragments {
		body = strings.Replace(body, f, "", 1)
	}
	return body
}

func connectTo(t *testing.T, api *fakeAPI) client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		query := r.URL.Query().Encode()
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: query, Body: body})
		rep, ok := api.routes[route(r.Method, r.URL.Path, query)]
		if !ok {
			rep = reply{http.StatusTeapot, `{"detail":"unexpected request"}`}
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func unreachable(t *testing.T) client {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func customField(externalName string, fp v1alpha1.CustomFieldParameters) *v1alpha1.CustomField {
	cr := &v1alpha1.CustomField{Spec: v1alpha1.CustomFieldSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func requiredSpec() v1alpha1.CustomFieldParameters {
	return v1alpha1.CustomFieldParameters{Name: "Data Owner", ReferenceID: "data-owner", Entity: "project", Type: "Text"}
}

func fullSpec() v1alpha1.CustomFieldParameters {
	p := requiredSpec()
	p.Description = new("Who owns the data")
	p.Required = new(false)
	p.Visible = new(true)
	p.Editable = new(true)
	p.Exportable = new(true)
	p.DefaultValue = new("nobody")
	p.MaxSize = new(int32(255))
	p.RegexValidator = new(".*")
	p.GroupID = new(groupID)
	p.After = new(afterID)
	return p
}

func observing(cr *v1alpha1.CustomField) func(context.Context, client) error {
	return func(ctx context.Context, c client) error {
		_, err := c.Observe(ctx, cr)
		return err
	}
}

func creating(cr *v1alpha1.CustomField) func(context.Context, client) error {
	return func(ctx context.Context, c client) error {
		_, err := c.Create(ctx, cr)
		return err
	}
}

func updating(cr *v1alpha1.CustomField) func(context.Context, client) error {
	return func(ctx context.Context, c client) error {
		_, err := c.Update(ctx, cr)
		return err
	}
}

func deleting(cr *v1alpha1.CustomField) func(context.Context, client) error {
	return func(ctx context.Context, c client) error {
		_, err := c.Delete(ctx, cr)
		return err
	}
}

type errorCase struct {
	routes map[string]reply
	call   func(context.Context, client) error
	want   []string
}

func runErrorCases(t *testing.T, cases map[string]errorCase) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.call(t.Context(), connectTo(t, &fakeAPI{routes: tc.routes}))
			if err == nil {
				t.Fatalf("error = nil, want an error containing %q", tc.want)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error = %v, want it to contain %q", err, w)
				}
			}
		})
	}
}

func observeRoutes(body string) map[string]reply {
	return map[string]reply{
		route(http.MethodGet, fieldPath, ""):           {http.StatusOK, body},
		route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
	}
}

func typesRoutes(body string) map[string]reply {
	return map[string]reply{route(http.MethodGet, typesPath, pageQuery(0)): {http.StatusOK, body}}
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func getRequest(path, query string) request {
	return request{Method: http.MethodGet, Path: path, Query: query}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), customField("", fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveExternalNameThatIsNotAUUIDIsAnError(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Observe(t.Context(), customField("data-owner", fullSpec())); err == nil {
		t.Error("error = nil, want an error for an external name that is not a UUID")
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{routes: map[string]reply{
		route(http.MethodGet, fieldPath, ""): {http.StatusNotFound, `{"status":404,"title":"Not Found"}`},
	}}
	got, err := connectTo(t, api).Observe(t.Context(), customField(fieldID, fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, getRequest(fieldPath, ""))
}

func TestErrorStatusIsAnErrorCarryingStatusAndBody(t *testing.T) {
	runErrorCases(t, map[string]errorCase{
		"ObserveCustomField": {
			routes: map[string]reply{route(http.MethodGet, fieldPath, ""): {http.StatusInternalServerError, problem}},
			call:   observing(customField(fieldID, fullSpec())),
			want:   []string{"500", "boom"},
		},
		"ListTypes": {
			routes: map[string]reply{route(http.MethodGet, typesPath, pageQuery(0)): {http.StatusInternalServerError, problem}},
			call:   creating(customField("", requiredSpec())),
			want:   []string{"500", "boom"},
		},
		"CreateCustomField": {
			routes: map[string]reply{
				route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
				route(http.MethodPost, fieldsPath, ""):         {http.StatusBadRequest, `{"status":400,"detail":"bad referenceId"}`},
			},
			call: creating(customField("", requiredSpec())),
			want: []string{"400", "bad referenceId"},
		},
		"UpdateCustomField": {
			routes: map[string]reply{
				route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
				route(http.MethodPut, fieldPath, ""):           {http.StatusBadRequest, `{"status":400,"detail":"bad name"}`},
			},
			call: updating(customField(fieldID, fullSpec())),
			want: []string{"400", "bad name"},
		},
		"DeleteCustomField": {
			routes: map[string]reply{route(http.MethodDelete, fieldPath, ""): {http.StatusInternalServerError, problem}},
			call:   deleting(customField(fieldID, fullSpec())),
			want:   []string{"500", "boom"},
		},
	})
}

func TestObserveMatchingFieldIsUpToDateAndRecordsAtProvider(t *testing.T) {
	api := &fakeAPI{routes: observeRoutes(remoteBody)}
	cr := customField(fieldID, fullSpec())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	wantAt := v1alpha1.CustomFieldObservation{ID: fieldID, TypeID: typeID, Provider: "custom", Usages: new(int32(5))}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, wantAt)
	}
}

func TestObserveRequiredDriftIsNotUpToDate(t *testing.T) {
	spec := fullSpec()
	spec.Required = new(true)
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(remoteBody)}).Observe(t.Context(), customField(fieldID, spec))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists || got.ResourceUpToDate {
		t.Errorf("observation = %+v, want existing and not up to date", got)
	}
}

func TestObserveTypeDriftIsNotUpToDate(t *testing.T) {
	spec := fullSpec()
	spec.Type = "Date"
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(remoteBody)}).Observe(t.Context(), customField(fieldID, spec))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists || got.ResourceUpToDate {
		t.Errorf("observation = %+v, want existing and not up to date", got)
	}
}

func TestObserveAdoptedFieldWithDifferentReferenceIDIsAnError(t *testing.T) {
	spec := fullSpec()
	spec.ReferenceID = "data-steward"
	runErrorCases(t, map[string]errorCase{
		"Observe": {
			routes: observeRoutes(remoteBody),
			call:   observing(customField(fieldID, spec)),
			want:   []string{`"data-owner"`, `"data-steward"`},
		},
	})
}

func TestSuccessWithoutBodyIsAnErrorNamingTheStatus(t *testing.T) {
	runErrorCases(t, map[string]errorCase{
		"ObserveCustomField": {
			routes: map[string]reply{route(http.MethodGet, fieldPath, ""): {http.StatusNoContent, ""}},
			call:   observing(customField(fieldID, fullSpec())),
			want:   []string{"204"},
		},
		"ListTypes": {
			routes: map[string]reply{route(http.MethodGet, typesPath, pageQuery(0)): {http.StatusNoContent, ""}},
			call:   creating(customField("", requiredSpec())),
			want:   []string{"204"},
		},
		"CreateCustomField": {
			routes: map[string]reply{
				route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
				route(http.MethodPost, fieldsPath, ""):         {http.StatusNoContent, ""},
			},
			call: creating(customField("", requiredSpec())),
			want: []string{"204"},
		},
	})
}

func TestSuccessWithIncompleteBodyIsAnErrorNamingTheStatus(t *testing.T) {
	textItem := `{"_embedded":{"items":[{"id":"` + typeID + `","name":"Text"}]}`
	runErrorCases(t, map[string]errorCase{
		"ObserveWithoutType": {
			routes: map[string]reply{route(http.MethodGet, fieldPath, ""): {http.StatusOK, without(remoteBody, `"type":{"id":"`+typeID+`","name":"Text","multiSelectable":false},`)}},
			call:   observing(customField(fieldID, fullSpec())),
			want:   []string{"200"},
		},
		"ObserveWithoutTypeID": {
			routes: map[string]reply{route(http.MethodGet, fieldPath, ""): {http.StatusOK, without(remoteBody, `"id":"`+typeID+`",`)}},
			call:   observing(customField(fieldID, fullSpec())),
			want:   []string{"200"},
		},
		"ObserveWithoutReferenceID": {
			routes: map[string]reply{route(http.MethodGet, fieldPath, ""): {http.StatusOK, without(remoteBody, `"referenceId":"data-owner",`)}},
			call:   observing(customField(fieldID, fullSpec())),
			want:   []string{"200", "without a referenceId"},
		},
		"CreateWithoutID": {
			routes: map[string]reply{
				route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
				route(http.MethodPost, fieldsPath, ""):         {http.StatusOK, `{"name":"Data Owner"}`},
			},
			call: creating(customField("", requiredSpec())),
			want: []string{"200"},
		},
		"CreateWithNilID": {
			routes: map[string]reply{
				route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
				route(http.MethodPost, fieldsPath, ""):         {http.StatusOK, `{"id":"` + nilUUID + `","name":"Data Owner"}`},
			},
			call: creating(customField("", requiredSpec())),
			want: []string{"200"},
		},
		"TypesPageWithoutPage": {
			routes: typesRoutes(textItem + `}`),
			call:   creating(customField("", requiredSpec())),
			want:   []string{"200"},
		},
		"TypesPageWithoutNumber": {
			routes: typesRoutes(textItem + `,"page":{"size":100,"totalPages":1}}`),
			call:   creating(customField("", requiredSpec())),
			want:   []string{"200"},
		},
		"TypesPageWithoutTotalPages": {
			routes: typesRoutes(textItem + `,"page":{"size":100,"number":0}}`),
			call:   creating(customField("", requiredSpec())),
			want:   []string{"200"},
		},
		"MatchingTypeWithoutID": {
			routes: typesRoutes(`{"_embedded":{"items":[{"name":"Text"}]},"page":{"size":100,"number":0,"totalPages":1}}`),
			call:   creating(customField("", requiredSpec())),
			want:   []string{"200", `"Text"`},
		},
	})
}

func TestObserveEmptyRemoteStringsMatchUnsetSpecWithoutLateInitialization(t *testing.T) {
	empty := strings.Replace(remoteBody, `"description":"Who owns the data"`, `"description":""`, 1)
	empty = strings.Replace(empty, `"defaultValue":"nobody"`, `"defaultValue":""`, 1)
	empty = strings.Replace(empty, `"regexValidator":".*"`, `"regexValidator":""`, 1)
	spec := fullSpec()
	spec.Description, spec.DefaultValue, spec.RegexValidator = nil, nil, nil
	cr := customField(fieldID, spec)
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(empty)}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, spec) {
		t.Errorf("forProvider = %+v, want unchanged %+v", cr.Spec.ForProvider, spec)
	}
}

func TestObserveExplicitEmptySpecStringsMatchAbsentRemote(t *testing.T) {
	absent := without(remoteBody, `"description":"Who owns the data",`, `"defaultValue":"nobody",`, `"regexValidator":".*",`)
	spec := fullSpec()
	spec.Description, spec.DefaultValue, spec.RegexValidator = new(""), new(""), new("")
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(absent)}).Observe(t.Context(), customField(fieldID, spec))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestUnreachableServerIsAnError(t *testing.T) {
	cases := map[string]func(context.Context, client) error{
		"Observe": observing(customField(fieldID, fullSpec())),
		"Create":  creating(customField("", fullSpec())),
		"Update":  updating(customField(fieldID, fullSpec())),
		"Delete":  deleting(customField(fieldID, fullSpec())),
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			if err := call(t.Context(), unreachable(t)); err == nil {
				t.Error("error = nil, want a connection error")
			}
		})
	}
}

func TestObserveLateInitializesDescriptionAndGroupID(t *testing.T) {
	spec := fullSpec()
	spec.Description, spec.GroupID = nil, nil
	cr := customField(fieldID, spec)
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(remoteBody)}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, fullSpec()) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, fullSpec())
	}
}

func TestObserveUngroupedFieldWithoutGroupIDOrAfterIsUpToDate(t *testing.T) {
	ungrouped := without(remoteBody, `"group":{"id":"`+groupID+`","name":"Ownership"},`, `,"after":"`+afterID+`"`)
	spec := fullSpec()
	spec.GroupID, spec.After = nil, nil
	cr := customField(fieldID, spec)
	got, err := connectTo(t, &fakeAPI{routes: observeRoutes(ungrouped)}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.GroupID != nil || cr.Spec.ForProvider.After != nil {
		t.Errorf("groupId = %v, after = %v, want both unset", cr.Spec.ForProvider.GroupID, cr.Spec.ForProvider.After)
	}
}

func TestObserveTypeNameWithTwoMatchesIsAnError(t *testing.T) {
	runErrorCases(t, map[string]errorCase{
		"Observe": {
			routes: map[string]reply{
				route(http.MethodGet, fieldPath, ""):           {http.StatusOK, remoteBody},
				route(http.MethodGet, typesPath, pageQuery(0)): {http.StatusOK, typesPage(0, 1, typeID+"=Text", otherTypeID+"=Text")},
			},
			call: observing(customField(fieldID, fullSpec())),
			want: []string{`"Text"`, "2"},
		},
	})
}

func TestCreateTypeNameWithoutMatchIsAnErrorAndWritesNothing(t *testing.T) {
	api := &fakeAPI{routes: typesRoutes(`{"page":{"size":100,"number":0,"totalElements":0,"totalPages":0}}`)}
	_, err := connectTo(t, api).Create(t.Context(), customField("", requiredSpec()))
	if err == nil || !strings.Contains(err.Error(), `"Text"`) || !strings.Contains(err.Error(), "0") {
		t.Errorf(`error = %v, want an error naming type "Text" and 0 matches`, err)
	}
	assertReceived(t, api, getRequest(typesPath, pageQuery(0)))
}

func TestCreatePostsResolvedTypeIDAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{routes: map[string]reply{
		route(http.MethodGet, typesPath, pageQuery(0)): {http.StatusOK, typesPage(0, 2, otherTypeID+"=Date")},
		route(http.MethodGet, typesPath, pageQuery(1)): {http.StatusOK, typesPage(1, 2, typeID+"=Text")},
		route(http.MethodPost, fieldsPath, ""):         {http.StatusOK, remoteBody},
	}}
	spec := requiredSpec()
	spec.Visible = new(true)
	spec.GroupID = new(groupID)
	cr := customField("", spec)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != fieldID {
		t.Errorf("external name = %q, want %q", got, fieldID)
	}
	assertReceived(t, api,
		getRequest(typesPath, pageQuery(0)),
		getRequest(typesPath, pageQuery(1)),
		request{Method: http.MethodPost, Path: fieldsPath, Body: map[string]any{
			"name": "Data Owner", "referenceId": "data-owner", "entity": "project", "typeId": typeID, "visible": true, "groupId": groupID,
		}},
	)
}

func TestUpdateSendsEveryField(t *testing.T) {
	api := &fakeAPI{routes: map[string]reply{
		route(http.MethodGet, typesPath, pageQuery(0)): singleTypesPage(),
		route(http.MethodPut, fieldPath, ""):           {http.StatusOK, remoteBody},
	}}
	if _, err := connectTo(t, api).Update(t.Context(), customField(fieldID, requiredSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		getRequest(typesPath, pageQuery(0)),
		request{Method: http.MethodPut, Path: fieldPath, Body: map[string]any{
			"name": "Data Owner", "entity": "project", "typeId": typeID, "description": "",
			"required": false, "visible": true, "editable": true, "exportable": true,
			"defaultValue": "", "maxSize": float64(0), "regexValidator": "", "groupId": nilUUID, "after": nilUUID,
		}},
	)
}

func TestUpdateAfterObservingAbsentBoolsSendsAPIDefaults(t *testing.T) {
	absent := without(remoteBody, `"required":false,`, `"visible":true,`, `"editable":true,`, `"exportable":true,`)
	routes := observeRoutes(absent)
	routes[route(http.MethodPut, fieldPath, "")] = reply{http.StatusOK, absent}
	api := &fakeAPI{routes: routes}
	external := connectTo(t, api)
	cr := customField(fieldID, requiredSpec())
	if _, err := external.Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := external.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	put := api.received[len(api.received)-1].Body
	want := map[string]any{"required": false, "visible": true, "editable": true, "exportable": true}
	for k, v := range want {
		if put[k] != v {
			t.Errorf("PUT %s = %v, want %v", k, put[k], v)
		}
	}
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{routes: map[string]reply{
		route(http.MethodDelete, fieldPath, ""): {http.StatusNotFound, `{"status":404,"title":"Not Found"}`},
	}}
	if _, err := connectTo(t, api).Delete(t.Context(), customField(fieldID, fullSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: fieldPath})
}

func TestDeleteNoContentSucceeds(t *testing.T) {
	api := &fakeAPI{routes: map[string]reply{
		route(http.MethodDelete, fieldPath, ""): {http.StatusNoContent, ""},
	}}
	if _, err := connectTo(t, api).Delete(t.Context(), customField(fieldID, fullSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: fieldPath})
}
