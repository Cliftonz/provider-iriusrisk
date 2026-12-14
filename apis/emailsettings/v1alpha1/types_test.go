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

	"github.com/Cliftonz/provider-iriusrisk/apis/emailsettings/v1alpha1"
)

func TestInvalidSettingsAreRejected(t *testing.T) {
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "emailsettings.iriusrisk.m.clifton.quest_emailsettings.yaml")},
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
		params v1alpha1.EmailSettingsParameters
		want   string
	}{
		"custom without customDeliveryServer": {
			params: v1alpha1.EmailSettingsParameters{DeliveryServer: "custom"},
			want:   "customDeliveryServer is required when deliveryServer is custom",
		},
		"iriusrisk with customDeliveryServer": {
			params: v1alpha1.EmailSettingsParameters{DeliveryServer: "iriusrisk", CustomDeliveryServer: &v1alpha1.CustomDeliveryServer{Host: new("smtp.example.com")}},
			want:   "customDeliveryServer must be absent when deliveryServer is iriusrisk",
		},
		"port below 1": {
			params: v1alpha1.EmailSettingsParameters{DeliveryServer: "custom", CustomDeliveryServer: &v1alpha1.CustomDeliveryServer{Port: new(int32(0))}},
			want:   "should be greater than or equal to 1",
		},
		"port above 65535": {
			params: v1alpha1.EmailSettingsParameters{DeliveryServer: "custom", CustomDeliveryServer: &v1alpha1.CustomDeliveryServer{Port: new(int32(65536))}},
			want:   "should be less than or equal to 65535",
		},
		"unknown deliveryServer": {
			params: v1alpha1.EmailSettingsParameters{DeliveryServer: "CUSTOM"},
			want:   "Unsupported value",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cr := &v1alpha1.EmailSettings{
				ObjectMeta: metav1.ObjectMeta{GenerateName: "email-", Namespace: "default"},
				Spec:       v1alpha1.EmailSettingsSpec{ForProvider: tc.params},
			}
			err := kube.Create(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want %q", err, tc.want)
			}
		})
	}
}
