// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// FeatureSettingsParameters are the IriusRisk feature settings. Every field is optional; an omitted field is late-initialized from IriusRisk.
type FeatureSettingsParameters struct {
	EnableCustomFields                                *bool `json:"enableCustomFields,omitempty"`
	EnableThreatDeletion                              *bool `json:"enableThreatDeletion,omitempty"`
	EnableModelWithAi                                 *bool `json:"enableModelWithAi,omitempty"`
	ShowImportTemplateOnMainQuestionnaire             *bool `json:"showImportTemplateOnMainQuestionnaire,omitempty"`
	EnableMarkCountermeasureAsImplementedWhenTestPass *bool `json:"enableMarkCountermeasureAsImplementedWhenTestPass,omitempty"`
	EnableMarkCountermeasureAsImplementedWhenTestRun  *bool `json:"enableMarkCountermeasureAsImplementedWhenTestRun,omitempty"`
	// DefaultOwnerForThreatsAndCountermeasures is the username of the default owner.
	DefaultOwnerForThreatsAndCountermeasures *string `json:"defaultOwnerForThreatsAndCountermeasures,omitempty"`
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=999999999
	MaxRetentionForAuditLogsInDays                              *int32  `json:"maxRetentionForAuditLogsInDays,omitempty"`
	ExternalURL                                                 *string `json:"externalUrl,omitempty"`
	EnableAutomaticRemovalOfThreatAndCountermeasuresNotApplying *bool   `json:"enableAutomaticRemovalOfThreatAndCountermeasuresNotApplying,omitempty"`
	EnableAutomaticRemovalOfWeaknessesWithoutCountermeasures    *bool   `json:"enableAutomaticRemovalOfWeaknessesWithoutCountermeasures,omitempty"`
	IgnoreRulesWithErrors                                       *bool   `json:"ignoreRulesWithErrors,omitempty"`
	UseProjectRiskProfile                                       *bool   `json:"useProjectRiskProfile,omitempty"`
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	MaxRiskProfile *int32 `json:"maxRiskProfile,omitempty"`
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	MinRiskProfile              *int32  `json:"minRiskProfile,omitempty"`
	AutoGenerateProjectRef      *bool   `json:"autoGenerateProjectRef,omitempty"`
	ProjectRefValidationPattern *string `json:"projectRefValidationPattern,omitempty"`
	// +optional
	// +listType=set
	// +kubebuilder:validation:items:Pattern=`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`
	SearchableLibrariesWhitelist                                  []string `json:"searchableLibrariesWhitelist"`
	IgnoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures *bool    `json:"ignoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures,omitempty"`
	EnableEmbeddedProjects                                        *bool    `json:"enableEmbeddedProjects,omitempty"`
	// +kubebuilder:validation:Pattern=`^((https?:\/\/)?[\w-]+(\.[\w-]+)*(:\d+)?)(\s+('self'|(https?:\/\/)?[\w-]+(\.[\w-]+)*(:\d+)?))*$|^$`
	AllowedExternalSitesToEmbedProjects     *string `json:"allowedExternalSitesToEmbedProjects,omitempty"`
	AllowComponentsWithoutTrustZone         *bool   `json:"allowComponentsWithoutTrustZone,omitempty"`
	AutoAddNewProjectsToCreatorBusinessUnit *bool   `json:"autoAddNewProjectsToCreatorBusinessUnit,omitempty"`
	EnableArchiveProjects                   *bool   `json:"enableArchiveProjects,omitempty"`
}

type FeatureSettingsSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              FeatureSettingsParameters `json:"forProvider"`
}

type FeatureSettingsStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
}

// +kubebuilder:object:root=true

// A FeatureSettings manages the IriusRisk feature settings. Its external name is always "features".
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=featuresettings,scope=Namespaced,categories={crossplane,managed,iriusrisk}
type FeatureSettings struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   FeatureSettingsSpec   `json:"spec"`
	Status FeatureSettingsStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type FeatureSettingsList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FeatureSettings `json:"items"`
}
