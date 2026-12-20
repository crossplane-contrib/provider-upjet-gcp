// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package config

import (
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-google/google/services/workloadidentity"

	"github.com/upbound/provider-gcp/v3/config/cluster"
	"github.com/upbound/provider-gcp/v3/config/namespaced"
)

func TestServiceAgentRead(t *testing.T) {
	t.Run("cluster", func(t *testing.T) { testServiceAgentRead(t, cluster.ProviderConfiguration) })
	t.Run("namespaced", func(t *testing.T) { testServiceAgentRead(t, namespaced.ProviderConfiguration) })
}

func testServiceAgentRead[F ~func(*config.Provider)](t *testing.T, configure []F) {
	p := config.NewProvider([]byte(`{"format_version":"1.0","provider_schemas":{"google":{}}}`), "google", "", nil)
	r := workloadidentity.ResourceWorkloadIdentityServiceAgent()
	p.Resources["google_workload_identity_service_agent"] = &config.Resource{TerraformResource: r}
	for _, fn := range configure {
		fn(p)
	}
	p.ConfigureResources()

	for _, tc := range []struct {
		name   string
		agents []interface{}
		wantID string
	}{
		{name: "LostStatus"},
		{name: "EmptyAgents", agents: []interface{}{}},
		{name: "Populated", agents: []interface{}{map[string]interface{}{"principal": "serviceAccount:agent@example.com"}}, wantID: "external-name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, r.Schema, nil)
			d.SetId("external-name")
			if tc.agents != nil {
				if err := d.Set("service_agents", tc.agents); err != nil {
					t.Fatal(err)
				}
			}
			if err := r.Read(d, nil); err != nil { //nolint:staticcheck // upstream uses Read
				t.Fatal(err)
			}
			if d.Id() != tc.wantID {
				t.Errorf("got ID %q, want %q", d.Id(), tc.wantID)
			}
		})
	}
}
