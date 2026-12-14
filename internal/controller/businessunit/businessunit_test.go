// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package businessunit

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

	"github.com/Cliftonz/provider-iriusrisk/apis/businessunit/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	businessUnitID    = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	businessUnitsPath = "/api/v2/business-units"
	businessUnitPath  = businessUnitsPath + "/" + businessUnitID
	businessUnitName  = "Platform"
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

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.BusinessUnit] {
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

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.BusinessUnit] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func businessUnit(externalName string, fp v1alpha1.BusinessUnitParameters) *v1alpha1.BusinessUnit {
	cr := &v1alpha1.BusinessUnit{Spec: v1alpha1.BusinessUnitSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func platform() v1alpha1.BusinessUnitParameters {
	return v1alpha1.BusinessUnitParameters{ReferenceID: "platform", Name: businessUnitName, Description: new("Platform team")}
}

func withoutDescription() v1alpha1.BusinessUnitParameters {
	fp := platform()
	fp.Description = nil
	return fp
}

func remoteBody(name, description string) string {
	return `{"id":"` + businessUnitID + `","referenceId":"platform","name":"` + name + `","description":"` + description + `"}`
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
	got, err := connectTo(t, api).Observe(t.Context(), businessUnit("", platform()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, response: `{"message":"not found"}`}
	got, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: businessUnitPath})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"message":"boom"}`}
	_, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	assertErrorContains(t, err, "500")
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	assertErrorContains(t, err, "204")
}

func TestObserveNonUUIDExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), businessUnit("platform", platform()))
	assertErrorContains(t, err, `"platform"`)
	assertReceived(t, api)
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Observe(t.Context(), businessUnit(businessUnitID, platform())); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestObserveMatchingBusinessUnitIsUpToDateAndAvailable(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Platform team")}
	cr := businessUnit(businessUnitID, platform())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.BusinessUnitObservation{ID: businessUnitID}); !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: businessUnitPath})
}

func TestObserveRenamedBusinessUnitIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody("Infrastructure", "Platform team")}
	got, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveMissingRemoteNameIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"id":"` + businessUnitID + `","referenceId":"platform","description":"Platform team"}`}
	got, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveChangedDescriptionIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Someone else")}
	got, err := connectTo(t, api).Observe(t.Context(), businessUnit(businessUnitID, platform()))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveLateInitializesDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Platform team")}
	cr := businessUnit(businessUnitID, withoutDescription())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := platform(); !reflect.DeepEqual(cr.Spec.ForProvider, want) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, want)
	}
}

func TestObserveEmptyRemoteDescriptionIsNotLateInitialized(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "")}
	cr := businessUnit(businessUnitID, withoutDescription())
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

func TestObserveEmptySpecDescriptionMatchesAbsentRemoteDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"id":"` + businessUnitID + `","referenceId":"platform","name":"Platform"}`}
	fp := platform()
	fp.Description = new("")
	cr := businessUnit(businessUnitID, fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, fp) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, fp)
	}
}

func TestCreatePostsBusinessUnitAndSetsExternalNameFromBody(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Platform team")}
	cr := businessUnit("", platform())
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != businessUnitID {
		t.Errorf("external name = %q, want %q", got, businessUnitID)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: businessUnitsPath, Body: map[string]any{
		"referenceId": "platform", "name": businessUnitName, "description": "Platform team",
	}})
}

func TestCreateWithoutDescriptionOmitsIt(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "")}
	if _, err := connectTo(t, api).Create(t.Context(), businessUnit("", withoutDescription())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: businessUnitsPath, Body: map[string]any{
		"referenceId": "platform", "name": businessUnitName,
	}})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, response: `{"message":"duplicate referenceId"}`}
	cr := businessUnit("", platform())
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "duplicate referenceId")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Create(t.Context(), businessUnit("", platform()))
	assertErrorContains(t, err, "204")
}

func TestCreateBodyWithoutIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{}`}
	cr := businessUnit("", platform())
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "200")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestCreateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Create(t.Context(), businessUnit("", platform())); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestUpdatePutsNameAndDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Platform team")}
	if _, err := connectTo(t, api).Update(t.Context(), businessUnit(businessUnitID, platform())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: businessUnitPath, Body: map[string]any{
		"name": businessUnitName, "description": "Platform team",
	}})
}

func TestUpdateWithoutDescriptionSendsEmptyDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody(businessUnitName, "Platform team")}
	if _, err := connectTo(t, api).Update(t.Context(), businessUnit(businessUnitID, withoutDescription())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: businessUnitPath, Body: map[string]any{
		"name": businessUnitName, "description": "",
	}})
}

func TestUpdateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"message":"boom"}`}
	_, err := connectTo(t, api).Update(t.Context(), businessUnit(businessUnitID, platform()))
	assertErrorContains(t, err, "500")
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Update(t.Context(), businessUnit(businessUnitID, platform())); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestDeleteSendsDeleteForExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	if _, err := connectTo(t, api).Delete(t.Context(), businessUnit(businessUnitID, platform())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: businessUnitPath})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, response: `{"message":"not found"}`}
	if _, err := connectTo(t, api).Delete(t.Context(), businessUnit(businessUnitID, platform())); err != nil {
		t.Errorf("error = %v, want none", err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"message":"boom"}`}
	_, err := connectTo(t, api).Delete(t.Context(), businessUnit(businessUnitID, platform()))
	assertErrorContains(t, err, "500")
}

func TestDeleteUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Delete(t.Context(), businessUnit(businessUnitID, platform())); err == nil {
		t.Error("error = nil, want the transport error")
	}
}
