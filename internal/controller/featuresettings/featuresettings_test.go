// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package featuresettings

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/Cliftonz/provider-iriusrisk/apis/featuresettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
)

const (
	settingsPath   = "/api/v2/features/settings"
	libraryA       = "a73275a0-2243-674d-f976-3344dff7f999"
	libraryB       = "3fa85f64-5717-4562-b3fc-2c963f66afa6"
	remoteSettings = `{
		"enableCustomFields": true,
		"enableThreatDeletion": false,
		"enableModelWithAi": true,
		"showImportTemplateOnMainQuestionnaire": false,
		"enableMarkCountermeasureAsImplementedWhenTestPass": true,
		"enableMarkCountermeasureAsImplementedWhenTestRun": false,
		"defaultOwnerForThreatsAndCountermeasures": {"username": "bob", "fullName": "Bob Smith"},
		"maxRetentionForAuditLogsInDays": 90,
		"externalUrl": "https://acme.iriusrisk.com",
		"enableAutomaticRemovalOfThreatAndCountermeasuresNotApplying": true,
		"enableAutomaticRemovalOfWeaknessesWithoutCountermeasures": false,
		"ignoreRulesWithErrors": true,
		"useProjectRiskProfile": false,
		"maxRiskProfile": 100,
		"minRiskProfile": 0,
		"autoGenerateProjectRef": true,
		"projectRefValidationPattern": "^[a-z]+$",
		"searchableLibrariesWhitelist": [
			{"uuid": "` + libraryA + `", "referenceId": "lib-a", "name": "Library A"},
			{"uuid": "` + libraryB + `", "referenceId": "lib-b", "name": "Library B"}
		],
		"ignoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures": false,
		"enableEmbeddedProjects": true,
		"allowedExternalSitesToEmbedProjects": "https://jira.com",
		"allowComponentsWithoutTrustZone": true,
		"autoAddNewProjectsToCreatorBusinessUnit": false,
		"enableArchiveProjects": true
	}`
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
	down     bool
}

func connectTo(t *testing.T, api *fakeAPI) managed.TypedExternalClient[*v1alpha1.FeatureSettings] {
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
	if api.down {
		srv.Close()
	}
	return newExternal(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func featureSettings(externalName string, fp v1alpha1.FeatureSettingsParameters) *v1alpha1.FeatureSettings {
	cr := &v1alpha1.FeatureSettings{Spec: v1alpha1.FeatureSettingsSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func remote(t *testing.T, edit func(map[string]any)) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(remoteSettings), &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func observe(t *testing.T, cr *v1alpha1.FeatureSettings, response string) managed.ExternalObservation {
	t.Helper()
	api := &fakeAPI{status: http.StatusOK, response: response}
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: settingsPath})
	return got
}

func update(t *testing.T, cr *v1alpha1.FeatureSettings) map[string]any {
	t.Helper()
	api := &fakeAPI{status: http.StatusOK, response: remoteSettings}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if len(api.received) != 1 || api.received[0].Method != http.MethodPut || api.received[0].Path != settingsPath {
		t.Fatalf("received requests = %#v, want one PUT %s", api.received, settingsPath)
	}
	return api.received[0].Body
}

func assertUpToDate(t *testing.T, got managed.ExternalObservation, want bool) {
	t.Helper()
	if !got.ResourceExists || got.ResourceUpToDate != want {
		t.Errorf("observation = %+v, want an existing resource with ResourceUpToDate %v", got, want)
	}
}

func TestObserveAdoptsAndLateInitializesUnsetFields(t *testing.T) {
	cr := featureSettings("", v1alpha1.FeatureSettingsParameters{})
	got := observe(t, cr, remoteSettings)
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if name := meta.GetExternalName(cr); name != "features" {
		t.Errorf("external name = %q, want %q", name, "features")
	}
	fp := cr.Spec.ForProvider
	if fp.EnableCustomFields == nil || !*fp.EnableCustomFields {
		t.Errorf("enableCustomFields = %v, want true", fp.EnableCustomFields)
	}
	if fp.MaxRetentionForAuditLogsInDays == nil || *fp.MaxRetentionForAuditLogsInDays != 90 {
		t.Errorf("maxRetentionForAuditLogsInDays = %v, want 90", fp.MaxRetentionForAuditLogsInDays)
	}
	if fp.DefaultOwnerForThreatsAndCountermeasures == nil || *fp.DefaultOwnerForThreatsAndCountermeasures != "bob" {
		t.Errorf("defaultOwnerForThreatsAndCountermeasures = %v, want bob", fp.DefaultOwnerForThreatsAndCountermeasures)
	}
	if want := []string{libraryA, libraryB}; !reflect.DeepEqual(fp.SearchableLibrariesWhitelist, want) {
		t.Errorf("searchableLibrariesWhitelist = %v, want %v", fp.SearchableLibrariesWhitelist, want)
	}
	if !cr.GetCondition(xpv2.TypeReady).Equal(xpv2.Available()) {
		t.Errorf("Ready condition = %#v, want Available", cr.GetCondition(xpv2.TypeReady))
	}
}

func TestObserveOverwritesForeignExternalName(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	observe(t, cr, remoteSettings)
	meta.SetExternalName(cr, "foo")
	got := observe(t, cr, remoteSettings)
	if !got.ResourceLateInitialized {
		t.Errorf("observation = %+v, want ResourceLateInitialized", got)
	}
	if name := meta.GetExternalName(cr); name != "features" {
		t.Errorf("external name = %q, want %q", name, "features")
	}
}

func TestObserveWithNothingToLateInitializeDoesNotFlag(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	observe(t, cr, remoteSettings)
	if got := observe(t, cr, remoteSettings); got.ResourceLateInitialized {
		t.Errorf("observation = %+v, want ResourceLateInitialized false", got)
	}
}

func TestObserveDifferingEnableCustomFieldsIsDrift(t *testing.T) {
	assertUpToDate(t, observe(t, featureSettings("features", v1alpha1.FeatureSettingsParameters{EnableCustomFields: new(false)}), remoteSettings), false)
}

func TestObserveComparesWhitelistAsSet(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{libraryB, libraryA}})
	assertUpToDate(t, observe(t, cr, remoteSettings), true)
}

