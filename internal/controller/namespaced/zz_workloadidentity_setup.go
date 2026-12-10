// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	serviceagent "github.com/upbound/provider-gcp/v3/internal/controller/namespaced/workloadidentity/serviceagent"
)

// Setup_workloadidentity creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_workloadidentity(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		serviceagent.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated_workloadidentity creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated_workloadidentity(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		serviceagent.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager_workloadidentity registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager_workloadidentity(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		serviceagent.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
