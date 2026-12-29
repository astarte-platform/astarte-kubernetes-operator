# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## [27.1.0-rc.0] - 2026-12-15

### Added
- Add support for Astarte 1.5.0-rc.0

## [26.7.0-rc.6] - 2026-10-06

### Added
- Add `/fdo` routing rule to ADI to redirect requests to the pairing service, mirroring the existing `/pairing` path behavior.

## [26.7.0-rc.5] - 2026-09-29

### Fixed
- When scaling DUP horizontally each deployment now references the correct SA

## [26.7.0-rc.4] - 2026-08-07

### Changed
- Improve Vault and RV server env var injection

## [26.7.0-rc.3] - 2026-08-04

### Added
- Add Artifact Hub repository metadata to the Helm chart.

## [26.7.0-rc.2] - 2026-07-31

### Fixed
- Fix bug that was not setting external CSFFL URL from the CR on VerneMQ

## [26.7.0-rc.1] - 2026-07-15

### Fixed
- Fix HTTP to HTTPS redirect on port 443 instead of 8443

### Changed
- Improve Vault configuration and related env vars

## [26.7.0-rc.0] - 2026-07-13

### Added
- Add `Operator Version`, `Astarte Version`, `Health`, `Base API URL` and `Broker URL` columns as print columns to the Astarte CRD.
- Add `API IP` and `Broker IP` columns as print columns to the ADI CRD.
- Add configurable metrics endpoint in the Helm chart. Metrics are disabled by default (`metrics.enable: false`). When enabled (`metrics.enable: true`), metrics are served on the configured port (`metrics.port`, default `8443`) over HTTPS by default (`metrics.secure: true`). Set `metrics.secure: false` to use HTTP instead.
- Add support for Astarte v1.4.0.
- Enforce FDO as mandatory starting from Astarte 1.4.0.
- Add support for Vault configuration in the Astarte CR. Vault configuration is now required for Astarte 1.4 and above and ignored for Astarte 1.3.
- Add upgrade documentation for the v26.5 to v26.7 upgrade path.

### Changed
- Bump Operator SDK version to v1.42.3.

## [26.5.1] - 2026-05-03

### Fixed
- Service `astarte-vernemq` now expose `mqtt-ssl` (8883) port

### Changed
- Astarte Operator Helm Chart version bumped to 26.5.2. Default image tag changed to "26.5.1".

## [26.5.0] - 2026-05-07
### Added
- When the `manualMaintenanceMode` field is set to `true` in the Astarte CR, the reconciliation of AstarteDefaultIngress resources is skipped.

### Changed
- Moved FDO configuration from the `spec.features` field to a dedicated `spec.fdo` field in the Astarte CR.
- FDO configuration now support a more granular configuration of the Rendezvous Server connection parameters under the `spec.fdo.rendezvousServer.connection` field.

## [26.5.0-alpha.0] - 2026-04-10
### Added
- Add v2alpha1 API version for the api.astarte-platform.org group.
- Add v2alpha1 API version for the flow.astarte-platform.org group.
- Support the NetworkTopologyStrategy replication strategy for Cassandra.
- Add kubernetes 1.30.x, 1.31.x, 1.32.x and 1.33.x to the test matrix of the Helm chart installation tests.
- Added env vars required by Astarte v1.3+.
- Unit and integration tests.
- Add AstarteCassandraConnectionSpec.EnableKeepalive field to the Astarte CRD.
- Support custom probes for all Astarte components. Default probes are still provided if none are specified.
- Add v2alpha1 API version for the ingress.astarte-platform.org group.
- Add annotation support for selecting the ingress controller in AstarteDefaultIngress.
- Add HAProxy Ingress Controller support.
- RealmManagement and Pairing have `get` and `list` permissions on
  endpoints, pods and services.
- Add experimental support for FIDO Device Onboard (FDO) in Astarte Pairing. The feature
  can be enabled and configured through the `features.fdo` field in the Astarte CR.
- Add `managementConnection` field to the Astarte CRD under the RabbitMQ spec to 
  allow granular configuration of RabbitMQ management API connection parameters.
