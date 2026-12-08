package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	corev1 "k8s.io/api/core/v1"
)

type podWorkload struct {
	Kind string `json:"kind"`
	Spec struct {
		Template corev1.PodTemplateSpec `json:"template"`
	} `json:"spec"`
}

// internalCertSecretNames renders a template and returns the secretName of every
// "internal-cert" volume found in Deployments/DaemonSets.
func internalCertSecretNames(t *testing.T, values map[string]string, template string) []string {
	helmChartPath := "../charts/core"
	options := &helm.Options{SetValues: values}
	out := helm.RenderTemplate(t, options, helmChartPath, nvRel, []string{template})

	var names []string
	for _, doc := range splitYaml(out) {
		var w podWorkload
		helm.UnmarshalK8SYaml(t, doc, &w)
		if w.Kind != "Deployment" && w.Kind != "DaemonSet" {
			continue
		}
		for _, v := range w.Spec.Template.Spec.Volumes {
			if v.Name == "internal-cert" && v.Secret != nil {
				names = append(names, v.Secret.SecretName)
			}
		}
	}
	return names
}

var internalCertTemplates = map[string]string{
	"templates/controller-deployment.yaml": "controller.internal.certificate.secret",
	"templates/enforcer-daemonset.yaml":    "enforcer.internal.certificate.secret",
	"templates/scanner-deployment.yaml":    "cve.scanner.internal.certificate.secret",
	"templates/registry-adapter.yaml":      "cve.adapter.internal.certificate.secret",
}

func TestCertManagerInternalSecretName(t *testing.T) {
	for template, secretKey := range internalCertTemplates {
		cases := []struct {
			name     string
			values   map[string]string
			expected []string
		}{
			{
				name:     "certmanager enabled uses the cert-manager secret",
				values:   map[string]string{"internal.certmanager.enabled": "true"},
				expected: []string{"neuvector-internal"},
			},
			{
				name: "certmanager enabled honours a custom certmanager secretname",
				values: map[string]string{
					"internal.certmanager.enabled":    "true",
					"internal.certmanager.secretname": "my-internal",
				},
				expected: []string{"my-internal"},
			},
			{
				name: "explicit component secret takes precedence",
				values: map[string]string{
					"internal.certmanager.enabled": "true",
					secretKey:                      "component-secret",
				},
				expected: []string{"component-secret"},
			},
			{
				name:     "explicit component secret without certmanager",
				values:   map[string]string{secretKey: "component-secret"},
				expected: []string{"component-secret"},
			},
			{
				name:     "no internal-cert secret volume by default",
				values:   map[string]string{},
				expected: nil,
			},
		}

		for _, tc := range cases {
			t.Run(template+"/"+tc.name, func(t *testing.T) {
				values := map[string]string{"autoGenerateCert": "false", "cve.adapter.enabled": "true"}
				for k, v := range tc.values {
					values[k] = v
				}
				got := internalCertSecretNames(t, values, template)
				if len(got) != len(tc.expected) {
					t.Fatalf("internal-cert secret volumes: got %v, want %v", got, tc.expected)
				}
				for i := range got {
					if got[i] != tc.expected[i] {
						t.Errorf("secretName: got %q, want %q", got[i], tc.expected[i])
					}
				}
			})
		}
	}
}
