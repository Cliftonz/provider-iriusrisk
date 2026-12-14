// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package issuetrackerprofile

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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/Cliftonz/provider-iriusrisk/apis/issuetrackerprofile/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const (
	profileID     = "52ce06fa-551a-11ed-bdc3-0242ac120002"
	profilesPath  = "/api/v2/issue-tracker-profiles"
	profilePath   = profilesPath + "/" + profileID
	publishPath   = profilePath + "/publish"
	namespace     = "team-a"
	secretName    = "jira-token"
	secretKey     = "token"
	token         = "jira-api-token"
	jiraURL       = "https://acme.atlassian.net"
	publishedJira = `{"name":"Jira Cloud","issueTrackerType":"jira","url":"https://acme.atlassian.net","proxyUrl":"","proxyUsername":"","projectId":"SEC","authenticationMethod":"token","userAsReporter":false,"issueType":"Task"}`
)

type externalClient = managed.TypedExternalClient[*v1alpha1.IssueTrackerProfile]

type request struct {
	Method string
	Path   string
	Body   map[string]any
}

type reply struct {
	status int
	body   string
	abort  bool
}

type fakeAPI struct {
	replies  map[string]reply
	received []request
}

func kube(secrets ...*corev1.Secret) client.Client {
	b := kfake.NewClientBuilder()
	for _, s := range secrets {
		b = b.WithObjects(s)
	}
	return b.Build()
}

func connectTo(t *testing.T, api *fakeAPI, secrets ...*corev1.Secret) externalClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Body: body})
		rep := api.replies[r.Method+" "+r.URL.Path]
		if rep.abort {
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(kube(secrets...))(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func unreachable(t *testing.T, secrets ...*corev1.Secret) externalClient {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(kube(secrets...))(&clients.Connection{HTTPClient: http.DefaultClient, BaseURL: srv.URL})
}

func azureSpec() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{IssueTrackerType: "azure-dev-ops", Name: "Azure"}
}

func jiraSpec() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType:     "jira",
		Name:                 "Jira Cloud",
		URL:                  new(jiraURL),
		ProjectID:            new("SEC"),
		ProxyURL:             new(""),
		ProxyUsername:        new(""),
		UserAsReporter:       new(false),
		AuthenticationMethod: new("token"),
		IssueType:            new("Task"),
		TokenSecretRef: &xpv2.LocalSecretKeySelector{
			LocalSecretReference: xpv2.LocalSecretReference{Name: secretName},
			Key:                  secretKey,
		},
	}
}

func profile(externalName string, fp v1alpha1.IssueTrackerProfileParameters) *v1alpha1.IssueTrackerProfile {
	cr := &v1alpha1.IssueTrackerProfile{
		ObjectMeta: metav1.ObjectMeta{Name: "jira", Namespace: namespace},
		Spec:       v1alpha1.IssueTrackerProfileSpec{ForProvider: fp},
	}
	meta.SetExternalName(cr, externalName)
	return cr
}

func observed(fp v1alpha1.IssueTrackerProfileParameters) *v1alpha1.IssueTrackerProfile {
	cr := profile(profileID, fp)
	cr.Status.AtProvider.TokenHash = kit.Hash([]byte(token))
	return cr
}

func tokenSecret(value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: namespace},
		Data:       map[string][]byte{secretKey: []byte(value)},
	}
}

func remoteBody(fields string) string {
	return `{"id":"` + profileID + `"` + fields + `}`
}

func published(configuration string) string {
	return remoteBody(`,"published":` + configuration)
}

func getReply(status int, body string) map[string]reply {
	return map[string]reply{http.MethodGet + " " + profilePath: {status: status, body: body}}
}

