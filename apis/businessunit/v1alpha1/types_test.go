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

	"github.com/Cliftonz/provider-iriusrisk/apis/businessunit/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "businessunit.iriusrisk.m.clifton.quest_businessunits.yaml")},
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

func businessUnit(name string, fp v1alpha1.BusinessUnitParameters) *v1alpha1.BusinessUnit {
	return &v1alpha1.BusinessUnit{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.BusinessUnitSpec{ForProvider: fp},
	}
}

func TestReferenceIDIsImmutable(t *testing.T) {
	kube := startKube(t)
	bu := businessUnit("platform", v1alpha1.BusinessUnitParameters{ReferenceID: "platform", Name: "Platform"})
	if err := kube.Create(t.Context(), bu); err != nil {
		t.Fatal(err)
	}
	bu.Spec.ForProvider.ReferenceID = "infrastructure"
	err := kube.Update(t.Context(), bu)
	if err == nil || !strings.Contains(err.Error(), "referenceId is immutable") {
		t.Errorf("update error = %v, want referenceId is immutable", err)
	}
}

func TestReferenceIDAndNameOutsideThreeTo255AreRejected(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		fp    v1alpha1.BusinessUnitParameters
		field string
	}{
		"short-reference-id": {v1alpha1.BusinessUnitParameters{ReferenceID: "ab", Name: "Platform"}, "spec.forProvider.referenceId"},
		"long-reference-id":  {v1alpha1.BusinessUnitParameters{ReferenceID: strings.Repeat("a", 256), Name: "Platform"}, "spec.forProvider.referenceId"},
		"short-name":         {v1alpha1.BusinessUnitParameters{ReferenceID: "platform", Name: "ab"}, "spec.forProvider.name"},
		"long-name":          {v1alpha1.BusinessUnitParameters{ReferenceID: "platform", Name: strings.Repeat("a", 256)}, "spec.forProvider.name"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), businessUnit(name, tc.fp))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}
