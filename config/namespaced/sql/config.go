// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package sql

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/upbound/provider-gcp/v3/config/namespaced/common"
)

// CloudSQL connection detail keys
const (
	CloudSQLSecretServerCACertificateCertKey            = "serverCACertificateCert"
	CloudSQLSecretServerCACertificateCommonNameKey      = "serverCACertificateCommonName"
	CloudSQLSecretServerCACertificateCreateTimeKey      = "serverCACertificateCreateTime"
	CloudSQLSecretServerCACertificateExpirationTimeKey  = "serverCACertificateExpirationTime"
	CloudSQLSecretServerCACertificateSha1FingerprintKey = "serverCACertificateSha1Fingerprint"

	CloudSQLSecretConnectionName = "connectionName"

	PrivateIPKey = "privateIP"
	PublicIPKey  = "publicIP"
)

// Configure configures individual resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) { //nolint:gocyclo
	p.AddResourceConfigurator("google_sql_database_instance", func(r *config.Resource) {
		// we need to workaround the newly added (with v4.56.0)
		// of `Optional=True` in the native provider
		config.MoveToStatus(r.TerraformResource, "instance_type")
		// NOTE(@tnthornton) most of the connection details that were exported
		// to the connection details secret are marked as non-sensitive for tf.
		// We need to manually construct the secret details for those items.
		// replica_names is Optional+Computed in the native provider, but the
		// Cloud SQL API does not accept it on an instance patch: replicas are
		// managed as their own resources referencing master_instance_name.
		// Late-initializing it pins the replica set observed at the time and
		// never refreshes it, so any later replica change leaves a diff that
		// can never converge and the instance updates forever.
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"maintenance_version", "replica_names"},
		}
		r.Sensitive.AdditionalConnectionDetailsFn = func(attr map[string]interface{}) (map[string][]byte, error) {
			conn := map[string][]byte{}
			if a, ok := attr["connection_name"].(string); ok {
				conn[CloudSQLSecretConnectionName] = []byte(a)
			}
			if a, ok := attr["private_ip_address"].(string); ok {
				conn[PrivateIPKey] = []byte(a)
			}
			if a, ok := attr["public_ip_address"].(string); ok {
				conn[PublicIPKey] = []byte(a)
			}
			if a, ok := attr["root_password"].(string); ok {
				conn[xpv2.CredentialsSecretPasswordKey] = []byte(a)
			}
			// map
			if certSlice, ok := attr["server_ca_cert"].([]interface{}); ok && len(certSlice) > 0 {
				if certattrs, ok := certSlice[0].(map[string]interface{}); ok {
					if a, ok := certattrs["cert"].(string); ok {
						conn[CloudSQLSecretServerCACertificateCertKey] = []byte(a)
					}
					if a, ok := certattrs["common_name"].(string); ok {
						conn[CloudSQLSecretServerCACertificateCommonNameKey] = []byte(a)
					}
					if a, ok := certattrs["create_time"].(string); ok {
						conn[CloudSQLSecretServerCACertificateCreateTimeKey] = []byte(a)
					}
					if a, ok := certattrs["expiration_time"].(string); ok {
						conn[CloudSQLSecretServerCACertificateExpirationTimeKey] = []byte(a)
					}
					if a, ok := certattrs["sha1_fingerprint"].(string); ok {
						conn[CloudSQLSecretServerCACertificateSha1FingerprintKey] = []byte(a)
					}
				}
			}
			return conn, nil
		}
		delete(r.TerraformResource.Schema, "root_password_wo")
		delete(r.TerraformResource.Schema, "root_password_wo_version")
	})
	p.AddResourceConfigurator("google_sql_database", func(r *config.Resource) {
		r.References["instance"] = config.Reference{
			TerraformName: "google_sql_database_instance",
		}
	})
	p.AddResourceConfigurator("google_sql_source_representation_instance", func(r *config.Resource) {
		r.References["instance"] = config.Reference{
			TerraformName: "google_sql_database_instance",
		}
	})
	p.AddResourceConfigurator("google_sql_user", func(r *config.Resource) {
		r.ExternalName = config.NameAsIdentifier
		r.ExternalName.GetExternalNameFn = func(tfstate map[string]interface{}) (string, error) {
			id, ok := tfstate["id"].(string)
			if !ok {
				return "", errors.New("cannot get the id field as string in tfstate")
			}
			host, _ := tfstate["host"].(string)
			instance, _ := tfstate["instance"].(string)
			return userNameFromID(id, host, instance)
		}
		r.ExternalName.GetIDFn = func(_ context.Context, externalName string, parameters map[string]interface{}, providerConfig map[string]interface{}) (string, error) {
			instance, err := common.GetField(parameters, "instance")
			if err != nil {
				return "", err
			}
			host, err := common.GetField(parameters, "host")
			if err != nil {
				host = ""
			}

			return fmt.Sprintf("%s/%s/%s", externalName, host, instance), nil
		}

		r.References["instance"] = config.Reference{
			TerraformName: "google_sql_database_instance",
		}

		// The 'type' field is write-only and not returned by the GCP API.
		// We need to ignore it during late initialization to prevent it from
		// being reset to empty (which would create a BUILT_IN user instead of IAM user).
		r.LateInitializer = config.LateInitializer{
			IgnoredFields: []string{"type"},
		}

		r.Sensitive.AdditionalConnectionDetailsFn = func(attr map[string]any) (map[string][]byte, error) {
			conn := map[string][]byte{}
			if a, ok := attr["password"].(string); ok {
				conn["password"] = []byte(a)
			}
			return conn, nil
		}
		// password_wo stays in the runtime schema: upstream Create and
		// Update call .AsString() on GetRawConfigAt("password_wo") when
		// password is unset, which panics if the path is missing.
		// Marking it sensitive before moving it to status drops it from
		// the CRD.
		r.TerraformResource.Schema["password_wo"].Sensitive = true
		r.TerraformResource.Schema["password_wo"].RequiredWith = nil
		r.TerraformResource.Schema["password_wo_version"].RequiredWith = nil
		config.MoveToStatus(r.TerraformResource, "password_wo", "password_wo_version")
	})
	p.AddResourceConfigurator("google_sql_ssl_cert", func(r *config.Resource) {
		r.References["instance"] = config.Reference{
			TerraformName: "google_sql_database_instance",
		}
	})
}

// userNameFromID returns the user name from a google_sql_user Terraform ID of
// the form <name>/<host>/<instance>. Both the name (e.g. Cloud SQL IAM
// workload principals such as "ns/<namespace>/sa/<service account>") and the
// host (e.g. "10.0.0.0/24") can contain "/", so the ID cannot be split by
// position. The "/<host>/<instance>" suffix is trimmed using the host and
// instance from the same state instead. When they do not form the suffix,
// the first segment is returned, as before, so existing external names stay
// stable.
func userNameFromID(id, host, instance string) (string, error) {
	if instance != "" {
		if name, ok := strings.CutSuffix(id, "/"+host+"/"+instance); ok && name != "" {
			return name, nil
		}
	}
	words := strings.Split(id, "/")
	if words[0] == "" {
		return "", fmt.Errorf("unexpected google_sql_user id %q, expected <name>/<host>/<instance>", id)
	}
	return words[0], nil
}
