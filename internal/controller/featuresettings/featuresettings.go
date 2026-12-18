// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package featuresettings

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"

	"github.com/Cliftonz/provider-iriusrisk/apis/featuresettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const externalName = "features"

type external struct {
	client *iriusrisk.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.FeatureSettings) (managed.ExternalObservation, error) {
	if meta.WasDeleted(cr) {
		return managed.ExternalObservation{}, nil
	}
	renamed := meta.GetExternalName(cr) != externalName
	meta.SetExternalName(cr, externalName)
	resp, err := e.client.GetAllFeatureSettingsWithResponse(ctx)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if err := kit.CheckStatus("get feature settings", resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get feature settings: %s without a body", resp.Status())
	}
	remote := parametersFrom(resp.HALJSON200)
	lateInitialized := lateInitialize(&cr.Spec.ForProvider, remote)
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        upToDate(cr.Spec.ForProvider, remote),
		ResourceLateInitialized: renamed || lateInitialized,
	}, nil
}

func parametersFrom(r *iriusrisk.FeatureSettingsResponse) v1alpha1.FeatureSettingsParameters {
	p := v1alpha1.FeatureSettingsParameters{
		EnableCustomFields:                                            r.EnableCustomFields,
		EnableThreatDeletion:                                          r.EnableThreatDeletion,
		EnableModelWithAi:                                             r.EnableModelWithAi,
		ShowImportTemplateOnMainQuestionnaire:                         r.ShowImportTemplateOnMainQuestionnaire,
		EnableMarkCountermeasureAsImplementedWhenTestPass:             r.EnableMarkCountermeasureAsImplementedWhenTestPass,
		EnableMarkCountermeasureAsImplementedWhenTestRun:              r.EnableMarkCountermeasureAsImplementedWhenTestRun,
		MaxRetentionForAuditLogsInDays:                                r.MaxRetentionForAuditLogsInDays,
		ExternalURL:                                                   r.ExternalUrl,
		EnableAutomaticRemovalOfThreatAndCountermeasuresNotApplying:   r.EnableAutomaticRemovalOfThreatAndCountermeasuresNotApplying,
		EnableAutomaticRemovalOfWeaknessesWithoutCountermeasures:      r.EnableAutomaticRemovalOfWeaknessesWithoutCountermeasures,
		IgnoreRulesWithErrors:                                         r.IgnoreRulesWithErrors,
		UseProjectRiskProfile:                                         r.UseProjectRiskProfile,
		MaxRiskProfile:                                                r.MaxRiskProfile,
		MinRiskProfile:                                                r.MinRiskProfile,
		AutoGenerateProjectRef:                                        r.AutoGenerateProjectRef,
		ProjectRefValidationPattern:                                   r.ProjectRefValidationPattern,
		IgnoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures: r.IgnoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures,
		EnableEmbeddedProjects:                                        r.EnableEmbeddedProjects,
		AllowedExternalSitesToEmbedProjects:                           r.AllowedExternalSitesToEmbedProjects,
		AllowComponentsWithoutTrustZone:                               r.AllowComponentsWithoutTrustZone,
		AutoAddNewProjectsToCreatorBusinessUnit:                       r.AutoAddNewProjectsToCreatorBusinessUnit,
		EnableArchiveProjects:                                         r.EnableArchiveProjects,
	}
	if r.DefaultOwnerForThreatsAndCountermeasures != nil {
		p.DefaultOwnerForThreatsAndCountermeasures = r.DefaultOwnerForThreatsAndCountermeasures.Username
	}
	for _, library := range kit.Value(r.SearchableLibrariesWhitelist) {
		if library.Uuid != nil {
			p.SearchableLibrariesWhitelist = append(p.SearchableLibrariesWhitelist, library.Uuid.String())
		}
	}
	return p
}

func lateInitialize(fp *v1alpha1.FeatureSettingsParameters, remote v1alpha1.FeatureSettingsParameters) bool {
	before := fp.DeepCopy()
	spec, observed := reflect.ValueOf(fp).Elem(), reflect.ValueOf(remote)
	for i := range spec.NumField() {
		if spec.Field(i).IsNil() && !blank(observed.Field(i)) {
			spec.Field(i).Set(observed.Field(i))
		}
	}
	return !reflect.DeepEqual(before, fp)
}