func jiraBody() map[string]any {
	return map[string]any{
		"issueTrackerType":     "jira",
		"name":                 "Jira Cloud",
		"url":                  jiraURL,
		"projectId":            "SEC",
		"proxyUrl":             "",
		"proxyUsername":        "",
		"userAsReporter":       false,
		"authenticationMethod": "token",
		"issueType":            "Task",
		"token":                token,
	}
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func observe(t *testing.T, e externalClient, cr *v1alpha1.IssueTrackerProfile) managed.ExternalObservation {
	t.Helper()
	got, err := e.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func assertObservation(t *testing.T, got, want managed.ExternalObservation) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

var (
	absent   = managed.ExternalObservation{}
	drifted  = managed.ExternalObservation{ResourceExists: true}
	upToDate = managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
)

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	assertObservation(t, observe(t, connectTo(t, api), profile("", jiraSpec())), absent)
	assertReceived(t, api)
}

func TestObserveNonUUIDExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	if _, err := connectTo(t, api).Observe(t.Context(), profile("jira", jiraSpec())); err == nil {
		t.Error("error = nil, want an error for an external name that is not a UUID")
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusNotFound, `{"status":404}`)}
	assertObservation(t, observe(t, connectTo(t, api), observed(jiraSpec())), absent)
	assertReceived(t, api, request{Method: http.MethodGet, Path: profilePath})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusInternalServerError, `{"detail":"boom"}`)}
	_, err := connectTo(t, api).Observe(t.Context(), observed(jiraSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("error = %v, want an error reporting HTTP 500 and the body", err)
	}
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusNoContent, "")}
	_, err := connectTo(t, api).Observe(t.Context(), observed(jiraSpec()))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming status 204", err)
	}
}

func TestObservePublishedMatchingSpecIsUpToDate(t *testing.T) {
	draft := strings.Replace(publishedJira, jiraURL, "https://draft.example", 1)
	api := &fakeAPI{replies: getReply(http.StatusOK, remoteBody(`,"published":`+publishedJira+`,"draft":`+draft))}
	cr := observed(jiraSpec())
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), cr), upToDate)
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready reason = %q, want %q", c.Reason, xpv2.ReasonAvailable)
	}
	if cr.Status.AtProvider.ID != profileID {
		t.Errorf("atProvider.id = %q, want %q", cr.Status.AtProvider.ID, profileID)
	}
}

func TestObserveOnlyDraftIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, remoteBody(`,"draft":`+publishedJira))}
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), observed(jiraSpec())), drifted)
}

func TestObservePublishedURLDifferentIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(strings.Replace(publishedJira, jiraURL, "https://other.atlassian.net", 1)))}
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), observed(jiraSpec())), drifted)
}

func TestObservePublishedWithoutURLIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(strings.Replace(publishedJira, `"url":"https://acme.atlassian.net",`, "", 1)))}
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), observed(jiraSpec())), drifted)
}

func TestObserveChangedTokenSecretIsNotUpToDate(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(publishedJira))}
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret("rotated-token")), observed(jiraSpec())), drifted)
}

func TestObserveMissingSecretIsAnError(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(publishedJira))}
	_, err := connectTo(t, api).Observe(t.Context(), observed(jiraSpec()))
	if err == nil || !strings.Contains(err.Error(), secretName) {
		t.Errorf("error = %v, want an error naming Secret %q", err, secretName)
	}
}

func TestObserveMistypedPublishedFieldIsAnError(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(strings.Replace(publishedJira, `"url":"https://acme.atlassian.net"`, `"url":5`, 1)))}
	if _, err := connectTo(t, api, tokenSecret(token)).Observe(t.Context(), observed(jiraSpec())); err == nil {
		t.Error("error = nil, want an error for a published url that is not a string")
	}
}

func TestObserveLateInitializesUnsetFieldsFromPublished(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(strings.Replace(publishedJira, `"issueType":"Task"`, `"issueType":"Task","weaknessPriority":"High","countermeasureManualPriority":["Low","High"],"allowOverride":false`, 1)))}
	cr := observed(jiraSpec())
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), cr), managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true})
	want := jiraSpec()
	want.WeaknessPriority = new("High")
	want.CountermeasureManualPriority = []string{"Low", "High"}
	want.AllowOverride = new(false)
	if !reflect.DeepEqual(cr.Spec.ForProvider, want) {
		t.Errorf("forProvider\n got: %+v\nwant: %+v", cr.Spec.ForProvider, want)
	}
}

