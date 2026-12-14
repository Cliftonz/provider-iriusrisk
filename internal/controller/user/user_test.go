// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package user

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-iriusrisk/apis/user/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const (
	namespace    = "team-a"
	userID       = "5b3c1d2e-3f40-4a5b-8c6d-7e8f9a0b1c2d"
	roleOne      = "1111abcd-1111-4111-8111-111111111111"
	roleTwo      = "22222222-2222-4222-8222-222222222222"
	roleThree    = "33333333-3333-4333-8333-333333333333"
	unitOne      = "4444aaaa-4444-4444-8444-444444444444"
	unitTwo      = "55555555-5555-4555-8555-555555555555"
	usersPath    = "/api/v2/users"
	userPath     = usersPath + "/" + userID
	rolesPath    = userPath + "/global-roles"
	unitsPath    = userPath + "/business-units"
	enablePath   = userPath + "/enable"
	disablePath  = userPath + "/disable"
	firstPage    = "page=0&size=100"
	secondPage   = "page=1&size=100"
	password     = "s3cret"
	secretName   = "jdoe-password"
	secretKey    = "password"
	tokenHint    = "3598"
	previousHash = "previously-applied-password-hash"
	serverError  = `{"status":500,"title":"boom"}`
)

type request struct {
	Method string
	Path   string
	Query  string
	Body   any
}

type reply struct {
	status int
	body   string
}

type fakeAPI struct {
	replies  map[string]reply
	received []request
}

func connectTo(t *testing.T, api *fakeAPI, secrets ...*corev1.Secret) managed.TypedExternalClient[*v1alpha1.User] {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body any
		_ = json.Unmarshal(raw, &body)
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: body})
		key := r.Method + " " + r.URL.Path
		if r.URL.RawQuery != "" {
			key += "?" + r.URL.RawQuery
		}
		rep, ok := api.replies[key]
		if !ok {
			t.Errorf("unexpected request %s", key)
			return
		}
		w.Header().Set("Content-Type", "application/hal+json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return newExternal(fakeKube(secrets...))(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func unreachable(t *testing.T, secrets ...*corev1.Secret) managed.TypedExternalClient[*v1alpha1.User] {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	return newExternal(fakeKube(secrets...))(&clients.Connection{HTTPClient: srv.Client(), BaseURL: srv.URL})
}

func fakeKube(secrets ...*corev1.Secret) client.Client {
	b := kfake.NewClientBuilder()
	for _, s := range secrets {
		b = b.WithObjects(s)
	}
	return b.Build()
}

func passwordSecret() *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: namespace},
		Data:       map[string][]byte{secretKey: []byte(password)},
	}
}

func remoteBody(changes map[string]any) string {
	u := map[string]any{
		"id":                       userID,
		"username":                 "jdoe",
		"firstName":                "Jane",
		"lastName":                 "Doe",
		"email":                    "jane.doe@example.com",
		"passwordExpired":          false,
		"enabled":                  true,
		"showOnboarding":           false,
		"showLibraryNotifications": true,
		"apiToken":                 map[string]any{"hint": tokenHint},
	}
	for k, v := range changes {
		if v == nil {
			delete(u, k)
			continue
		}
		u[k] = v
	}
	raw, err := json.Marshal(u)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func page(number, totalPages int, ids ...string) string {
	items := make([]string, 0, len(ids))
	for _, id := range ids {
		items = append(items, fmt.Sprintf(`{"id":%q}`, id))
	}
	return fmt.Sprintf(`{"_embedded":{"items":[%s]},"page":{"size":100,"number":%d,"totalElements":%d,"totalPages":%d}}`, strings.Join(items, ","), number, len(ids), totalPages)
}

func okReply(body string) reply {
	return reply{status: http.StatusOK, body: body}
}

func userAPI(user string, units ...string) *fakeAPI {
	return &fakeAPI{replies: map[string]reply{
		"GET " + userPath:                     okReply(user),
		"GET " + rolesPath + "?" + firstPage:  okReply(page(0, 2, roleOne)),
		"GET " + rolesPath + "?" + secondPage: okReply(page(1, 2, roleTwo)),
		"GET " + unitsPath + "?" + firstPage:  okReply(page(0, 1, units...)),
		"PUT " + userPath:                     okReply(user),
		"POST " + enablePath:                  okReply(""),
		"POST " + rolesPath + "/" + roleThree: okReply(""),
		"DELETE " + rolesPath + "/" + roleOne: okReply(""),
		"POST " + unitsPath + "/" + unitTwo:   okReply(""),
		"DELETE " + unitsPath + "/" + unitOne: okReply(""),
		"DELETE " + unitsPath + "/" + unitTwo: okReply(""),
	}}
}

func user(externalName string) *v1alpha1.User {
	cr := &v1alpha1.User{
		ObjectMeta: metav1.ObjectMeta{Name: "jdoe", Namespace: namespace},
		Spec: v1alpha1.UserSpec{ForProvider: v1alpha1.UserParameters{
			Username:  "jdoe",
			FirstName: "Jane",
			LastName:  "Doe",
			Email:     "jane.doe@example.com",
			PasswordSecretRef: xpv2.LocalSecretKeySelector{
				LocalSecretReference: xpv2.LocalSecretReference{Name: secretName},
				Key:                  secretKey,
			},
			Enabled:                  true,
			ShowOnboarding:           new(false),
			ShowLibraryNotifications: new(true),
			GlobalRoles:              []string{roleTwo, roleOne},
			BusinessUnits:            []string{unitOne},
		}},
	}
	meta.SetExternalName(cr, externalName)
	return cr
}

func observed(cr *v1alpha1.User) *v1alpha1.User {
	cr.Status.AtProvider = v1alpha1.UserObservation{ID: userID, Enabled: true, APITokenHint: tokenHint, PasswordHash: previousHash}
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func assertErrorNames(t *testing.T, err error, status string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), status) {
		t.Errorf("error = %v, want an error naming HTTP %s", err, status)
	}
}

