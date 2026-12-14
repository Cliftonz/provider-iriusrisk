// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package kit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/Cliftonz/provider-iriusrisk/apis/v1beta1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
)

var kinds atomic.Int64

func kindFor(t *testing.T) schema.GroupVersionKind {
	return schema.GroupVersionKind{Group: "test.iriusrisk.clifton.quest", Version: "v1alpha1", Kind: fmt.Sprintf("%s%d", strings.ReplaceAll(t.Name(), "/", ""), kinds.Add(1))}
}

func newManager(t *testing.T, gvk schema.GroupVersionKind) (manager.Manager, *bytes.Buffer) {
	t.Helper()
	s := runtime.NewScheme()
	s.AddKnownTypeWithName(gvk, &fake.ModernManaged{})
	var logs bytes.Buffer
	mgr, err := manager.New(&rest.Config{Host: "http://127.0.0.1:1"}, manager.Options{
		Scheme:                 s,
		Logger:                 zap.New(zap.WriteTo(&logs)),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
	})
	if err != nil {
		t.Fatal(err)
	}
	return mgr, &logs
}

func options(gate controller.Gate) controller.Options {
	o := controller.DefaultOptions()
	o.Logger = logging.NewNopLogger()
	o.MetricOptions = &controller.MetricOptions{}
	o.Gate = gate
	return o
}

func noExternal(*clients.Connection) managed.TypedExternalClient[*fake.ModernManaged] {
	return nil
}

func TestSetupRegistersControllerNamedForKind(t *testing.T) {
	gvk := kindFor(t)
	mgr, _ := newManager(t, gvk)

	if err := Setup(mgr, options(nil), gvk, &fake.ModernManaged{}, nil, noExternal); err != nil {
		t.Fatalf("Setup() unexpected error: %v", err)
	}
	err := Setup(mgr, options(nil), gvk, &fake.ModernManaged{}, nil, noExternal)
	if want := managed.ControllerName(gvk.GroupKind().String()); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("second Setup() error = %v, want a duplicate controller %q", err, want)
	}
}

type firstAddFails struct {
	manager.Manager
	err error
}

func (m *firstAddFails) Add(r manager.Runnable) error {
	if err := m.err; err != nil {
		m.err = nil
		return err
	}
	return m.Manager.Add(r)
}

func TestSetupReturnsStateRecorderAddError(t *testing.T) {
	gvk := kindFor(t)
	mgr, _ := newManager(t, gvk)
	boom := errors.New("boom")

	if err := Setup(&firstAddFails{Manager: mgr, err: boom}, options(nil), gvk, &fake.ModernManaged{}, nil, noExternal); !errors.Is(err, boom) {
		t.Fatalf("Setup() error = %v, want %v", err, boom)
	}
}

type recordingGate struct {
	controller.Gate
	callbacks []func()
	gvks      []schema.GroupVersionKind
}

func (g *recordingGate) Register(callback func(), gvks ...schema.GroupVersionKind) {
	g.callbacks = append(g.callbacks, callback)
	g.gvks = append(g.gvks, gvks...)
}

func (g *recordingGate) open() {
	for _, cb := range g.callbacks {
		cb()
	}
}

func TestSetupGatedDefersSetupUntilKindIsReady(t *testing.T) {
	gvk := kindFor(t)
	mgr, logs := newManager(t, gvk)
	gate := &recordingGate{}

	if err := SetupGated(mgr, options(gate), gvk, &fake.ModernManaged{}, nil, noExternal); err != nil {
		t.Fatalf("SetupGated() unexpected error: %v", err)
	}
	if len(gate.gvks) != 1 || gate.gvks[0] != gvk {
		t.Fatalf("gate registered for %v, want [%v]", gate.gvks, gvk)
	}
	gate.open()

	if logs.Len() != 0 {
		t.Fatalf("logs = %q, want none", logs)
	}
	err := Setup(mgr, options(nil), gvk, &fake.ModernManaged{}, nil, noExternal)
	if want := managed.ControllerName(gvk.GroupKind().String()); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("Setup() after the gate opened error = %v, want a duplicate controller %q", err, want)
	}
}

