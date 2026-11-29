// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	denypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/denypolicy"
	folderspolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/folderspolicybinding"
	oauthclient "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclient"
	oauthclientcredential "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclientcredential"
	organizationspolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/organizationspolicybinding"
	principalaccessboundarypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/principalaccessboundarypolicy"
	projectspolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/projectspolicybinding"
	workloadidentitypool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypool"
	workloadidentitypoolprovider "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypoolprovider"
)

// Setup_iam creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_iam(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		denypolicy.Setup,
		folderspolicybinding.Setup,
		oauthclient.Setup,
		oauthclientcredential.Setup,
		organizationspolicybinding.Setup,
		principalaccessboundarypolicy.Setup,
		projectspolicybinding.Setup,
		workloadidentitypool.Setup,
		workloadidentitypoolprovider.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_iam creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_iam(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		denypolicy.SetupGated,
		folderspolicybinding.SetupGated,
		oauthclient.SetupGated,
		oauthclientcredential.SetupGated,
		organizationspolicybinding.SetupGated,
		principalaccessboundarypolicy.SetupGated,
		projectspolicybinding.SetupGated,
		workloadidentitypool.SetupGated,
		workloadidentitypoolprovider.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_iam registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_iam(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		denypolicy.SetupWebhookWithManager,
		folderspolicybinding.SetupWebhookWithManager,
		oauthclient.SetupWebhookWithManager,
		oauthclientcredential.SetupWebhookWithManager,
		organizationspolicybinding.SetupWebhookWithManager,
		principalaccessboundarypolicy.SetupWebhookWithManager,
		projectspolicybinding.SetupWebhookWithManager,
		workloadidentitypool.SetupWebhookWithManager,
		workloadidentitypoolprovider.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
