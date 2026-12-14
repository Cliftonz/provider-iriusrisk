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

	"github.com/Cliftonz/provider-iriusrisk/apis/authenticationstrategies/v1alpha1"
)

func TestParametersAreRejected(t *testing.T) {
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "authenticationstrategies.iriusrisk.m.clifton.quest_authenticationstrategies.yaml")},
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
		parameters v1alpha1.AuthenticationStrategiesParameters
		want       string
	}{
		"all inactive": {
			parameters: v1alpha1.AuthenticationStrategiesParameters{Db: "INACTIVE", Ldap: "INACTIVE", Saml: "INACTIVE"},
			want:       "at least one authentication strategy must be ACTIVE",
		},
		"unknown value": {
			parameters: v1alpha1.AuthenticationStrategiesParameters{Db: "on", Ldap: "INACTIVE", Saml: "ACTIVE"},
			want:       `Unsupported value: "on"`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cr := &v1alpha1.AuthenticationStrategies{
				ObjectMeta: metav1.ObjectMeta{GenerateName: "authentication-", Namespace: "default"},
				Spec:       v1alpha1.AuthenticationStrategiesSpec{ForProvider: tc.parameters},
			}
			err := kube.Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want %q", err, tc.want)
			}
		})
	}
}
