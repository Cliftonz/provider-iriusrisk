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

	"github.com/Cliftonz/provider-iriusrisk/apis/project/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "project.iriusrisk.m.clifton.quest_projects.yaml")},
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

func TestInvalidParametersAreRejected(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		params v1alpha1.ProjectParameters
		field  string
	}{
		"short-name":      {params: v1alpha1.ProjectParameters{Name: "a", ReferenceID: "payments-api"}, field: "spec.forProvider.name"},
		"short-reference": {params: v1alpha1.ProjectParameters{Name: "Payments API", ReferenceID: "p"}, field: "spec.forProvider.referenceId"},
		"tag-with-space":  {params: v1alpha1.ProjectParameters{Name: "Payments API", ReferenceID: "payments-api", Tags: []string{"two words"}}, field: "spec.forProvider.tags[0]"},
		"empty-tag":       {params: v1alpha1.ProjectParameters{Name: "Payments API", ReferenceID: "payments-api", Tags: []string{""}}, field: "spec.forProvider.tags[0]"},
		"duplicate-tags":  {params: v1alpha1.ProjectParameters{Name: "Payments API", ReferenceID: "payments-api", Tags: []string{"pci", "pci"}}, field: "spec.forProvider.tags[1]"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := &v1alpha1.Project{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
				Spec:       v1alpha1.ProjectSpec{ForProvider: tc.params},
			}
			err := kube.Create(t.Context(), p)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}

func TestValidProjectIsAccepted(t *testing.T) {
	kube := startKube(t)
	p := &v1alpha1.Project{
		ObjectMeta: metav1.ObjectMeta{Name: "payments", Namespace: "default"},
		Spec: v1alpha1.ProjectSpec{ForProvider: v1alpha1.ProjectParameters{
			Name:         "Payments API",
			ReferenceID:  "payments-api",
			Tags:         []string{"payments", "pci"},
			CustomFields: map[string]string{"colour": "Red"},
		}},
	}
	if err := kube.Create(t.Context(), p); err != nil {
		t.Fatal(err)
	}
}
