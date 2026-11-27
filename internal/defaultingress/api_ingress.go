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

package defaultingress

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-logr/logr"
	"go.openly.dev/pointy"
	v1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	apiv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/api/v2alpha1"
	ingressv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/ingress/v2alpha1"
	"github.com/astarte-platform/astarte-kubernetes-operator/internal/misc"
)

func EnsureAPIIngress(cr *ingressv2alpha1.AstarteDefaultIngress, parent *apiv2alpha1.Astarte, c client.Client, scheme *runtime.Scheme, log logr.Logger) error {
	ingressName := getAPIIngressName(cr)
	if !pointy.BoolValue(cr.Spec.API.Deploy, true) {
		// We're not deploying the Ingress, so we're stopping here.
		// However, maybe we have an Ingress to clean up?
		ingress := &networkingv1.Ingress{}
		if err := c.Get(context.TODO(), types.NamespacedName{Name: ingressName, Namespace: cr.Namespace}, ingress); err == nil {
			// Delete the ingress
			if err := c.Delete(context.TODO(), ingress); err != nil {
				return err
			}
		}
		return nil
	}

	// Log a deprecation warning if NGINX is in use
	if !cr.HAProxyIngressControllerSelected() {
		log.Info("NGINX Ingress Controller support is deprecated and will be removed in future releases. Please migrate to HAProxy Ingress Controller.")
	}

	// Ensure the configMap is properly configured
	configMapName := getConfigMapName(cr)

	configMap := &v1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: configMapName, Namespace: cr.Namespace}}
	result, err := controllerutil.CreateOrUpdate(context.TODO(), c, configMap, func() error {
		if e := controllerutil.SetControllerReference(cr, configMap, scheme); e != nil {
			return e
		}
		configMap.Data = map[string]string{
			"use-forwarded-headers": "true",
		}

		if pointy.BoolValue(parent.Spec.API.SSL, true) || pointy.BoolValue(cr.Spec.Dashboard.SSL, true) {
			configMap.Data["hsts"] = strconv.FormatBool(true)
			configMap.Data["hsts-preload"] = strconv.FormatBool(true)
			configMap.Data["hsts-include-subdomains"] = strconv.FormatBool(true)
			configMap.Data["hsts-max-age"] = "180"
		}
		return nil
	})
	if err != nil {
		return err
	}
	misc.LogCreateOrUpdateOperationResult(log, result, cr, configMap)

	// Start with the Ingress Annotations
	annotations := getCommonIngressAnnotations(cr, parent)

	// Then build the Ingress Spec
	ingressSpec := getAPIIngressSpec(cr, parent)

	// Reconcile the Ingress
	ingress := &networkingv1.Ingress{ObjectMeta: metav1.ObjectMeta{Name: ingressName, Namespace: cr.Namespace}}
	result, err = controllerutil.CreateOrUpdate(context.TODO(), c, ingress, func() error {
		if e := controllerutil.SetControllerReference(cr, ingress, scheme); e != nil {
			return e
		}

		ingress.SetAnnotations(annotations)
		ingress.Spec = ingressSpec

		return nil
	})
	if err == nil {
		misc.LogCreateOrUpdateOperationResult(log, result, cr, ingress)
	}

	return err
}

func getAPIIngressName(cr *ingressv2alpha1.AstarteDefaultIngress) string {
	return cr.Name + "-api-ingress"
}

func getConfigMapName(cr *ingressv2alpha1.AstarteDefaultIngress) string {
	return cr.Name + "-api-ingress-config"
}

func getAPIIngressSpec(cr *ingressv2alpha1.AstarteDefaultIngress, parent *apiv2alpha1.Astarte) networkingv1.IngressSpec {
	var rules []networkingv1.IngressRule

	// Get Ingress Rules depending on the Ingress Controller selected
	rules = getNgnixAPIIngressRules(cr, parent)
	if cr.HAProxyIngressControllerSelected() {
		rules = getHAProxyAPIIngressRules(cr, parent)
	}

	ingressSpec := networkingv1.IngressSpec{
		// define which ingress controller will implement the ingress
		IngressClassName: pointy.String(cr.GetIngressClassName()),
		TLS:              getIngressTLS(cr, parent, true),
		Rules:            rules,
	}

	return ingressSpec
}