- Add experimental support to hidden sidebar feature in the Astarte Dashboard.
- Add ADI annotations to customize Content Security Policy header.

### Changed
- Forward port changes from release-24.5
- Upgrade Operator SDK to v1.42.2.
- Add Kubernetes 1.33 to the supported list.
- Add E2E tests for Kubernetes 1.33 and remove tests for Kubernetes 1.29.
- Allow to override the global ImagePullPolicy for every Astarte component.
- Use a single deployment for components formerly split into API/backend (i.e.: remove
  Realm Management API, Housekeeping API and Pairing API).
- [Breaking] Support Astarte v1.3+. Support to previous Astarte versions is dropped.
- Moved CFSSL validation logic to the Astarte CRD validation webhook.
- Updated Helm chart installation tests to work with Astarte v1.3+.
- Refactor of env var injection logic for squashed services.

### Removed
- [Breaking] Remove v1alpha2 and v1alpha3 API version for the api.astarte-platform.org group.
- [Breaking] Remove management of RabbitMQ and Cassandra by the operator. Users are now
  expected to deploy and manage RabbitMQ and Cassandra independently of the operator.
- Removed unimplemented VerneMQ validation logic from the reconciliation cycle.
- [Breaking] Remove v1alpha1 API version for the ingress.astarte-platform.org group.
- [Breaking] Remove metrics ingress support from AstarteDefaultIngress. The `serveMetrics` and
  `serveMetricsToSubnet` fields are no longer available in the API spec.
- [Breaking] The support to ingress-nginx Ingress Controller is deprecated and will be removed
  in a future release. Users are encouraged to migrate to HAProxy Ingress Controller. The last supported
  version of ingress-nginx is 1.11.5 (Helm chart version 4.11.5).

### Fixed
- Fix the propagation of replicaCount, installCrds, and pullPolicy values
  in values.yaml during Helm chart installation.
