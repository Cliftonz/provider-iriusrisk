// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package issuetrackerprofile

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/uuid"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-iriusrisk/apis/issuetrackerprofile/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const jsonContentType = "application/json"

var variantFields = map[string][]string{
	"azure-dev-ops":  {"url", "projectId", "proxyUrl", "proxyUsername", "username", "workItemType", "tags", "severityLevels", "priorityLevels", "openIssueStates", "closedIssueStates", "rejectedIssueStates"},
	"jira":           {"url", "projectId", "proxyUrl", "proxyUsername", "username", "issueType", "weaknessPriority", "priorityStrategy", "countermeasureManualPriority", "openIssueStates", "closedIssueStates", "rejectedIssueStates", "closedIssueStatesField", "rejectedIssueStatesField", "issueLinkType", "userAsReporter", "authenticationMethod", "allowOverride"},
	"service-now":    {"url", "proxyUrl", "proxyUsername", "username", "table", "typeColumn", "typeDefaultValue", "stateColumn", "openIssueStates", "closedIssueStates", "rejectedIssueStates", "summaryColumn", "descriptionColumn", "priorityColumn", "priorityValue", "labelsColumn", "labels", "standardColumn", "standards", "commentsColumn"},
	"rally-software": {"url", "projectId", "proxyUrl", "proxyUsername", "tags", "severityLevels", "priorityLevels", "openIssueStates", "closedIssueStates", "rejectedIssueStates", "defaultValueForMandatoryFields", "allowOverride"},
}

type external struct {
	kube   client.Client
	client *iriusrisk.ClientWithResponses
}

type secretField struct {
	name string
	ref  *xpv2.LocalSecretKeySelector
	hash *string
}

func secretFields(cr *v1alpha1.IssueTrackerProfile) []secretField {
	fp, ap := &cr.Spec.ForProvider, &cr.Status.AtProvider
	return []secretField{
		{"password", fp.PasswordSecretRef, &ap.PasswordHash},
		{"token", fp.TokenSecretRef, &ap.TokenHash},
		{"apiAccessKey", fp.APIAccessKeySecretRef, &ap.APIAccessKeyHash},
		{"proxyPassword", fp.ProxyPasswordSecretRef, &ap.ProxyPasswordHash},
	}
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) (managed.ExternalObservation, error) {
	if meta.GetExternalName(cr) == "" {
		return managed.ExternalObservation{}, nil
	}
	id, err := kit.ExternalUUID(cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	resp, err := e.client.GetIssueTrackerProfileWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get issue tracker profile %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get issue tracker profile %q: %s without a body", id, resp.Status())
	}
	secrets, err := e.readSecrets(ctx, cr)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	cr.Status.AtProvider.ID = resp.HALJSON200.Id
	cr.SetConditions(xpv2.Available())
	if resp.HALJSON200.Published == nil {
		return managed.ExternalObservation{ResourceExists: true}, nil
	}
	remote, err := publishedParameters(resp.HALJSON200.Published)
	if err != nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot read published configuration of issue tracker profile %q: %w", id, err)
	}
	spec, published := fields(cr.Spec.ForProvider), fields(remote)
	upToDate := true
	for k, v := range spec {
		upToDate = upToDate && (reflect.DeepEqual(v, published[k]) || empty(v) && empty(published[k]))
	}
	for _, f := range secretFields(cr) {
		upToDate = upToDate && hashOf(secrets, f.name) == *f.hash
	}
	lateInitialized := remote.IssueTrackerType == cr.Spec.ForProvider.IssueTrackerType && lateInitialize(&cr.Spec.ForProvider, spec, published)
	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: upToDate, ResourceLateInitialized: lateInitialized}, nil
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) (managed.ExternalCreation, error) {
	raw, secrets, err := e.draftBody(ctx, cr)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	resp, err := e.client.CreateIssueTrackerProfileWithBodyWithResponse(ctx, jsonContentType, bytes.NewReader(raw))
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus("create issue tracker profile", resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	if resp.HALJSON200 == nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create issue tracker profile: %s without a body", resp.Status())
	}
	id, err := uuid.Parse(resp.HALJSON200.Id)
	if err != nil || id == uuid.Nil {
		return managed.ExternalCreation{}, fmt.Errorf("cannot create issue tracker profile: %s without an id", resp.Status())
	}
	meta.SetExternalName(cr, id.String())
	if err := e.publish(ctx, id); err != nil {
		return managed.ExternalCreation{}, err
	}
	storeHashes(cr, secrets)
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) (managed.ExternalUpdate, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	raw, secrets, err := e.draftBody(ctx, cr)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	resp, err := e.client.UpdateIssueTrackerProfileWithBodyWithResponse(ctx, id, jsonContentType, bytes.NewReader(raw))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update issue tracker profile %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := e.publish(ctx, id); err != nil {
		return managed.ExternalUpdate{}, err
	}
	storeHashes(cr, secrets)
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) (managed.ExternalDelete, error) {
	id := uuid.MustParse(meta.GetExternalName(cr))
	resp, err := e.client.DeleteIssueTrackerProfileWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete issue tracker profile %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}

