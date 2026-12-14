// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type UserParameters struct {
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="username is immutable"
	// +kubebuilder:validation:MinLength=1
	Username string `json:"username"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	FirstName string `json:"firstName"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	LastName string `json:"lastName"`

	// +kubebuilder:validation:MinLength=1
	Email string `json:"email"`

	// +kubebuilder:default=false
	// +optional
	PasswordExpired bool `json:"passwordExpired"`

	// PasswordSecretRef selects the Secret key holding the initial password. It is read once on create; later changes are ignored.
	PasswordSecretRef xpv2.LocalSecretKeySelector `json:"passwordSecretRef"`

	// +kubebuilder:default=true
	// +optional
	Enabled bool `json:"enabled"`

	// +optional
	ShowOnboarding *bool `json:"showOnboarding,omitempty"`

	// +optional
	ShowLibraryNotifications *bool `json:"showLibraryNotifications,omitempty"`

	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-iriusrisk/apis/globalrole/v1alpha1.GlobalRole
	// +crossplane:generate:reference:refFieldName=GlobalRolesRefs
	// +crossplane:generate:reference:selectorFieldName=GlobalRolesSelector
	// +kubebuilder:validation:items:Format=uuid
	// +optional
	GlobalRoles []string `json:"globalRoles"`

	// +optional
	GlobalRolesRefs []xpv2.NamespacedReference `json:"globalRolesRefs,omitempty"`

	// +optional
	GlobalRolesSelector *xpv2.NamespacedSelector `json:"globalRolesSelector,omitempty"`

	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-iriusrisk/apis/businessunit/v1alpha1.BusinessUnit
	// +crossplane:generate:reference:refFieldName=BusinessUnitsRefs
	// +crossplane:generate:reference:selectorFieldName=BusinessUnitsSelector
	// +kubebuilder:validation:items:Format=uuid
	// +optional
	BusinessUnits []string `json:"businessUnits"`

	// +optional
	BusinessUnitsRefs []xpv2.NamespacedReference `json:"businessUnitsRefs,omitempty"`

	// +optional
	BusinessUnitsSelector *xpv2.NamespacedSelector `json:"businessUnitsSelector,omitempty"`
}

type UserObservation struct {
	ID           string `json:"id,omitempty"`
	Enabled      bool   `json:"enabled,omitempty"`
	APITokenHint string `json:"apiTokenHint,omitempty"`
	PasswordHash string `json:"passwordHash,omitempty"`
}

type UserSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              UserParameters `json:"forProvider"`
}

type UserStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 UserObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A User is an IriusRisk user and its global role and business unit memberships.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type User struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   UserSpec   `json:"spec"`
	Status UserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type UserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []User `json:"items"`
}
