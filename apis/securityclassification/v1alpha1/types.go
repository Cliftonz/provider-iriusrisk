// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type SecurityClassificationParameters struct {
	// Unique within the IriusRisk instance.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="referenceId is immutable"
	ReferenceID string `json:"referenceId"`

	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// +optional
	Description *string `json:"description,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	Confidentiality int32 `json:"confidentiality"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	Integrity int32 `json:"integrity"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	Availability int32 `json:"availability"`
}

type SecurityClassificationObservation struct {
	ID string `json:"id,omitempty"`
}

type SecurityClassificationSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              SecurityClassificationParameters `json:"forProvider"`
}

type SecurityClassificationStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 SecurityClassificationObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A SecurityClassification is an IriusRisk security classification.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type SecurityClassification struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SecurityClassificationSpec   `json:"spec"`
	Status SecurityClassificationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type SecurityClassificationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SecurityClassification `json:"items"`
}
