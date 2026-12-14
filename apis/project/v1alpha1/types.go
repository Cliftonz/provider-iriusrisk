// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type ProjectParameters struct {
	// +kubebuilder:validation:MinLength=2
	Name string `json:"name"`

	// +kubebuilder:validation:MinLength=2
	ReferenceID string `json:"referenceId"`

	// +optional
	Description *string `json:"description,omitempty"`

	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:Pattern=`^\S+$`
	// +optional
	Tags []string `json:"tags"`

	// CustomFields maps project custom field referenceIds to their values; an empty map clears every remote value.
	// +optional
	CustomFields map[string]string `json:"customFields"`
}

type WorkflowState struct {
	Name        string `json:"name,omitempty"`
	ReferenceID string `json:"referenceId,omitempty"`
}

type ProjectObservation struct {
	ID                  string        `json:"id,omitempty"`
	WorkflowState       WorkflowState `json:"workflowState,omitempty"`
	IsThreatModelLocked *bool         `json:"isThreatModelLocked,omitempty"`
	IsArchived          *bool         `json:"isArchived,omitempty"`
	State               string        `json:"state,omitempty"`
	Operation           string        `json:"operation,omitempty"`
	IsBlueprint         *bool         `json:"isBlueprint,omitempty"`
	ReadOnly            *bool         `json:"readOnly,omitempty"`
	ModelUpdated        string        `json:"modelUpdated,omitempty"`
}

type ProjectSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              ProjectParameters `json:"forProvider"`
}

type ProjectStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 ProjectObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A Project is an IriusRisk project.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type Project struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProjectSpec   `json:"spec"`
	Status ProjectStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type ProjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Project `json:"items"`
}
