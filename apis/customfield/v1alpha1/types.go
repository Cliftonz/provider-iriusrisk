// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type CustomFieldParameters struct {
	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// ReferenceID is the unique reference of the custom field. It cannot be changed.
	// +kubebuilder:validation:MaxLength=255
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="referenceId is immutable"
	ReferenceID string `json:"referenceId"`

	// +kubebuilder:validation:Enum=project;countermeasure;test;threat
	Entity string `json:"entity"`

	// Type is the name of the custom field type, resolved to its id on every reconcile.
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`

	// +kubebuilder:validation:MaxLength=200000
	// +optional
	Description *string `json:"description,omitempty"`

	// +optional
	Required *bool `json:"required,omitempty"`

	// +optional
	Visible *bool `json:"visible,omitempty"`

	// +optional
	Editable *bool `json:"editable,omitempty"`

	// +optional
	Exportable *bool `json:"exportable,omitempty"`

	// +kubebuilder:validation:MaxLength=100000
	// +optional
	DefaultValue *string `json:"defaultValue,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +optional
	MaxSize *int32 `json:"maxSize,omitempty"`

	// +kubebuilder:validation:MaxLength=255
	// +optional
	RegexValidator *string `json:"regexValidator,omitempty"`

	// +kubebuilder:validation:Format=uuid
	// +optional
	GroupID *string `json:"groupId,omitempty"`

	// +kubebuilder:validation:Format=uuid
	// +optional
	After *string `json:"after,omitempty"`
}

type CustomFieldObservation struct {
	ID       string `json:"id,omitempty"`
	TypeID   string `json:"typeId,omitempty"`
	Provider string `json:"provider,omitempty"`
	Usages   *int32 `json:"usages,omitempty"`
}

type CustomFieldSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              CustomFieldParameters `json:"forProvider"`
}

type CustomFieldStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 CustomFieldObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A CustomField is an IriusRisk custom field.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type CustomField struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CustomFieldSpec   `json:"spec"`
	Status CustomFieldStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type CustomFieldList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CustomField `json:"items"`
}