func TestSetupGatedLogsSetupError(t *testing.T) {
	gvk := kindFor(t)
	mgr, logs := newManager(t, gvk)
	gate := &recordingGate{}
	if err := Setup(mgr, options(nil), gvk, &fake.ModernManaged{}, nil, noExternal); err != nil {
		t.Fatalf("Setup() unexpected error: %v", err)
	}

	if err := SetupGated(mgr, options(gate), gvk, &fake.ModernManaged{}, nil, noExternal); err != nil {
		t.Fatalf("SetupGated() unexpected error: %v", err)
	}
	gate.open()

	for _, want := range []string{"unable to setup reconciler", gvk.String(), managed.ControllerName(gvk.GroupKind().String())} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs = %q, want them to contain %q", logs, want)
		}
	}
}

func fakeIriusRisk(t *testing.T) (api *httptest.Server, token *string) {
	t.Helper()
	token = new(string)
	api = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*token = r.Header.Get("api-token")
	}))
	t.Cleanup(api.Close)
	return api, token
}

func kubeWithProviderConfig(t *testing.T, credentials string) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	if err := corev1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	if err := v1beta1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	pc := &v1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: "team-a"},
		Spec: v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{
			Source: xpv2.CredentialsSourceSecret,
			CommonCredentialSelectors: xpv2.CommonCredentialSelectors{SecretRef: &xpv2.SecretKeySelector{
				SecretReference: xpv2.SecretReference{Name: "iriusrisk-creds"},
				Key:             "credentials",
			}},
		}},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "iriusrisk-creds", Namespace: "team-a"},
		Data:       map[string][]byte{"credentials": []byte(credentials)},
	}
	return kfake.NewClientBuilder().WithScheme(s).WithObjects(pc, secret).Build()
}

func managedWithConfig(kind string) *fake.ModernManaged {
	mg := &fake.ModernManaged{ObjectMeta: metav1.ObjectMeta{Name: "my-project", Namespace: "team-a", UID: "mg-uid"}}
	mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Kind: kind, Name: "default"})
	return mg
}

func TestConnectHandsConnectionToExternal(t *testing.T) {
	api, token := fakeIriusRisk(t)
	kube := kubeWithProviderConfig(t, fmt.Sprintf(`{"baseUrl":%q,"apiToken":"secret-token"}`, api.URL))
	var got *clients.Connection
	newExternal := func(c *clients.Connection) managed.TypedExternalClient[*fake.ModernManaged] {
		got = c
		return nil
	}

	if _, err := connector(kube, newExternal).Connect(t.Context(), managedWithConfig(v1beta1.ProviderConfigKind)); err != nil {
		t.Fatalf("Connect() unexpected error: %v", err)
	}

	if got == nil {
		t.Fatal("NewExternal was not handed a Connection")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, got.BaseURL+"/api/v2/projects", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := got.HTTPClient.Do(req)
	if err != nil {
		t.Fatalf("GET unexpected error: %v", err)
	}
	_ = resp.Body.Close()
	if *token != "secret-token" {
		t.Fatalf("api-token = %q, want secret-token", *token)
	}
}

func TestConnectReturnsConnectionError(t *testing.T) {
	kube := kubeWithProviderConfig(t, `{"baseUrl":"https://acme.iriusrisk.com"}`)
	_, err := connector(kube, noExternal).Connect(t.Context(), managedWithConfig(v1beta1.ProviderConfigKind))

	if !errors.Is(err, clients.ErrMissingAPIToken) {
		t.Fatalf("Connect() error = %v, want %v", err, clients.ErrMissingAPIToken)
	}
}

func kubeWithSecret(t *testing.T, secret *corev1.Secret) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	if err := corev1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	return kfake.NewClientBuilder().WithScheme(s).WithObjects(secret).Build()
}

func trackerToken() xpv2.LocalSecretKeySelector {
	return xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "tracker-token"}, Key: "token"}
}

func secretIn(namespace, key string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "tracker-token", Namespace: namespace},
		Data:       map[string][]byte{key: []byte("t0k3n")},
	}
}

