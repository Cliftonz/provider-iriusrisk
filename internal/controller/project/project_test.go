// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package project

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/project/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	projectID        = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	projectName      = "Payments API"
	projectReference = "payments-api"
	colourReference  = "colour"
	remoteTags       = "payments pci"
	colourID         = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	sizeID           = "e5f6a1b2-c3d4-e5f6-a1b2-c3d4e5f6a1b2"
	projectPath      = "/api/v2/projects/" + projectID
	projectsPath     = "/api/v2/projects"
	fieldsPath       = "/api/v2/custom-fields"
	firstPage        = "filter=%27entity%27%3D%27project%27&page=0&size=100"
	secondPage       = "filter=%27entity%27%3D%27project%27&page=1&size=100"
	colourField      = `{"id":"` + colourID + `","referenceId":"colour"}`
	sizeField        = `{"id":"` + sizeID + `","referenceId":"size"}`
	oneFieldPage     = `{"_embedded":{"items":[` + colourField + `]},"page":{"size":100,"number":0,"totalElements":1,"totalPages":1}}`
	twoFieldPage     = `{"_embedded":{"items":[` + colourField + `,` + sizeField + `]},"page":{"size":100,"number":0,"totalElements":2,"totalPages":1}}`
)

func remoteBody(tags, customFieldValues string) string {
	return `{"id":"` + projectID + `","name":"Payments API","referenceId":"payments-api","description":"Card payments","tags":"` + tags + `",` +
		`"workflowState":{"name":"In Progress","referenceId":"in-progress"},` +
		`"isThreatModelLocked":false,"isArchived":false,"modelUpdated":"2023-03-15T08:59:45.798+0000","state":"synced","operation":"none",` +
		`"customFields":{"customFieldValues":` + customFieldValues + `},"isBlueprint":false,"readOnly":true}`
}

type reply struct {
	status int
	body   string
}

type request struct {
	Method string
	Path   string
	Query  string
	Body   map[string]any
}

type fakeAPI struct {
	replies  map[string]reply
	received []request
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.Project] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: body})
		key := r.Method + " " + r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		rep, ok := api.replies[key]
		if !ok {
			t.Errorf("unexpected request %s", key)
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func project(externalName string, fp v1alpha1.ProjectParameters) *v1alpha1.Project {
	cr := &v1alpha1.Project{Spec: v1alpha1.ProjectSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func fullSpec() v1alpha1.ProjectParameters {
	return v1alpha1.ProjectParameters{
		Name:         projectName,
		ReferenceID:  projectReference,
		Description:  new("Card payments"),
		Tags:         []string{"payments", "pci"},
		CustomFields: map[string]string{colourReference: "Red"},
	}
}

func observing(remote string) *fakeAPI {
	return &fakeAPI{replies: map[string]reply{
		"GET " + projectPath:                  {http.StatusOK, remote},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
	}}
}

func observeRequests() []request {
	return []request{
		{Method: http.MethodGet, Path: projectPath},
		{Method: http.MethodGet, Path: fieldsPath, Query: firstPage},
	}
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func assertObservation(t *testing.T, got, want managed.ExternalObservation) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), project("", fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{})
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + projectPath: {http.StatusNotFound, `{"status":404,"title":"Not Found"}`}}}
	got, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{})
	assertReceived(t, api, request{Method: http.MethodGet, Path: projectPath})
}

func TestObserveExternalNameThatIsNotAUUIDIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectReference, fullSpec()))
	if err == nil {
		t.Error("error = nil, want an error for an external name that is not a UUID")
	}
	assertReceived(t, api)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + projectPath: {http.StatusInternalServerError, `{"status":500,"traceId":"7c9e6679-7425-40de-944b-e07fc1f90ae7"}`}}}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "7c9e6679-7425-40de-944b-e07fc1f90ae7") {
		t.Errorf("error = %v, want an error reporting HTTP 500 and the body", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + projectPath: {http.StatusNoContent, ""}}}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}

