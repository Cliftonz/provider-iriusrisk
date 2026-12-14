// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="self.db == 'ACTIVE' || self.ldap == 'ACTIVE' || self.saml == 'ACTIVE'",message="at least one authentication strategy must be ACTIVE"
type AuthenticationStrategiesParameters struct {
	// +kubebuilder:validation:Enum=ACTIVE;INACTIVE
	Db string `json:"db"`
	// +kubebuilder:validation:Enum=ACTIVE;INACTIVE
	Ldap string `json:"ldap"`
	// +kubebuilder:validation:Enum=ACTIVE;INACTIVE
	Saml string `json:"saml"`
}

type AuthenticationStrategiesSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              AuthenticationStrategiesParameters `json:"forProvider"`
}

type AuthenticationStrategiesStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
}

// +kubebuilder:object:root=true

// An AuthenticationStrategies manages which IriusRisk authentication strategies are active. Its external name is always "authentication".
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=authenticationstrategies,scope=Namespaced,categories={crossplane,managed,iriusrisk}
type AuthenticationStrategies struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AuthenticationStrategiesSpec   `json:"spec"`
	Status AuthenticationStrategiesStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type AuthenticationStrategiesList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AuthenticationStrategies `json:"items"`
}
