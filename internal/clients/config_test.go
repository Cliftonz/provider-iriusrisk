// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/Cliftonz/provider-iriusrisk/apis/v1beta1"
)

const (
	namespace          = "team-a"
	providerConfigName = "default"
	validCredentials   = `{"baseUrl":"https://acme.iriusrisk.com","apiToken":"token-123"}`
)

func credentialsSpec(secretNamespace string) v1beta1.ProviderConfigSpec {
	return v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{
		Source: xpv2.CredentialsSourceSecret,
		CommonCredentialSelectors: xpv2.CommonCredentialSelectors{SecretRef: &xpv2.SecretKeySelector{
			SecretReference: xpv2.SecretReference{Name: "iriusrisk-creds", Namespace: secretNamespace},
			Key:             "credentials",
		}},
	}}
}

func kubeClient(t *testing.T, pc client.Object, secretNamespace, credentials string) client.WithWatch {
	t.Helper()
	s := runtime.NewScheme()
	if err := corev1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	if err := v1beta1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "iriusrisk-creds", Namespace: secretNamespace},
		Data:       map[string][]byte{"credentials": []byte(credentials)},
	}
	return kfake.NewClientBuilder().WithScheme(s).WithObjects(pc, secret).Build()
}

func managed(kind string) *fake.ModernManaged {
	mg := &fake.ModernManaged{ObjectMeta: metav1.ObjectMeta{Name: "my-project", Namespace: namespace, UID: "mg-uid"}}
	mg.SetProviderConfigReference(&xpv2.ProviderConfigReference{Kind: kind, Name: providerConfigName})
	return mg
}

func namespacedProviderConfig() *v1beta1.ProviderConfig {
	return &v1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: providerConfigName, Namespace: namespace},
		Spec:       credentialsSpec(""),
	}
}

func newClient(t *testing.T, credentials string) (*Connection, error) {
	t.Helper()
	kube := kubeClient(t, namespacedProviderConfig(), namespace, credentials)
	return NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind))
}

func listUsages(t *testing.T, kube client.Client) []v1beta1.ProviderConfigUsage {
	t.Helper()
	usages := &v1beta1.ProviderConfigUsageList{}
	if err := kube.List(context.Background(), usages); err != nil {
		t.Fatal(err)
	}
	return usages.Items
}

func TestNewClientRejectsMalformedJSON(t *testing.T) {
	_, err := newClient(t, `{"baseUrl":`)
	var syntaxErr *json.SyntaxError
	if !errors.Is(err, ErrMalformedCredentials) || !errors.As(err, &syntaxErr) {
		t.Fatalf("NewClient() error = %v, want %v wrapping a JSON syntax error", err, ErrMalformedCredentials)
	}
}

func TestNewClientRequiresBaseURL(t *testing.T) {
	cases := map[string]string{
		"Absent":    `{"apiToken":"token-123"}`,
		"Blank":     `{"baseUrl":"","apiToken":"token-123"}`,
		"SlashOnly": `{"baseUrl":"/","apiToken":"token-123"}`,
	}
	for name, credentials := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := newClient(t, credentials); !errors.Is(err, ErrMissingBaseURL) {
				t.Fatalf("NewClient() error = %v, want %v", err, ErrMissingBaseURL)
			}
		})
	}
}

func TestNewClientRequiresAPIToken(t *testing.T) {
	cases := map[string]string{
		"Absent":         `{"baseUrl":"https://acme.iriusrisk.com"}`,
		"Blank":          `{"baseUrl":"https://acme.iriusrisk.com","apiToken":""}`,
		"WhitespaceOnly": `{"baseUrl":"https://acme.iriusrisk.com","apiToken":"  "}`,
		"NewlineOnly":    `{"baseUrl":"https://acme.iriusrisk.com","apiToken":"\n"}`,
	}
	for name, credentials := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := newClient(t, credentials); !errors.Is(err, ErrMissingAPIToken) {
				t.Fatalf("NewClient() error = %v, want %v", err, ErrMissingAPIToken)
			}
		})
	}
}

func TestNewClientRejectsInvalidBaseURL(t *testing.T) {
	cases := map[string]string{
		"Relative":     "acme.iriusrisk.com",
		"NotHTTP":      "ftp://acme.iriusrisk.com",
		"NoHost":       "https://",
		"Unparseable":  "https://acme.iriusrisk.com:port",
		"Query":        "https://acme.iriusrisk.com?x=1",
		"Fragment":     "https://acme.iriusrisk.com#f",
		"UserInfo":     "https://u:p@acme.iriusrisk.com",
		"BareQuery":    "https://acme.iriusrisk.com?",
		"BareFragment": "https://acme.iriusrisk.com#",
	}
	for name, baseURL := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := newClient(t, `{"baseUrl":"`+baseURL+`","apiToken":"token-123"}`); !errors.Is(err, ErrInvalidBaseURL) {
				t.Fatalf("NewClient() error = %v, want %v", err, ErrInvalidBaseURL)
			}
		})
	}
}

func TestNewClientTrimsTrailingSlashesFromBaseURL(t *testing.T) {
	cases := map[string]string{
		"Plain":           "https://acme.iriusrisk.com",
		"TrailingSlash":   "https://acme.iriusrisk.com/",
		"TrailingSlashes": "https://acme.iriusrisk.com//",
		"HTTP":            "http://acme.iriusrisk.com",
		"Path":            "https://acme.iriusrisk.com/sub",
	}
	for name, baseURL := range cases {
		t.Run(name, func(t *testing.T) {
			conn, err := newClient(t, `{"baseUrl":"`+baseURL+`","apiToken":"token-123"}`)
			if err != nil {
				t.Fatalf("NewClient() unexpected error: %v", err)
			}
			want := strings.TrimRight(baseURL, "/")
			if conn.BaseURL != want {
				t.Fatalf("Connection.BaseURL = %q, want %q", conn.BaseURL, want)
			}
		})
	}
}

