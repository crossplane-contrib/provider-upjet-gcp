// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package config

import (
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/google/go-cmp/cmp"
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

	cases := map[string]struct {
		reason string
		agents []interface{}
		wantID string
	}{
		"LostStatus": {
			reason: "An external name alone should not establish that the resource exists",
			wantID: "",
		},
		"EmptyAgents": {
			reason: "An empty agent list should clear the ID so creation can restore status",
			agents: []interface{}{},
			wantID: "",
		},
		"Populated": {
			reason: "A non-empty agent list should preserve the ID",
			agents: []interface{}{map[string]interface{}{"principal": "serviceAccount:agent@example.com"}},
			wantID: "external-name",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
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
			if diff := cmp.Diff(tc.wantID, d.Id()); diff != "" {
				t.Errorf("%s\nRead(...): -want ID, +got ID:\n%s", tc.reason, diff)
			}
		})
	}
}
