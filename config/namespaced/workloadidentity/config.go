// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package workloadidentity

import (
	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure registers the ServiceAgent read override.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("google_workload_identity_service_agent", func(r *config.Resource) {
		origRead := r.TerraformResource.Read                                              //nolint:staticcheck // upstream uses the deprecated Read field
		r.TerraformResource.Read = func(d *schema.ResourceData, meta interface{}) error { //nolint:staticcheck // wrap upstream Read
			// Read is a no-op and Create always returns at least one agent.
			// Report missing state as absent so an idempotent Create can
			// restore lost status when management policies allow it.
			if len(d.Get("service_agents").([]interface{})) == 0 {
				d.SetId("")
				return nil
			}
			return origRead(d, meta)
		}
	})
}
