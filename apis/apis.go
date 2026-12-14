// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package apis

import (
	"k8s.io/apimachinery/pkg/runtime"

	apisettingsv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/apisettings/v1alpha1"
	authenticationstrategiesv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/authenticationstrategies/v1alpha1"
	businessunitv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/businessunit/v1alpha1"
	customfieldv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/customfield/v1alpha1"
	emailsettingsv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/emailsettings/v1alpha1"
	featuresettingsv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/featuresettings/v1alpha1"
	globalrolev1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/globalrole/v1alpha1"
	issuetrackerprofilev1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/issuetrackerprofile/v1alpha1"
	projectv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/project/v1alpha1"
	projectrolev1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/projectrole/v1alpha1"
	securityclassificationv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/securityclassification/v1alpha1"
	trustzonev1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/trustzone/v1alpha1"
	userv1alpha1 "github.com/Cliftonz/provider-iriusrisk/apis/user/v1alpha1"
	"github.com/Cliftonz/provider-iriusrisk/apis/v1beta1"
)

var schemeBuilder = runtime.SchemeBuilder{
	v1beta1.SchemeBuilder.AddToScheme,
	apisettingsv1alpha1.SchemeBuilder.AddToScheme,
	authenticationstrategiesv1alpha1.SchemeBuilder.AddToScheme,
	businessunitv1alpha1.SchemeBuilder.AddToScheme,
	customfieldv1alpha1.SchemeBuilder.AddToScheme,
	emailsettingsv1alpha1.SchemeBuilder.AddToScheme,
	featuresettingsv1alpha1.SchemeBuilder.AddToScheme,
	globalrolev1alpha1.SchemeBuilder.AddToScheme,
	issuetrackerprofilev1alpha1.SchemeBuilder.AddToScheme,
	projectv1alpha1.SchemeBuilder.AddToScheme,
	projectrolev1alpha1.SchemeBuilder.AddToScheme,
	securityclassificationv1alpha1.SchemeBuilder.AddToScheme,
	trustzonev1alpha1.SchemeBuilder.AddToScheme,
	userv1alpha1.SchemeBuilder.AddToScheme,
}

var AddToScheme = schemeBuilder.AddToScheme
