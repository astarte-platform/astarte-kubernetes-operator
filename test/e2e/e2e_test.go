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

package e2e

import (
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck
	. "github.com/onsi/gomega"    //nolint:staticcheck
)

func ensureAstarteExternalSecrets() {
	secretExists := func(name string) bool {
		cmd := exec.Command("kubectl", "get", "secret", name, "-n", astarteNamespace)
		_, err := Run(cmd)
		return err == nil
	}

	if !secretExists("rabbitmq-connection-secret") {
		EventuallyWithOffset(1,
			CreateRabbitMQConnectionSecret,
			DefaultTimeout,
			DefaultRetryInterval,
		).Should(Succeed())
	}

	if !secretExists("scylladb-connection-secret") {
		EventuallyWithOffset(1,
			CreateScyllaConnectionSecret,
			DefaultTimeout,
			DefaultRetryInterval,
		).Should(Succeed())
	}

	if !secretExists("vault-connection-string") {
		secretData := map[string]string{"connection-string": "root"}
		Expect(CreateSecret("vault-connection-string", astarteNamespace, secretData)).To(Succeed())
	}
}

var _ = Describe("Astarte Operator", Ordered, func() {
	Context("CR lifecycle", func() {
		targetTestVersions := []struct {
			version      string
			manifestPath string
		}{
			{version: "1.4", manifestPath: "test/manifests/api_v2alpha1_astarte_1.4.yaml"},
			{version: "1.5", manifestPath: "test/manifests/api_v2alpha1_astarte_1.5.yaml"},
		}

		for _, target := range targetTestVersions {
			version := target.version
			manifestPath := target.manifestPath

			It("should create, verify health, and clean up an Astarte v"+version+" instance", func() {
				projectDir, _ := GetProjectDir()
				manifest := filepath.Join(projectDir, manifestPath)

				By("ensuring external dependency secrets exist")
				ensureAstarteExternalSecrets()

				By("creating an instance of Astarte (CR)")
				EventuallyWithOffset(1,
					InstallAstarte,
					DefaultTimeout,
					DefaultRetryInterval,
				).WithArguments(manifest).Should(Succeed())

				By("ensuring that the Astarte v" + version + " health becomes green")
				EventuallyWithOffset(1,
					EnsureAstarteWithInfoDump,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("deleting an instance of Astarte (CR)")
				Expect(UninstallAstarte(manifest)).To(Succeed())

				By("ensuring that every deployment of Astarte is removed")
				EventuallyWithOffset(1,
					EnsureAstarteDeployementsAreRemoved,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("ensuring that every statefulset of Astarte is removed")
				EventuallyWithOffset(1,
					EnsureAstarteStatefulsetsAreRemoved,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("ensuring that every configmap of Astarte is removed")
				EventuallyWithOffset(1,
					EnsureAstarteConfigmapsAreRemoved,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("deleting the RabbitMq connection secret")
				EventuallyWithOffset(1,
					DeleteRabbitMQConnectionSecret,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("deleting the Scylla connection secret")
				EventuallyWithOffset(1,
					DeleteScyllaConnectionSecret,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("deleting the Vault connection secret")
				EventuallyWithOffset(1,
					DeleteVaultConnectionSecret,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("ensuring that every secret of Astarte is removed")
				EventuallyWithOffset(1,
					EnsureAstarteSecretsAreRemoved,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())

				By("ensuring that every pvc of Astarte is removed")
				EventuallyWithOffset(1,
					EnsureAstartePvcAreRemoved,
					DefaultTimeout,
					DefaultRetryInterval,
				).Should(Succeed())
			})
		}
	})
})
