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

	"github.com/Cliftonz/provider-iriusrisk/apis/globalrole/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "globalrole.iriusrisk.m.clifton.quest_globalroles.yaml")},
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

func globalRole(name string, fp v1alpha1.GlobalRoleParameters) *v1alpha1.GlobalRole {
	return &v1alpha1.GlobalRole{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.GlobalRoleSpec{ForProvider: fp},
	}
}

func TestFieldLengthsAreBounded(t *testing.T) {
	kube := startKube(t)
	long := strings.Repeat("a", 256)
	cases := map[string]struct {
		fp    v1alpha1.GlobalRoleParameters
		field string
	}{
		"name-too-short":       {fp: v1alpha1.GlobalRoleParameters{Name: "ab"}, field: "spec.forProvider.name"},
		"name-too-long":        {fp: v1alpha1.GlobalRoleParameters{Name: long}, field: "spec.forProvider.name"},
		"description-too-long": {fp: v1alpha1.GlobalRoleParameters{Name: "Platform Admin", Description: &long}, field: "spec.forProvider.description"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), globalRole(name, tc.fp))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}

func TestEmptyPermissionsStayDistinctFromOmitted(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		permissions []string
		wantNil     bool
	}{
		"omitted": {wantNil: true},
		"empty":   {permissions: []string{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if err := kube.Create(t.Context(), globalRole(name, v1alpha1.GlobalRoleParameters{Name: "Platform Admin", Permissions: tc.permissions})); err != nil {
				t.Fatal(err)
			}
			got := &v1alpha1.GlobalRole{}
			if err := kube.Get(t.Context(), client.ObjectKey{Namespace: "default", Name: name}, got); err != nil {
				t.Fatal(err)
			}
			if p := got.Spec.ForProvider.Permissions; (p == nil) != tc.wantNil || len(p) != 0 {
				t.Errorf("permissions = %#v, want nil %t", p, tc.wantNil)
			}
		})
	}
}