func getHAProxyAPIIngressRules(cr *ingressv2alpha1.AstarteDefaultIngress, parent *apiv2alpha1.Astarte) (ingressRules []networkingv1.IngressRule) {
	pathTypePrefix := networkingv1.PathTypePrefix

	// Create rules for all Astarte components
	astarteComponents := []apiv2alpha1.AstarteComponent{apiv2alpha1.AppEngineAPI, apiv2alpha1.FlowComponent, apiv2alpha1.Pairing, apiv2alpha1.RealmManagement}

	// are we supposed to expose housekeeping?
	if pointy.BoolValue(cr.Spec.API.ExposeHousekeeping, true) {
		astarteComponents = append(astarteComponents, apiv2alpha1.Housekeeping)
	}

	// Generate API Paths
	var apiPaths []networkingv1.HTTPIngressPath
	for _, component := range astarteComponents {
		if misc.IsAstarteComponentDeployed(parent, component) {
			apiPaths = append(apiPaths, networkingv1.HTTPIngressPath{
				Path:     fmt.Sprintf("/%s", component.ServiceRelativePath()),
				PathType: &pathTypePrefix,
				Backend: networkingv1.IngressBackend{
					Service: &networkingv1.IngressServiceBackend{
						Name: cr.Spec.Astarte + "-" + component.ServiceName(),
						Port: networkingv1.ServiceBackendPort{Name: "http"},
					},
				},
			})
			if component == apiv2alpha1.Pairing && parent.Spec.Features.FDO != nil && parent.Spec.Features.FDO.Enable {
				apiPaths = append(apiPaths, networkingv1.HTTPIngressPath{
					Path:     "/fdo",
					PathType: &pathTypePrefix,
					Backend: networkingv1.IngressBackend{
						Service: &networkingv1.IngressServiceBackend{
							Name: cr.Spec.Astarte + "-" + component.ServiceName(),
							Port: networkingv1.ServiceBackendPort{Name: "http"},
						},
					},
				})
			}
		}
	}

	// Add /fdo path pointing to the pairing service
	if misc.IsAstarteComponentDeployed(parent, apiv2alpha1.Pairing) {
		pairing := apiv2alpha1.Pairing
		apiPaths = append(apiPaths, networkingv1.HTTPIngressPath{
			Path:     "/fdo",
			PathType: &pathTypePrefix,
			Backend: networkingv1.IngressBackend{
				Service: &networkingv1.IngressServiceBackend{
					Name: cr.Spec.Astarte + "-" + pairing.ServiceName(),
					Port: networkingv1.ServiceBackendPort{Name: "http"},
				},
			},
		})
	}

	// Add API host with all API paths
	ingressRules = append(ingressRules, networkingv1.IngressRule{
		Host: parent.Spec.API.Host,
		IngressRuleValue: networkingv1.IngressRuleValue{
			HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: apiPaths,
			},
		},
	})

	// if the dashboard is not deployed, we're done
	if !pointy.BoolValue(cr.Spec.Dashboard.Deploy, true) {
		return ingressRules
	}

	dashboardPaths := make([]networkingv1.HTTPIngressPath, 0, 1)
	dashboard := apiv2alpha1.Dashboard

	dashboardPaths = append(dashboardPaths, networkingv1.HTTPIngressPath{
		Path:     getDashboardServiceRelativePath(cr),
		PathType: &pathTypePrefix,
		Backend: networkingv1.IngressBackend{
			Service: &networkingv1.IngressServiceBackend{
				Name: cr.Spec.Astarte + "-" + dashboard.ServiceName(),
				Port: networkingv1.ServiceBackendPort{Name: "http"},
			},
		},
	})

	ingressRules = append(ingressRules, networkingv1.IngressRule{
		Host: getDashboardHost(cr, parent),
		IngressRuleValue: networkingv1.IngressRuleValue{
			HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: dashboardPaths,
			},
		},
	})

	return ingressRules
}

