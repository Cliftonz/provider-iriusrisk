// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type TrustZoneParameters struct {
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="referenceId is immutable"
	ReferenceID string `json:"referenceId"`

	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// +optional
	Description *string `json:"description,omitempty"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	TrustRating int32 `json:"trustRating"`

	SharedWithAllUsers bool `json:"sharedWithAllUsers"`
}

type TrustZoneObservation struct {
	ID               string `json:"id,omitempty"`
	DefaultTrustZone bool   `json:"defaultTrustZone,omitempty"`
}

type TrustZoneSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              TrustZoneParameters `json:"forProvider"`
}

type TrustZoneStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 TrustZoneObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A TrustZone is an IriusRisk trust zone.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type TrustZone struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TrustZoneSpec   `json:"spec"`
	Status TrustZoneStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type TrustZoneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TrustZone `json:"items"`
}