var (
	getUser            = request{Method: http.MethodGet, Path: userPath}
	getRoles           = request{Method: http.MethodGet, Path: rolesPath, Query: firstPage}
	getRolesSecondPage = request{Method: http.MethodGet, Path: rolesPath, Query: secondPage}
	getUnits           = request{Method: http.MethodGet, Path: unitsPath, Query: firstPage}
	enableUser         = request{Method: http.MethodPost, Path: enablePath}
	putUser            = request{Method: http.MethodPut, Path: userPath, Body: map[string]any{
		"firstName":                "Jane",
		"lastName":                 "Doe",
		"email":                    "jane.doe@example.com",
		"passwordExpired":          false,
		"showOnboarding":           false,
		"showLibraryNotifications": true,
	}}
)

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), user(""))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNonUUIDExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), user("jdoe"))
	if err == nil || !strings.Contains(err.Error(), `"jdoe"`) {
		t.Errorf("error = %v, want an error naming the external name", err)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + userPath: {status: http.StatusNotFound, body: `{"status":404,"title":"Not Found"}`}}}
	got, err := connectTo(t, api).Observe(t.Context(), user(userID))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, getUser)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + userPath: {status: http.StatusInternalServerError, body: serverError}}}
	_, err := connectTo(t, api).Observe(t.Context(), user(userID))
	assertErrorNames(t, err, "500")
}

func TestObserveSuccessWithoutBodyIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"GET " + userPath: {status: http.StatusNoContent}}}
	_, err := connectTo(t, api).Observe(t.Context(), user(userID))
	assertErrorNames(t, err, "204")
}

func TestObserveUserWithoutEnabledIsAnError(t *testing.T) {
	api := userAPI(remoteBody(map[string]any{"enabled": nil}), unitOne)
	_, err := connectTo(t, api).Observe(t.Context(), user(userID))
	assertErrorNames(t, err, "200")
}

func TestObserveMembershipListFailureIsAnError(t *testing.T) {
	cases := map[string]struct {
		key    string
		reply  reply
		status string
	}{
		"GlobalRolesServerError":   {key: "GET " + rolesPath + "?" + firstPage, reply: reply{status: http.StatusInternalServerError, body: serverError}, status: "500"},
		"BusinessUnitsWithoutBody": {key: "GET " + unitsPath + "?" + firstPage, reply: reply{status: http.StatusNoContent}, status: "204"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := userAPI(remoteBody(nil), unitOne)
			api.replies[tc.key] = tc.reply
			_, err := connectTo(t, api).Observe(t.Context(), user(userID))
			assertErrorNames(t, err, tc.status)
		})
	}
}

