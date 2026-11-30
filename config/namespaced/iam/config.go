// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package iam

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/upbound/provider-gcp/v3/config/namespaced/common"
)

// Configure configures individual resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	// The policy field of a policy binding takes the full resource name of the
	// policy (organizations/<org>/locations/<location>/principalAccessBoundaryPolicies/<id>),
	// which is the Terraform ID of the referenced PrincipalAccessBoundaryPolicy,
	// not its external name.
	policyReference := config.Reference{
		TerraformName: "google_iam_principal_access_boundary_policy",
		Extractor:     common.ExtractResourceIDFuncPath,
	}
	// The binding kinds use the singular form (ProjectPolicyBinding instead of the
	// derived ProjectsPolicyBinding), consistent with ProjectIAMMember, FolderSink, ...
	p.AddResourceConfigurator("google_iam_projects_policy_binding", func(r *config.Resource) {
		r.Kind = "ProjectPolicyBinding"
		r.References["policy"] = policyReference
		r.References["project"] = config.Reference{
			TerraformName: "google_project",
			Extractor:     common.ExtractProjectIDFuncPath,
		}
	})
	p.AddResourceConfigurator("google_iam_folders_policy_binding", func(r *config.Resource) {
		r.Kind = "FolderPolicyBinding"
		r.References["policy"] = policyReference
		r.References["folder"] = config.Reference{
			TerraformName: "google_folder",
			Extractor:     common.ExtractFolderIDFuncPath,
		}
	})
	p.AddResourceConfigurator("google_iam_organizations_policy_binding", func(r *config.Resource) {
		r.Kind = "OrganizationPolicyBinding"
		r.References["policy"] = policyReference
	})
}
