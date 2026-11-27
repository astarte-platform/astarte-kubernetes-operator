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
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apiv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/api/v2alpha1"
	ingressv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/ingress/v2alpha1"
)

const (
	testIngressAPIHost  = "api.astarte.example.com"
	testIngressAstarte  = "test-astarte"
	testHAProxyFDOPath  = "/fdo"
	testNginxFDORawPath = "/()(fdo(?:/|$).*)"
)

func TestHAProxyAPIIngressRulesFDORoute(t *testing.T) {
	parent := &apiv2alpha1.Astarte{
		Spec: apiv2alpha1.AstarteSpec{
			Version: "1.4.0",
			API: apiv2alpha1.AstarteAPISpec{
				Host: testIngressAPIHost,
			},
			FDO: &apiv2alpha1.AstarteFDOSpec{Enable: true},
		},
	}
	cr := &ingressv2alpha1.AstarteDefaultIngress{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				ingressv2alpha1.AnnotationIngressControllerSelector: ingressv2alpha1.HAProxySelectorValue,
			},
		},
		Spec: ingressv2alpha1.AstarteDefaultIngressSpec{
			Astarte: testIngressAstarte,
		},
	}

	rules := getHAProxyAPIIngressRules(cr, parent)
	if len(rules) == 0 {
		t.Fatalf("Expected ingress rules, got none")
	}

	foundFDO := false
	for _, rule := range rules {
		if rule.HTTP == nil {
			continue
		}
		for _, path := range rule.HTTP.Paths {
			if path.Path == testHAProxyFDOPath {
				foundFDO = true
				break
			}
		}
	}

	if !foundFDO {
		t.Errorf("Expected /fdo ingress route in HAProxy rules when FDO is enabled, but none was found")
	}

	// Verify FDO disabled on < 1.4.0 removes the /fdo route
	parent.Spec.Version = "1.3.0"
	parent.Spec.FDO = &apiv2alpha1.AstarteFDOSpec{Enable: false}
	rulesDisabled := getHAProxyAPIIngressRules(cr, parent)
	for _, rule := range rulesDisabled {
		if rule.HTTP == nil {
			continue
		}
		for _, path := range rule.HTTP.Paths {
			if path.Path == testHAProxyFDOPath {
				t.Errorf("Did not expect /fdo ingress route in HAProxy rules when FDO is disabled on 1.3.0")
			}
		}
	}
}

func TestNginxAPIIngressRulesFDORoute(t *testing.T) {
	parent := &apiv2alpha1.Astarte{
		Spec: apiv2alpha1.AstarteSpec{
			Version: "1.4.0",
			API: apiv2alpha1.AstarteAPISpec{
				Host: testIngressAPIHost,
			},
			FDO: &apiv2alpha1.AstarteFDOSpec{Enable: true},
		},
	}
	cr := &ingressv2alpha1.AstarteDefaultIngress{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				ingressv2alpha1.AnnotationIngressControllerSelector: ingressv2alpha1.NGINXSelectorValue,
			},
		},
		Spec: ingressv2alpha1.AstarteDefaultIngressSpec{
			Astarte: testIngressAstarte,
		},
	}

	rules := getNgnixAPIIngressRules(cr, parent)
	if len(rules) == 0 {
		t.Fatalf("Expected ingress rules, got none")
	}

	foundFDO := false
	for _, rule := range rules {
		if rule.HTTP == nil {
			continue
		}
		for _, path := range rule.HTTP.Paths {
			if path.Path == testNginxFDORawPath {
				foundFDO = true
				break
			}
		}
	}

	if !foundFDO {
		t.Errorf("Expected /()(fdo(?:/|$).*) ingress route in Nginx rules when FDO is enabled, but none was found")
	}
}