func TestNewClientSetsSixtySecondTimeout(t *testing.T) {
	conn, err := newClient(t, validCredentials)
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
	if conn.HTTPClient.Timeout != 60*time.Second {
		t.Fatalf("HTTPClient.Timeout = %v, want 60s", conn.HTTPClient.Timeout)
	}
}

func TestNewClientPanicsOnUnknownProviderConfigKind(t *testing.T) {
	kube := kubeClient(t, namespacedProviderConfig(), namespace, validCredentials)
	want := "providerConfigRef kind must be ProviderConfig or ClusterProviderConfig, got UnregisteredKind"
	defer func() {
		if got := recover(); got != want {
			t.Fatalf("NewClient() panic = %v, want %q", got, want)
		}
	}()
	_, _ = NewClient(context.Background(), kube, managed("UnregisteredKind"))
}

func TestNewClientNamespacedConfigUsesResourceNamespace(t *testing.T) {
	pc := &v1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: providerConfigName, Namespace: namespace},
		Spec:       credentialsSpec("elsewhere"),
	}
	kube := kubeClient(t, pc, namespace, validCredentials)
	if _, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind)); err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
}

func TestNewClientClusterConfigUsesSecretRefNamespace(t *testing.T) {
	pc := &v1beta1.ClusterProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: providerConfigName},
		Spec:       credentialsSpec("crossplane-system"),
	}
	kube := kubeClient(t, pc, "crossplane-system", validCredentials)
	if _, err := NewClient(context.Background(), kube, managed(v1beta1.ClusterProviderConfigKind)); err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
}

func TestNewClientReportsMissingProviderConfig(t *testing.T) {
	cases := map[string]struct {
		pc   client.Object
		kind string
	}{
		"ProviderConfig":        {pc: &v1beta1.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: namespace}, Spec: credentialsSpec("")}, kind: v1beta1.ProviderConfigKind},
		"ClusterProviderConfig": {pc: &v1beta1.ClusterProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "other"}, Spec: credentialsSpec(namespace)}, kind: v1beta1.ClusterProviderConfigKind},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			kube := kubeClient(t, tc.pc, namespace, validCredentials)
			_, err := NewClient(context.Background(), kube, managed(tc.kind))
			if !kerrors.IsNotFound(err) || !strings.HasPrefix(err.Error(), errGetProviderConfig) {
				t.Fatalf("NewClient() error = %v, want a not-found error wrapped with %q", err, errGetProviderConfig)
			}
		})
	}
}

func TestNewClientReportsMissingSecret(t *testing.T) {
	kube := kubeClient(t, namespacedProviderConfig(), "elsewhere", validCredentials)
	_, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind))
	if !kerrors.IsNotFound(err) || !strings.HasPrefix(err.Error(), errExtractCredentials) {
		t.Fatalf("NewClient() error = %v, want a not-found error wrapped with %q", err, errExtractCredentials)
	}
}

func TestNewClientReportsMissingCredentialsKey(t *testing.T) {
	pc := namespacedProviderConfig()
	pc.Spec.Credentials.SecretRef.Key = "apiCredentials"
	kube := kubeClient(t, pc, namespace, validCredentials)
	_, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind))
	if !errors.Is(err, ErrMissingCredentialsKey) || !strings.Contains(err.Error(), "apiCredentials") || !strings.Contains(err.Error(), "iriusrisk-creds") {
		t.Fatalf("NewClient() error = %v, want %v naming Secret iriusrisk-creds and key apiCredentials", err, ErrMissingCredentialsKey)
	}
}

func TestNewClientTracksProviderConfigUsage(t *testing.T) {
	kube := kubeClient(t, namespacedProviderConfig(), namespace, validCredentials)
	if _, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind)); err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
	usages := listUsages(t, kube)
	if len(usages) != 1 || usages[0].ProviderConfigReference.Name != providerConfigName {
		t.Fatalf("ProviderConfigUsages = %+v, want one usage of ProviderConfig default", usages)
	}
}

func TestNewClientDoesNotTrackUsageForInvalidCredentials(t *testing.T) {
	kube := kubeClient(t, namespacedProviderConfig(), namespace, `{"baseUrl":"https://acme.iriusrisk.com"}`)
	if _, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind)); !errors.Is(err, ErrMissingAPIToken) {
		t.Fatalf("NewClient() error = %v, want %v", err, ErrMissingAPIToken)
	}
	if usages := listUsages(t, kube); len(usages) != 0 {
		t.Fatalf("ProviderConfigUsages = %d, want 0", len(usages))
	}
}

func TestNewClientReportsUsageTrackingFailure(t *testing.T) {
	rejected := errors.New("usage create rejected")
	kube := interceptor.NewClient(kubeClient(t, namespacedProviderConfig(), namespace, validCredentials), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if _, ok := obj.(*v1beta1.ProviderConfigUsage); ok {
				return rejected
			}
			return c.Create(ctx, obj, opts...)
		},
	})
	_, err := NewClient(context.Background(), kube, managed(v1beta1.ProviderConfigKind))
	if !errors.Is(err, rejected) || !strings.HasPrefix(err.Error(), errTrackUsage) {
		t.Fatalf("NewClient() error = %v, want %v wrapped with %q", err, rejected, errTrackUsage)
	}
}
