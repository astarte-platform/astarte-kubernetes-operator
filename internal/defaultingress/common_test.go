package defaultingress

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apiv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/api/v2alpha1"
	ingressv2alpha1 "github.com/astarte-platform/astarte-kubernetes-operator/api/ingress/v2alpha1"
)

func TestGetHAProxyPathRewrite(t *testing.T) {
	expected := "/appengine/(.*) /\\1\n" +
		"/flow/(.*) /\\1\n" +
		"/pairing/(.*) /\\1\n" +
		"/realmmanagement/(.*) /\\1\n" +
		"/housekeeping/(.*) /\\1"
	if got := getHAProxyPathRewrite(); got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func TestGetCommonIngressAnnotationsHAProxy(t *testing.T) {
	adi := &ingressv2alpha1.AstarteDefaultIngress{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				ingressv2alpha1.AnnotationIngressControllerSelector: ingressv2alpha1.HAProxySelectorValue,
			},
		},
	}
	parent := &apiv2alpha1.Astarte{}
	parent.Spec.API.Host = "api.example.com"

	annotations := getCommonIngressAnnotations(adi, parent)

	if _, ok := annotations["haproxy.org/backend-config-snippet"]; ok {
		t.Error("backend-config-snippet annotation must not be set: it is silently ignored by HAProxy Ingress Controller >= 3.3")
	}
	got, ok := annotations["haproxy.org/path-rewrite"]
	if !ok {
		t.Fatal("path-rewrite annotation not set")
	}
	expected := "/appengine/(.*) /\\1\n" +
		"/flow/(.*) /\\1\n" +
		"/pairing/(.*) /\\1\n" +
		"/realmmanagement/(.*) /\\1\n" +
		"/housekeeping/(.*) /\\1"
	if got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}
