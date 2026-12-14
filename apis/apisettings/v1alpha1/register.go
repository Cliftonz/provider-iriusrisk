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
	Group   = "apisettings.iriusrisk.m.clifton.quest"
	Version = "v1alpha1"
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}
	SchemeBuilder      = runtime.NewSchemeBuilder()
)

var (
	ApiSettingsKind             = reflect.TypeOf(ApiSettings{}).Name()
	ApiSettingsGroupVersionKind = SchemeGroupVersion.WithKind(ApiSettingsKind)
)

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &ApiSettings{}, &ApiSettingsList{})
		metav1.AddToGroupVersion(s, SchemeGroupVersion)
		return nil
	})
}
