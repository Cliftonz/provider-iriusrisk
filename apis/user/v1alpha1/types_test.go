// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"path/filepath"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-iriusrisk/apis/user/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "user.iriusrisk.m.clifton.quest_users.yaml")},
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

func user(name string) *v1alpha1.User {
	return &v1alpha1.User{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: v1alpha1.UserSpec{ForProvider: v1alpha1.UserParameters{
			Username:  "jdoe",
			FirstName: "Jane",
			LastName:  "Doe",
			Email:     "jane.doe@example.com",
			PasswordSecretRef: xpv2.LocalSecretKeySelector{
				LocalSecretReference: xpv2.LocalSecretReference{Name: "jdoe-password"},
				Key:                  "password",
			},
			Enabled: true,
		}},
	}
}

func TestUsernameIsImmutable(t *testing.T) {
	kube := startKube(t)
	u := user("jdoe")
	if err := kube.Create(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	u.Spec.ForProvider.Username = "janed"
	err := kube.Update(t.Context(), u)
	if err == nil || !strings.Contains(err.Error(), "username is immutable") {
		t.Errorf("update error = %v, want username is immutable", err)
	}
}

func TestRequiredStringsMustNotBeEmpty(t *testing.T) {
	kube := startKube(t)
	cases := map[string]func(*v1alpha1.UserParameters){
		"username":  func(fp *v1alpha1.UserParameters) { fp.Username = "" },
		"firstName": func(fp *v1alpha1.UserParameters) { fp.FirstName = "" },
		"lastName":  func(fp *v1alpha1.UserParameters) { fp.LastName = "" },
		"email":     func(fp *v1alpha1.UserParameters) { fp.Email = "" },
	}
	for field, clear := range cases {
		t.Run(field, func(t *testing.T) {
			u := user("empty-" + strings.ToLower(field))
			clear(&u.Spec.ForProvider)
			err := kube.Create(t.Context(), u)
			if err == nil || !strings.Contains(err.Error(), "spec.forProvider."+field) {
				t.Errorf("create error = %v, want spec.forProvider.%s rejected", err, field)
			}
		})
	}
}

func TestOmittedEnabledAndPasswordExpiredTakeTheirDefaults(t *testing.T) {
	kube := startKube(t)
	u := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": v1alpha1.SchemeGroupVersion.String(),
		"kind":       v1alpha1.UserKind,
		"metadata":   map[string]any{"name": "defaults", "namespace": "default"},
		"spec": map[string]any{"forProvider": map[string]any{
			"username":          "jdoe",
			"firstName":         "Jane",
			"lastName":          "Doe",
			"email":             "jane.doe@example.com",
			"passwordSecretRef": map[string]any{"name": "jdoe-password", "key": "password"},
		}},
	}}
	if err := kube.Create(t.Context(), u); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]bool{"enabled": true, "passwordExpired": false} {
		got, found, err := unstructured.NestedBool(u.Object, "spec", "forProvider", field)
		if err != nil || !found || got != want {
			t.Errorf("%s = %t (found %t, error %v), want defaulted to %t", field, got, found, err, want)
		}
	}
}

func TestMembershipsMustBeUUIDs(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		set   func(*v1alpha1.UserParameters)
		field string
	}{
		"globalRoles":   {set: func(fp *v1alpha1.UserParameters) { fp.GlobalRoles = []string{"platform-admin"} }, field: "spec.forProvider.globalRoles"},
		"businessUnits": {set: func(fp *v1alpha1.UserParameters) { fp.BusinessUnits = []string{"platform"} }, field: "spec.forProvider.businessUnits"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			u := user(strings.ToLower(name))
			tc.set(&u.Spec.ForProvider)
			err := kube.Create(t.Context(), u)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("create error = %v, want %s rejected", err, tc.field)
			}
		})
	}
}

func TestEmptyMembershipsStayDistinctFromOmitted(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		members []string
		wantNil bool
	}{
		"omitted": {wantNil: true},
		"empty":   {members: []string{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			u := user(name)
			u.Spec.ForProvider.GlobalRoles = tc.members
			u.Spec.ForProvider.BusinessUnits = tc.members
			if err := kube.Create(t.Context(), u); err != nil {
				t.Fatal(err)
			}
			got := &v1alpha1.User{}
			if err := kube.Get(t.Context(), client.ObjectKey{Namespace: "default", Name: name}, got); err != nil {
				t.Fatal(err)
			}
			for field, m := range map[string][]string{"globalRoles": got.Spec.ForProvider.GlobalRoles, "businessUnits": got.Spec.ForProvider.BusinessUnits} {
				if (m == nil) != tc.wantNil || len(m) != 0 {
					t.Errorf("%s = %#v, want nil %t", field, m, tc.wantNil)
				}
			}
		})
	}
}
