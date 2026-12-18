// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"path/filepath"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-iriusrisk/apis/featuresettings/v1alpha1"
)

func kubeClient(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "featuresettings.iriusrisk.m.clifton.quest_featuresettings.yaml")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Stop() })

	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	kube, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	return kube
}

func featureSettings(forProvider v1alpha1.FeatureSettingsParameters) *v1alpha1.FeatureSettings {
	return &v1alpha1.FeatureSettings{
		ObjectMeta: metav1.ObjectMeta{GenerateName: "features-", Namespace: "default"},
		Spec:       v1alpha1.FeatureSettingsSpec{ForProvider: forProvider},
	}
}

func TestOutOfRangeValuesAreRejected(t *testing.T) {
	kube := kubeClient(t)
	cases := map[string]struct {
		forProvider v1alpha1.FeatureSettingsParameters
		want        string
	}{
		"maxRetentionForAuditLogsInDays below minimum": {
			forProvider: v1alpha1.FeatureSettingsParameters{MaxRetentionForAuditLogsInDays: new(int32(-1))},
			want:        "should be greater than or equal to 0",
		},
		"maxRiskProfile above maximum": {
			forProvider: v1alpha1.FeatureSettingsParameters{MaxRiskProfile: new(int32(101))},
			want:        "should be less than or equal to 100",
		},
		"allowedExternalSitesToEmbedProjects not matching the pattern": {
			forProvider: v1alpha1.FeatureSettingsParameters{AllowedExternalSitesToEmbedProjects: new("not a url!")},
			want:        "should match",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), featureSettings(tc.forProvider))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestNonUUIDWhitelistEntryIsRejected(t *testing.T) {
	cr := featureSettings(v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{"not-a-uuid"}})
	if err := kubeClient(t).Create(t.Context(), cr); err == nil || !strings.Contains(err.Error(), "should match") {
		t.Errorf("create error = %v, want %q", err, "should match")
	}
}

func TestUppercaseWhitelistEntryIsRejected(t *testing.T) {
	cr := featureSettings(v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{"3FA85F64-5717-4562-B3FC-2C963F66AFA6"}})
	if err := kubeClient(t).Create(t.Context(), cr); err == nil || !strings.Contains(err.Error(), "should match") {
		t.Errorf("create error = %v, want %q", err, "should match")
	}
}

func TestUUIDWhitelistEntryIsAccepted(t *testing.T) {
	cr := featureSettings(v1alpha1.FeatureSettingsParameters{SearchableLibrariesWhitelist: []string{"3fa85f64-5717-4562-b3fc-2c963f66afa6"}})
	if err := kubeClient(t).Create(t.Context(), cr); err != nil {
		t.Errorf("create error = %v, want nil", err)
	}
}