// To be deprecated in future releases
func getNgnixAPIIngressRules(cr *ingressv2alpha1.AstarteDefaultIngress, parent *apiv2alpha1.Astarte) (ingressRules []networkingv1.IngressRule) {
	pathTypePrefix := networkingv1.PathTypePrefix

	// Create rules for all Astarte components
	astarteComponents := []apiv2alpha1.AstarteComponent{apiv2alpha1.AppEngineAPI, apiv2alpha1.FlowComponent, apiv2alpha1.Pairing, apiv2alpha1.RealmManagement}

	// are we supposed to expose housekeeping?
	if pointy.BoolValue(cr.Spec.API.ExposeHousekeeping, true) {
		astarteComponents = append(astarteComponents, apiv2alpha1.Housekeeping)
	}

	for _, component := range astarteComponents {
		if misc.IsAstarteComponentDeployed(parent, component) {
			ingressRules = append(ingressRules, networkingv1.IngressRule{
				Host: parent.Spec.API.Host,
				IngressRuleValue: networkingv1.IngressRuleValue{
					HTTP: &networkingv1.HTTPIngressRuleValue{
						Paths: []networkingv1.HTTPIngressPath{
							{
								Path:     fmt.Sprintf("/%s(/|$)(.*)", component.ServiceRelativePath()),
								PathType: &pathTypePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: cr.Spec.Astarte + "-" + component.ServiceName(),
										Port: networkingv1.ServiceBackendPort{Name: "http"},
									},
								},
							},
						},
					},
				},
			})
			if component == apiv2alpha1.Pairing && parent.Spec.Features.FDO != nil && parent.Spec.Features.FDO.Enable {
				ingressRules = append(ingressRules, networkingv1.IngressRule{
					Host: parent.Spec.API.Host,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/fdo(/|$)(.*)",
									PathType: &pathTypePrefix,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: cr.Spec.Astarte + "-" + component.ServiceName(),
											Port: networkingv1.ServiceBackendPort{Name: "http"},
										},
									},
								},
							},
						},
					},
				})
			}
		}
	}

	if misc.IsAstarteComponentDeployed(parent, apiv2alpha1.Pairing) {
		pairing := apiv2alpha1.Pairing
		ingressRules = append(ingressRules, networkingv1.IngressRule{
			Host: parent.Spec.API.Host,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{
						{
							Path:     "/fdo(/|$)(.*)",
							PathType: &pathTypePrefix,
							Backend: networkingv1.IngressBackend{
								Service: &networkingv1.IngressServiceBackend{
									Name: cr.Spec.Astarte + "-" + pairing.ServiceName(),
									Port: networkingv1.ServiceBackendPort{Name: "http"},
								},
							},
						},
					},
				},
			},
		})
	}

	// and handle the Dashboard, if needed
	if pointy.BoolValue(cr.Spec.Dashboard.Deploy, true) {
		theDashboard := apiv2alpha1.Dashboard
		if misc.IsAstarteComponentDeployed(parent, apiv2alpha1.Dashboard) {
			ingressRules = append(ingressRules, networkingv1.IngressRule{
				Host: getDashboardHost(cr, parent),
				IngressRuleValue: networkingv1.IngressRuleValue{
					HTTP: &networkingv1.HTTPIngressRuleValue{
						Paths: []networkingv1.HTTPIngressPath{
							{
								Path:     getDashboardServiceRelativePath(cr),
								PathType: &pathTypePrefix,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: cr.Spec.Astarte + "-" + theDashboard.ServiceName(),
										Port: networkingv1.ServiceBackendPort{Name: "http"},
									},
								},
							},
						},
					},
				},
			})
		}
	}

	return ingressRules
}

func getDashboardHost(cr *ingressv2alpha1.AstarteDefaultIngress, parent *apiv2alpha1.Astarte) string {
	// Is the Dashboard deployed without a host?
	if cr.Spec.Dashboard.Host == "" {
		return parent.Spec.API.Host
	}
	return cr.Spec.Dashboard.Host
}

func getDashboardServiceRelativePath(cr *ingressv2alpha1.AstarteDefaultIngress) string {
	// Is the Dashboard deployed without a host?
	theDashboard := apiv2alpha1.Dashboard

	// NGINX needs special handling for path rewriting
	if !cr.HAProxyIngressControllerSelected() {
		if cr.Spec.Dashboard.Host == "" {
			return fmt.Sprintf("/%s(/|$)(.*)", theDashboard.ServiceRelativePath())
		}
		return "/()(.*)"
	}

	// HAProxy does not need special path rewriting
	if cr.Spec.Dashboard.Host == "" {
		return fmt.Sprintf("/%s", theDashboard.ServiceRelativePath())
	}
	return "/"

}