func TestObserveDoesNotLateInitializeEmptyPublishedValues(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(`{"name":"Azure","issueTrackerType":"azure-dev-ops","workItemType":"","tags":[],"username":null}`))}
	cr := profile(profileID, azureSpec())
	assertObservation(t, observe(t, connectTo(t, api), cr), upToDate)
	if !reflect.DeepEqual(cr.Spec.ForProvider, azureSpec()) {
		t.Errorf("forProvider = %+v, want it unchanged", cr.Spec.ForProvider)
	}
}

func TestObserveDoesNotLateInitializeFieldsForeignToTheVariant(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(`{"name":"Azure","issueTrackerType":"azure-dev-ops","issueType":"Bug"}`))}
	cr := profile(profileID, azureSpec())
	assertObservation(t, observe(t, connectTo(t, api), cr), upToDate)
	if !reflect.DeepEqual(cr.Spec.ForProvider, azureSpec()) {
		t.Errorf("forProvider = %+v, want it unchanged", cr.Spec.ForProvider)
	}
}

func TestObserveDoesNotLateInitializeFromAnotherTrackerType(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(publishedJira))}
	cr := profile(profileID, azureSpec())
	assertObservation(t, observe(t, connectTo(t, api), cr), drifted)
	if !reflect.DeepEqual(cr.Spec.ForProvider, azureSpec()) {
		t.Errorf("forProvider = %+v, want it unchanged", cr.Spec.ForProvider)
	}
}

func TestObserveComparesLabelsColumnWithPublishedLabelColumn(t *testing.T) {
	spec := v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType: "service-now",
		Name:             "ServiceNow",
		URL:              new("https://acme.service-now.com"),
		ProxyURL:         new(""),
		ProxyUsername:    new(""),
		Username:         new("iriusrisk"),
		LabelsColumn:     new("u_labels"),
	}
	api := &fakeAPI{replies: getReply(http.StatusOK, published(`{"name":"ServiceNow","issueTrackerType":"service-now","url":"https://acme.service-now.com","proxyUrl":"","proxyUsername":"","username":"iriusrisk","labelColumn":"u_labels"}`))}
	assertObservation(t, observe(t, connectTo(t, api), profile(profileID, spec)), upToDate)
}

func TestObserveEmptyProxyURLAgainstPublishedWithoutProxyURLIsUpToDate(t *testing.T) {
	api := &fakeAPI{replies: getReply(http.StatusOK, published(strings.Replace(publishedJira, `"proxyUrl":"",`, "", 1)))}
	assertObservation(t, observe(t, connectTo(t, api, tokenSecret(token)), observed(jiraSpec())), upToDate)
}

func TestObserveEmptyTagsAgainstPublishedWithoutTagsIsUpToDate(t *testing.T) {
	spec := azureSpec()
	spec.Tags = []string{}
	api := &fakeAPI{replies: getReply(http.StatusOK, published(`{"name":"Azure","issueTrackerType":"azure-dev-ops"}`))}
	assertObservation(t, observe(t, connectTo(t, api), profile(profileID, spec)), upToDate)
}

func TestObserveEmptyTagsAgainstPublishedTagsIsNotUpToDate(t *testing.T) {
	spec := azureSpec()
	spec.Tags = []string{}
	api := &fakeAPI{replies: getReply(http.StatusOK, published(`{"name":"Azure","issueTrackerType":"azure-dev-ops","tags":["a"]}`))}
	assertObservation(t, observe(t, connectTo(t, api), profile(profileID, spec)), drifted)
}

func createReplies(publish reply) map[string]reply {
	return map[string]reply{
		http.MethodPost + " " + profilesPath: {status: http.StatusOK, body: remoteBody("")},
		http.MethodPost + " " + publishPath:  publish,
	}
}

