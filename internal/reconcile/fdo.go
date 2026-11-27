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
	"github.com/astarte-platform/astarte-kubernetes-operator/internal/misc"
)

func appendAstarteRendezvousServerEnvVars(ret []v1.EnvVar, cr *apiv2alpha1.Astarte) []v1.EnvVar {
	if cr.Spec.FDO == nil || cr.Spec.FDO.RendezvousServer == nil {
		return ret
	}

	scheme := "https"
	port := 443
	if !pointy.BoolValue(cr.Spec.API.SSL, true) {
		scheme = "http"
		port = 80
	}

	host := cr.Spec.FDO.RendezvousServer.Connection.Host
	rsPort := pointy.Int32Value(cr.Spec.FDO.RendezvousServer.Connection.Port, 8041)

	ret = append(ret,
		v1.EnvVar{
			Name:  "PAIRING_FDO_RENDEZVOUS_HOST",
			Value: host,
		},
		v1.EnvVar{
			Name:  "PAIRING_FDO_RENDEZVOUS_PORT",
			Value: strconv.Itoa(int(rsPort)),
		},
		v1.EnvVar{
			Name:  "ASTARTE_BASE_URL_HOST",
			Value: cr.Spec.API.Host,
		},
		v1.EnvVar{
			Name:  "ASTARTE_BASE_URL_PORT",
			Value: strconv.Itoa(port),
		},
		v1.EnvVar{
			Name:  "ASTARTE_BASE_URL_PROTOCOL",
			Value: scheme,
		},
	)

	// Rendezvous SSL configuration
	if cr.Spec.FDO.RendezvousServer.Connection.SSLConfiguration.Enable {
		ret = append(ret, v1.EnvVar{
			Name:  "PAIRING_FDO_RENDEZVOUS_SSL_ENABLED",
			Value: strconv.FormatBool(true),
		})

		// CA configuration
		if cr.Spec.FDO.RendezvousServer.Connection.SSLConfiguration.CustomCASecret.Name != "" {
			// getAstarteCommonVolumes will mount the volume for us, if we're here. So trust the rest of our code.
			ret = append(ret, v1.EnvVar{
				Name:  "PAIRING_FDO_RENDEZVOUS_SSL_CA_FILE",
				Value: "/rendezvous-ssl/ca.crt",
			})
		}

		// SNI configuration
		switch {
		case cr.Spec.FDO.RendezvousServer.Connection.SSLConfiguration.CustomSNI != "":
			ret = append(ret, v1.EnvVar{
				Name:  "PAIRING_FDO_RENDEZVOUS_SSL_CUSTOM_SNI",
				Value: cr.Spec.FDO.RendezvousServer.Connection.SSLConfiguration.CustomSNI,
			})
		case !pointy.BoolValue(cr.Spec.FDO.RendezvousServer.Connection.SSLConfiguration.SNI, true):
			ret = append(ret, v1.EnvVar{
				Name:  "PAIRING_FDO_RENDEZVOUS_SSL_DISABLE_SNI",
				Value: strconv.FormatBool(true),
			})
		}
	}

	return ret
}

// appendAstarteFDOEnvVars returns the environment variables needed to enable FDO support in Pairing
func appendAstarteFDOEnvVars(ret []v1.EnvVar, cr *apiv2alpha1.Astarte) []v1.EnvVar {
	fdoEnabled := misc.IsFDOEnabled(cr)

	// In Astarte >= 1.4, FDO is mandatory and cannot be disabled.
	// The webhook prevents reaching this state, but CRs created before the webhook was
	// active may still have FDO disabled on a version that requires it. Here we force it.
	if cr.Spec.FDO != nil && !cr.Spec.FDO.Enable && fdoEnabled {
		log.Info("FDO is disabled but Astarte version >= 1.4 requires it. Forcing FDO enable.",
			"version", cr.Spec.Version)
	}

	ret = append(ret, v1.EnvVar{Name: "PAIRING_ENABLE_FDO", Value: strconv.FormatBool(fdoEnabled)})

	if fdoEnabled {
		ret = appendAstarteRendezvousServerEnvVars(ret, cr)
	}

	return ret
}
