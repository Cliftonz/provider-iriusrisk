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

	"github.com/Cliftonz/provider-iriusrisk/apis/customfield/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "customfield.iriusrisk.m.clifton.quest_customfields.yaml")},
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

func customField(name string) *v1alpha1.CustomField {
	return &v1alpha1.CustomField{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: v1alpha1.CustomFieldSpec{ForProvider: v1alpha1.CustomFieldParameters{
			Name: "Data Owner", ReferenceID: "data-owner", Entity: "project", Type: "Text",
		}},
	}
}

func TestInvalidForProviderIsRejected(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		field  string
		change func(*v1alpha1.CustomFieldParameters)
	}{
		"name-256":             {"name", func(p *v1alpha1.CustomFieldParameters) { p.Name = strings.Repeat("a", 256) }},
		"reference-id-256":     {"referenceId", func(p *v1alpha1.CustomFieldParameters) { p.ReferenceID = strings.Repeat("a", 256) }},
		"entity-component":     {"entity", func(p *v1alpha1.CustomFieldParameters) { p.Entity = "component" }},
		"type-empty":           {"type", func(p *v1alpha1.CustomFieldParameters) { p.Type = "" }},
		"description-200001":   {"description", func(p *v1alpha1.CustomFieldParameters) { p.Description = new(strings.Repeat("a", 200001)) }},
		"default-value-100001": {"defaultValue", func(p *v1alpha1.CustomFieldParameters) { p.DefaultValue = new(strings.Repeat("a", 100001)) }},
		"max-size-negative":    {"maxSize", func(p *v1alpha1.CustomFieldParameters) { p.MaxSize = new(int32(-1)) }},
		"regex-validator-256":  {"regexValidator", func(p *v1alpha1.CustomFieldParameters) { p.RegexValidator = new(strings.Repeat("a", 256)) }},
		"group-id-not-uuid":    {"groupId", func(p *v1alpha1.CustomFieldParameters) { p.GroupID = new("not-a-uuid") }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cf := customField(name)
			tc.change(&cf.Spec.ForProvider)
			err := kube.Create(t.Context(), cf)
			if err == nil || !strings.Contains(err.Error(), "spec.forProvider."+tc.field) {
				t.Errorf("create error = %v, want spec.forProvider.%s rejected", err, tc.field)
			}
		})
	}
}

func TestReferenceIDIsImmutable(t *testing.T) {
	kube := startKube(t)
	cf := customField("data-owner")
	if err := kube.Create(t.Context(), cf); err != nil {
		t.Fatal(err)
	}
	cf.Spec.ForProvider.ReferenceID = "data-steward"
	err := kube.Update(t.Context(), cf)
	if err == nil || !strings.Contains(err.Error(), "referenceId is immutable") {
		t.Errorf("update error = %v, want referenceId is immutable", err)
	}
}