func TestObserveExistingProjectIsUpToDateWithTagsInAnotherOrder(t *testing.T) {
	api := observing(remoteBody("pci  payments", `{"`+colourID+`":"Red"}`))
	spec := fullSpec()
	cr := project(projectID, spec)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
	if !reflect.DeepEqual(cr.Spec.ForProvider, spec) {
		t.Errorf("forProvider = %+v, want it unchanged", cr.Spec.ForProvider)
	}
	wantAt := v1alpha1.ProjectObservation{
		ID:                  projectID,
		WorkflowState:       v1alpha1.WorkflowState{Name: "In Progress", ReferenceID: "in-progress"},
		IsThreatModelLocked: new(false),
		IsArchived:          new(false),
		State:               "synced",
		Operation:           "none",
		IsBlueprint:         new(false),
		ReadOnly:            new(true),
		ModelUpdated:        "2023-03-15T08:59:45.798+0000",
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, wantAt)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, observeRequests()...)
}

func remoteBodyReplacing(t *testing.T, old, replacement string) string {
	t.Helper()
	body := remoteBody(remoteTags, `{"`+colourID+`":"Red"}`)
	if !strings.Contains(body, old) {
		t.Fatalf("remoteBody lacks %s", old)
	}
	return strings.Replace(body, old, replacement, 1)
}

func TestObserveAbsentReadOnlyLeavesStatusUnset(t *testing.T) {
	api := observing(remoteBodyReplacing(t, `,"readOnly":true`, ``))
	cr := project(projectID, fullSpec())
	if _, err := connectTo(t, api).Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if cr.Status.AtProvider.ReadOnly != nil {
		t.Errorf("readOnly = %v, want nil", *cr.Status.AtProvider.ReadOnly)
	}
}

func TestObserveNullReadOnlyLeavesStatusUnset(t *testing.T) {
	api := observing(remoteBodyReplacing(t, `"readOnly":true`, `"readOnly":null`))
	cr := project(projectID, fullSpec())
	if _, err := connectTo(t, api).Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if cr.Status.AtProvider.ReadOnly != nil {
		t.Errorf("readOnly = %v, want nil", *cr.Status.AtProvider.ReadOnly)
	}
}

