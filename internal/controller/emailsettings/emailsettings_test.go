// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package emailsettings

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/Cliftonz/provider-iriusrisk/apis/emailsettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const (
	namespace               = "team-a"
	settingsPath            = "/api/v2/email/settings"
	password                = "s3cret"
	secretName              = "smtp-password"
	secretKey               = "password"
	sender                  = "noreply@example.com"
	iriusriskServerResponse = `{"deliveryEnabled":true,"deliveryServer":"IRIUSRISK","defaultSender":"noreply@example.com","defaultEmailServerAvailable":true}`
	emptySenderResponse     = `{"deliveryEnabled":true,"deliveryServer":"IRIUSRISK","defaultSender":"","defaultEmailServerAvailable":true}`
)

type request struct {
	Method string
	Path   string
	Body   map[string]any
}

type fakeAPI struct {
	status   int
	response string
	drop     bool
	received []request
}

func connectTo(t *testing.T, api *fakeAPI, secrets ...*corev1.Secret) managed.TypedExternalClient[*v1alpha1.EmailSettings] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Body: body})
		if api.drop {
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
			return
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(api.status)
		_, _ = io.WriteString(w, api.response)
	}))
	t.Cleanup(srv.Close)
	b := kfake.NewClientBuilder()
	for _, secret := range secrets {
		b = b.WithObjects(secret)
	}
	return newExternal(b.Build())(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func settings(externalName string) *v1alpha1.EmailSettings {
	cr := &v1alpha1.EmailSettings{
		ObjectMeta: metav1.ObjectMeta{Name: "email", Namespace: namespace},
		Spec: v1alpha1.EmailSettingsSpec{ForProvider: v1alpha1.EmailSettingsParameters{
			DeliveryEnabled: true,
			DeliveryServer:  "iriusrisk",
		}},
	}
	meta.SetExternalName(cr, externalName)
	return cr
}

func customSettings() *v1alpha1.EmailSettings {
	cr := settings("email")
	cr.Spec.ForProvider.DeliveryServer = "custom"
	cr.Spec.ForProvider.DefaultSender = new(sender)
	cr.Spec.ForProvider.CustomDeliveryServer = &v1alpha1.CustomDeliveryServer{
		Host:           new("smtp.example.com"),
		Port:           new(int32(587)),
		Username:       new("notifications"),
		EnableSSLTLS:   new(false),
		EnableStartTLS: new(true),
	}
	return cr
}

func withPassword(cr *v1alpha1.EmailSettings) *v1alpha1.EmailSettings {
	cr.Spec.ForProvider.CustomDeliveryServer.PasswordSecretRef = &xpv2.LocalSecretKeySelector{
		LocalSecretReference: xpv2.LocalSecretReference{Name: secretName},
		Key:                  secretKey,
	}
	cr.Status.AtProvider.PasswordHash = kit.Hash([]byte(password))
	return cr
}

func passwordSecret(value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: namespace},
		Data:       map[string][]byte{secretKey: []byte(value)},
	}
}

func customServerResponse(settingsChanges, serverChanges map[string]any) string {
	server := map[string]any{"host": "smtp.example.com", "port": 587, "username": "notifications", "isPasswordSet": true, "enableSSLTLS": false, "enableStartTLS": true}
	settings := map[string]any{"deliveryEnabled": true, "deliveryServer": "CUSTOM", "customDeliveryServer": server, "defaultSender": sender, "defaultEmailServerAvailable": false}
	apply(server, serverChanges)
	apply(settings, settingsChanges)
	raw, err := json.Marshal(settings)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func apply(dst, changes map[string]any) {
	for k, v := range changes {
		if v == nil {
			delete(dst, k)
			continue
		}
		dst[k] = v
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

var (
	wantGet  = request{Method: http.MethodGet, Path: settingsPath}
	upToDate = managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	drifted  = managed.ExternalObservation{ResourceExists: true}
)

func TestObserveAdoptsIriusriskSettingsAndIsUpToDate(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: iriusriskServerResponse}
	cr := settings("")
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true})
	if name := meta.GetExternalName(cr); name != "email" {
		t.Errorf("external name = %q, want %q", name, "email")
	}
	if got := cr.Spec.ForProvider.DefaultSender; got == nil || *got != sender {
		t.Errorf("forProvider.defaultSender = %v, want it late-initialised to %q", got, sender)
	}
	if got := cr.Status.AtProvider.DefaultEmailServerAvailable; got == nil || !*got {
		t.Errorf("atProvider.defaultEmailServerAvailable = %v, want true", got)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, wantGet)
}

func TestObserveOverwritesOtherExternalName(t *testing.T) {
	cr := settings("foo")
	cr.Spec.ForProvider.DefaultSender = new(sender)
	got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: iriusriskServerResponse}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true})
	if name := meta.GetExternalName(cr); name != "email" {
		t.Errorf("external name = %q, want %q", name, "email")
	}
}

func TestObserveDoesNotLateInitialiseEmptyRemoteString(t *testing.T) {
	cr := settings("email")
	got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: emptySenderResponse}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, upToDate)
	if cr.Spec.ForProvider.DefaultSender != nil {
		t.Errorf("forProvider.defaultSender = %q, want it left unset", *cr.Spec.ForProvider.DefaultSender)
	}
}

func TestObserveDifferentHostIsDrift(t *testing.T) {
	cr := customSettings()
	got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: customServerResponse(nil, map[string]any{"host": "mail.example.com"})}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, drifted)
}

