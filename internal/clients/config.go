// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-iriusrisk/apis/v1beta1"
)

const (
	errGetProviderConfig  = "cannot get referenced ProviderConfig"
	errTrackUsage         = "cannot track ProviderConfig usage"
	errExtractCredentials = "cannot extract credentials"
)

var (
	ErrMalformedCredentials  = errors.New("IriusRisk credentials are malformed JSON")
	ErrMissingBaseURL        = errors.New("IriusRisk credentials are missing baseUrl")
	ErrMissingAPIToken       = errors.New("IriusRisk credentials are missing apiToken")
	ErrInvalidBaseURL        = errors.New("IriusRisk baseUrl is not an absolute http or https URL")
	ErrMissingCredentialsKey = errors.New("IriusRisk credentials Secret is missing the referenced key")
)

type Connection struct {
	HTTPClient *http.Client
	BaseURL    string
}

type credentials struct {
	BaseURL  string `json:"baseUrl"`
	APIToken string `json:"apiToken"`
}

func NewClient(ctx context.Context, c client.Client, mg resource.ModernManaged) (*Connection, error) {
	configRef := mg.GetProviderConfigReference()
	var pcSpec v1beta1.ProviderConfigSpec
	switch configRef.Kind {
	case v1beta1.ProviderConfigKind:
		pc := &v1beta1.ProviderConfig{}
		if err := c.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pc); err != nil {
			return nil, errors.Wrap(err, errGetProviderConfig)
		}
		pcSpec = pc.Spec
		pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
	case v1beta1.ClusterProviderConfigKind:
		pc := &v1beta1.ClusterProviderConfig{}
		if err := c.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
			return nil, errors.Wrap(err, errGetProviderConfig)
		}
		pcSpec = pc.Spec
	default:
		panic("providerConfigRef kind must be ProviderConfig or ClusterProviderConfig, got " + configRef.Kind)
	}
	data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, c, pcSpec.Credentials.CommonCredentialSelectors)
	if err != nil {
		return nil, errors.Wrap(err, errExtractCredentials)
	}
	if len(data) == 0 {
		ref := pcSpec.Credentials.SecretRef
		return nil, fmt.Errorf("%w: Secret %s/%s has no key %q", ErrMissingCredentialsKey, ref.Namespace, ref.Name, ref.Key)
	}
	var creds credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedCredentials, err)
	}
	creds.BaseURL = strings.TrimRight(creds.BaseURL, "/")
	creds.APIToken = strings.TrimSpace(creds.APIToken)
	switch {
	case creds.BaseURL == "":
		return nil, ErrMissingBaseURL
	case creds.APIToken == "":
		return nil, ErrMissingAPIToken
	}
	base, err := url.Parse(creds.BaseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" || strings.ContainsAny(creds.BaseURL, "?#") || base.User != nil {
		return nil, ErrInvalidBaseURL
	}
	if err := resource.NewProviderConfigUsageTracker(c, &v1beta1.ProviderConfigUsage{}).Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &Connection{
		HTTPClient: &http.Client{
			Transport:     apiTokenTransport{token: creds.APIToken},
			Timeout:       60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		BaseURL: creds.BaseURL,
	}, nil
}