func TestSecretValueReturnsReferencedKey(t *testing.T) {
	got, err := SecretValue(t.Context(), kubeWithSecret(t, secretIn("team-a", "token")), "team-a", trackerToken())
	if err != nil {
		t.Fatalf("SecretValue() unexpected error: %v", err)
	}
	if string(got) != "t0k3n" {
		t.Errorf("SecretValue() = %q, want t0k3n", got)
	}
}

func TestSecretValueReportsMissingSecret(t *testing.T) {
	_, err := SecretValue(t.Context(), kubeWithSecret(t, secretIn("team-b", "token")), "team-a", trackerToken())
	if !kerrors.IsNotFound(err) {
		t.Fatalf("SecretValue() error = %v, want NotFound", err)
	}
}

func TestSecretValueNamesMissingKey(t *testing.T) {
	_, err := SecretValue(t.Context(), kubeWithSecret(t, secretIn("team-a", "other")), "team-a", trackerToken())
	if err == nil {
		t.Fatal("SecretValue() error = nil, want a missing key error")
	}
	for _, want := range []string{`"token"`, `"tracker-token"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("SecretValue() error = %q, want it to contain %s", err, want)
		}
	}
}

func TestHashIsLowercaseHexSHA256(t *testing.T) {
	if got, want := Hash([]byte("abc")), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"; got != want {
		t.Errorf("Hash(abc) = %q, want %q", got, want)
	}
}

type fakeResponse struct {
	code int
	body string
}

func (r fakeResponse) StatusCode() int { return r.code }
func (r fakeResponse) Status() string  { return fmt.Sprintf("%d %s", r.code, http.StatusText(r.code)) }
func (r fakeResponse) GetBody() []byte { return []byte(r.body) }

func TestCheckStatusAcceptsSuccess(t *testing.T) {
	for _, code := range []int{http.StatusOK, http.StatusCreated, http.StatusNoContent} {
		if err := CheckStatus("get project", fakeResponse{code: code}); err != nil {
			t.Errorf("CheckStatus(%d) = %v, want nil", code, err)
		}
	}
}

func TestCheckStatusReportsActionStatusAndBody(t *testing.T) {
	for _, code := range []int{http.StatusSwitchingProtocols, http.StatusMultipleChoices, http.StatusBadRequest, http.StatusNotFound, http.StatusTooManyRequests, http.StatusInternalServerError} {
		r := fakeResponse{code: code, body: `{"message":"nope"}`}
		err := CheckStatus("get project", r)
		if err == nil {
			t.Fatalf("CheckStatus(%d) = nil, want error", code)
		}
		for _, want := range []string{"get project", r.Status(), r.body} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("CheckStatus(%d) = %q, want it to contain %q", code, err, want)
			}
		}
	}
}

func TestNotFound(t *testing.T) {
	for code, want := range map[int]bool{http.StatusNotFound: true, http.StatusOK: false, http.StatusGone: false, http.StatusInternalServerError: false} {
		if got := NotFound(fakeResponse{code: code}); got != want {
			t.Errorf("NotFound(%d) = %v, want %v", code, got, want)
		}
	}
}

func TestValueOfNilIsZero(t *testing.T) {
	if got := Value[string](nil); got != "" {
		t.Errorf("Value(nil) = %q, want empty", got)
	}
}

func TestValueOfPointerIsPointee(t *testing.T) {
	s := "x"
	if got := Value(&s); got != "x" {
		t.Errorf("Value(&x) = %q, want x", got)
	}
}

func TestTimeOfNilIsNil(t *testing.T) {
	if got := Time(nil); got != nil {
		t.Errorf("Time(nil) = %v, want nil", got)
	}
}

func TestTimeOfValueIsSameInstant(t *testing.T) {
	at := time.Date(2026, 11, 18, 9, 30, 0, 0, time.UTC)
	if got := Time(&at); got == nil || !got.Time.Equal(at) {
		t.Errorf("Time(%v) = %v, want %v", at, got, at)
	}
}

func managedNamed(externalName string) *fake.ModernManaged {
	mg := &fake.ModernManaged{}
	meta.SetExternalName(mg, externalName)
	return mg
}

func TestExternalUUIDParsesExternalName(t *testing.T) {
	want := uuid.MustParse("3f2c1b7e-9a4d-4c2e-8f1a-6b5d4e3c2a10")
	got, err := ExternalUUID(managedNamed(want.String()))
	if err != nil {
		t.Fatalf("ExternalUUID() unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("ExternalUUID() = %v, want %v", got, want)
	}
}

func TestExternalUUIDNamesMalformedExternalName(t *testing.T) {
	_, err := ExternalUUID(managedNamed("not-a-uuid"))
	if err == nil || !strings.Contains(err.Error(), `"not-a-uuid"`) {
		t.Fatalf("ExternalUUID() error = %v, want it to name %q", err, "not-a-uuid")
	}
}

func TestSecretValueRejectsEmptyValue(t *testing.T) {
	secret := secretIn("team-a", "token")
	secret.Data["token"] = []byte{}

	_, err := SecretValue(t.Context(), kubeWithSecret(t, secret), "team-a", trackerToken())
	if err == nil {
		t.Fatal("SecretValue() error = nil, want an empty value error")
	}
	for _, want := range []string{`"token"`, `"tracker-token"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("SecretValue() error = %q, want it to contain %s", err, want)
		}
	}
}