func TestObserveDetectsDrift(t *testing.T) {
	cases := map[string]struct {
		change func(*v1alpha1.ProjectParameters)
		tags   string
		values string
	}{
		"ExtraRemoteTag":    {change: func(*v1alpha1.ProjectParameters) {}, tags: "payments pci legacy", values: `{"` + colourID + `":"Red"}`},
		"EmptyTags":         {change: func(p *v1alpha1.ProjectParameters) { p.Tags = []string{} }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
		"Name":              {change: func(p *v1alpha1.ProjectParameters) { p.Name = "Billing API" }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
		"ReferenceID":       {change: func(p *v1alpha1.ProjectParameters) { p.ReferenceID = "billing-api" }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
		"Description":       {change: func(p *v1alpha1.ProjectParameters) { p.Description = new("Other") }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
		"CustomFieldValue":  {change: func(p *v1alpha1.ProjectParameters) { p.CustomFields = map[string]string{colourReference: "Blue"} }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
		"EmptyCustomFields": {change: func(p *v1alpha1.ProjectParameters) { p.CustomFields = map[string]string{} }, tags: remoteTags, values: `{"` + colourID + `":"Red"}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := fullSpec()
			tc.change(&spec)
			got, err := connectTo(t, observing(remoteBody(tc.tags, tc.values))).Observe(t.Context(), project(projectID, spec))
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true})
		})
	}
}

func TestObserveLateInitializesOmittedFields(t *testing.T) {
	cr := project(projectID, v1alpha1.ProjectParameters{Name: projectName, ReferenceID: projectReference})
	got, err := connectTo(t, observing(remoteBody(remoteTags, `{"`+colourID+`":"Red"}`))).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true})
	if !reflect.DeepEqual(cr.Spec.ForProvider, fullSpec()) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, fullSpec())
	}
}

func TestObserveUnknownCustomFieldIsAnError(t *testing.T) {
	api := observing(remoteBody(remoteTags, `{}`))
	spec := fullSpec()
	spec.CustomFields = map[string]string{"flavour": "Mint"}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectID, spec))
	if err == nil || !strings.Contains(err.Error(), `"flavour"`) {
		t.Errorf("error = %v, want an error naming the unknown custom field", err)
	}
	assertReceived(t, api, observeRequests()...)
}

func TestObserveResolvesCustomFieldsAcrossPages(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"GET " + projectPath:                   {http.StatusOK, remoteBody(remoteTags, `{"`+colourID+`":"Red","`+sizeID+`":"L"}`)},
		"GET " + fieldsPath + "?" + firstPage:  {http.StatusOK, `{"_embedded":{"items":[` + colourField + `]},"page":{"size":100,"number":0,"totalElements":2,"totalPages":2}}`},
		"GET " + fieldsPath + "?" + secondPage: {http.StatusOK, `{"_embedded":{"items":[` + sizeField + `]},"page":{"size":100,"number":1,"totalElements":2,"totalPages":2}}`},
	}}
	spec := fullSpec()
	spec.CustomFields = map[string]string{colourReference: "Red", "size": "L"}
	got, err := connectTo(t, api).Observe(t.Context(), project(projectID, spec))
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
	assertReceived(t, api, append(observeRequests(), request{Method: http.MethodGet, Path: fieldsPath, Query: secondPage})...)
}

func TestCustomFieldLookupWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{}`)},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusNoContent, ""},
	}}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}

func TestCreateSendsEveryFieldAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + projectsPath:                {http.StatusOK, remoteBody(remoteTags, `{"`+colourID+`":"Red"}`)},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
	}}
	cr := project("", fullSpec())
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != projectID {
		t.Errorf("external name = %q, want %q", got, projectID)
	}
	assertReceived(t, api,
		request{Method: http.MethodGet, Path: fieldsPath, Query: firstPage},
		request{Method: http.MethodPost, Path: projectsPath, Body: map[string]any{
			"name":         projectName,
			"referenceId":  projectReference,
			"description":  "Card payments",
			"tags":         remoteTags,
			"customFields": map[string]any{"customFieldValues": map[string]any{colourID: "Red"}},
		}},
	)
}

func TestCreateSendsEmptyValuesForOmittedFields(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + projectsPath: {http.StatusOK, remoteBody("", `{}`)},
	}}
	if _, err := connectTo(t, api).Create(t.Context(), project("", v1alpha1.ProjectParameters{Name: projectName, ReferenceID: projectReference})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		request{Method: http.MethodPost, Path: projectsPath, Body: map[string]any{
			"name":         projectName,
			"referenceId":  projectReference,
			"description":  "",
			"tags":         "",
			"customFields": map[string]any{"customFieldValues": map[string]any{}},
		}},
	)
}

func TestCreateUnknownCustomFieldWritesNothing(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage}}}
	spec := fullSpec()
	spec.CustomFields = map[string]string{"flavour": "Mint"}
	_, err := connectTo(t, api).Create(t.Context(), project("", spec))
	if err == nil || !strings.Contains(err.Error(), `"flavour"`) {
		t.Errorf("error = %v, want an error naming the unknown custom field", err)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: fieldsPath, Query: firstPage})
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + projectsPath:                {http.StatusNoContent, ""},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
	}}
	_, err := connectTo(t, api).Create(t.Context(), project("", fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming HTTP 204", err)
	}
}

func TestCreateRejectionReportsAPIDetail(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + projectsPath:                {http.StatusBadRequest, `{"status":400,"detail":"duplicate referenceId"}`},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
	}}
	_, err := connectTo(t, api).Create(t.Context(), project("", fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "duplicate referenceId") {
		t.Errorf("error = %v, want the API error", err)
	}
}