func TestObserveMembershipPageWithoutPagingIsAnError(t *testing.T) {
	cases := map[string]struct {
		path string
		body string
	}{
		"GlobalRolesWithoutPage":         {path: rolesPath, body: `{"_embedded":{"items":[]}}`},
		"BusinessUnitsWithoutTotalPages": {path: unitsPath, body: `{"_embedded":{"items":[]},"page":{"size":100,"number":0,"totalElements":0}}`},
		"BusinessUnitsWithoutPageNumber": {path: unitsPath, body: `{"_embedded":{"items":[]},"page":{"size":100,"totalElements":0,"totalPages":1}}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := userAPI(remoteBody(nil), unitOne)
			api.replies["GET "+tc.path+"?"+firstPage] = okReply(tc.body)
			_, err := connectTo(t, api).Observe(t.Context(), user(userID))
			assertErrorNames(t, err, "200")
		})
	}
}

func TestObserveMembershipWithoutIDIsAnError(t *testing.T) {
	withoutID := `{"_embedded":{"items":[{"name":"member"}]},"page":{"size":100,"number":0,"totalElements":1,"totalPages":1}}`
	for name, path := range map[string]string{"GlobalRole": rolesPath, "BusinessUnit": unitsPath} {
		t.Run(name, func(t *testing.T) {
			api := userAPI(remoteBody(nil), unitOne)
			api.replies["GET "+path+"?"+firstPage] = okReply(withoutID)
			_, err := connectTo(t, api).Observe(t.Context(), user(userID))
			assertErrorNames(t, err, "200")
		})
	}
}

func TestObserveMatchingUserAndMembershipsAcrossPagesIsUpToDate(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	cr := user(userID)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if want := (v1alpha1.UserObservation{ID: userID, Enabled: true, APITokenHint: tokenHint}); cr.Status.AtProvider != want {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
	assertReceived(t, api, getUser, getRoles, getRolesSecondPage, getUnits)
}

func TestObserveUppercaseSpecUUIDMatchesRemote(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	cr := user(userID)
	cr.Spec.ForProvider.GlobalRoles = []string{roleTwo, strings.ToUpper(roleOne)}
	cr.Spec.ForProvider.BusinessUnits = []string{strings.ToUpper(unitOne)}
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveDetectsDrift(t *testing.T) {
	cases := map[string]struct {
		remote map[string]any
		spec   func(*v1alpha1.UserParameters)
	}{
		"EmailDiffers":                    {remote: map[string]any{"email": "jane@elsewhere.example.com"}},
		"FirstNameDiffers":                {remote: map[string]any{"firstName": "Janet"}},
		"LastNameDiffers":                 {remote: map[string]any{"lastName": "Doherty"}},
		"EnabledDiffers":                  {remote: map[string]any{"enabled": false}},
		"UsernameDiffers":                 {remote: map[string]any{"username": "janed"}},
		"ShowOnboardingDiffers":           {remote: map[string]any{"showOnboarding": true}},
		"ShowLibraryNotificationsDiffers": {remote: map[string]any{"showLibraryNotifications": false}},
		"PasswordExpiredAbsent":           {remote: map[string]any{"passwordExpired": nil}},
		"ExtraRemoteGlobalRole":           {spec: func(fp *v1alpha1.UserParameters) { fp.GlobalRoles = []string{roleTwo} }},
		"MissingRemoteBusinessUnit":       {spec: func(fp *v1alpha1.UserParameters) { fp.BusinessUnits = []string{unitOne, unitTwo} }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := userAPI(remoteBody(tc.remote), unitOne)
			cr := user(userID)
			if tc.spec != nil {
				tc.spec(&cr.Spec.ForProvider)
			}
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

func TestObserveOmittedFieldsLateInitializeFromRemote(t *testing.T) {
	api := userAPI(remoteBody(nil), unitTwo, unitOne)
	cr := user(userID)
	cr.Spec.ForProvider.GlobalRoles = nil
	cr.Spec.ForProvider.BusinessUnits = nil
	cr.Spec.ForProvider.ShowOnboarding = nil
	cr.Spec.ForProvider.ShowLibraryNotifications = nil
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	fp := cr.Spec.ForProvider
	if want := []string{roleOne, roleTwo}; !reflect.DeepEqual(fp.GlobalRoles, want) {
		t.Errorf("globalRoles = %v, want %v", fp.GlobalRoles, want)
	}
	if want := []string{unitOne, unitTwo}; !reflect.DeepEqual(fp.BusinessUnits, want) {
		t.Errorf("businessUnits = %v, want %v", fp.BusinessUnits, want)
	}
	if fp.ShowOnboarding == nil || *fp.ShowOnboarding {
		t.Errorf("showOnboarding = %v, want late-initialized false", fp.ShowOnboarding)
	}
	if fp.ShowLibraryNotifications == nil || !*fp.ShowLibraryNotifications {
		t.Errorf("showLibraryNotifications = %v, want late-initialized true", fp.ShowLibraryNotifications)
	}
}

func TestEmptyMembershipsMatchAnEmptyOrAbsentRemoteSet(t *testing.T) {
	api := userAPI(remoteBody(nil))
	api.replies["GET "+rolesPath+"?"+firstPage] = okReply(`{"page":{"size":100,"number":0,"totalElements":0,"totalPages":0}}`)
	cr := user(userID)
	cr.Spec.ForProvider.GlobalRoles = []string{}
	cr.Spec.ForProvider.BusinessUnits = []string{}
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestEmptyBusinessUnitsRemoveEveryMembership(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne, unitTwo)
	cr := observed(user(userID))
	cr.Spec.ForProvider.BusinessUnits = []string{}
	ext := connectTo(t, api)
	got, err := ext.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if bu := cr.Spec.ForProvider.BusinessUnits; bu == nil || len(bu) != 0 {
		t.Errorf("businessUnits = %#v, want to stay explicitly empty", bu)
	}
	api.received = nil
	if _, err := ext.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, putUser, getRoles, getRolesSecondPage, getUnits,
		request{Method: http.MethodDelete, Path: unitsPath + "/" + unitOne},
		request{Method: http.MethodDelete, Path: unitsPath + "/" + unitTwo})
}

func TestObserveDoesNotCompareOrRecomputePasswordHash(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	cr := observed(user(userID))
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if want := (managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if got := cr.Status.AtProvider.PasswordHash; got != previousHash {
		t.Errorf("passwordHash = %q, want %q kept", got, previousHash)
	}
}

func TestCreateReadsPasswordPostsUserAndStoresHash(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"POST " + usersPath: okReply(remoteBody(nil))}}
	cr := user("")
	if _, err := connectTo(t, api, passwordSecret()).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != userID {
		t.Errorf("external-name = %q, want %q", got, userID)
	}
	if got, want := cr.Status.AtProvider.PasswordHash, kit.Hash([]byte(password)); got != want {
		t.Errorf("passwordHash = %q, want %q", got, want)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: usersPath, Body: map[string]any{
		"username":        "jdoe",
		"firstName":       "Jane",
		"lastName":        "Doe",
		"email":           "jane.doe@example.com",
		"password":        password,
		"passwordExpired": false,
	}})
}

func TestCreateWithoutPasswordSecretIsAnErrorWithoutRequests(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Create(t.Context(), user(""))
	if err == nil || !strings.Contains(err.Error(), secretName) {
		t.Errorf("error = %v, want an error naming Secret %q", err, secretName)
	}
	assertReceived(t, api)
}

func TestCreateServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{"POST " + usersPath: {status: http.StatusInternalServerError, body: serverError}}}
	cr := user("")
	_, err := connectTo(t, api, passwordSecret()).Create(t.Context(), cr)
	assertErrorNames(t, err, "500")
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external-name = %q, want it unset", got)
	}
}

func TestCreateDisabledUserDisablesItAfterCreate(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + usersPath:   okReply(remoteBody(nil)),
		"POST " + disablePath: okReply(""),
	}}
	cr := user("")
	cr.Spec.ForProvider.Enabled = false
	if _, err := connectTo(t, api, passwordSecret()).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if len(api.received) != 2 || api.received[1] != (request{Method: http.MethodPost, Path: disablePath}) {
		t.Errorf("received requests = %#v, want the create followed by POST %s", api.received, disablePath)
	}
}

func TestCreateDisableFailureKeepsExternalNameAndReturnsError(t *testing.T) {
	api := &fakeAPI{replies: map[string]reply{
		"POST " + usersPath:   okReply(remoteBody(nil)),
		"POST " + disablePath: {status: http.StatusInternalServerError, body: serverError},
	}}
	cr := user("")
	cr.Spec.ForProvider.Enabled = false
	_, err := connectTo(t, api, passwordSecret()).Create(t.Context(), cr)
	assertErrorNames(t, err, "500")
	if got := meta.GetExternalName(cr); got != userID {
		t.Errorf("external-name = %q, want %q", got, userID)
	}
}

func TestCreateSuccessWithoutUserIDIsAnError(t *testing.T) {
	cases := map[string]struct {
		reply  reply
		status string
	}{
		"WithoutBody": {reply: reply{status: http.StatusNoContent}, status: "204"},
		"WithoutID":   {reply: okReply(remoteBody(map[string]any{"id": nil})), status: "200"},
		"NilUUID":     {reply: okReply(remoteBody(map[string]any{"id": "00000000-0000-0000-0000-000000000000"})), status: "200"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"POST " + usersPath: tc.reply}}
			cr := user("")
			_, err := connectTo(t, api, passwordSecret()).Create(t.Context(), cr)
			assertErrorNames(t, err, tc.status)
			if got := meta.GetExternalName(cr); got != "" {
				t.Errorf("external-name = %q, want it unset", got)
			}
		})
	}
}

func TestUpdatePutsUserThenEnablesThenSyncsMemberships(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	cr := observed(user(userID))
	cr.Status.AtProvider.Enabled = false
	cr.Spec.ForProvider.GlobalRoles = []string{roleThree, roleTwo}
	cr.Spec.ForProvider.BusinessUnits = []string{unitTwo}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, putUser, enableUser,
		getRoles, getRolesSecondPage, getUnits,
		request{Method: http.MethodPost, Path: rolesPath + "/" + roleThree},
		request{Method: http.MethodDelete, Path: rolesPath + "/" + roleOne},
		request{Method: http.MethodPost, Path: unitsPath + "/" + unitTwo},
		request{Method: http.MethodDelete, Path: unitsPath + "/" + unitOne})
}

func TestUpdateServerErrorIsAnError(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	api.replies["PUT "+userPath] = reply{status: http.StatusInternalServerError, body: serverError}
	_, err := connectTo(t, api).Update(t.Context(), observed(user(userID)))
	assertErrorNames(t, err, "500")
	assertReceived(t, api, putUser)
}

func TestUpdateToggleFailureSkipsMemberships(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	api.replies["POST "+enablePath] = reply{status: http.StatusInternalServerError, body: serverError}
	cr := observed(user(userID))
	cr.Status.AtProvider.Enabled = false
	_, err := connectTo(t, api).Update(t.Context(), cr)
	assertErrorNames(t, err, "500")
	assertReceived(t, api, putUser, enableUser)
}

func TestUpdateMembershipDeleteFailureIsAnError(t *testing.T) {
	api := userAPI(remoteBody(nil), unitOne)
	api.replies["DELETE "+unitsPath+"/"+unitOne] = reply{status: http.StatusInternalServerError, body: serverError}
	cr := observed(user(userID))
	cr.Spec.ForProvider.BusinessUnits = []string{}
	_, err := connectTo(t, api).Update(t.Context(), cr)
	assertErrorNames(t, err, "500")
}

func TestDelete(t *testing.T) {
	cases := map[string]struct {
		reply   reply
		wantErr bool
	}{
		"Deleted":     {reply: reply{status: http.StatusNoContent}},
		"NotFound":    {reply: reply{status: http.StatusNotFound, body: `{"status":404,"title":"Not Found"}`}},
		"ServerError": {reply: reply{status: http.StatusInternalServerError, body: serverError}, wantErr: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{replies: map[string]reply{"DELETE " + userPath: tc.reply}}
			_, err := connectTo(t, api).Delete(t.Context(), observed(user(userID)))
			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, want error %t", err, tc.wantErr)
			}
			assertReceived(t, api, request{Method: http.MethodDelete, Path: userPath})
		})
	}
}

func TestObserveUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Observe(t.Context(), user(userID)); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestCreateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t, passwordSecret()).Create(t.Context(), user("")); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestUpdateUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Update(t.Context(), observed(user(userID))); err == nil {
		t.Error("error = nil, want the transport error")
	}
}

func TestDeleteUnreachableServerIsAnError(t *testing.T) {
	if _, err := unreachable(t).Delete(t.Context(), observed(user(userID))); err == nil {
		t.Error("error = nil, want the transport error")
	}
}