func blank(v reflect.Value) bool {
	switch {
	case v.IsNil():
		return true
	case v.Kind() == reflect.Slice:
		return v.Len() == 0
	default:
		return v.Elem().Kind() == reflect.String && v.Elem().String() == ""
	}
}

func upToDate(fp, remote v1alpha1.FeatureSettingsParameters) bool {
	fp.SearchableLibrariesWhitelist = set(fp.SearchableLibrariesWhitelist)
	remote.SearchableLibrariesWhitelist = set(remote.SearchableLibrariesWhitelist)
	spec, observed := reflect.ValueOf(fp), reflect.ValueOf(remote)
	for i := range spec.NumField() {
		if !spec.Field(i).IsNil() && (!blank(spec.Field(i)) || !blank(observed.Field(i))) && !reflect.DeepEqual(spec.Field(i).Interface(), observed.Field(i).Interface()) {
			return false
		}
	}
	return true
}

func set(ids []string) []string {
	s := slices.Clone(ids)
	slices.Sort(s)
	return slices.Compact(s)
}

func (e *external) Create(context.Context, *v1alpha1.FeatureSettings) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.FeatureSettings) (managed.ExternalUpdate, error) {
	fp := cr.Spec.ForProvider
	whitelist := make([]uuid.UUID, len(fp.SearchableLibrariesWhitelist))
	for i, id := range fp.SearchableLibrariesWhitelist {
		whitelist[i] = uuid.MustParse(id)
	}
	resp, err := e.client.UpdateFeatureSettingsWithResponse(ctx, iriusrisk.FeatureSettingsRequest{
		EnableCustomFields:                                            kit.Value(fp.EnableCustomFields),
		EnableThreatDeletion:                                          kit.Value(fp.EnableThreatDeletion),
		EnableModelWithAi:                                             kit.Value(fp.EnableModelWithAi),
		ShowImportTemplateOnMainQuestionnaire:                         kit.Value(fp.ShowImportTemplateOnMainQuestionnaire),
		EnableMarkCountermeasureAsImplementedWhenTestPass:             kit.Value(fp.EnableMarkCountermeasureAsImplementedWhenTestPass),
		EnableMarkCountermeasureAsImplementedWhenTestRun:              kit.Value(fp.EnableMarkCountermeasureAsImplementedWhenTestRun),
		DefaultOwnerForThreatsAndCountermeasures:                      kit.Value(fp.DefaultOwnerForThreatsAndCountermeasures),
		MaxRetentionForAuditLogsInDays:                                kit.Value(fp.MaxRetentionForAuditLogsInDays),
		ExternalUrl:                                                   kit.Value(fp.ExternalURL),
		EnableAutomaticRemovalOfThreatAndCountermeasuresNotApplying:   kit.Value(fp.EnableAutomaticRemovalOfThreatAndCountermeasuresNotApplying),
		EnableAutomaticRemovalOfWeaknessesWithoutCountermeasures:      kit.Value(fp.EnableAutomaticRemovalOfWeaknessesWithoutCountermeasures),
		IgnoreRulesWithErrors:                                         kit.Value(fp.IgnoreRulesWithErrors),
		UseProjectRiskProfile:                                         kit.Value(fp.UseProjectRiskProfile),
		MaxRiskProfile:                                                kit.Value(fp.MaxRiskProfile),
		MinRiskProfile:                                                kit.Value(fp.MinRiskProfile),
		AutoGenerateProjectRef:                                        kit.Value(fp.AutoGenerateProjectRef),
		ProjectRefValidationPattern:                                   kit.Value(fp.ProjectRefValidationPattern),
		SearchableLibrariesWhitelist:                                  whitelist,
		IgnoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures: kit.Value(fp.IgnoreCustomFieldsValuesWhenImportingThreatsOrCountermeasures),
		EnableEmbeddedProjects:                                        kit.Value(fp.EnableEmbeddedProjects),
		AllowedExternalSitesToEmbedProjects:                           kit.Value(fp.AllowedExternalSitesToEmbedProjects),
		AllowComponentsWithoutTrustZone:                               fp.AllowComponentsWithoutTrustZone,
		AutoAddNewProjectsToCreatorBusinessUnit:                       kit.Value(fp.AutoAddNewProjectsToCreatorBusinessUnit),
		EnableArchiveProjects:                                         kit.Value(fp.EnableArchiveProjects),
	})
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus("update feature settings", resp)
}

func (e *external) Delete(context.Context, *v1alpha1.FeatureSettings) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