func TestObserveSpecFieldSetWhileRemoteAbsentIsDrift(t *testing.T) {
	for name, tc := range map[string]struct {
		settingsChanges map[string]any
		serverChanges   map[string]any
		deliveryEnabled bool
	}{
		"DeliveryEnabled": {settingsChanges: map[string]any{"deliveryEnabled": nil}},
		"EnableSSLTLS":    {serverChanges: map[string]any{"enableSSLTLS": nil}, deliveryEnabled: true},
		"EnableStartTLS":  {serverChanges: map[string]any{"enableStartTLS": nil}, deliveryEnabled: true},
		"Port":            {serverChanges: map[string]any{"port": nil}, deliveryEnabled: true},
		"Host":            {serverChanges: map[string]any{"host": nil}, deliveryEnabled: true},
	} {
		t.Run(name, func(t *testing.T) {
			cr := customSettings()
			cr.Spec.ForProvider.DeliveryEnabled = tc.deliveryEnabled
			got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: customServerResponse(tc.settingsChanges, tc.serverChanges)}).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, drifted)
		})
	}
}

func TestObserveSpecFieldUnsetWhileRemoteAbsentIsNotCompared(t *testing.T) {
	cr := customSettings()
	cr.Spec.ForProvider.CustomDeliveryServer.EnableSSLTLS = nil
	got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: customServerResponse(nil, map[string]any{"enableSSLTLS": nil})}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, upToDate)
}

func TestObserveCustomServerPasswordIsUpToDateOnlyWhenSetAndHashMatches(t *testing.T) {
	for name, tc := range map[string]struct {
		isPasswordSet bool
		secret        string
		want          managed.ExternalObservation
	}{
		"HashMatchesAndPasswordSet": {isPasswordSet: true, secret: password, want: upToDate},
		"PasswordNotSet":            {isPasswordSet: false, secret: password, want: drifted},
		"SecretChanged":             {isPasswordSet: true, secret: "rotated", want: drifted},
	} {
		t.Run(name, func(t *testing.T) {
			cr := withPassword(customSettings())
			response := customServerResponse(nil, map[string]any{"isPasswordSet": tc.isPasswordSet})
			got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: response}, passwordSecret(tc.secret)).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			assertObservation(t, got, tc.want)
		})
	}
}

func TestObserveMissingPasswordSecretIsAnError(t *testing.T) {
	cr := withPassword(customSettings())
	_, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: customServerResponse(nil, nil)}).Observe(t.Context(), cr)
	if !kerrors.IsNotFound(err) {
		t.Errorf("error = %v, want the Secret not found", err)
	}
}

func TestObserveDeletedIsAbsentWithoutRequest(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: iriusriskServerResponse}
	cr := settings("email")
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, managed.ExternalObservation{})
	assertReceived(t, api)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	_, err := connectTo(t, &fakeAPI{status: http.StatusInternalServerError, response: `{"detail":"boom"}`}).Observe(t.Context(), settings("email"))
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("error = %v, want an error reporting HTTP 500 with its body", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	_, err := connectTo(t, &fakeAPI{status: http.StatusNoContent}).Observe(t.Context(), settings("email"))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error reporting HTTP 204", err)
	}
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	if _, err := connectTo(t, &fakeAPI{drop: true}).Observe(t.Context(), settings("email")); err == nil {
		t.Error("error = nil, want a transport error")
	}
}

func TestUpdateSendsLowercaseServerStringUsernameAndPasswordAndRecordsHash(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, response: customServerResponse(nil, nil)}
	cr := withPassword(customSettings())
	cr.Status.AtProvider.PasswordHash = ""
	if _, err := connectTo(t, api, passwordSecret(password)).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if want := kit.Hash([]byte(password)); cr.Status.AtProvider.PasswordHash != want {
		t.Errorf("atProvider.passwordHash = %q, want %q", cr.Status.AtProvider.PasswordHash, want)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: settingsPath, Body: map[string]any{
		"deliveryEnabled": true,
		"deliveryServer":  "custom",
		"defaultSender":   sender,
		"customDeliveryServer": map[string]any{
			"host":           "smtp.example.com",
			"port":           float64(587),
			"username":       "notifications",
			"password":       password,
			"enableSSLTLS":   false,
			"enableStartTLS": true,
		},
	}})
}

func TestUpdateClientErrorIsAnErrorAndDoesNotRecordHash(t *testing.T) {
	cr := withPassword(customSettings())
	cr.Status.AtProvider.PasswordHash = ""
	_, err := connectTo(t, &fakeAPI{status: http.StatusBadRequest, response: `{"detail":"invalid host"}`}, passwordSecret(password)).Update(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	if cr.Status.AtProvider.PasswordHash != "" {
		t.Errorf("atProvider.passwordHash = %q, want it unset after a failed update", cr.Status.AtProvider.PasswordHash)
	}
}

func TestUpdateMissingPasswordSecretIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK}
	_, err := connectTo(t, api).Update(t.Context(), withPassword(customSettings()))
	if !kerrors.IsNotFound(err) {
		t.Errorf("error = %v, want the Secret not found", err)
	}
	assertReceived(t, api)
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	if _, err := connectTo(t, &fakeAPI{drop: true}).Update(t.Context(), settings("email")); err == nil {
		t.Error("error = nil, want a transport error")
	}
}

func TestCreateAndDeleteMakeNoRequest(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError}
	cr := settings("email")
	e := connectTo(t, api)
	if _, err := e.Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Delete(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestObserveEmptySpecStringMatchesAbsentRemote(t *testing.T) {
	cr := settings("email")
	cr.Spec.ForProvider.DefaultSender = new("")
	got, err := connectTo(t, &fakeAPI{status: http.StatusOK, response: `{"deliveryEnabled":true,"deliveryServer":"IRIUSRISK"}`}).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertObservation(t, got, upToDate)
}
