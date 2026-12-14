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

func TestOutOfRangeValuesAreRejected(t *testing.T) {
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
			cr := &v1alpha1.FeatureSettings{
				ObjectMeta: metav1.ObjectMeta{GenerateName: "features-", Namespace: "default"},
				Spec:       v1alpha1.FeatureSettingsSpec{ForProvider: tc.forProvider},
			}
			err := kube.Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want %q", err, tc.want)
			}
		})
	}
}
