// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="self.issueTrackerType != 'azure-dev-ops' || (!has(self.issueType) && !has(self.weaknessPriority) && !has(self.priorityStrategy) && !has(self.countermeasureManualPriority) && !has(self.closedIssueStatesField) && !has(self.rejectedIssueStatesField) && !has(self.issueLinkType) && !has(self.userAsReporter) && !has(self.authenticationMethod) && !has(self.allowOverride) && !has(self.defaultValueForMandatoryFields) && !has(self.table) && !has(self.typeColumn) && !has(self.typeDefaultValue) && !has(self.stateColumn) && !has(self.summaryColumn) && !has(self.descriptionColumn) && !has(self.priorityColumn) && !has(self.priorityValue) && !has(self.labelsColumn) && !has(self.labels) && !has(self.standardColumn) && !has(self.standards) && !has(self.commentsColumn) && !has(self.tokenSecretRef) && !has(self.apiAccessKeySecretRef))",messageExpression="has(self.issueType) ? 'issueTrackerType azure-dev-ops: issueType is not allowed' : has(self.weaknessPriority) ? 'issueTrackerType azure-dev-ops: weaknessPriority is not allowed' : has(self.priorityStrategy) ? 'issueTrackerType azure-dev-ops: priorityStrategy is not allowed' : has(self.countermeasureManualPriority) ? 'issueTrackerType azure-dev-ops: countermeasureManualPriority is not allowed' : has(self.closedIssueStatesField) ? 'issueTrackerType azure-dev-ops: closedIssueStatesField is not allowed' : has(self.rejectedIssueStatesField) ? 'issueTrackerType azure-dev-ops: rejectedIssueStatesField is not allowed' : has(self.issueLinkType) ? 'issueTrackerType azure-dev-ops: issueLinkType is not allowed' : has(self.userAsReporter) ? 'issueTrackerType azure-dev-ops: userAsReporter is not allowed' : has(self.authenticationMethod) ? 'issueTrackerType azure-dev-ops: authenticationMethod is not allowed' : has(self.allowOverride) ? 'issueTrackerType azure-dev-ops: allowOverride is not allowed' : has(self.defaultValueForMandatoryFields) ? 'issueTrackerType azure-dev-ops: defaultValueForMandatoryFields is not allowed' : has(self.table) ? 'issueTrackerType azure-dev-ops: table is not allowed' : has(self.typeColumn) ? 'issueTrackerType azure-dev-ops: typeColumn is not allowed' : has(self.typeDefaultValue) ? 'issueTrackerType azure-dev-ops: typeDefaultValue is not allowed' : has(self.stateColumn) ? 'issueTrackerType azure-dev-ops: stateColumn is not allowed' : has(self.summaryColumn) ? 'issueTrackerType azure-dev-ops: summaryColumn is not allowed' : has(self.descriptionColumn) ? 'issueTrackerType azure-dev-ops: descriptionColumn is not allowed' : has(self.priorityColumn) ? 'issueTrackerType azure-dev-ops: priorityColumn is not allowed' : has(self.priorityValue) ? 'issueTrackerType azure-dev-ops: priorityValue is not allowed' : has(self.labelsColumn) ? 'issueTrackerType azure-dev-ops: labelsColumn is not allowed' : has(self.labels) ? 'issueTrackerType azure-dev-ops: labels is not allowed' : has(self.standardColumn) ? 'issueTrackerType azure-dev-ops: standardColumn is not allowed' : has(self.standards) ? 'issueTrackerType azure-dev-ops: standards is not allowed' : has(self.commentsColumn) ? 'issueTrackerType azure-dev-ops: commentsColumn is not allowed' : has(self.tokenSecretRef) ? 'issueTrackerType azure-dev-ops: tokenSecretRef is not allowed' : 'issueTrackerType azure-dev-ops: apiAccessKeySecretRef is not allowed'"
// +kubebuilder:validation:XValidation:rule="self.issueTrackerType != 'jira' || (has(self.url) && has(self.projectId) && has(self.proxyUrl) && has(self.proxyUsername) && has(self.userAsReporter) && has(self.authenticationMethod) && !has(self.workItemType) && !has(self.tags) && !has(self.severityLevels) && !has(self.priorityLevels) && !has(self.defaultValueForMandatoryFields) && !has(self.table) && !has(self.typeColumn) && !has(self.typeDefaultValue) && !has(self.stateColumn) && !has(self.summaryColumn) && !has(self.descriptionColumn) && !has(self.priorityColumn) && !has(self.priorityValue) && !has(self.labelsColumn) && !has(self.labels) && !has(self.standardColumn) && !has(self.standards) && !has(self.commentsColumn) && !has(self.apiAccessKeySecretRef))",messageExpression="!has(self.url) ? 'issueTrackerType jira: url is required' : !has(self.projectId) ? 'issueTrackerType jira: projectId is required' : !has(self.proxyUrl) ? 'issueTrackerType jira: proxyUrl is required' : !has(self.proxyUsername) ? 'issueTrackerType jira: proxyUsername is required' : !has(self.userAsReporter) ? 'issueTrackerType jira: userAsReporter is required' : !has(self.authenticationMethod) ? 'issueTrackerType jira: authenticationMethod is required' : has(self.workItemType) ? 'issueTrackerType jira: workItemType is not allowed' : has(self.tags) ? 'issueTrackerType jira: tags is not allowed' : has(self.severityLevels) ? 'issueTrackerType jira: severityLevels is not allowed' : has(self.priorityLevels) ? 'issueTrackerType jira: priorityLevels is not allowed' : has(self.defaultValueForMandatoryFields) ? 'issueTrackerType jira: defaultValueForMandatoryFields is not allowed' : has(self.table) ? 'issueTrackerType jira: table is not allowed' : has(self.typeColumn) ? 'issueTrackerType jira: typeColumn is not allowed' : has(self.typeDefaultValue) ? 'issueTrackerType jira: typeDefaultValue is not allowed' : has(self.stateColumn) ? 'issueTrackerType jira: stateColumn is not allowed' : has(self.summaryColumn) ? 'issueTrackerType jira: summaryColumn is not allowed' : has(self.descriptionColumn) ? 'issueTrackerType jira: descriptionColumn is not allowed' : has(self.priorityColumn) ? 'issueTrackerType jira: priorityColumn is not allowed' : has(self.priorityValue) ? 'issueTrackerType jira: priorityValue is not allowed' : has(self.labelsColumn) ? 'issueTrackerType jira: labelsColumn is not allowed' : has(self.labels) ? 'issueTrackerType jira: labels is not allowed' : has(self.standardColumn) ? 'issueTrackerType jira: standardColumn is not allowed' : has(self.standards) ? 'issueTrackerType jira: standards is not allowed' : has(self.commentsColumn) ? 'issueTrackerType jira: commentsColumn is not allowed' : 'issueTrackerType jira: apiAccessKeySecretRef is not allowed'"
// +kubebuilder:validation:XValidation:rule="self.issueTrackerType != 'service-now' || (has(self.url) && has(self.proxyUrl) && has(self.proxyUsername) && has(self.username) && !has(self.projectId) && !has(self.workItemType) && !has(self.tags) && !has(self.severityLevels) && !has(self.priorityLevels) && !has(self.issueType) && !has(self.weaknessPriority) && !has(self.priorityStrategy) && !has(self.countermeasureManualPriority) && !has(self.closedIssueStatesField) && !has(self.rejectedIssueStatesField) && !has(self.issueLinkType) && !has(self.userAsReporter) && !has(self.authenticationMethod) && !has(self.allowOverride) && !has(self.defaultValueForMandatoryFields) && !has(self.tokenSecretRef) && !has(self.apiAccessKeySecretRef))",messageExpression="!has(self.url) ? 'issueTrackerType service-now: url is required' : !has(self.proxyUrl) ? 'issueTrackerType service-now: proxyUrl is required' : !has(self.proxyUsername) ? 'issueTrackerType service-now: proxyUsername is required' : !has(self.username) ? 'issueTrackerType service-now: username is required' : has(self.projectId) ? 'issueTrackerType service-now: projectId is not allowed' : has(self.workItemType) ? 'issueTrackerType service-now: workItemType is not allowed' : has(self.tags) ? 'issueTrackerType service-now: tags is not allowed' : has(self.severityLevels) ? 'issueTrackerType service-now: severityLevels is not allowed' : has(self.priorityLevels) ? 'issueTrackerType service-now: priorityLevels is not allowed' : has(self.issueType) ? 'issueTrackerType service-now: issueType is not allowed' : has(self.weaknessPriority) ? 'issueTrackerType service-now: weaknessPriority is not allowed' : has(self.priorityStrategy) ? 'issueTrackerType service-now: priorityStrategy is not allowed' : has(self.countermeasureManualPriority) ? 'issueTrackerType service-now: countermeasureManualPriority is not allowed' : has(self.closedIssueStatesField) ? 'issueTrackerType service-now: closedIssueStatesField is not allowed' : has(self.rejectedIssueStatesField) ? 'issueTrackerType service-now: rejectedIssueStatesField is not allowed' : has(self.issueLinkType) ? 'issueTrackerType service-now: issueLinkType is not allowed' : has(self.userAsReporter) ? 'issueTrackerType service-now: userAsReporter is not allowed' : has(self.authenticationMethod) ? 'issueTrackerType service-now: authenticationMethod is not allowed' : has(self.allowOverride) ? 'issueTrackerType service-now: allowOverride is not allowed' : has(self.defaultValueForMandatoryFields) ? 'issueTrackerType service-now: defaultValueForMandatoryFields is not allowed' : has(self.tokenSecretRef) ? 'issueTrackerType service-now: tokenSecretRef is not allowed' : 'issueTrackerType service-now: apiAccessKeySecretRef is not allowed'"
// +kubebuilder:validation:XValidation:rule="self.issueTrackerType != 'rally-software' || (has(self.url) && has(self.projectId) && has(self.proxyUrl) && has(self.proxyUsername) && has(self.tags) && has(self.severityLevels) && has(self.priorityLevels) && has(self.openIssueStates) && has(self.closedIssueStates) && has(self.rejectedIssueStates) && has(self.defaultValueForMandatoryFields) && !has(self.username) && !has(self.workItemType) && !has(self.issueType) && !has(self.weaknessPriority) && !has(self.priorityStrategy) && !has(self.countermeasureManualPriority) && !has(self.closedIssueStatesField) && !has(self.rejectedIssueStatesField) && !has(self.issueLinkType) && !has(self.userAsReporter) && !has(self.authenticationMethod) && !has(self.table) && !has(self.typeColumn) && !has(self.typeDefaultValue) && !has(self.stateColumn) && !has(self.summaryColumn) && !has(self.descriptionColumn) && !has(self.priorityColumn) && !has(self.priorityValue) && !has(self.labelsColumn) && !has(self.labels) && !has(self.standardColumn) && !has(self.standards) && !has(self.commentsColumn) && !has(self.passwordSecretRef) && !has(self.tokenSecretRef))",messageExpression="!has(self.url) ? 'issueTrackerType rally-software: url is required' : !has(self.projectId) ? 'issueTrackerType rally-software: projectId is required' : !has(self.proxyUrl) ? 'issueTrackerType rally-software: proxyUrl is required' : !has(self.proxyUsername) ? 'issueTrackerType rally-software: proxyUsername is required' : !has(self.tags) ? 'issueTrackerType rally-software: tags is required' : !has(self.severityLevels) ? 'issueTrackerType rally-software: severityLevels is required' : !has(self.priorityLevels) ? 'issueTrackerType rally-software: priorityLevels is required' : !has(self.openIssueStates) ? 'issueTrackerType rally-software: openIssueStates is required' : !has(self.closedIssueStates) ? 'issueTrackerType rally-software: closedIssueStates is required' : !has(self.rejectedIssueStates) ? 'issueTrackerType rally-software: rejectedIssueStates is required' : !has(self.defaultValueForMandatoryFields) ? 'issueTrackerType rally-software: defaultValueForMandatoryFields is required' : has(self.username) ? 'issueTrackerType rally-software: username is not allowed' : has(self.workItemType) ? 'issueTrackerType rally-software: workItemType is not allowed' : has(self.issueType) ? 'issueTrackerType rally-software: issueType is not allowed' : has(self.weaknessPriority) ? 'issueTrackerType rally-software: weaknessPriority is not allowed' : has(self.priorityStrategy) ? 'issueTrackerType rally-software: priorityStrategy is not allowed' : has(self.countermeasureManualPriority) ? 'issueTrackerType rally-software: countermeasureManualPriority is not allowed' : has(self.closedIssueStatesField) ? 'issueTrackerType rally-software: closedIssueStatesField is not allowed' : has(self.rejectedIssueStatesField) ? 'issueTrackerType rally-software: rejectedIssueStatesField is not allowed' : has(self.issueLinkType) ? 'issueTrackerType rally-software: issueLinkType is not allowed' : has(self.userAsReporter) ? 'issueTrackerType rally-software: userAsReporter is not allowed' : has(self.authenticationMethod) ? 'issueTrackerType rally-software: authenticationMethod is not allowed' : has(self.table) ? 'issueTrackerType rally-software: table is not allowed' : has(self.typeColumn) ? 'issueTrackerType rally-software: typeColumn is not allowed' : has(self.typeDefaultValue) ? 'issueTrackerType rally-software: typeDefaultValue is not allowed' : has(self.stateColumn) ? 'issueTrackerType rally-software: stateColumn is not allowed' : has(self.summaryColumn) ? 'issueTrackerType rally-software: summaryColumn is not allowed' : has(self.descriptionColumn) ? 'issueTrackerType rally-software: descriptionColumn is not allowed' : has(self.priorityColumn) ? 'issueTrackerType rally-software: priorityColumn is not allowed' : has(self.priorityValue) ? 'issueTrackerType rally-software: priorityValue is not allowed' : has(self.labelsColumn) ? 'issueTrackerType rally-software: labelsColumn is not allowed' : has(self.labels) ? 'issueTrackerType rally-software: labels is not allowed' : has(self.standardColumn) ? 'issueTrackerType rally-software: standardColumn is not allowed' : has(self.standards) ? 'issueTrackerType rally-software: standards is not allowed' : has(self.commentsColumn) ? 'issueTrackerType rally-software: commentsColumn is not allowed' : has(self.passwordSecretRef) ? 'issueTrackerType rally-software: passwordSecretRef is not allowed' : 'issueTrackerType rally-software: tokenSecretRef is not allowed'"
type IssueTrackerProfileParameters struct {
	// +kubebuilder:validation:Enum=azure-dev-ops;jira;service-now;rally-software
	IssueTrackerType string `json:"issueTrackerType"`

	Name string `json:"name"`

	// +optional
	URL *string `json:"url,omitempty"`

	// Required for jira, rally-software; optional for azure-dev-ops.
	// +optional
	ProjectID *string `json:"projectId,omitempty"`

	// +optional
	ProxyURL *string `json:"proxyUrl,omitempty"`

	// +optional
	ProxyUsername *string `json:"proxyUsername,omitempty"`

	// +optional
	ProxyPasswordSecretRef *xpv2.LocalSecretKeySelector `json:"proxyPasswordSecretRef,omitempty"`

	// Required for service-now; optional for azure-dev-ops, jira.
	// +optional
	Username *string `json:"username,omitempty"`

	// Optional for azure-dev-ops, jira, service-now.
	// +optional
	PasswordSecretRef *xpv2.LocalSecretKeySelector `json:"passwordSecretRef,omitempty"`

	// Optional for jira.
	// +optional
	TokenSecretRef *xpv2.LocalSecretKeySelector `json:"tokenSecretRef,omitempty"`

	// Optional for rally-software.
	// +optional
	APIAccessKeySecretRef *xpv2.LocalSecretKeySelector `json:"apiAccessKeySecretRef,omitempty"`

	// Optional for azure-dev-ops.
	// +optional
	WorkItemType *string `json:"workItemType,omitempty"`

	// Required for rally-software; optional for azure-dev-ops.
	// +optional
	Tags []string `json:"tags"`

	// Required for rally-software; optional for azure-dev-ops.
	// +optional
	SeverityLevels []string `json:"severityLevels"`

	// Required for rally-software; optional for azure-dev-ops.
	// +optional
	PriorityLevels []string `json:"priorityLevels"`

	// +optional
	OpenIssueStates []string `json:"openIssueStates"`

	// +optional
	ClosedIssueStates []string `json:"closedIssueStates"`

	// +optional
	RejectedIssueStates []string `json:"rejectedIssueStates"`

	// Optional for jira.
	// +optional
	IssueType *string `json:"issueType,omitempty"`

	// Optional for jira. The priority set to the issue when the source of creation is a weakness.
	// +optional
	WeaknessPriority *string `json:"weaknessPriority,omitempty"`

	// Optional for jira. Strategy priority set to the issues.
	// +kubebuilder:validation:Enum=manual;automatic;default
	// +optional
	PriorityStrategy *string `json:"priorityStrategy,omitempty"`

	// Optional for jira.
	// +optional
	CountermeasureManualPriority []string `json:"countermeasureManualPriority"`

	// Optional for jira. Sets whether the type of status in field closedIssueStates is workflow or resolution.
	// +kubebuilder:validation:Enum=workflow;resolution
	// +optional
	ClosedIssueStatesField *string `json:"closedIssueStatesField,omitempty"`

	// Optional for jira. Sets whether the type of status in field rejectedIssueStates is workflow or resolution.
	// +kubebuilder:validation:Enum=workflow;resolution
	// +optional
	RejectedIssueStatesField *string `json:"rejectedIssueStatesField,omitempty"`

	// Optional for jira. Define how IriusRisk relate automatically issues created in issue tracker between related objects.
	// +optional
	IssueLinkType *string `json:"issueLinkType,omitempty"`

	// Required for jira. Set automatically the reporter of the issue created based on the user that create the issue from IriusRisk.
	// +optional
	UserAsReporter *bool `json:"userAsReporter,omitempty"`

	// Required for jira.
	// +kubebuilder:validation:Enum=token;username-password
	// +optional
	AuthenticationMethod *string `json:"authenticationMethod,omitempty"`

	// Optional for jira, rally-software. Allow to override the existing issue tracker configuration from project settings.
	// +optional
	AllowOverride *bool `json:"allowOverride,omitempty"`

	// Required for rally-software. The value to be applied by default for mandatory custom fields configured in the issue tracker.
	// +optional
	DefaultValueForMandatoryFields *string `json:"defaultValueForMandatoryFields,omitempty"`

	// Optional for service-now.
	// +optional
	Table *string `json:"table,omitempty"`

	// Optional for service-now.
	// +optional
	TypeColumn *string `json:"typeColumn,omitempty"`

	// Optional for service-now.
	// +optional
	TypeDefaultValue *string `json:"typeDefaultValue,omitempty"`

	// Optional for service-now.
	// +optional
	StateColumn *string `json:"stateColumn,omitempty"`

	// Optional for service-now.
	// +optional
	SummaryColumn *string `json:"summaryColumn,omitempty"`

	// Optional for service-now.
	// +optional
	DescriptionColumn *string `json:"descriptionColumn,omitempty"`

	// Optional for service-now.
	// +optional
	PriorityColumn *string `json:"priorityColumn,omitempty"`

	// Optional for service-now. Value to save in the priority column.
	// +optional
	PriorityValue *string `json:"priorityValue,omitempty"`

	// Optional for service-now.
	// +optional
	LabelsColumn *string `json:"labelsColumn,omitempty"`

	// Optional for service-now.
	// +optional
	Labels []string `json:"labels"`

	// Optional for service-now.
	// +optional
	StandardColumn *string `json:"standardColumn,omitempty"`

	// Optional for service-now.
	// +optional
	Standards []string `json:"standards"`

	// Optional for service-now.
	// +optional
	CommentsColumn *string `json:"commentsColumn,omitempty"`
}

type IssueTrackerProfileObservation struct {
	ID                string `json:"id,omitempty"`
	PasswordHash      string `json:"passwordHash,omitempty"`
	TokenHash         string `json:"tokenHash,omitempty"`
	APIAccessKeyHash  string `json:"apiAccessKeyHash,omitempty"`
	ProxyPasswordHash string `json:"proxyPasswordHash,omitempty"`
}

type IssueTrackerProfileSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              IssueTrackerProfileParameters `json:"forProvider"`
}

type IssueTrackerProfileStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 IssueTrackerProfileObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An IssueTrackerProfile is an IriusRisk issue tracker profile, published on every change.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,iriusrisk}
type IssueTrackerProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IssueTrackerProfileSpec   `json:"spec"`
	Status IssueTrackerProfileStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type IssueTrackerProfileList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []IssueTrackerProfile `json:"items"`
}