const statusOK = "200 OK"

func pageMeta(number, totalPages int) *iriusrisk.PageMetadata {
	return &iriusrisk.PageMetadata{Number: &number, TotalPages: &totalPages}
}

func pages(t *testing.T, ps ...Page[string]) func(context.Context, int) (Page[string], error) {
	t.Helper()
	next := 0
	return func(_ context.Context, page int) (Page[string], error) {
		if page != next {
			t.Fatalf("fetch(page %d), want page %d", page, next)
		}
		next++
		return ps[page], nil
	}
}

func TestWalkAccumulatesPagesInOrder(t *testing.T) {
	got, err := Walk(t.Context(), "list projects", pages(t,
		Page[string]{Items: []string{"a", "b"}, Meta: pageMeta(0, 2), Status: statusOK},
		Page[string]{Items: []string{"c"}, Meta: pageMeta(1, 2), Status: statusOK},
	))
	if err != nil {
		t.Fatalf("Walk() unexpected error: %v", err)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Walk() = %v, want %v", got, want)
	}
}

func TestWalkReturnsSinglePage(t *testing.T) {
	got, err := Walk(t.Context(), "list projects", pages(t,
		Page[string]{Items: []string{"a"}, Meta: pageMeta(0, 1), Status: statusOK},
	))
	if err != nil {
		t.Fatalf("Walk() unexpected error: %v", err)
	}
	if want := []string{"a"}; !slices.Equal(got, want) {
		t.Errorf("Walk() = %v, want %v", got, want)
	}
}

func TestWalkOfEmptyPageIsNil(t *testing.T) {
	got, err := Walk(t.Context(), "list projects", pages(t,
		Page[string]{Meta: pageMeta(0, 0), Status: statusOK},
	))
	if err != nil {
		t.Fatalf("Walk() unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("Walk() = %#v, want nil", got)
	}
}

func TestWalkRejectsPageWithoutNumberAndTotalPages(t *testing.T) {
	number, totalPages := 0, 1
	for name, m := range map[string]*iriusrisk.PageMetadata{
		"MissingMeta":       nil,
		"MissingNumber":     {TotalPages: &totalPages},
		"MissingTotalPages": {Number: &number},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Walk(t.Context(), "list projects", pages(t,
				Page[string]{Items: []string{"a"}, Meta: m, Status: statusOK},
			))
			if err == nil {
				t.Fatal("Walk() error = nil, want a missing page metadata error")
			}
			for _, want := range []string{"list projects", statusOK} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("Walk() error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestWalkReturnsFetchError(t *testing.T) {
	boom := errors.New("boom")
	_, err := Walk(t.Context(), "list projects", func(context.Context, int) (Page[string], error) {
		return Page[string]{}, boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Walk() error = %v, want %v unchanged", err, boom)
	}
}