- Fix E2E tests for Astarte v1.3+ and Astarte Operator v26.5+.
- Fix HPA race condition on initialization (#397).
  If the HPA reports 0 desired replicas, the operator will ignore the HPA and use
  the replica count from the Astarte custom resource instead.
- Fix index out of range bug in `astarte_webhook.go`.


## [24.5.2] - 2026-03-25

## [24.5.2-rc.0] - 2025-09-24
### Added
- AppEngine, DUP, VerneMQ have `get` and `list` permissions on
  endpoints, pods and services.
- Add `VERNEMQ_CLUSTERING_KUBERNETES_SERVICE_NAME`, `CLUSTERING_STRATEGY`,
  `DATA_UPDATER_PLANT_CLUSTERING_KUBERNETES_SELECTOR` and 
  `DATA_UPDATER_PLANT_CLUSTERING_KUBERNETES_LABELS` environment variables to
  AppEngine and DUP for Erlang clustering support.
- Add Astarte v1.2.1 to E2E tests matrix.

### Changed
- AppEngine, DUP, VerneMQ use the same Erlang cookie.
  This will not affect Astartes up to and including 1.2.0.

## [24.5.1] - 2025-01-10
### Fixed
- Properly inject cassandra user credentials in the VerneMQ statefulset.
- Ensure the status of Flows is properly computed.

## [24.5.0] - 2024-08-13

## [24.5.0-rc.1] - 2024-08-09

## [24.5.0-rc.0] - 2024-08-01
### Added
- Add a v1alpha3 API version for the api.astarte-platform.org group.
- Add the `astarteInstanceID` to the astarte spec.

### Changed
- Use the imperative form for fields in the spec, i.e.: `enabled` --> `enable` in Astarte v1alpha3.
- Do not remove CRDs when uninstalling the Operator's Helm chart.
- Add deprecation notice for RabbitMQ managed by Astarte Operator.

### Removed
- Remove support for AstarteVoyagerIngress resources.
- Remove v1alpha1 API version for the api.astarte-platform.org group.

## [23.5.2] - 2024-07-03
### Fixed
- Fix a regression due to which it was not possible to specify custom URLs for Astarte
  services in the Dashboard.

## [23.5.1] - 2024-01-16
### Changed
- Upgrade OperatorSDK to 1.32.0.

### Fixed
- It is now possible to explictly set a CA for Cassandra through a Kubernetes TLS Secret.

## [23.5] - 2023-10-04
### Changed
- Restart the broker when its SSLListener secret changes. See
  [#317](https://github.com/astarte-platform/astarte-kubernetes-operator/issues/317).
- Upgrade OperatorSDK to v1.27.0.
- Upgrade go to v1.19.
- Add Kubernetes 1.26 and 1.27 to the supported list. Remove tests for Kubernetes 1.22.
- Support VerneMQ connection to Cassandra/ScyllaDB when handling Astarte v1.2+.
- Spin up a dedicated metrics ingress when `ServeMetrics` is set to `true`. Metrics are available by
  querying the `/metrics/<service-name>` endpoint.

### Removed
- Remove support for Astarte <= 0.11.

## [22.11.01] - 2023-06-07
### Changed
- Ensure the usage of controller-gen v0.9.2 for autogenerated files.
- Update project dependencies to address security warnings.

## [22.11.00] - 2022-11-30

## [22.11.00-rc.0] - 2022-11-30
### Changed
- Removed support for Astarte 0.10
- Upgrade OperatorSDK to v1.17.0.
- Upgrade go to v1.17.
- Remove common types. Automate CRD conversion functions generation.
- Reconcile AstarteDefaultIngress when the Astarte CR changes.
- Upgrade OperatorSDK to v1.21.0.
- Add deprecation notice for v1alpha1 resources in the api.astarte-platform.org group: i.e. Astarte,
  AstarteFlow and AstarteVoyagerIngresses will be unavailable starting from Astarte Operator v1.2+.
- v1alpha2 is the storage version for resources in the api.astarte-platform.org group.
- Upgrade go to v1.18.
- Upgrade OperatorSDK to v1.23.0.
- Add Kubernetes 1.24 and 1.25 to the supported list. Remove tests for Kubernetes 1.20 and 1.21.

### Added
- Add API reference docs generation.
- Add status fields to AstarteDefaultIngress.
- Add the `autoscaling` feature gate to allow autoscaling Astarte resources using
  third-party tools such as, e.g. HPA.
- Add `autoscaler.horizontal` field to AstarteGenericClusteredResource to support HPA
  integration.
- Add `astartePodPriorities` field to `features`, allowing to use 3 PriorityClasses for Astarte
  pods. The priority value is customizable.
- Add documentation to the Operator's repository. See
  [#308](https://github.com/astarte-platform/astarte-kubernetes-operator/issues/308).

### Fixed
- Makefile: fix `make bundle` target. Generate a valid OLM bundle.

## [1.0.4] - 2022-10-26
### Changed
- From the next release, we will use the [CalVer](https://calver.org/) versioning scheme instead of
  [SemVer](https://semver.org). This is the last release following the SemVer scheme.
  See https://github.com/astarte-platform/astarte-kubernetes-operator/issues/306.

## [1.0.3] - 2022-07-04
### Added
- Add `podLabels` field to Astarte components specs to set custom labels for Astarte pods.
- Add `serviceAnnotations` field to ADI broker specs to set custom annotations
  for the exposed broker service.

### Changed
- Add Kubernetes 1.22 and 1.23 to the supported list. Remove tests for Kubernetes 1.19.
- Upgrade OperatorSDK to v1.9.0.
- Update CFSSL to 1.5.0-astarte.3.
- Update rabbitmq to 3.8.34.

### Fixed
- Force HTTPS for API and dashboard when SSL is enabled.

## [1.0.2] - 2022-04-01

## [1.0.1] - 2021-12-17
### Changed
- Implement DUP scalability correctly by distributing multiple deployments and managing queue
  allocation over different replicas.
- Make tests and CI work on Kubernetes 1.20+
- Add Kubernetes 1.19, 1.20 and 1.21 to the supported list. Deprecate anything < 1.18
- Upgrade OperatorSDK to v1.7.1.
- Use kustomize v3.8.7.
- Drop support for Kubernetes < v1.19.

### Added
- Add `SSLListener` field to handle SSL termination at VerneMQ level. Defaults to `false`. Enabling
  this feature requires the installation of certificates within a Kubernetes secret.
- Add `SSLListenerCertSecretName` field to reference the name of the secret containing the
  certificate that will be used for handling SSL termination at VerneMQ level. The referenced
  secret must be present in the same namespace in which Astarte resides. This field is parsed only
  if `SSLListener` is set to true.
- Add `manualMaintenanceMode`, which pauses reconciliation for an Astarte resource and enables manual
  intervention.
- Add AstarteDefaultIngress type.
- Add validating and mutating webhooks for AstarteDefaultIngress.

### Fixed
- Fix bug that prevented the Astarte controller from deleting collections of deployments.

## [1.0.0] - 2021-07-01
### Changed
- Fix bug that prevent OSX users to upgrade from v0.11 to v1.0 (now the upgrade procedure requires
  `gawk`)
- Update CFSSL to 1.5.0-astarte.1.

## [1.0.0-rc.0] - 2021-05-10
### Fixed
- Fixed a regression in 1.0 causing CPU requests for components to go to 0

### Changed
- Deploy Flow only if explicitly requested. If you have an existing deployment, set `deploy: true`
  in the flow component before upgrading if you want to keep it deployed.
- When computing the cluster health, neglect all the Astarte components which are not to be deployed
  (i.e. replicas is set to 0 or deploy is false).
- Update rabbitmq to 3.8.16.

## [1.0.0-beta.2] - 2021-03-26
### Changed
- Updated Operator SDK to 1.4.2
- Remove the dangling CFSSL statefulset while upgrading Astarte from v0.11 to v1.0.
- Update CFSSL to 1.5.0-astarte.0.
- Update rabbitmq to 3.8.14.

### Added
- Add `additionalEnv` field to `AstarteGenericClusteredResource`, allowing to pass custom
  environment variables to all Astarte components.
- Add Astarte and AVI (v1plha2) custom resource samples.
- Add support to `additionalEnv` also to Cassandra, RabbitMQ and VerneMQ.

## [1.0.0-beta.1] - 2021-02-16
### Added
- It is now possible to explictly set a CA for Devices through a Kubernetes TLS Secret
- Add support for the Dashboard configuration used in Astarte 1.0 and later.
- Add a k8s service for each Astarte service.
- Make port 15692 available for RabbitMQ metrics.
- Expose port 8888 for VerneMQ metrics.
- Added a Helm chart for deploying the Operator
- Added Kubernetes Webhooks
- Allow disabling webhooks with ENABLE_WEBHOOKS env var.

### Changed
- Force deployment strategy to Recreate for Flow, overriding user preferences
- Default Flow's deployment strategy to Recreate
- Astarte Operator SDK now uses Kubebuilder as the base project structure
- Update RabbitMQ version to 3.8.x for 1.0.x releases
- Starting with Astarte 1.0.0, CFSSL by default doesn't use a Database instead of using SQLite.
- CFSSL is now deployed as a Deployment, and no longer requires a Persistent Volume. This also
  means SQLite is no longer supported as a Database.
- Append `-api` to existing API service names.
- Enable multi-group layout.
- Upgrade apiextensions to v1.
- Add v1alpha2 CRDs.
- Use Go 1.15.x by default
- Migrate to controller-gen 0.4.1 to ensure we can support all Kubernetes v1 APIs
- Change logs format to logfmt
- Define common types to be shared by different CRD versions.

## [0.11.4] - 2021-01-26
### Changed
- Force deployment strategy to Recreate for DUP and TE, overriding user preferences

### Added
- Allow using the mirror queue functionality in the VerneMQ plugin. Note that this is not a stable
  API and it will be removed in future versions of Astarte, since it is superseeded by AMQP
  Triggers.

## [0.11.3] - 2020-09-24
### Changed
- Default Trigger Engine's deployment strategy to Recreate
- Default DUP's deployment strategy to Recreate (fixes #152)

## [0.11.2] - 2020-09-01

## [0.11.1] - 2020-05-18
### Added
- Add the `DATA_UPDATER_PLANT_AMQP_DATA_QUEUE_TOTAL_COUNT` variable to support Astarte >= 0.11.1

### Fixed
- Fixed a situation where Housekeeping might never enter in ready state with low CPU allocations

## [0.11.0] - 2020-04-14
### Added
- AstarteVoyagerIngress now has two more options in `api`: `serveMetrics` and `serveMetricsToSubnet`, to
  give fine-grained control on who has access to `/metrics`
- Astarte has a new option `astarteSystemKeyspace`, which allows to specify the replication factor for the
  main `astarte` keyspace upon cluster initialization (#83)

### Fixed
- When checking whether an upgrade can be performed, do not deadlock in case the cluster wasn't green
  when performing the request

### Changed
- All `/metrics` endpoints are no longer exposed by default

## [0.11.0-rc.1] - 2020-03-26
### Fixed
- Allocate resources correctly in Components when non-explicit per-component requirements are given
- tests: Fix Limits/Requests for the installed Astarte resource
- cfssl_ca_secret: Destroy Job in case it failed to avoid deadlocks on the internal CA

## [0.11.0-rc.0] - 2020-02-26
### Added
- Kubernetes Event support

### Fixed
- Ensure that the Astarte CR status takes into account VerneMQ and CFSSL StatefulSets as well.
- Fixed all omitempty fields for AstarteVoyagerIngress
- Fixed SSL and Host directives for Dashboard
- Fixed relative Dashboard path when deploying on a dedicated Host
- Fixed Housekeeping Key Generation in new clusters
- Fixed potential bug in Upgrade by draining RabbitMQ queues before migrating Cassandra

### Changed
- Added new configuration fields to Dashboard to support new 0.11 config format
- Use distroless nonroot static image for the Operator container, and ditch ubi as base image

## [0.11.0-beta.2] - 2020-01-25
### Added
- Upgrade support
- Custom affinity for all clustered deployments

### Changed
- Rewrote the Operator entirely in Go
- Updated Operator SDK to 0.14.0

## [0.11.0-beta.1]
### Added
- Added support for multi-queue Data Updater Plant and VerneMQ plugin. When migrating from single-queue deployments,
the recommended procedure is this: scale VerneMQ to 0 replicas to allow the existing queue to be emptied. When it
is empty, replace Data Updater Plant with the new version and bring VerneMQ back up to start publishing on the new queues.
- Molecule-based CI
- Added Finalizers upon Astarte deletion

### Fixed
- Reconciliation policy now prevents the Operator from reconciling forever for no reason
- Fix deprecations in Playbook
- Allow correctly passing the certificate expiry to CFSSL

### Changed
- Updated Operator SDK to 0.12
- Updated Kubernetes minimum requirement to 1.14
- Updated RBAC APIs

### Removed
- Remove deprecated `/realm` path, use `/realmmanagement` to access Realm Management

## [0.10.2] - 2019-12-09

## [0.10.1] - 2019-10-02
### Added
- Added static IP support to load balancer in AVI
- Support to Let's Encrypt Staging in AVI Certificates
- Allow setting a different version for each Astarte component
- Allow setting custom images for individual Astarte components
- Support setting maxResultsLimit in AppEngine API
- Support fetching images from private registries
- Allow setting a custom image for RabbitMQ
- Support enabling additional plugins in RabbitMQ

### Changed
- Update default RabbitMQ version to 3.7.15

### Fixed
- Ensure Let's Encrypt http-01 challenge works in AVI
- Fixed typo which caused RabbitMQ pods to have memory limits identical to requests, even when explicitly set otherwise
- AVI: Fixed typo which caused the Playbook operator to crash when Dashboard host was not defined
- Use mqtts URI scheme in PAIRING_BROKER_URL
- Fixed an issue which resulted in an invalid resource when using a Cassandra custom volume definition
- Fixed an issue which prevented using a custom TLS secret
- Remove extra leading / in URL rewrites

## [0.10.0] - 2019-04-17
### Changed
- Change Houseekeeping API secrets naming

### Fixed
- Enhance resource auto-distribution in the operator
- Use correct domain in APIs

## [0.10.0-rc.0] - 2019-04-03
### Added
- First Astarte Kubernetes operator release.
