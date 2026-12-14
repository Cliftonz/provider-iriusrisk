// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package apisettings

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-iriusrisk/apis/apisettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const settingsPath = "/api/v2/api/settings"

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

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.ApiSettings] {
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

func apiSettings(externalName string) *v1alpha1.ApiSettings {
	cr := &v1alpha1.ApiSettings{Spec: v1alpha1.ApiSettingsSpec{ForProvider: v1alpha1.ApiSettingsParameters{EnableApi: true}}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func TestObserveAdoptsTheSingletonAndIsUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"enableApi":true}`}
	cr := apiSettings("")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists || !got.ResourceUpToDate || !got.ResourceLateInitialized {
		t.Errorf("got %#v, want an existing up-to-date late-initialized resource", got)
	}
	if name := meta.GetExternalName(cr); name != "api" {
		t.Errorf("got external name %q, want %q", name, "api")
	}
	if !cr.GetCondition(xpv2.TypeReady).Equal(xpv2.Available()) {
		t.Errorf("got Ready condition %#v, want Available", cr.GetCondition(xpv2.TypeReady))
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: settingsPath})
}

func TestObserveOverwritesAnotherExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"enableApi":true}`}
	cr := apiSettings("foo")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceLateInitialized {
		t.Errorf("got %#v, want a late-initialized resource", got)
	}
	if name := meta.GetExternalName(cr); name != "api" {
		t.Errorf("got external name %q, want %q", name, "api")
	}
}

func TestObserveWithExternalNameApiIsNotLateInitialized(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"enableApi":true}`}
	got, err := connectTo(t, api).Observe(t.Context(), apiSettings("api"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists || got.ResourceLateInitialized {
		t.Errorf("got %#v, want an existing resource that is not late-initialized", got)
	}
}

func TestObserveDisabledRemoteApiIsDrift(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"enableApi":false}`}
	got, err := connectTo(t, api).Observe(t.Context(), apiSettings("api"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists || got.ResourceUpToDate {
		t.Errorf("got %#v, want an existing resource with drift", got)
	}
}

func TestObserveDeletingDoesNotExistWithoutRequest(t *testing.T) {
	api := &fakeAPI{}
	cr := apiSettings("api")
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("got %#v, want a nonexistent resource", got)
	}
	assertReceived(t, api)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	if _, err := connectTo(t, api).Observe(t.Context(), apiSettings("api")); err == nil {
		t.Error("want an error for a 500 response")
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Observe(t.Context(), apiSettings("api"))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming 204", err)
	}
}

func TestCreateMakesNoRequest(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Create(t.Context(), apiSettings("api")); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestUpdatePutsEnableApi(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"enableApi":true}`}
	if _, err := connectTo(t, api).Update(t.Context(), apiSettings("api")); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: settingsPath, Body: map[string]any{"enableApi": true}})
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, response: `{"status":400,"title":"bad"}`}
	if _, err := connectTo(t, api).Update(t.Context(), apiSettings("api")); err == nil {
		t.Error("want an error for a 400 response")
	}
}

func TestDeleteMakesNoRequest(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Delete(t.Context(), apiSettings("api")); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.ApiSettings] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Observe(t.Context(), apiSettings("api")); err == nil {
		t.Error("want an error when the server is unreachable")
	}
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Update(t.Context(), apiSettings("api")); err == nil {
		t.Error("want an error when the server is unreachable")
	}
}