func TestCreatePostsJiraBodyWithTokenThenPublishes(t *testing.T) {
	api := &fakeAPI{replies: createReplies(reply{status: http.StatusOK, body: remoteBody("")})}
	cr := profile("", jiraSpec())
	if _, err := connectTo(t, api, tokenSecret(token)).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		request{Method: http.MethodPost, Path: profilesPath, Body: jiraBody()},
		request{Method: http.MethodPost, Path: publishPath},
	)
	if got := meta.GetExternalName(cr); got != profileID {
		t.Errorf("external name = %q, want %q", got, profileID)
	}
	if got, want := cr.Status.AtProvider.TokenHash, kit.Hash([]byte(token)); got != want {
		t.Errorf("tokenHash = %q, want %q", got, want)
	}
}

func TestCreateMissingSecretIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Create(t.Context(), profile("", jiraSpec()))
	if err == nil || !strings.Contains(err.Error(), secretName) {
		t.Errorf("error = %v, want an error naming Secret %q", err, secretName)
	}
	assertReceived(t, api)
}

func TestCreateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{http.MethodPost + " " + profilesPath: {status: http.StatusBadRequest, body: `{"detail":"bad"}`}}}
	cr := profile("", jiraSpec())
	_, err := connectTo(t, api, tokenSecret(token)).Create(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external name = %q, want it unset", got)
	}
}

func TestCreateSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{http.MethodPost + " " + profilesPath: {status: http.StatusNoContent}}}
	_, err := connectTo(t, api, tokenSecret(token)).Create(t.Context(), profile("", jiraSpec()))
	if err == nil || !strings.Contains(err.Error(), "204") {
		t.Errorf("error = %v, want an error naming status 204", err)
	}
}

func TestCreateWithoutUsableIDIsAnError(t *testing.T) {
	for name, body := range map[string]string{
		"missing":     `{}`,
		"nil":         `{"id":"00000000-0000-0000-0000-000000000000"}`,
		"unparseable": `{"id":"not-a-uuid"}`,
	} {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{http.MethodPost + " " + profilesPath: {status: http.StatusOK, body: body}}}
			cr := profile("", jiraSpec())
			_, err := connectTo(t, api, tokenSecret(token)).Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), "200") {
				t.Errorf("error = %v, want an error naming status 200", err)
			}
			if got := meta.GetExternalName(cr); got != "" {
				t.Errorf("external name = %q, want it unset", got)
			}
			assertReceived(t, api, request{Method: http.MethodPost, Path: profilesPath, Body: jiraBody()})
		})
	}
}

func TestCreatePublishFailureSetsExternalNameAndIsAnError(t *testing.T) {
	api := &fakeAPI{replies: createReplies(reply{status: http.StatusInternalServerError, body: `{"detail":"publish failed"}`})}
	cr := profile("", jiraSpec())
	_, err := connectTo(t, api, tokenSecret(token)).Create(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "publish failed") {
		t.Errorf("error = %v, want the publish error", err)
	}
	if got := meta.GetExternalName(cr); got != profileID {
		t.Errorf("external name = %q, want %q", got, profileID)
	}
	if got := cr.Status.AtProvider.TokenHash; got != "" {
		t.Errorf("tokenHash = %q, want it unset until publish succeeds", got)
	}
}

func updateReplies(publish reply) map[string]reply {
	return map[string]reply{
		http.MethodPut + " " + profilePath:  {status: http.StatusOK, body: remoteBody("")},
		http.MethodPost + " " + publishPath: publish,
	}
}

func TestUpdatePutsFullDraftThenPublishes(t *testing.T) {
	api := &fakeAPI{replies: updateReplies(reply{status: http.StatusOK, body: remoteBody("")})}
	cr := profile(profileID, jiraSpec())
	cr.Status.AtProvider.TokenHash = kit.Hash([]byte("old-token"))
	if _, err := connectTo(t, api, tokenSecret(token)).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		request{Method: http.MethodPut, Path: profilePath, Body: jiraBody()},
		request{Method: http.MethodPost, Path: publishPath},
	)
	if got, want := cr.Status.AtProvider.TokenHash, kit.Hash([]byte(token)); got != want {
		t.Errorf("tokenHash = %q, want %q", got, want)
	}
}

func TestUpdateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{http.MethodPut + " " + profilePath: {status: http.StatusBadRequest, body: `{"detail":"bad"}`}}}
	if _, err := connectTo(t, api, tokenSecret(token)).Update(t.Context(), observed(jiraSpec())); err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	assertReceived(t, api, request{Method: http.MethodPut, Path: profilePath, Body: jiraBody()})
}

func TestUpdatePublishFailureKeepsOldHashSoObserveReportsDrift(t *testing.T) {
	api := &fakeAPI{replies: updateReplies(reply{status: http.StatusInternalServerError, body: `{"detail":"publish failed"}`})}
	api.replies[http.MethodGet+" "+profilePath] = reply{status: http.StatusOK, body: published(publishedJira)}
	e := connectTo(t, api, tokenSecret("rotated-token"))
	cr := observed(jiraSpec())
	if _, err := e.Update(t.Context(), cr); err == nil {
		t.Fatal("error = nil, want the publish error")
	}
	if got, want := cr.Status.AtProvider.TokenHash, kit.Hash([]byte(token)); got != want {
		t.Errorf("tokenHash = %q, want the old hash %q", got, want)
	}
	assertObservation(t, observe(t, e, cr), drifted)
}

func TestUpdatePublishTransportErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: updateReplies(reply{abort: true})}
	if _, err := connectTo(t, api, tokenSecret(token)).Update(t.Context(), observed(jiraSpec())); err == nil {
		t.Error("error = nil, want the publish transport error")
	}
}

func TestUpdateWithoutTokenSecretRefOmitsTokenAndClearsHash(t *testing.T) {
	api := &fakeAPI{replies: updateReplies(reply{status: http.StatusOK, body: remoteBody("")})}
	spec := jiraSpec()
	spec.TokenSecretRef = nil
	cr := observed(spec)
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	body := jiraBody()
	delete(body, "token")
	assertReceived(t, api,
		request{Method: http.MethodPut, Path: profilePath, Body: body},
		request{Method: http.MethodPost, Path: publishPath},
	)
	if got := cr.Status.AtProvider.TokenHash; got != "" {
		t.Errorf("tokenHash = %q, want it cleared", got)
	}
}

func TestUpdateSendsEmptyTags(t *testing.T) {
	api := &fakeAPI{replies: updateReplies(reply{status: http.StatusOK, body: remoteBody("")})}
	spec := azureSpec()
	spec.Tags = []string{}
	if _, err := connectTo(t, api).Update(t.Context(), profile(profileID, spec)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api,
		request{Method: http.MethodPut, Path: profilePath, Body: map[string]any{"issueTrackerType": "azure-dev-ops", "name": "Azure", "tags": []any{}}},
		request{Method: http.MethodPost, Path: publishPath},
	)
}

func TestDeleteNotFoundIsSuccess(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{http.MethodDelete + " " + profilePath: {status: http.StatusNotFound, body: `{"status":404}`}}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(jiraSpec())); err != nil {
		t.Errorf("error = %v, want 404 on delete to succeed", err)
	}
	assertReceived(t, api, request{Method: http.MethodDelete, Path: profilePath})
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{http.MethodDelete + " " + profilePath: {status: http.StatusInternalServerError, body: `{"detail":"boom"}`}}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(jiraSpec())); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestUnreachableServerIsAnError(t *testing.T) {
	cases := map[string]func(externalClient) error{
		"observe": func(e externalClient) error {
			_, err := e.Observe(t.Context(), observed(jiraSpec()))
			return err
		},
		"create": func(e externalClient) error {
			_, err := e.Create(t.Context(), profile("", jiraSpec()))
			return err
		},
		"update": func(e externalClient) error {
			_, err := e.Update(t.Context(), observed(jiraSpec()))
			return err
		},
		"delete": func(e externalClient) error {
			_, err := e.Delete(t.Context(), observed(jiraSpec()))
			return err
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			if err := call(unreachable(t, tokenSecret(token))); err == nil {
				t.Error("error = nil, want an error for an unreachable server")
			}
		})
	}
}
