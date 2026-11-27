/*
This file is part of Astarte.

Copyright 2020-26 SECO Mind Srl.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package reconcile

import (
	"strconv"

	"go.openly.dev/pointy"
	v1 "k8s.io/api/core/v1"

	apiv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/api/v2alpha1"
	"github.com/astarte-platform/astarte-kubernetes-operator/internal/version"
)

// appendAstarteVaultEnvVarsForComponent injects Vault environment variables only for
// components and Astarte versions that use Vault:
// - Pairing: Astarte >= 1.4.0
// - DataUpdaterPlant, Housekeeping, AppEngineAPI: Astarte >= 1.5.0
func appendAstarteVaultEnvVarsForComponent(ret []v1.EnvVar, cr *apiv2alpha1.Astarte, component apiv2alpha1.AstarteComponent) []v1.EnvVar {
	astarteVersionCheck, err := version.NewChecker(cr.Spec.Version)
	if err != nil {
		log.Info("skipping Vault env var injection: invalid Astarte version", "version", cr.Spec.Version, "error", err)
		return ret
	}

	switch component {
	case apiv2alpha1.Pairing:
		if astarteVersionCheck.Supports(version.Vault) {
			return appendAstarteVaultEnvVars(ret, cr)
		}
	case apiv2alpha1.DataUpdaterPlant, apiv2alpha1.Housekeeping, apiv2alpha1.AppEngineAPI:
		if version.CheckConstraintAgainstAstarteVersion(astarte15Constraint, cr.Spec.Version) == nil {
			return appendAstarteVaultEnvVars(ret, cr)
		}
	}

	return ret
}

// appendAstarteVaultEnvVars returns the environment variables needed to enable Vault support
func appendAstarteVaultEnvVars(ret []v1.EnvVar, cr *apiv2alpha1.Astarte) []v1.EnvVar {
	if cr.Spec.Vault == nil {
		return ret
	}

	host := cr.Spec.Vault.Connection.Host
	vPort := pointy.Int32Value(cr.Spec.Vault.Connection.Port, 8200)

	ret = append(ret,
		v1.EnvVar{
			Name:  "ASTARTE_VAULT_HOST",
			Value: host,
		},
		v1.EnvVar{
			Name:  "ASTARTE_VAULT_PORT",
			Value: strconv.Itoa(int(vPort)),
		},
	)

	// Vault authentication configuration
	if cr.Spec.Vault.Connection.ConnectionStringSecret != nil {
		ret = append(ret,
			v1.EnvVar{
				Name:  "ASTARTE_VAULT_AUTHENTICATION_MECHANISM",
				Value: "token",
			},
		)

		ret = append(ret,
			v1.EnvVar{
				Name: "ASTARTE_VAULT_TOKEN",
				ValueFrom: &v1.EnvVarSource{SecretKeyRef: &v1.SecretKeySelector{
					LocalObjectReference: v1.LocalObjectReference{Name: cr.Spec.Vault.Connection.ConnectionStringSecret.Name},
					Key:                  cr.Spec.Vault.Connection.ConnectionStringSecret.Key,
				}},
			},
		)
	}

	// Base vault namespace prefix
	if cr.Spec.Vault.BaseNamespace != "" {
		ret = append(ret, v1.EnvVar{
			Name:  "ASTARTE_VAULT_BASE_NAMESPACE",
			Value: cr.Spec.Vault.BaseNamespace,
		})
	}

	ret = append(ret, v1.EnvVar{
		Name:  "ASTARTE_VAULT_SSL_ENABLED",
		Value: strconv.FormatBool(cr.Spec.Vault.Connection.SSLConfiguration.Enable),
	})

	// Vault SSL configuration
	if cr.Spec.Vault.Connection.SSLConfiguration.Enable {
		// CA configuration
		if cr.Spec.Vault.Connection.SSLConfiguration.CustomCASecret.Name != "" {
			ret = append(ret, v1.EnvVar{
				Name:  "ASTARTE_VAULT_SSL_CA_FILE",
				Value: "/vault-ssl/ca.crt",
			})
		}

		// SNI configuration
		switch {
		case cr.Spec.Vault.Connection.SSLConfiguration.CustomSNI != "":
			ret = append(ret, v1.EnvVar{
				Name:  "ASTARTE_VAULT_SSL_CUSTOM_SNI",
				Value: cr.Spec.Vault.Connection.SSLConfiguration.CustomSNI,
			})
		case !pointy.BoolValue(cr.Spec.Vault.Connection.SSLConfiguration.SNI, true):
			ret = append(ret, v1.EnvVar{
				Name:  "ASTARTE_VAULT_SSL_DISABLE_SNI",
				Value: "true",
			})
		}
	}

	return ret
}
