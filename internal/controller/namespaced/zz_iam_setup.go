// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	denypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/denypolicy"
	folderpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/folderpolicybinding"
	oauthclient "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclient"
	oauthclientcredential "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/oauthclientcredential"
	organizationpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/organizationpolicybinding"
	principalaccessboundarypolicy "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/principalaccessboundarypolicy"
	projectpolicybinding "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/projectpolicybinding"
	workloadidentitypool "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypool"
	workloadidentitypoolprovider "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/iam/workloadidentitypoolprovider"
)

// Setup_iam creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_iam(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		denypolicy.Setup,
		folderpolicybinding.Setup,
		oauthclient.Setup,
		oauthclientcredential.Setup,
		organizationpolicybinding.Setup,
		principalaccessboundarypolicy.Setup,
		projectpolicybinding.Setup,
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
		folderpolicybinding.SetupGated,
		oauthclient.SetupGated,
		oauthclientcredential.SetupGated,
		organizationpolicybinding.SetupGated,
		principalaccessboundarypolicy.SetupGated,
		projectpolicybinding.SetupGated,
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
		folderpolicybinding.SetupWebhookWithManager,
		oauthclient.SetupWebhookWithManager,
		oauthclientcredential.SetupWebhookWithManager,
		organizationpolicybinding.SetupWebhookWithManager,
		principalaccessboundarypolicy.SetupWebhookWithManager,
		projectpolicybinding.SetupWebhookWithManager,
		workloadidentitypool.SetupWebhookWithManager,
		workloadidentitypoolprovider.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
