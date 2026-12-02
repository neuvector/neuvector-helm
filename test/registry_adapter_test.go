package test

import (
	"maps"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func TestRegistryAdapter(t *testing.T) {
	helmChartPath := "../charts/core"

	options := &helm.Options{
		SetValues: map[string]string{
			"leastPrivilege":      "true",
			"cve.adapter.enabled": "true",
			"autoGenerateCert":    "false",
		},
	}

	out := helm.RenderTemplate(t, options, helmChartPath, nvRel, []string{"templates/registry-adapter.yaml"})
	outs := splitYaml(out)

	if len(outs) != 2 {
		t.Errorf("Resource count is wrong. count=%v\n", len(outs))
	}
}

func TestRegistryAdapterDeployment(t *testing.T) {
	helmChartPath := "../charts/core"

	cases := []struct {
		name                   string
		values                 map[string]string
		expectedReplicas       int32
		expectedStrategyType   appsv1.DeploymentStrategyType
		expectedMaxSurge       string
		expectedMaxUnavailable string
		expectedEnvs           []corev1.EnvVar
	}{
		{
			name:                   "defaults",
			values:                 map[string]string{},
			expectedReplicas:       1,
			expectedStrategyType:   appsv1.RollingUpdateDeploymentStrategyType,
			expectedMaxSurge:       "1",
			expectedMaxUnavailable: "0",
		},
		{
			name: "custom replicas and rolling update",
			values: map[string]string{
				"cve.adapter.replicas":                              "3",
				"cve.adapter.strategy.rollingUpdate.maxSurge":       "2",
				"cve.adapter.strategy.rollingUpdate.maxUnavailable": "1",
			},
			expectedReplicas:       3,
			expectedStrategyType:   appsv1.RollingUpdateDeploymentStrategyType,
			expectedMaxSurge:       "2",
			expectedMaxUnavailable: "1",
		},
		{
			name: "zero replicas",
			values: map[string]string{
				"cve.adapter.replicas": "0",
			},
			expectedReplicas:       0,
			expectedStrategyType:   appsv1.RollingUpdateDeploymentStrategyType,
			expectedMaxSurge:       "1",
			expectedMaxUnavailable: "0",
		},
		{
			name: "custom env",
			values: map[string]string{
				"cve.adapter.env[0].name":  "TEST_ENV_1",
				"cve.adapter.env[0].value": "custom_val_1",
				"cve.adapter.env[1].name":  "TEST_ENV_2",
				"cve.adapter.env[1].value": "custom_val_2",
			},
			expectedReplicas:       1,
			expectedStrategyType:   appsv1.RollingUpdateDeploymentStrategyType,
			expectedMaxSurge:       "1",
			expectedMaxUnavailable: "0",
			expectedEnvs: []corev1.EnvVar{
				{
					Name:  "TEST_ENV_1",
					Value: "custom_val_1",
				},
				{
					Name:  "TEST_ENV_2",
					Value: "custom_val_2",
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			values := map[string]string{
				"cve.adapter.enabled": "true",
				"autoGenerateCert":    "false",
			}
			maps.Copy(values, c.values)
			options := &helm.Options{SetValues: values}

			out := helm.RenderTemplate(t, options, helmChartPath, nvRel, []string{"templates/registry-adapter.yaml"})
			outs := splitYaml(out)
			require.Len(t, outs, 2)

			var deploy appsv1.Deployment
			for _, o := range outs {
				var obj appsv1.Deployment
				helm.UnmarshalK8SYaml(t, o, &obj)
				if obj.Kind == "Deployment" {
					deploy = obj
				}
			}
			require.Equal(t, "Deployment", deploy.Kind)

			require.NotNil(t, deploy.Spec.Replicas)
			assert.Equal(t, c.expectedReplicas, *deploy.Spec.Replicas)
			assert.Equal(t, c.expectedStrategyType, deploy.Spec.Strategy.Type)
			require.NotNil(t, deploy.Spec.Strategy.RollingUpdate)
			require.NotNil(t, deploy.Spec.Strategy.RollingUpdate.MaxSurge)
			require.NotNil(t, deploy.Spec.Strategy.RollingUpdate.MaxUnavailable)
			assert.Equal(t, c.expectedMaxSurge, deploy.Spec.Strategy.RollingUpdate.MaxSurge.String())
			assert.Equal(t, c.expectedMaxUnavailable, deploy.Spec.Strategy.RollingUpdate.MaxUnavailable.String())

			if len(c.expectedEnvs) > 0 {
				require.NotEmpty(t, deploy.Spec.Template.Spec.Containers)
				for _, expected := range c.expectedEnvs {
					assert.Contains(t, deploy.Spec.Template.Spec.Containers[0].Env, expected)
				}
			}
		})
	}
}

func TestRegistryAdapterIngress(t *testing.T) {
	helmChartPath := "../charts/core"

	options := &helm.Options{
		SetValues: map[string]string{
			"leastPrivilege":              "true",
			"cve.adapter.enabled":         "true",
			"cve.adapter.ingress.enabled": "true",
			"openshift":                   "true",
			"autoGenerateCert":            "false",
		},
	}

	// Test ingress
	out := helm.RenderTemplate(t, options, helmChartPath, nvRel, []string{"templates/registry-adapter-ingress.yaml"})
	outs := splitYaml(out)

	if len(outs) != 2 {
		t.Errorf("Resource count is wrong. count=%v\n", len(outs))
	}
}
