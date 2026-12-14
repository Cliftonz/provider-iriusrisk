// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type ProjectRoleParameters struct {
	// +kubebuilder:validation:MinLength=3
	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// +kubebuilder:validation:MaxLength=255
	// +optional
	Description *string `json:"description,omitempty"`

	// Permissions are permission names compared as a set. Omitted, they are taken from IriusRisk; empty, every permission is removed.
	// +optional
	Permissions []string `json:"permissions"`
}

type ProjectRoleObservation struct {
	ID         string `json:"id,omitempty"`
	IsEditable *bool  `json:"isEditable,omitempty"`
}

type ProjectRoleSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              ProjectRoleParameters `json:"forProvider"`
}

type ProjectRoleStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 ProjectRoleObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A ProjectRole is an IriusRisk project role and its permissions.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type ProjectRole struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProjectRoleSpec   `json:"spec"`
	Status ProjectRoleStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type ProjectRoleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProjectRole `json:"items"`
}
