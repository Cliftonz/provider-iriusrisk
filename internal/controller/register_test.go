// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/providerconfig"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	crcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/Cliftonz/provider-iriusrisk/apis"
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

var kindGVKs = []schema.GroupVersionKind{
	apisettingsv1alpha1.ApiSettingsGroupVersionKind,
	authenticationstrategiesv1alpha1.AuthenticationStrategiesGroupVersionKind,
	businessunitv1alpha1.BusinessUnitGroupVersionKind,
	customfieldv1alpha1.CustomFieldGroupVersionKind,
	emailsettingsv1alpha1.EmailSettingsGroupVersionKind,
	featuresettingsv1alpha1.FeatureSettingsGroupVersionKind,
	globalrolev1alpha1.GlobalRoleGroupVersionKind,
	issuetrackerprofilev1alpha1.IssueTrackerProfileGroupVersionKind,
	projectv1alpha1.ProjectGroupVersionKind,
	projectrolev1alpha1.ProjectRoleGroupVersionKind,
	securityclassificationv1alpha1.SecurityClassificationGroupVersionKind,
	trustzonev1alpha1.TrustZoneGroupVersionKind,
	userv1alpha1.UserGroupVersionKind,
}

func newManager(t *testing.T) manager.Manager {
	t.Helper()
	s := runtime.NewScheme()
	if err := apis.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	mgr, err := manager.New(&rest.Config{Host: "http://127.0.0.1:1"}, manager.Options{
		Scheme:                 s,
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
	})
	if err != nil {
		t.Fatal(err)
	}
	return mgr
}

func options(gate controller.Gate) controller.Options {
	o := controller.DefaultOptions()
	o.Logger = logging.NewNopLogger()
	o.MetricOptions = &controller.MetricOptions{}
	o.Gate = gate
	return o
}

func TestSetupRegistersConfigAndKindControllers(t *testing.T) {
	mgr := newManager(t)

	if err := Setup(mgr, options(nil)); err != nil {
		t.Fatalf("Setup() unexpected error: %v", err)
	}
	names := []string{
		providerconfig.ControllerName(v1beta1.ProviderConfigGroupKind),
		providerconfig.ControllerName(v1beta1.ClusterProviderConfigGroupKind),
	}
	for _, gvk := range kindGVKs {
		names = append(names, managed.ControllerName(gvk.GroupKind().String()))
	}
	for _, name := range names {
		_, err := crcontroller.New(name, mgr, crcontroller.Options{Reconciler: reconcile.Func(nil)})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("registering %q after Setup() error = %v, want a duplicate controller", name, err)
		}
	}
}

type recordingGate struct {
	controller.Gate
	gvks []schema.GroupVersionKind
}

func (g *recordingGate) Register(_ func(), gvks ...schema.GroupVersionKind) {
	g.gvks = append(g.gvks, gvks...)
}

func TestSetupGatedRegistersAllKinds(t *testing.T) {
	gate := &recordingGate{}

	if err := SetupGated(newManager(t), options(gate)); err != nil {
		t.Fatalf("SetupGated() unexpected error: %v", err)
	}
	want := append([]schema.GroupVersionKind{
		v1beta1.ClusterProviderConfigGroupVersionKind,
		v1beta1.ProviderConfigGroupVersionKind,
		v1beta1.ProviderConfigUsageGroupVersionKind,
	}, kindGVKs...)
	byString := func(a, b schema.GroupVersionKind) int { return cmp.Compare(a.String(), b.String()) }
	slices.SortFunc(gate.gvks, byString)
	slices.SortFunc(want, byString)
	if !slices.Equal(gate.gvks, want) {
		t.Fatalf("gate registered %v, want %v", gate.gvks, want)
	}
}

func TestRunStopsAtFirstError(t *testing.T) {
	boom := errors.New("boom")
	ranAfterError := false

	err := run(nil, options(nil),
		func(ctrl.Manager, controller.Options) error { return boom },
		func(ctrl.Manager, controller.Options) error { ranAfterError = true; return nil },
	)

	if !errors.Is(err, boom) {
		t.Errorf("run() error = %v, want %v", err, boom)
	}
	if ranAfterError {
		t.Error("run() called a setup after one failed")
	}
}