func TestUpdateSendsEveryFieldAndClearsEmptyCollections(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"PUT " + projectPath: {http.StatusOK, remoteBody("", `{}`)},
	}}
	spec := fullSpec()
	spec.Tags = []string{}
	spec.CustomFields = map[string]string{}
	if _, err := connectTo(t, api).Update(t.Context(), project(projectID, spec)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		request{Method: http.MethodPut, Path: projectPath, Body: map[string]any{
			"name":         projectName,
			"referenceId":  projectReference,
			"description":  "Card payments",
			"tags":         "",
			"customFields": map[string]any{"customFieldValues": map[string]any{}},
		}},
	)
}

func TestUpdateRejectionReportsStatus(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"PUT " + projectPath:                  {http.StatusForbidden, `{"status":403,"title":"Forbidden"}`},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
	}}
	_, err := connectTo(t, api).Update(t.Context(), project(projectID, fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %v, want an error reporting HTTP 403", err)
	}
}

func TestDelete(t *testing.T) {
	cases := map[string]struct {
		status  int
		wantErr bool
	}{
		"Deleted":  {status: http.StatusNoContent},
		"NotFound": {status: http.StatusNotFound},
		"Refused":  {status: http.StatusBadRequest, wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"DELETE " + projectPath: {tc.status, `{"status":0}`}}}
			_, err := connectTo(t, api).Delete(t.Context(), project(projectID, fullSpec()))
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %v", err, tc.wantErr)
			}
			assertReceived(t, api, request{Method: http.MethodDelete, Path: projectPath})
		})
	}
}

func TestObserveFormatsScalarCustomFieldValues(t *testing.T) {
	cases := map[string]struct {
		remote string
		want   string
	}{
		"WholeNumber":    {remote: `12345678`, want: "12345678"},
		"FractionNumber": {remote: `1.5`, want: "1.5"},
		"Boolean":        {remote: `true`, want: "true"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := fullSpec()
			spec.CustomFields = nil
			cr := project(projectID, spec)
			got, err := connectTo(t, observing(remoteBody(remoteTags, `{"`+colourID+`":`+tc.remote+`}`))).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true})
			if want := map[string]string{colourReference: tc.want}; !reflect.DeepEqual(cr.Spec.ForProvider.CustomFields, want) {
				t.Errorf("customFields = %v, want %v", cr.Spec.ForProvider.CustomFields, want)
			}
		})
	}
}

func TestObserveStructuredCustomFieldValueIsAnError(t *testing.T) {
	for name, value := range map[string]string{"Array": `["Red"]`, "Object": `{"shade":"Red"}`} {
		t.Run(name, func(t *testing.T) {
			_, err := connectTo(t, observing(remoteBody(remoteTags, `{"`+colourID+`":`+value+`}`))).Observe(t.Context(), project(projectID, fullSpec()))
			if err == nil || !strings.Contains(err.Error(), `"colour"`) {
				t.Errorf("error = %v, want an error naming the custom field", err)
			}
		})
	}
}

func TestObserveIgnoresRemoteCustomFieldsOutsideTheCatalogue(t *testing.T) {
	cases := map[string]struct {
		catalogue    string
		customFields map[string]string
	}{
		"FieldMissingFromCatalogue":     {catalogue: oneFieldPage, customFields: map[string]string{colourReference: "Red"}},
		"CatalogueWithoutEmbeddedItems": {catalogue: `{"page":{"size":100,"number":0,"totalElements":0,"totalPages":0}}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{
				"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{"`+colourID+`":"Red","`+sizeID+`":"L"}`)},
				"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, tc.catalogue},
			}}
			spec := fullSpec()
			spec.CustomFields = tc.customFields
			cr := project(projectID, spec)
			got, err := connectTo(t, api).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
			if !reflect.DeepEqual(cr.Spec.ForProvider, spec) {
				t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, spec)
			}
		})
	}
}

