// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package authenticationstrategies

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

	"github.com/Cliftonz/provider-iriusrisk/apis/authenticationstrategies/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const authenticationPath = "/api/v2/authentication"

type request struct {
	Method string
	Path   string
	Body   map[string]string
}

type fakeAPI struct {
	status   int
	response string
	received []request
}

func authenticationStrategies(externalName, db, ldap, saml string) *v1alpha1.AuthenticationStrategies {
	cr := &v1alpha1.AuthenticationStrategies{Spec: v1alpha1.AuthenticationStrategiesSpec{
		ForProvider: v1alpha1.AuthenticationStrategiesParameters{Db: db, Ldap: ldap, Saml: saml},
	}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.AuthenticationStrategies] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]string
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Body: body})
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(api.status)
		_, _ = io.WriteString(w, api.response)
	}))
	t.Cleanup(srv.Close)
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.AuthenticationStrategies] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

const dbOnly = `{"db":"ACTIVE","ldap":"INACTIVE","saml":"INACTIVE"}`

func observe(t *testing.T, response, externalName string) (managed.ExternalObservation, *v1alpha1.AuthenticationStrategies) {
	t.Helper()
	api := &fakeAPI{status: http.StatusOK, response: response}
	cr := authenticationStrategies(externalName, "ACTIVE", "INACTIVE", "INACTIVE")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: authenticationPath})
	return got, cr
}

func TestObserveAdoptsMatchingSettingsAsUpToDate(t *testing.T) {
	got, cr := observe(t, dbOnly, "")
	if !got.ResourceExists || !got.ResourceUpToDate || !got.ResourceLateInitialized {
		t.Errorf("got %#v, want an existing up-to-date late-initialized resource", got)
	}
	if name := meta.GetExternalName(cr); name != "authentication" {
		t.Errorf("got external name %q, want %q", name, "authentication")
	}
	if !cr.GetCondition(xpv2.TypeReady).Equal(xpv2.Available()) {
		t.Errorf("got Ready condition %#v, want Available", cr.GetCondition(xpv2.TypeReady))
	}
}

func TestObserveOverwritesOtherExternalName(t *testing.T) {
	got, cr := observe(t, dbOnly, "foo")
	if name := meta.GetExternalName(cr); name != "authentication" {
		t.Errorf("got external name %q, want %q", name, "authentication")
	}
	if !got.ResourceLateInitialized {
		t.Errorf("got %#v, want a late-initialized resource", got)
	}
}

func TestObserveWithExternalNameAuthenticationIsNotLateInitialized(t *testing.T) {
	got, _ := observe(t, dbOnly, "authentication")
	if !got.ResourceExists || got.ResourceLateInitialized {
		t.Errorf("got %#v, want an existing resource that is not late-initialized", got)
	}
}

func TestObserveDifferingSamlIsDrift(t *testing.T) {
	got, _ := observe(t, `{"db":"ACTIVE","ldap":"INACTIVE","saml":"ACTIVE"}`, "authentication")
	if !got.ResourceExists || got.ResourceUpToDate {
		t.Errorf("got %#v, want an existing resource with drift", got)
	}
}

func TestObserveMissingSamlIsDrift(t *testing.T) {
	got, _ := observe(t, `{"db":"ACTIVE","ldap":"INACTIVE"}`, "authentication")
	if !got.ResourceExists || got.ResourceUpToDate {
		t.Errorf("got %#v, want an existing resource with drift", got)
	}
}

func TestObserveDeletingDoesNotExistWithoutRequest(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: dbOnly}
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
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
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := connectTo(t, api).Observe(t.Context(), cr); err == nil {
		t.Error("want an error for a 500 response")
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	_, err := connectTo(t, api).Observe(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "204 No Content without an authentication strategies body") {
		t.Errorf("error = %v, want an error naming 204 without an authentication strategies body", err)
	}
}

func TestUpdatePutsAllThreeStrategies(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"db":"INACTIVE","ldap":"ACTIVE","saml":"ACTIVE"}`}
	cr := authenticationStrategies("authentication", "INACTIVE", "ACTIVE", "ACTIVE")
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: authenticationPath, Body: map[string]string{"db": "INACTIVE", "ldap": "ACTIVE", "saml": "ACTIVE"}})
}

func TestUpdateClientErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, response: `{"status":400,"title":"bad"}`}
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := connectTo(t, api).Update(t.Context(), cr); err == nil {
		t.Error("want an error for a 400 response")
	}
}

func TestCreateSendsNoRequest(t *testing.T) {
	api := &fakeAPI{}
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestDeleteSendsNoRequest(t *testing.T) {
	api := &fakeAPI{}
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := connectTo(t, api).Delete(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := unreachable(t).Observe(t.Context(), cr); err == nil {
		t.Error("want an error when the server is unreachable")
	}
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	cr := authenticationStrategies("authentication", "ACTIVE", "INACTIVE", "INACTIVE")
	if _, err := unreachable(t).Update(t.Context(), cr); err == nil {
		t.Error("want an error when the server is unreachable")
	}
}
