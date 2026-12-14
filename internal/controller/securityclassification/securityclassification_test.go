// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package securityclassification

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-iriusrisk/apis/securityclassification/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	classificationID    = "e37fae99-be33-44d8-95c8-96da1afc03d6"
	classificationsPath = "/api/v2/security-classifications"
	classificationPath  = classificationsPath + "/" + classificationID
	remoteBody          = `{"id":"` + classificationID + `","referenceId":"confidential","name":"Confidential","description":"Customer data","confidentiality":3,"integrity":3,"availability":3}`
)

type request struct {
	Method string
	Path   string
	Body   map[string]any
}

type fakeAPI struct {
	status   int
	response string
	received []request
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.SecurityClassification] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Body: body})
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(api.status)
		_, _ = io.WriteString(w, api.response)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func params() v1alpha1.SecurityClassificationParameters {
	return v1alpha1.SecurityClassificationParameters{
		ReferenceID:     "confidential",
		Name:            "Confidential",
		Description:     new("Customer data"),
		Confidentiality: 3,
		Integrity:       3,
		Availability:    3,
	}
}

func classification(externalName string, fp v1alpha1.SecurityClassificationParameters) *v1alpha1.SecurityClassification {
	cr := &v1alpha1.SecurityClassification{Spec: v1alpha1.SecurityClassificationSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want an error containing %q", err, want)
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), classification("", params()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, response: `{"status":404,"title":"Not Found"}`}
	got, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: classificationPath})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, `500 Internal Server Error: {"status":500,"title":"boom"}`)
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, "204 No Content")
}

func TestObserveMatchingClassificationIsUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := classification(classificationID, params())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.SecurityClassificationObservation{ID: classificationID}); !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: classificationPath})
}

func TestObserveIntegrityDriftIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"integrity":3`, `"integrity":1`, 1)}
	got, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveLateInitializesDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	fp := params()
	fp.Description = nil
	cr := classification(classificationID, fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, params()) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, params())
	}
}

func TestCreateSetsExternalNameFromBodyID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := classification("", params())
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != classificationID {
		t.Errorf("external name = %q, want %q", got, classificationID)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: classificationsPath, Body: map[string]any{
		"referenceId":     "confidential",
		"name":            "Confidential",
		"description":     "Customer data",
		"confidentiality": float64(3),
		"integrity":       float64(3),
		"availability":    float64(3),
	}})
}

func TestUpdatePutsEverythingButReferenceID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	if _, err := connectTo(t, api).Update(t.Context(), classification(classificationID, params())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: classificationPath, Body: map[string]any{
		"name":            "Confidential",
		"description":     "Customer data",
		"confidentiality": float64(3),
		"integrity":       float64(3),
		"availability":    float64(3),
	}})
}

func TestUpdateWithoutDescriptionSendsEmptyDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	fp := params()
	fp.Description = nil
	if _, err := connectTo(t, api).Update(t.Context(), classification(classificationID, fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: classificationPath, Body: map[string]any{
		"name":            "Confidential",
		"description":     "",
		"confidentiality": float64(3),
		"integrity":       float64(3),
		"availability":    float64(3),
	}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, response: `{"status":404,"title":"Not Found"}`}
	if _, err := connectTo(t, api).Delete(t.Context(), classification(classificationID, params())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: classificationPath})
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Delete(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, "500")
}

func TestCreateConflictIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusConflict, response: `{"status":409,"title":"Conflict"}`}
	cr := classification("", params())
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "409")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestUpdateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Update(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, "500")
}

func TestObserveNonUUIDExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), classification("confidential", params()))
	assertErrorContains(t, err, `"confidential"`)
	assertReceived(t, api)
}

func TestCreateSuccessWithoutIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{}`}
	cr := classification("", params())
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "200 OK")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestObserveEmptyRemoteDescriptionIsNotLateInitialized(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"id":"` + classificationID + `","referenceId":"confidential","name":"Confidential","description":"","confidentiality":3,"integrity":3,"availability":3}`}
	fp := params()
	fp.Description = nil
	cr := classification(classificationID, fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if cr.Spec.ForProvider.Description != nil {
		t.Errorf("description = %q, want nil", *cr.Spec.ForProvider.Description)
	}
}

func TestObserveRemoteWithoutIntegrityIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"id":"` + classificationID + `","referenceId":"confidential","name":"Confidential","description":"Customer data","confidentiality":3,"availability":3}`}
	fp := params()
	fp.Integrity = 0
	got, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, fp))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.SecurityClassification] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func TestUnreachableServerIsAnError(t *testing.T) {
	cases := map[string]func(managed.TypedExternalClient[*v1alpha1.SecurityClassification], *testing.T) error{
		"observe": func(c managed.TypedExternalClient[*v1alpha1.SecurityClassification], t *testing.T) error {
			_, err := c.Observe(t.Context(), classification(classificationID, params()))
			return err
		},
		"create": func(c managed.TypedExternalClient[*v1alpha1.SecurityClassification], t *testing.T) error {
			_, err := c.Create(t.Context(), classification("", params()))
			return err
		},
		"update": func(c managed.TypedExternalClient[*v1alpha1.SecurityClassification], t *testing.T) error {
			_, err := c.Update(t.Context(), classification(classificationID, params()))
			return err
		},
		"delete": func(c managed.TypedExternalClient[*v1alpha1.SecurityClassification], t *testing.T) error {
			_, err := c.Delete(t.Context(), classification(classificationID, params()))
			return err
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			if err := call(unreachable(t), t); err == nil {
				t.Error("error = nil, want a connection error")
			}
		})
	}
}

func TestObserveDifferentRemoteReferenceIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"referenceId":"confidential"`, `"referenceId":"secret"`, 1)}
	_, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, `"secret"`)
	assertErrorContains(t, err, `"confidential"`)
}

func TestObserveEmptySpecDescriptionMatchesAbsentRemoteDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"description":"Customer data",`, ``, 1)}
	fp := params()
	fp.Description = new("")
	got, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, fp))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	cr := classification("", params())
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "204 No Content")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestObserveRemoteWithoutReferenceIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"referenceId":"confidential",`, ``, 1)}
	_, err := connectTo(t, api).Observe(t.Context(), classification(classificationID, params()))
	assertErrorContains(t, err, "200 OK without a referenceId")
}
