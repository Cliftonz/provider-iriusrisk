// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package emailsettings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-iriusrisk/apis/emailsettings/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/internal/clients/iriusrisk"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/kit"
)

const externalName = "email"

type external struct {
	kube   client.Client
	client *iriusrisk.ClientWithResponses
}

type customDeliveryServerWithStringUsername struct {
	Host           *string `json:"host,omitempty"`
	Port           *int32  `json:"port,omitempty"`
	Username       *string `json:"username,omitempty"`
	Password       *string `json:"password,omitempty"`
	EnableSSLTLS   *bool   `json:"enableSSLTLS,omitempty"`
	EnableStartTLS *bool   `json:"enableStartTLS,omitempty"`
}

type emailSettingsRequestWithStringUsername struct {
	DeliveryEnabled      bool                                    `json:"deliveryEnabled"`
	DeliveryServer       string                                  `json:"deliveryServer"`
	CustomDeliveryServer *customDeliveryServerWithStringUsername `json:"customDeliveryServer,omitempty"`
	DefaultSender        *string                                 `json:"defaultSender,omitempty"`
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.EmailSettings) (managed.ExternalObservation, error) {
	if meta.WasDeleted(cr) {
		return managed.ExternalObservation{}, nil
	}
	lateInitialized := false
	if meta.GetExternalName(cr) != externalName {
		meta.SetExternalName(cr, externalName)
		lateInitialized = true
	}
	resp, err := e.client.GetAllEmailSettingsWithResponse(ctx)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if err := kit.CheckStatus("get email settings", resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	remote := resp.HALJSON200
	if remote == nil {
		return managed.ExternalObservation{}, fmt.Errorf("cannot get email settings: %s without a body", resp.Status())
	}
	fp := &cr.Spec.ForProvider
	var passwordHash *string
	if s := fp.CustomDeliveryServer; s != nil && s.PasswordSecretRef != nil {
		password, err := kit.SecretValue(ctx, e.kube, cr.GetNamespace(), *s.PasswordSecretRef)
		if err != nil {
			return managed.ExternalObservation{}, err
		}
		passwordHash = new(kit.Hash(password))
	}
	lateInitialized = lateInitialize(fp, remote) || lateInitialized
	upToDate := isUpToDate(*fp, *remote, passwordHash, cr.Status.AtProvider.PasswordHash)
	cr.Status.AtProvider.DefaultEmailServerAvailable = remote.DefaultEmailServerAvailable
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: upToDate, ResourceLateInitialized: lateInitialized}, nil
}

func lateInitialize(fp *v1alpha1.EmailSettingsParameters, remote *iriusrisk.MailSettingsResponse) bool {
	changed := lateInitNonEmpty(&fp.DefaultSender, remote.DefaultSender)
	s := fp.CustomDeliveryServer
	if s == nil {
		return changed
	}
	remoteServer := kit.Value(remote.CustomDeliveryServer)
	changed = lateInitNonEmpty(&s.Host, remoteServer.Host) || changed
	changed = lateInit(&s.Port, remoteServer.Port) || changed
	changed = lateInitNonEmpty(&s.Username, remoteServer.Username) || changed
	changed = lateInit(&s.EnableSSLTLS, remoteServer.EnableSSLTLS) || changed
	return lateInit(&s.EnableStartTLS, remoteServer.EnableStartTLS) || changed
}

func isUpToDate(fp v1alpha1.EmailSettingsParameters, remote iriusrisk.MailSettingsResponse, passwordHash *string, storedHash string) bool {
	settingsMatch := matches(&fp.DeliveryEnabled, remote.DeliveryEnabled) &&
		strings.EqualFold(fp.DeliveryServer, string(kit.Value(remote.DeliveryServer))) &&
		matchesString(fp.DefaultSender, remote.DefaultSender)
	s := fp.CustomDeliveryServer
	if s == nil {
		return settingsMatch
	}
	remoteServer := kit.Value(remote.CustomDeliveryServer)
	serverMatches := matchesString(s.Host, remoteServer.Host) &&
		matches(s.Port, remoteServer.Port) &&
		matchesString(s.Username, remoteServer.Username) &&
		matches(s.EnableSSLTLS, remoteServer.EnableSSLTLS) &&
		matches(s.EnableStartTLS, remoteServer.EnableStartTLS)
	passwordMatches := passwordHash == nil || kit.Value(remoteServer.IsPasswordSet) && *passwordHash == storedHash
	return settingsMatch && serverMatches && passwordMatches
}

func lateInit[T any](dst **T, src *T) bool {
	if *dst != nil || src == nil {
		return false
	}
	*dst = src
	return true
}

func lateInitNonEmpty(dst **string, src *string) bool {
	return kit.Value(src) != "" && lateInit(dst, src)
}

func matches[T comparable](spec, remote *T) bool {
	return spec == nil || remote != nil && *spec == *remote
}

func matchesString(spec, remote *string) bool {
	return spec == nil || *spec == kit.Value(remote)
}

func (e *external) Create(context.Context, *v1alpha1.EmailSettings) (managed.ExternalCreation, error) {
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.EmailSettings) (managed.ExternalUpdate, error) {
	fp := cr.Spec.ForProvider
	body := emailSettingsRequestWithStringUsername{
		DeliveryEnabled: fp.DeliveryEnabled,
		DeliveryServer:  fp.DeliveryServer,
		DefaultSender:   fp.DefaultSender,
	}
	hash := ""
	if s := fp.CustomDeliveryServer; s != nil {
		body.CustomDeliveryServer = &customDeliveryServerWithStringUsername{
			Host:           s.Host,
			Port:           s.Port,
			Username:       s.Username,
			EnableSSLTLS:   s.EnableSSLTLS,
			EnableStartTLS: s.EnableStartTLS,
		}
		if s.PasswordSecretRef != nil {
			password, err := kit.SecretValue(ctx, e.kube, cr.GetNamespace(), *s.PasswordSecretRef)
			if err != nil {
				return managed.ExternalUpdate{}, err
			}
			body.CustomDeliveryServer.Password = new(string(password))
			hash = kit.Hash(password)
		}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	resp, err := e.client.UpdateEmailSettingsWithBodyWithResponse(ctx, "application/json", bytes.NewReader(raw))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus("update email settings", resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	cr.Status.AtProvider.PasswordHash = hash
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(context.Context, *v1alpha1.EmailSettings) (managed.ExternalDelete, error) {
	return managed.ExternalDelete{}, nil
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
