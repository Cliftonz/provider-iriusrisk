// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package trustzone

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/Cliftonz/provider-iriusrisk/apis/trustzone/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	trustZoneID    = "5bd55cf5-2b9f-4991-8099-40b40e98cdfc"
	trustZonesPath = "/api/v2/trust-zones"
	trustZonePath  = trustZonesPath + "/" + trustZoneID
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

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.TrustZone] {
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

func trustZone(externalName string) *v1alpha1.TrustZone {
	cr := &v1alpha1.TrustZone{Spec: v1alpha1.TrustZoneSpec{ForProvider: v1alpha1.TrustZoneParameters{
		ReferenceID:        "internet",
		Name:               "Internet",
		Description:        new("Untrusted public zone"),
		TrustRating:        10,
		SharedWithAllUsers: true,
	}}}
	meta.SetExternalName(cr, externalName)
	return cr
}

const remoteBody = `{"id":"` + trustZoneID + `","referenceId":"internet","name":"Internet","description":"Untrusted public zone","trustRating":10,"sharedWithAllUsers":true,"defaultTrustZone":false}`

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
	got, err := connectTo(t, api).Observe(t.Context(), trustZone(""))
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
	got, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: trustZonePath})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, `500 Internal Server Error: {"status":500,"title":"boom"}`)
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, "204")
}

func TestObserveNonUUIDExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), trustZone("internet"))
	assertErrorContains(t, err, `"internet"`)
	assertReceived(t, api)
}

func TestCreateWithoutDescriptionOmitsDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := trustZone("")
	cr.Spec.ForProvider.Description = nil
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.received[0].Body["description"]; ok {
		t.Errorf("body = %#v, want no description", api.received[0].Body)
	}
}

func TestObserveMatchingTrustZoneIsUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := trustZone(trustZoneID)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.TrustZoneObservation{ID: trustZoneID}); !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: trustZonePath})
}

func TestObserveChangedTrustRatingIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"trustRating":10`, `"trustRating":1`, 1)}
	got, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveLateInitializesDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := trustZone(trustZoneID)
	cr.Spec.ForProvider.Description = nil
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if got := cr.Spec.ForProvider.Description; got == nil || *got != "Untrusted public zone" {
		t.Errorf("description = %v, want late-initialized from the API", got)
	}
}

var fullRequestBody = map[string]any{
	"referenceId":        "internet",
	"name":               "Internet",
	"description":        "Untrusted public zone",
	"trustRating":        float64(10),
	"sharedWithAllUsers": true,
}

func TestCreateSetsExternalNameFromBodyID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := trustZone("")
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != trustZoneID {
		t.Errorf("external name = %q, want %q", got, trustZoneID)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: trustZonesPath, Body: fullRequestBody})
}

func TestCreateClientErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, response: `{"status":400,"title":"duplicate referenceId"}`}
	cr := trustZone("")
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "400")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Create(t.Context(), trustZone(""))
	assertErrorContains(t, err, "204")
}

func TestCreateSuccessWithoutIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{}`}
	cr := trustZone("")
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "200")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestObserveEmptyRemoteDescriptionIsNotLateInitialized(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"description":"Untrusted public zone"`, `"description":""`, 1)}
	cr := trustZone(trustZoneID)
	cr.Spec.ForProvider.Description = nil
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

func TestObserveOmittedRequiredFieldIsNotUpToDate(t *testing.T) {
	cases := map[string]struct {
		omit string
		zero func(*v1alpha1.TrustZoneParameters)
	}{
		"Name":               {omit: `"name":"Internet",`, zero: func(fp *v1alpha1.TrustZoneParameters) { fp.Name = "" }},
		"TrustRating":        {omit: `"trustRating":10,`, zero: func(fp *v1alpha1.TrustZoneParameters) { fp.TrustRating = 0 }},
		"SharedWithAllUsers": {omit: `"sharedWithAllUsers":true,`, zero: func(fp *v1alpha1.TrustZoneParameters) { fp.SharedWithAllUsers = false }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, tc.omit, "", 1)}
			cr := trustZone(trustZoneID)
			tc.zero(&cr.Spec.ForProvider)
			got, err := connectTo(t, api).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
				t.Errorf("observation = %+v, want %+v", got, want)
			}
		})
	}
}

func unreachable(t *testing.T) managed.TypedExternalClient[*v1alpha1.TrustZone] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func TestUnreachableServerIsAnError(t *testing.T) {
	cases := map[string]func(managed.TypedExternalClient[*v1alpha1.TrustZone]) error{
		"Observe": func(e managed.TypedExternalClient[*v1alpha1.TrustZone]) error {
			_, err := e.Observe(t.Context(), trustZone(trustZoneID))
			return err
		},
		"Create": func(e managed.TypedExternalClient[*v1alpha1.TrustZone]) error {
			_, err := e.Create(t.Context(), trustZone(""))
			return err
		},
		"Update": func(e managed.TypedExternalClient[*v1alpha1.TrustZone]) error {
			_, err := e.Update(t.Context(), trustZone(trustZoneID))
			return err
		},
		"Delete": func(e managed.TypedExternalClient[*v1alpha1.TrustZone]) error {
			_, err := e.Delete(t.Context(), trustZone(trustZoneID))
			return err
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			if err := call(unreachable(t)); err == nil {
				t.Error("error = nil, want the transport error")
			}
		})
	}
}

func TestUpdatePutsEveryField(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	if _, err := connectTo(t, api).Update(t.Context(), trustZone(trustZoneID)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: trustZonePath, Body: fullRequestBody})
}

func TestUpdateWithoutDescriptionSendsEmptyDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := trustZone(trustZoneID)
	cr.Spec.ForProvider.Description = nil
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := api.received[0].Body["description"]; got != "" {
		t.Errorf("description = %#v, want empty string", got)
	}
}

func TestUpdateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Update(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, "500")
}

func TestDeleteDeletesTrustZone(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	if _, err := connectTo(t, api).Delete(t.Context(), trustZone(trustZoneID)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: trustZonePath})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, response: `{"status":404,"title":"Not Found"}`}
	if _, err := connectTo(t, api).Delete(t.Context(), trustZone(trustZoneID)); err != nil {
		t.Errorf("error = %v, want none", err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"status":500,"title":"boom"}`}
	_, err := connectTo(t, api).Delete(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, "500")
}

func TestCreateWithNilUUIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: `{"id":"00000000-0000-0000-0000-000000000000"}`}
	cr := trustZone("")
	_, err := connectTo(t, api).Create(t.Context(), cr)
	assertErrorContains(t, err, "200")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want none", got)
	}
}

func TestObserveDifferentRemoteReferenceIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"referenceId":"internet"`, `"referenceId":"dmz"`, 1)}
	_, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, `"internet"`)
	assertErrorContains(t, err, `"dmz"`)
}

func TestObserveEmptySpecDescriptionMatchesAbsentRemoteDescription(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"description":"Untrusted public zone",`, "", 1)}
	cr := trustZone(trustZoneID)
	cr.Spec.ForProvider.Description = new("")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func defaultTrustZone(externalName string) *v1alpha1.TrustZone {
	cr := trustZone(externalName)
	cr.Status.AtProvider = v1alpha1.TrustZoneObservation{ID: trustZoneID, DefaultTrustZone: true}
	return cr
}

func TestObserveDefaultTrustZoneIsUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.NewReplacer(`"trustRating":10`, `"trustRating":1`, `"defaultTrustZone":false`, `"defaultTrustZone":true`).Replace(remoteBody)}
	cr := trustZone(trustZoneID)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestUpdateDefaultTrustZoneDoesNotCallAPI(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	if _, err := connectTo(t, api).Update(t.Context(), defaultTrustZone(trustZoneID)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestDeleteDefaultTrustZoneDoesNotCallAPI(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	if _, err := connectTo(t, api).Delete(t.Context(), defaultTrustZone(trustZoneID)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestObserveRemoteWithoutReferenceIDIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: strings.Replace(remoteBody, `"referenceId":"internet",`, "", 1)}
	_, err := connectTo(t, api).Observe(t.Context(), trustZone(trustZoneID))
	assertErrorContains(t, err, "200 OK without a referenceId")
}

func TestObserveDeletingDefaultTrustZoneDoesNotExistWithoutRequest(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: remoteBody}
	cr := defaultTrustZone(trustZoneID)
	cr.SetDeletionTimestamp(new(metav1.Now()))
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}