func TestObserveIgnoresRemoteWhitelistDuplicates(t *testing.T) {
	response := remote(t, func(m map[string]any) {
		m["searchableLibrariesWhitelist"] = []any{map[string]any{"uuid": libraryA}, map[string]any{"uuid": libraryB}, map[string]any{"uuid": libraryA}}
	})
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{libraryA, libraryB}})
	assertUpToDate(t, observe(t, cr, response), true)
}

func TestObserveSkipsWhitelistEntriesWithoutUUID(t *testing.T) {
	response := remote(t, func(m map[string]any) {
		m["searchableLibrariesWhitelist"] = []any{map[string]any{"uuid": libraryA}, map[string]any{"name": "no uuid"}}
	})
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	assertUpToDate(t, observe(t, cr, response), true)
	if want := []string{libraryA}; !reflect.DeepEqual(cr.Spec.ForProvider.SearchableLibrariesWhitelist, want) {
		t.Errorf("searchableLibrariesWhitelist = %v, want %v", cr.Spec.ForProvider.SearchableLibrariesWhitelist, want)
	}
	if got := update(t, cr)["searchableLibrariesWhitelist"]; !reflect.DeepEqual(got, []any{libraryA}) {
		t.Errorf("sent searchableLibrariesWhitelist = %v, want [%s]", got, libraryA)
	}
}

func TestObserveEmptyWhitelistAgainstNonEmptyRemoteIsDrift(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{}})
	assertUpToDate(t, observe(t, cr, remoteSettings), false)
}

func TestEmptyWhitelistSurvivesJSONRoundTrip(t *testing.T) {
	raw, err := json.Marshal(v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	var got v1alpha1.FeatureSettingsParameters
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.SearchableLibrariesWhitelist == nil {
		t.Errorf("searchableLibrariesWhitelist after round trip of %s is nil, want []", raw)
	}
}

func TestUpdateWithEmptyWhitelistSendsEmptyArray(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{}})
	if got := update(t, cr)["searchableLibrariesWhitelist"]; !reflect.DeepEqual(got, []any{}) {
		t.Errorf("sent searchableLibrariesWhitelist = %#v, want []", got)
	}
}

func TestObserveEmptyRemoteStringLeavesSpecUnsetAndUpToDate(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	assertUpToDate(t, observe(t, cr, remote(t, func(m map[string]any) { m["externalUrl"] = "" })), true)
	if cr.Spec.ForProvider.ExternalURL != nil {
		t.Errorf("externalUrl = %q, want unset", *cr.Spec.ForProvider.ExternalURL)
	}
}

func TestObserveAbsentRemoteFieldsLeaveUnsetSpecUpToDateAndUpdateFillsRequired(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	response := remote(t, func(m map[string]any) {
		delete(m, "externalUrl")
		delete(m, "allowComponentsWithoutTrustZone")
	})
	assertUpToDate(t, observe(t, cr, response), true)
	body := update(t, cr)
	if got, ok := body["externalUrl"]; !ok || got != "" {
		t.Errorf("sent externalUrl = %#v (present %v), want \"\"", got, ok)
	}
	if got, ok := body["allowComponentsWithoutTrustZone"]; ok {
		t.Errorf("sent allowComponentsWithoutTrustZone = %#v, want it omitted", got)
	}
}

