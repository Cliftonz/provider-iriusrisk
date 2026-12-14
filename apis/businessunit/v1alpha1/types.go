// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type BusinessUnitParameters struct {
	// Unique within the IriusRisk instance.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="referenceId is immutable"
	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:MaxLength=255
	ReferenceID string `json:"referenceId"`

	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// +optional
	Description *string `json:"description,omitempty"`
}

type BusinessUnitObservation struct {
	ID string `json:"id,omitempty"`
}

type BusinessUnitSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              BusinessUnitParameters `json:"forProvider"`
}

type BusinessUnitStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 BusinessUnitObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A BusinessUnit is an IriusRisk business unit.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type BusinessUnit struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BusinessUnitSpec   `json:"spec"`
	Status BusinessUnitStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type BusinessUnitList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BusinessUnit `json:"items"`
}
