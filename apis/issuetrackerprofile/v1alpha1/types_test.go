// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"path/filepath"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-iriusrisk/apis/issuetrackerprofile/v1alpha1"
)

func startKube(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "issuetrackerprofile.iriusrisk.m.clifton.quest_issuetrackerprofiles.yaml")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = env.Stop() })

	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	kube, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	return kube
}

func secretRef(name string) *xpv2.LocalSecretKeySelector {
	return &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: name}, Key: "value"}
}

func validJira() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType:     "jira",
		Name:                 "Jira Cloud",
		URL:                  new("https://acme.atlassian.net"),
		ProjectID:            new("SEC"),
		ProxyURL:             new(""),
		ProxyUsername:        new(""),
		UserAsReporter:       new(false),
		AuthenticationMethod: new("token"),
		TokenSecretRef:       secretRef("jira-token"),
	}
}

func validRally() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType:               "rally-software",
		Name:                           "Rally",
		URL:                            new("https://rally1.rallydev.com"),
		ProjectID:                      new("123"),
		ProxyURL:                       new(""),
		ProxyUsername:                  new(""),
		Tags:                           []string{"security"},
		SeverityLevels:                 []string{"High"},
		PriorityLevels:                 []string{"High"},
		OpenIssueStates:                []string{"Open"},
		ClosedIssueStates:              []string{"Closed"},
		RejectedIssueStates:            []string{"Rejected"},
		DefaultValueForMandatoryFields: new("n/a"),
		APIAccessKeySecretRef:          secretRef("rally-key"),
	}
}

func validServiceNow() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType:  "service-now",
		Name:              "ServiceNow",
		URL:               new("https://acme.service-now.com"),
		ProxyURL:          new(""),
		ProxyUsername:     new(""),
		Username:          new("iriusrisk"),
		PasswordSecretRef: secretRef("snow-password"),
		Table:             new("incident"),
	}
}

func validAzure() v1alpha1.IssueTrackerProfileParameters {
	return v1alpha1.IssueTrackerProfileParameters{
		IssueTrackerType: "azure-dev-ops",
		Name:             "Azure DevOps",
		URL:              new("https://dev.azure.com/acme"),
		WorkItemType:     new("Bug"),
	}
}

func create(t *testing.T, kube client.Client, name string, fp v1alpha1.IssueTrackerProfileParameters) error {
	t.Helper()
	return kube.Create(t.Context(), &v1alpha1.IssueTrackerProfile{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.IssueTrackerProfileSpec{ForProvider: fp},
	})
}

func TestVariantRulesRequireAndForbidFieldsPerTracker(t *testing.T) {
	kube := startKube(t)
	cases := map[string]struct {
		fp      v1alpha1.IssueTrackerProfileParameters
		wantErr string
	}{
		"valid-jira":       {fp: validJira()},
		"valid-rally":      {fp: validRally()},
		"valid-servicenow": {fp: validServiceNow()},
		"valid-azure":      {fp: validAzure()},
		"example-jira": {fp: v1alpha1.IssueTrackerProfileParameters{
			IssueTrackerType:     "jira",
			Name:                 "E2E Jira Cloud",
			URL:                  new("https://example.atlassian.net"),
			ProjectID:            new("SEC"),
			ProxyURL:             new(""),
			ProxyUsername:        new(""),
			UserAsReporter:       new(false),
			AuthenticationMethod: new("token"),
			TokenSecretRef:       &xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "jira-token"}, Key: "token"},
			IssueType:            new("Task"),
		}},
		"jira-with-empty-tags": {
			fp: func() v1alpha1.IssueTrackerProfileParameters {
				p := validJira()
				p.Tags = []string{}
				return p
			}(),
			wantErr: "issueTrackerType jira: tags is not allowed",
		},
		"jira-without-url": {
			fp:      func() v1alpha1.IssueTrackerProfileParameters { p := validJira(); p.URL = nil; return p }(),
			wantErr: "issueTrackerType jira: url is required",
		},
		"jira-with-api-access-key": {
			fp: func() v1alpha1.IssueTrackerProfileParameters {
				p := validJira()
				p.APIAccessKeySecretRef = secretRef("k")
				return p
			}(),
			wantErr: "issueTrackerType jira: apiAccessKeySecretRef is not allowed",
		},
		"rally-without-tags": {
			fp:      func() v1alpha1.IssueTrackerProfileParameters { p := validRally(); p.Tags = nil; return p }(),
			wantErr: "issueTrackerType rally-software: tags is required",
		},
		"rally-with-password": {
			fp: func() v1alpha1.IssueTrackerProfileParameters {
				p := validRally()
				p.PasswordSecretRef = secretRef("p")
				return p
			}(),
			wantErr: "issueTrackerType rally-software: passwordSecretRef is not allowed",
		},
		"servicenow-without-username": {
			fp:      func() v1alpha1.IssueTrackerProfileParameters { p := validServiceNow(); p.Username = nil; return p }(),
			wantErr: "issueTrackerType service-now: username is required",
		},
		"servicenow-with-project-id": {
			fp: func() v1alpha1.IssueTrackerProfileParameters {
				p := validServiceNow()
				p.ProjectID = new("x")
				return p
			}(),
			wantErr: "issueTrackerType service-now: projectId is not allowed",
		},
		"azure-with-token": {
			fp: func() v1alpha1.IssueTrackerProfileParameters {
				p := validAzure()
				p.TokenSecretRef = secretRef("t")
				return p
			}(),
			wantErr: "issueTrackerType azure-dev-ops: tokenSecretRef is not allowed",
		},
		"azure-with-table": {
			fp:      func() v1alpha1.IssueTrackerProfileParameters { p := validAzure(); p.Table = new("incident"); return p }(),
			wantErr: "issueTrackerType azure-dev-ops: table is not allowed",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := create(t, kube, name, tc.fp)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Errorf("create error = %v, want accepted", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Errorf("create error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestUnknownIssueTrackerTypeIsRejected(t *testing.T) {
	kube := startKube(t)
	p := validJira()
	p.IssueTrackerType = "github"
	if err := create(t, kube, "github", p); err == nil || !strings.Contains(err.Error(), "spec.forProvider.issueTrackerType") {
		t.Errorf("create error = %v, want issueTrackerType rejected", err)
	}
}

func TestUnknownJiraEnumValuesAreRejected(t *testing.T) {
	kube := startKube(t)
	cases := map[string]func(*v1alpha1.IssueTrackerProfileParameters){
		"authenticationMethod":     func(p *v1alpha1.IssueTrackerProfileParameters) { p.AuthenticationMethod = new("oauth") },
		"priorityStrategy":         func(p *v1alpha1.IssueTrackerProfileParameters) { p.PriorityStrategy = new("random") },
		"closedIssueStatesField":   func(p *v1alpha1.IssueTrackerProfileParameters) { p.ClosedIssueStatesField = new("status") },
		"rejectedIssueStatesField": func(p *v1alpha1.IssueTrackerProfileParameters) { p.RejectedIssueStatesField = new("status") },
	}
	for field, set := range cases {
		t.Run(field, func(t *testing.T) {
			p := validJira()
			set(&p)
			if err := create(t, kube, strings.ToLower(field), p); err == nil || !strings.Contains(err.Error(), "spec.forProvider."+field) {
				t.Errorf("create error = %v, want %s rejected", err, field)
			}
		})
	}
}
