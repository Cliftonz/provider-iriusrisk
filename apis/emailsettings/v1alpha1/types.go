// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

type CustomDeliveryServer struct {
	// +optional
	Host *string `json:"host,omitempty"`
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	Port *int32 `json:"port,omitempty"`
	// +optional
	Username *string `json:"username,omitempty"`
	// PasswordSecretRef selects the Secret key holding the SMTP password. Its SHA-256 is kept in status.atProvider.passwordHash.
	// +optional
	PasswordSecretRef *xpv2.LocalSecretKeySelector `json:"passwordSecretRef,omitempty"`
	// +optional
	EnableSSLTLS *bool `json:"enableSSLTLS,omitempty"`
	// +optional
	EnableStartTLS *bool `json:"enableStartTLS,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="self.deliveryServer != 'custom' || has(self.customDeliveryServer)",message="customDeliveryServer is required when deliveryServer is custom"
// +kubebuilder:validation:XValidation:rule="self.deliveryServer != 'iriusrisk' || !has(self.customDeliveryServer)",message="customDeliveryServer must be absent when deliveryServer is iriusrisk"
type EmailSettingsParameters struct {
	DeliveryEnabled bool `json:"deliveryEnabled"`
	// +kubebuilder:validation:Enum=iriusrisk;custom
	DeliveryServer string `json:"deliveryServer"`
	// +optional
	CustomDeliveryServer *CustomDeliveryServer `json:"customDeliveryServer,omitempty"`
	// +optional
	DefaultSender *string `json:"defaultSender,omitempty"`
}

type EmailSettingsObservation struct {
	PasswordHash                string `json:"passwordHash,omitempty"`
	DefaultEmailServerAvailable *bool  `json:"defaultEmailServerAvailable,omitempty"`
}

type EmailSettingsSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EmailSettingsParameters `json:"forProvider"`
}

type EmailSettingsStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EmailSettingsObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An EmailSettings manages the IriusRisk email delivery settings. Its external name is always "email".
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=emailsettings,scope=Namespaced,categories={crossplane,managed,iriusrisk}
type EmailSettings struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EmailSettingsSpec   `json:"spec"`
	Status EmailSettingsStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EmailSettingsList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EmailSettings `json:"items"`
}
