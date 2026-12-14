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

	"github.com/Cliftonz/provider-iriusrisk/apis/projectrole/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "projectrole.iriusrisk.m.clifton.quest_projectroles.yaml")},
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

func projectRole(name string, fp v1alpha1.ProjectRoleParameters) *v1alpha1.ProjectRole {
	return &v1alpha1.ProjectRole{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.ProjectRoleSpec{ForProvider: fp},
	}
}

func TestLengthLimitsAreEnforced(t *testing.T) {
	kube := startKube(t)
	long := strings.Repeat("a", 256)
	cases := map[string]struct {
		fp    v1alpha1.ProjectRoleParameters
		field string
	}{
		"short-name":       {fp: v1alpha1.ProjectRoleParameters{Name: "ab"}, field: "spec.forProvider.name"},
		"long-name":        {fp: v1alpha1.ProjectRoleParameters{Name: long}, field: "spec.forProvider.name"},
		"long-description": {fp: v1alpha1.ProjectRoleParameters{Name: "Threat Modeler", Description: &long}, field: "spec.forProvider.description"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), projectRole(name, tc.fp))
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}

func TestExplicitEmptyPermissionsSurviveAWrite(t *testing.T) {
	kube := startKube(t)
	pr := projectRole("empty", v1alpha1.ProjectRoleParameters{Name: "Threat Modeler", Permissions: []string{}})
	if err := kube.Create(t.Context(), pr); err != nil {
		t.Fatal(err)
	}
	got := &v1alpha1.ProjectRole{}
	if err := kube.Get(t.Context(), client.ObjectKeyFromObject(pr), got); err != nil {
		t.Fatal(err)
	}
	if got.Spec.ForProvider.Permissions == nil || len(got.Spec.ForProvider.Permissions) != 0 {
		t.Errorf("permissions = %#v, want an explicit empty list", got.Spec.ForProvider.Permissions)
	}
}

func TestOmittedPermissionsStayOmitted(t *testing.T) {
	kube := startKube(t)
	pr := projectRole("omitted", v1alpha1.ProjectRoleParameters{Name: "Threat Modeler"})
	if err := kube.Create(t.Context(), pr); err != nil {
		t.Fatal(err)
	}
	got := &v1alpha1.ProjectRole{}
	if err := kube.Get(t.Context(), client.ObjectKeyFromObject(pr), got); err != nil {
		t.Fatal(err)
	}
	if got.Spec.ForProvider.Permissions != nil {
		t.Errorf("permissions = %#v, want omitted", got.Spec.ForProvider.Permissions)
	}
}