func (e *external) publish(ctx context.Context, id uuid.UUID) error {
	resp, err := e.client.PublishIssueTrackerProfileWithResponse(ctx, id)
	if err != nil {
		return err
	}
	return kit.CheckStatus(fmt.Sprintf("publish issue tracker profile %q", id), resp)
}

func (e *external) draftBody(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) ([]byte, map[string]string, error) {
	secrets, err := e.readSecrets(ctx, cr)
	if err != nil {
		return nil, nil, err
	}
	body := fields(cr.Spec.ForProvider)
	for name, value := range secrets {
		body[name] = value
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return raw, secrets, nil
}

func (e *external) readSecrets(ctx context.Context, cr *v1alpha1.IssueTrackerProfile) (map[string]string, error) {
	secrets := map[string]string{}
	for _, f := range secretFields(cr) {
		if f.ref == nil {
			continue
		}
		value, err := kit.SecretValue(ctx, e.kube, cr.GetNamespace(), *f.ref)
		if err != nil {
			return nil, err
		}
		secrets[f.name] = string(value)
	}
	return secrets, nil
}

func storeHashes(cr *v1alpha1.IssueTrackerProfile, secrets map[string]string) {
	for _, f := range secretFields(cr) {
		*f.hash = hashOf(secrets, f.name)
	}
}

func hashOf(secrets map[string]string, name string) string {
	value, ok := secrets[name]
	if !ok {
		return ""
	}
	return kit.Hash([]byte(value))
}

func empty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	}
	return false
}

func fields(fp v1alpha1.IssueTrackerProfileParameters) map[string]any {
	raw, err := json.Marshal(fp)
	if err != nil {
		panic(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		panic(err)
	}
	for _, f := range secretFields(&v1alpha1.IssueTrackerProfile{}) {
		delete(m, f.name+"SecretRef")
	}
	maps.DeleteFunc(m, func(_ string, v any) bool { return v == nil })
	return m
}

func publishedParameters(published *iriusrisk.GetIssueTrackerConfigurationResponse) (v1alpha1.IssueTrackerProfileParameters, error) {
	raw, err := published.MarshalJSON()
	if err != nil {
		panic(err)
	}
	var remote struct {
		v1alpha1.IssueTrackerProfileParameters
		LabelColumn *string `json:"labelColumn"`
	}
	if err := json.Unmarshal(raw, &remote); err != nil {
		return v1alpha1.IssueTrackerProfileParameters{}, err
	}
	remote.LabelsColumn = remote.LabelColumn
	return remote.IssueTrackerProfileParameters, nil
}

func lateInitialize(fp *v1alpha1.IssueTrackerProfileParameters, spec, published map[string]any) bool {
	merged := maps.Clone(spec)
	for _, name := range variantFields[fp.IssueTrackerType] {
		if _, set := spec[name]; !set && !empty(published[name]) {
			merged[name] = published[name]
		}
	}
	if len(merged) == len(spec) {
		return false
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, fp); err != nil {
		panic(err)
	}
	return true
}
