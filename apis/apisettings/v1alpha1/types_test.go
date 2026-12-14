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

	"github.com/Cliftonz/provider-iriusrisk/apis/apisettings/v1alpha1"
)

func TestDisablingTheApiIsRejected(t *testing.T) {
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "apisettings.iriusrisk.m.clifton.quest_apisettings.yaml")},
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

	cr := &v1alpha1.ApiSettings{
		ObjectMeta: metav1.ObjectMeta{GenerateName: "api-", Namespace: "default"},
		Spec:       v1alpha1.ApiSettingsSpec{ForProvider: v1alpha1.ApiSettingsParameters{EnableApi: false}},
	}
	err = kube.Create(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "the provider cannot disable the API it uses") {
		t.Errorf("create error = %v, want the API disable rejection", err)
	}
}
