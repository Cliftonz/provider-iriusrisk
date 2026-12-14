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

	"github.com/Cliftonz/provider-iriusrisk/apis/securityclassification/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "securityclassification.iriusrisk.m.clifton.quest_securityclassifications.yaml")},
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

func securityClassification(name string, fp v1alpha1.SecurityClassificationParameters) *v1alpha1.SecurityClassification {
	return &v1alpha1.SecurityClassification{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.SecurityClassificationSpec{ForProvider: fp},
	}
}

func TestReferenceIDIsImmutable(t *testing.T) {
	kube := startKube(t)
	sc := securityClassification("confidential", v1alpha1.SecurityClassificationParameters{ReferenceID: "confidential", Name: "Confidential", Confidentiality: 3, Integrity: 3, Availability: 3})
	if err := kube.Create(t.Context(), sc); err != nil {
		t.Fatal(err)
	}
	sc.Spec.ForProvider.ReferenceID = "secret"
	err := kube.Update(t.Context(), sc)
	if err == nil || !strings.Contains(err.Error(), "referenceId is immutable") {
		t.Errorf("update error = %v, want referenceId is immutable", err)
	}
}

func TestNameLongerThan255IsRejected(t *testing.T) {
	kube := startKube(t)
	sc := securityClassification("long-name", v1alpha1.SecurityClassificationParameters{ReferenceID: "confidential", Name: strings.Repeat("a", 256), Confidentiality: 3, Integrity: 3, Availability: 3})
	err := kube.Create(t.Context(), sc)
	if err == nil || !strings.Contains(err.Error(), "spec.forProvider.name") {
		t.Errorf("create error = %v, want spec.forProvider.name rejected", err)
	}
}

func TestRatingsAreAtMost100(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		fp    v1alpha1.SecurityClassificationParameters
		field string
	}{
		"confidentiality": {v1alpha1.SecurityClassificationParameters{ReferenceID: "a", Name: "A", Confidentiality: 101, Integrity: 3, Availability: 3}, "spec.forProvider.confidentiality"},
		"integrity":       {v1alpha1.SecurityClassificationParameters{ReferenceID: "b", Name: "B", Confidentiality: 3, Integrity: 101, Availability: 3}, "spec.forProvider.integrity"},
		"availability":    {v1alpha1.SecurityClassificationParameters{ReferenceID: "c", Name: "C", Confidentiality: 3, Integrity: 3, Availability: 101}, "spec.forProvider.availability"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), securityClassification(name, tc.fp))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}

func TestNegativeRatingIsRejected(t *testing.T) {
	kube := startKube(t)
	sc := securityClassification("negative", v1alpha1.SecurityClassificationParameters{ReferenceID: "negative", Name: "Negative", Confidentiality: -1, Integrity: 3, Availability: 3})
	err := kube.Create(t.Context(), sc)
	if err == nil || !strings.Contains(err.Error(), "spec.forProvider.confidentiality") {
		t.Errorf("create error = %v, want spec.forProvider.confidentiality rejected", err)
	}
}
