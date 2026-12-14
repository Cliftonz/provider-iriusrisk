// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"reflect"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Group   = "emailsettings.iriusrisk.m.clifton.quest"
	Version = "v1alpha1"
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}
	SchemeBuilder      = runtime.NewSchemeBuilder()
)

var (
	EmailSettingsKind             = reflect.TypeOf(EmailSettings{}).Name()
	EmailSettingsGroupVersionKind = SchemeGroupVersion.WithKind(EmailSettingsKind)
)

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &EmailSettings{}, &EmailSettingsList{})
		metav1.AddToGroupVersion(s, SchemeGroupVersion)
		return nil
	})
}