func TestObserveRemoteCustomFieldOutsideTheSpecIsDrift(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{"`+colourID+`":"Red","`+sizeID+`":"L"}`)},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, twoFieldPage},
	}}
	got, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true})
}

func TestObserveTreatsEmptyRemoteCustomFieldValueAsAbsent(t *testing.T) {
	cases := map[string]map[string]string{"Omitted": nil, "Empty": {}}
	for name, customFields := range cases {
		t.Run(name, func(t *testing.T) {
			spec := fullSpec()
			spec.CustomFields = customFields
			cr := project(projectID, spec)
			got, err := connectTo(t, observing(remoteBody(remoteTags, `{"`+colourID+`":""}`))).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
			if !reflect.DeepEqual(cr.Spec.ForProvider.CustomFields, customFields) {
				t.Errorf("customFields = %#v, want %#v", cr.Spec.ForProvider.CustomFields, customFields)
			}
		})
	}
}

func TestCustomFieldCatalogueItemWithoutIdentifiersIsAnError(t *testing.T) {
	items := map[string]string{
		"NoReferenceID": `{"id":"` + colourID + `"}`,
		"NoID":          `{"referenceId":"colour"}`,
	}
	for name, item := range items {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{
				"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{}`)},
				"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, `{"_embedded":{"items":[` + item + `]},"page":{"size":100,"number":0,"totalElements":1,"totalPages":1}}`},
			}}
			_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
		})
	}
}

func TestObserveWithoutCustomFieldsOnEitherSideSkipsTheCatalogue(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + projectPath: {http.StatusOK, remoteBody(remoteTags, `{}`)}}}
	spec := fullSpec()
	spec.CustomFields = nil
	got, err := connectTo(t, api).Observe(t.Context(), project(projectID, spec))
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
	assertReceived(t, api, request{Method: http.MethodGet, Path: projectPath})
}

func TestObserveEmptyRemoteDescriptionIsNotLateInitialized(t *testing.T) {
	spec := fullSpec()
	spec.Description = nil
	cr := project(projectID, spec)
	remote := strings.Replace(remoteBody(remoteTags, `{"`+colourID+`":"Red"}`), `"description":"Card payments"`, `"description":""`, 1)
	got, err := connectTo(t, observing(remote)).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
	if cr.Spec.ForProvider.Description != nil {
		t.Errorf("description = %q, want nil", *cr.Spec.ForProvider.Description)
	}
}

func TestObserveMissingRequiredRemoteFieldIsDrift(t *testing.T) {
	for name, field := range map[string]string{"Name": `"name":"Payments API",`, "ReferenceID": `"referenceId":"payments-api",`} {
		t.Run(name, func(t *testing.T) {
			remote := strings.Replace(remoteBody(remoteTags, `{"`+colourID+`":"Red"}`), field, "", 1)
			got, err := connectTo(t, observing(remote)).Observe(t.Context(), project(projectID, fullSpec()))
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true})
		})
	}
}

func TestCreateWithoutIDIsAnError(t *testing.T) {
	for name, body := range map[string]string{"NoID": `{}`, "NilUUID": `{"id":"00000000-0000-0000-0000-000000000000"}`} {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{
				"POST " + projectsPath:                {http.StatusOK, body},
				"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, oneFieldPage},
			}}
			_, err := connectTo(t, api).Create(t.Context(), project("", fullSpec()))
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
		})
	}
}

