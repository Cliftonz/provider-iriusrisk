// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-iriusrisk/apis/trustzone/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "trustzone.iriusrisk.m.clifton.quest_trustzones.yaml")},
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

func trustZone(name string, fp v1alpha1.TrustZoneParameters) *v1alpha1.TrustZone {
	return &v1alpha1.TrustZone{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.TrustZoneSpec{ForProvider: fp},
	}
}

func TestReferenceIDIsImmutable(t *testing.T) {
	kube := startKube(t)
	tz := trustZone("internet", v1alpha1.TrustZoneParameters{ReferenceID: "internet", Name: "Internet", TrustRating: 10})
	if err := kube.Create(t.Context(), tz); err != nil {
		t.Fatal(err)
	}
	tz.Spec.ForProvider.ReferenceID = "dmz"
	err := kube.Update(t.Context(), tz)
	if err == nil || !strings.Contains(err.Error(), "referenceId is immutable") {
		t.Errorf("update error = %v, want referenceId is immutable", err)
	}
}

func TestNameIsAtMost255Characters(t *testing.T) {
	kube := startKube(t)
	tz := trustZone("long", v1alpha1.TrustZoneParameters{ReferenceID: "long", Name: strings.Repeat("a", 256), TrustRating: 10})
	err := kube.Create(t.Context(), tz)
	if err == nil || !strings.Contains(err.Error(), "spec.forProvider.name") {
		t.Errorf("create error = %v, want name longer than 255 rejected", err)
	}
}

func TestTrustRatingIsBoundedOneToHundred(t *testing.T) {
	kube := startKube(t)
	for _, rating := range []int32{0, 101} {
		t.Run(fmt.Sprint(rating), func(t *testing.T) {
			tz := trustZone(fmt.Sprintf("rating-%d", rating), v1alpha1.TrustZoneParameters{ReferenceID: "rated", Name: "Rated", TrustRating: rating})
			err := kube.Create(t.Context(), tz)
			if err == nil || !strings.Contains(err.Error(), "spec.forProvider.trustRating") {
				t.Errorf("create error = %v, want trustRating %d rejected", err, rating)
			}
		})
	}
}
