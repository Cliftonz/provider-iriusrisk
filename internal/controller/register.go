// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/Cliftonz/provider-iriusrisk/internal/controller/apisettings"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/authenticationstrategies"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/businessunit"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/config"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/customfield"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/emailsettings"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/featuresettings"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/globalrole"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/issuetrackerprofile"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/project"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/projectrole"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/securityclassification"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/trustzone"
	"github.com/Cliftonz/provider-iriusrisk/internal/controller/user"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return run(mgr, o,
		config.Setup,
		apisettings.Setup,
		authenticationstrategies.Setup,
		businessunit.Setup,
		customfield.Setup,
		emailsettings.Setup,
		featuresettings.Setup,
		globalrole.Setup,
		issuetrackerprofile.Setup,
		project.Setup,
		projectrole.Setup,
		securityclassification.Setup,
		trustzone.Setup,
		user.Setup,
	)
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return run(mgr, o,
		config.SetupGated,
		apisettings.SetupGated,
		authenticationstrategies.SetupGated,
		businessunit.SetupGated,
		customfield.SetupGated,
		emailsettings.SetupGated,
		featuresettings.SetupGated,
		globalrole.SetupGated,
		issuetrackerprofile.SetupGated,
		project.SetupGated,
		projectrole.SetupGated,
		securityclassification.SetupGated,
		trustzone.SetupGated,
		user.SetupGated,
	)
}

func run(mgr ctrl.Manager, o controller.Options, setups ...func(ctrl.Manager, controller.Options) error) error {
	for _, setup := range setups {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