func TestObserveEmptySpecStringEqualsEmptyOrAbsentRemote(t *testing.T) {
	cases := map[string]func(map[string]any){
		"remote empty":  func(m map[string]any) { m["externalUrl"] = "" },
		"remote absent": func(m map[string]any) { delete(m, "externalUrl") },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{ExternalURL: new("")})
			assertUpToDate(t, observe(t, cr, remote(t, edit)), true)
		})
	}
}

func TestObserveEmptySpecWhitelistEqualsAbsentRemote(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{}})
	assertUpToDate(t, observe(t, cr, remote(t, func(m map[string]any) { delete(m, "searchableLibrariesWhitelist") })), true)
}

func TestObserveSpecFieldAbsentFromRemoteIsDrift(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{ExternalURL: new("https://acme.iriusrisk.com")})
	assertUpToDate(t, observe(t, cr, remote(t, func(m map[string]any) { delete(m, "externalUrl") })), false)
}

func TestObserveWithoutRemoteOwnerLeavesSpecUnsetAndUpdateSendsEmpty(t *testing.T) {
	cases := map[string]func(map[string]any){
		"owner absent": func(m map[string]any) { delete(m, "defaultOwnerForThreatsAndCountermeasures") },
		"username nil": func(m map[string]any) {
			m["defaultOwnerForThreatsAndCountermeasures"] = map[string]any{"fullName": "Bob Smith"}
		},
		"username empty": func(m map[string]any) { m["defaultOwnerForThreatsAndCountermeasures"] = map[string]any{"username": ""} },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
			assertUpToDate(t, observe(t, cr, remote(t, edit)), true)
			if cr.Spec.ForProvider.DefaultOwnerForThreatsAndCountermeasures != nil {
				t.Errorf("defaultOwnerForThreatsAndCountermeasures = %q, want unset", *cr.Spec.ForProvider.DefaultOwnerForThreatsAndCountermeasures)
			}
			if got := update(t, cr)["defaultOwnerForThreatsAndCountermeasures"]; got != "" {
				t.Errorf("sent defaultOwnerForThreatsAndCountermeasures = %#v, want \"\"", got)
			}
		})
	}
}

func TestObserveDeletedDoesNotExistWithoutRequest(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want a nonexistent resource", got)
	}
	assertReceived(t, api)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, response: `{"detail":"boom"}`}
	_, err := connectTo(t, api).Observe(t.Context(), featureSettings("features", v1alpha1.FeatureSettingsParameters{}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error naming 500", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusNoContent}
	_, err := connectTo(t, api).Observe(t.Context(), featureSettings("features", v1alpha1.FeatureSettingsParameters{}))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming 204", err)
	}
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	if _, err := connectTo(t, &fakeAPI{down: true}).Observe(t.Context(), cr); err == nil {
		t.Error("want an error for an unreachable server")
	}
}

func TestUpdatePutsSpecOverLateInitializedRemoteValues(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{EnableCustomFields: new(false)})
	observe(t, cr, remoteSettings)
	want := map[string]any{}
	if err := json.Unmarshal([]byte(remoteSettings), &want); err != nil {
		t.Fatal(err)
	}
	want["enableCustomFields"] = false
	want["defaultOwnerForThreatsAndCountermeasures"] = "bob"
	want["searchableLibrariesWhitelist"] = []any{libraryA, libraryB}
	if got := update(t, cr); !reflect.DeepEqual(got, want) {
		t.Errorf("sent body\n got: %#v\nwant: %#v", got, want)
	}
}

func TestUpdateClientErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, response: `{"detail":"bad"}`}
	_, err := connectTo(t, api).Update(t.Context(), featureSettings("features", v1alpha1.FeatureSettingsParameters{}))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error naming 400", err)
	}
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	cr := featureSettings("features", v1alpha1.FeatureSettingsParameters{})
	if _, err := connectTo(t, &fakeAPI{down: true}).Update(t.Context(), cr); err == nil {
		t.Error("want an error for an unreachable server")
	}
}

func TestCreateMakesNoRequest(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Create(t.Context(), featureSettings("features", v1alpha1.FeatureSettingsParameters{})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}

func TestDeleteMakesNoRequest(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Delete(t.Context(), featureSettings("features", v1alpha1.FeatureSettingsParameters{})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api)
}