func TestEmptyCollectionsSurviveJSONRoundTrip(t *testing.T) {
	raw, err := json.Marshal(v1alpha1.ProjectParameters{Tags: []string{}, CustomFields: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	var got v1alpha1.ProjectParameters
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Tags == nil || got.CustomFields == nil {
		t.Errorf("round trip of %s = tags %#v, customFields %#v, want both empty and set", raw, got.Tags, got.CustomFields)
	}
}

func TestCustomFieldLookupErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{}`)},
		"GET " + fieldsPath + "?" + firstPage: {http.StatusUnauthorized, `{"status":401,"title":"Unauthorized"}`},
	}}
	_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("error = %v, want an error reporting HTTP 401", err)
	}
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.Project] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func TestUnreachableServerIsAnError(t *testing.T) {
	spec := fullSpec()
	spec.CustomFields = nil
	calls := map[string]func() error{
		"Observe": func() error { _, err := unreachable(t).Observe(t.Context(), project(projectID, spec)); return err },
		"Create":  func() error { _, err := unreachable(t).Create(t.Context(), project("", spec)); return err },
		"Update":  func() error { _, err := unreachable(t).Update(t.Context(), project(projectID, spec)); return err },
		"Delete":  func() error { _, err := unreachable(t).Delete(t.Context(), project(projectID, spec)); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); err == nil {
				t.Error("error = nil, want a transport error")
			}
		})
	}
}

func TestCustomFieldPageWithoutPagingIsAnError(t *testing.T) {
	pages := map[string]string{
		"NoPage":       `{"_embedded":{"items":[` + colourField + `]}}`,
		"NoNumber":     `{"_embedded":{"items":[` + colourField + `]},"page":{"size":100,"totalElements":1,"totalPages":1}}`,
		"NoTotalPages": `{"_embedded":{"items":[` + colourField + `]},"page":{"size":100,"number":0,"totalElements":1}}`,
	}
	for name, page := range pages {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{
				"GET " + projectPath:                  {http.StatusOK, remoteBody(remoteTags, `{}`)},
				"GET " + fieldsPath + "?" + firstPage: {http.StatusOK, page},
			}}
			_, err := connectTo(t, api).Observe(t.Context(), project(projectID, fullSpec()))
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming HTTP 200", err)
			}
		})
	}
}

func TestObserveIgnoresNullCustomFieldValues(t *testing.T) {
	spec := fullSpec()
	spec.CustomFields = nil
	cr := project(projectID, spec)
	got, err := connectTo(t, observing(remoteBody(remoteTags, `{"`+colourID+`":null}`))).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
	if cr.Spec.ForProvider.CustomFields != nil {
		t.Errorf("customFields = %v, want nil", cr.Spec.ForProvider.CustomFields)
	}
}

func TestObserveTreatsEmptyValuesAlike(t *testing.T) {
	cases := map[string]struct {
		change func(*v1alpha1.ProjectParameters)
		remote string
	}{
		"EmptyDescriptionAgainstAbsent": {
			change: func(p *v1alpha1.ProjectParameters) { p.Description = new("") },
			remote: strings.Replace(remoteBody(remoteTags, `{"`+colourID+`":"Red"}`), `"description":"Card payments",`, "", 1),
		},
		"EmptyTagsAgainstAbsent": {
			change: func(p *v1alpha1.ProjectParameters) { p.Tags = []string{} },
			remote: strings.Replace(remoteBody("", `{"`+colourID+`":"Red"}`), `"tags":"",`, "", 1),
		},
		"EmptyTagsAgainstEmptyString": {
			change: func(p *v1alpha1.ProjectParameters) { p.Tags = []string{} },
			remote: remoteBody("", `{"`+colourID+`":"Red"}`),
		},
		"EmptyCustomFieldsAgainstAbsent": {
			change: func(p *v1alpha1.ProjectParameters) { p.CustomFields = map[string]string{} },
			remote: strings.Replace(remoteBody(remoteTags, `{}`), `"customFields":{"customFieldValues":{}},`, "", 1),
		},
		"EmptyCustomFieldsAgainstEmpty": {
			change: func(p *v1alpha1.ProjectParameters) { p.CustomFields = map[string]string{} },
			remote: remoteBody(remoteTags, `{}`),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := fullSpec()
			tc.change(&spec)
			got, err := connectTo(t, observing(tc.remote)).Observe(t.Context(), project(projectID, spec))
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true})
		})
	}
}
