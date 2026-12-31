[![Secret Contract Operator](docs/brand/banner.png)](https://www.alekpopovic.com/secret-contract-operator/)

[![Tests](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/test.yml)
[![Kubernetes E2E](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/test-e2e.yml/badge.svg?branch=main)](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/test-e2e.yml)
[![Lint](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/lint.yml/badge.svg?branch=main)](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/lint.yml)
[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/secret-contract-operator)](https://artifacthub.io/packages/search?repo=secret-contract-operator)
[![Documentation](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/docs.yml/badge.svg?branch=main)](https://github.com/alekpopovic/secret-contract-operator/actions/workflows/docs.yml)

Check that Kubernetes Secrets satisfy application requirements before deployment and after rotation. Define a `SecretContract` and use its `Ready` condition in GitOps, monitoring or a rollout check. External Secrets Operator, CSI synchronization or another producer continues to manage the Secret.

**Validation is the default.** The controller never writes Secrets. Workload patches require explicit authorization. Restrict contract authoring to trusted operators because validation outcomes can reveal information about data.

[v0.1.0 downloads](https://github.com/alekpopovic/secret-contract-operator/releases/tag/v0.1.0) · [Documentation](https://www.alekpopovic.com/secret-contract-operator/) · [Wiki](https://github.com/alekpopovic/secret-contract-operator/wiki) · [Get started](docs/index.md) · [Install with Helm](#install-with-helm) · [API reference](docs/api.md) · [Troubleshooting](docs/troubleshooting.md) · [Migration](docs/migration.md) · [Recovery](docs/recovery.md)

## Choose a contract

| Requirement | Example |
| --- | --- |
| Check presence, length, pattern and format | [Basic contract](examples/basic.yaml) |
| Require an ExternalSecret to be ready | [ESO readiness](examples/external.yaml) |
| Verify workload references without changing them | [Workloads](examples/workloads.yaml) |
| Validate certificate and token lifetimes | [Expiry](examples/expiry.yaml) |
| Use shared rules or advanced checks | [Templates](examples/templates.yaml) · [Advanced formats](examples/advanced.yaml) |
| Combine policies and checks | [Combined example](config/samples/secrets_v1alpha1_secretcontract.yaml) |

Keys are required and non-empty by default. A missing optional key skips its checks. For present keys, explicit nonEmpty overrides policy.failIfKeyEmpty. Lengths count bytes, patterns use Go regexp syntax (anchor for full matches). JSON accepts any JSON value, URI requires an absolute URI and PEM expects nonempty encoded blocks. Format checks cannot establish application connectivity. Configure the optional trust checks explicitly.

Run the standalone rule tests with `go test ./internal/contract`.

## Architecture

```mermaid
flowchart LR
  Producer[External producer] --> S[Secret]
  S -->|Metadata watch| Q[Contract queue]
  C[SecretContract] -->|Spec change| Q
  Q --> R[Reconciler]
  R -->|Read| S
  R -->|Read readiness| E[ExternalSecret]
  R -->|Check references| W[Workloads]
  R -. Explicitly enabled patch .-> W
  R -->|Update status| C
  R --> O[Events and metrics]
```

The API serves v1beta1 and v1alpha1, with v1alpha1 storage. See [compatibility](docs/compatibility.md) and the [beta example](examples/beta.yaml). Use a dedicated namespace while evaluating changes. See [how reconciliation works](docs/architecture.md), [security boundaries](SECURITY.md) and [contribution and release instructions](CONTRIBUTING.md).

## Run locally

Development uses Go 1.27.5. The module, Make targets, CI, Docker and development container use the same toolchain.

With a development cluster as the current context, run `make install` and `make run`. In another terminal use `kubectl apply -f examples/basic.yaml`, then `kubectl describe scn webapp-database`. Inspect Ready, SecretExists, KeysValid, missingKeys and violations. Missing Secrets fail unless policy.failIfSecretMissing is false.

A metadata-only Secret watch uses an index keyed by Secret namespace and name. The controller fetches referenced objects directly, rechecks simple local contracts roughly every ten minutes and emits Events on Ready transitions. lastCheckedTime records checks at most once every five minutes for unchanged results. lastChangedTime records result changes. No Secret payload is stored in the informer cache. RBAC for listing Secrets still grants sensitive access. Run `make test` to install envtest binaries and exercise the API.

## External Secrets Operator

[Require ESO readiness](examples/external.yaml) when a Secret is populated by an ExternalSecret. Only external-secrets.io/v1 (default) and v1beta1 ExternalSecret objects in the same namespace are read. Ready=True is checked every minute when configured. Missing ESO, missing resources or read failures block Ready only with requireExternalSecretReady. Provider messages are discarded. The target name must match secretRef.name. An omitted target defaults to the ExternalSecret name.

## Workloads

[Validate several workloads](examples/workloads.yaml). Each apps/v1 Deployment, StatefulSet or DaemonSet is read at most a minute after a change under normal conditions. WorkloadsConfigured reports the result. Set policy.requireWorkloadReference to gate Ready. Every regular container must reference the Secret unless injection.enabled selects a containerName. With injection enabled choose EnvFrom, EnvVars or Volume. Otherwise any combination works. Only non-optional references count. Explicit key selections must cover all required keys. Volume checks require a mount and support Secret and projected sources. These are static reference checks only. They do not resolve subPath, environment overrides or actual application use.

## Rotation and opt-in changes

[Managed example](examples/rotation.yaml). Set rotation.maxAge to enforce an RFC3339 timestamp in the Secret annotation secret-contract.io/rotated-at (override with rotatedAtAnnotation). The producer must maintain it. Missing, future or invalid timestamps fail validation. The operator never rotates credentials.

Workload changes require explicit permission at each layer.

* Start with `--allow-workload-mutation`. Apply `config/optional/role.yaml` and bind secret-contract-mutator via a RoleBinding only in trusted namespaces.
* Enable injection.enabled and injection.managed for additive EnvFrom or EnvVars (required keys by name), or rotation.restartOnChange to request a rollout. Missing or invalid Secrets and failed required checks prevent writes. Mutation failures block Ready. Existing conflicting explicit variables are never overwritten. EnvFrom can change precedence and exposes all keys.
* Annotate the workload metadata with `secret-contract.io/allow-mutation` listing the approved Secret names. See [consent and hardening](#workload-consent-and-hardening).
* Restrict contract writers as tightly as workload admins. They can cause code to receive Secrets. Avoid competing controllers managing the same fields.

On first valid observation the controller records a baseline per workload. Later resourceVersion changes, including metadata edits, update the pod template annotation secret-contract.io/secret-resource-version suffixed by a digest of the public Secret name (custom restartAnnotation keys must be unique). Rollout behavior depends on the workload strategy. OnDelete requires manual replacement. Injection itself may cause a rollout. Removing a contract does not undo changes.

## Monitoring

Enable the [ServiceMonitor](config/prometheus/monitor.yaml) in config/default and bind the metrics reader role to Prometheus. Use a trusted serving certificate and CA verification for production. Import the [Grafana dashboard](examples/monitoring/grafana.json) and apply the [PrometheusRule](examples/monitoring/rules.yaml) with your selector labels. Adapt the job matcher to your scrape config.

Per-contract gauges show readiness, missing key count and rotation age sampled at evaluation. Aggregate counters measure failed evaluations and successful restart patches. Reconcile latency includes API calls. Controller-runtime exports queue and error metrics. No values, keys or provider messages appear in labels. Limit access to names and validation outcomes. Debug logs report counts and readiness only.

[Expiry dashboard](examples/monitoring/tls.json) · [Rotation dashboard](examples/monitoring/rotation.json) · [Alertmanager routing](examples/monitoring/alertmanager.yaml) · [Runbook and SLOs](examples/monitoring/RUNBOOK.md)

Lifetime gauges report the earliest parsed expiration per contract in whole seconds at evaluation. Last success and managed counts are process-local and reset on leader change. Replace the example receiver before deployment. Monitor the active leader as well as scrape health.

## Expiration

[Expiry example](examples/expiry.yaml). TLSCertificate checks the validity interval of the first PEM certificate. JWT checks three compact parts, a declared algorithm and integer exp seconds. A warnBefore duration adds ExpiringSoon=True and a Warning Event before expiration while Ready can remain true. Expiration fails validation. Expiry checks alone do not authenticate tokens or certificates. Configure [additional validation](#additional-validation) for signatures, certificate chains and key matching.

## Local key checks

```sh
go build -o bin/contract-check ./cmd/contract-check
kubectl get secret webapp-database -o json | bin/contract-check examples/basic.yaml
```

The CLI reads one Secret from standard input (up to 4 MiB), checks its name and any explicit namespace, and runs key and expiry rules offline. Exit codes are 0 for success, 1 for violations and 2 for input errors. It does not run Kubernetes schema validation, workload, rotation or ESO checks. Avoid shell tracing and intermediate files.

## Scope and limits

Use `--watch-namespace=default --workers=2` to watch one namespace. The binary defaults to all namespaces and two workers (range 1–32). Restrict RBAC separately. Leader election uses Leases. Controller-runtime rate limits API errors and retries with backoff. Dependency readiness is rechecked on a timer. Admission limits contracts to 128 rules, 32 workloads and 1024 characters per pattern. CEL rejects contradictory lengths, invalid duration policies and incomplete mutation settings.

[Remote validation](examples/remote.yaml) is denied unless the manager has an exact, repeatable `--allow-secret-read=tenant/shared/db` grant (contract namespace, source namespace, Secret name) and RBAC permits the read. Grant only to fully trusted namespaces. Remote contracts cannot include patterns or JSON Schema rules. Use a resourceNames-restricted get Role in the source namespace with a scoped manager. Remote checks poll every minute outside watch scope. They cannot specify workload or ESO references or change workloads.

## Optional admission

Supply `--webhook-cert-path` with a directory containing tls.crt and tls.key to serve /validate on port 9443. The validating webhook checks SecretContract patterns, annotation names and whether workload changes are enabled. It never receives Secret resources. [Helm settings](examples/admission.yaml) require a pre-created serving certificate and trusted public CA. FailurePolicy is Fail for contract creation and updates, so certificate or service failures block those operations.

## Install with Helm

For v0.1.0, [verify the release files](docs/distribution.md) and confirm cluster access to the image registry. With the downloaded chart and access to the default GHCR image, install in an isolated namespace.

```sh
helm upgrade --install contracts bin/release/secret-contract-operator-0.1.0.tgz \
  -n apps --create-namespace --wait
```

To build from source, push an image to a registry you control or load the image into Kind. From the repository root run

```sh
export IMG=registry.example.org/team/secret-contract-operator:dev
make docker-build docker-push IMG="$IMG"
helm upgrade --install contracts charts/secret-contract-operator \
  -n apps --create-namespace --set image.repository="${IMG%:*}" --set image.tag="${IMG##*:}"
```

The chart installs four CRDs, two replicas with leader election and namespace-scoped roles. On upgrades apply config/crd/bases separately first. The chart defaults to the matching release image. Override the repository and tag for local builds. Set namespaced=false for cluster-wide validation. allowWorkloadMutation grants patch access only in the release namespace. remoteGrants accepts a list of exact read grants. See [reusable rule sets](examples/helm-values.yaml).

To enable admission, provision a TLS Secret with SAN contracts-webhook.apps.svc and add `-f examples/admission.yaml --set-string admission.caBundle="$(base64 -w0 ca.crt)"`. Enable metrics.enabled and metrics.serviceMonitor with metrics.tlsSecret and metrics.caConfigMap for verified HTTPS scraping. Grant the scraper GET on /metrics. The certificate SAN must match contracts-metrics.apps.svc. Adjust both names for your release and namespace.

### Availability and OpenShift

With at least two replicas, the default PodDisruptionBudget keeps one available during voluntary disruption. The scheduler prefers different hosts. See [three replicas with zone spreading](examples/ha-values.yaml) for node selection and tolerations. Optional `priorityClassName` must already exist. A custom `affinity` overrides the preferred separation. Hard scheduling constraints can prevent rollout. Check `kubectl -n apps get pdb,pods` after installation.

[OpenShift settings](examples/openshift-values.yaml) request a serving certificate from the [Service CA](https://docs.redhat.com/en/documentation/openshift_container_platform/4.2/html/authentication/configuring-certificates) and use a dedicated injected CA ConfigMap for the ServiceMonitor. Use fresh object names. The platform manages the serving Secret, and its CA injector controls the entire ConfigMap. The chart leaves the non-root UID to the platform. Configure `metrics.bearerSecret` and `metrics.bearerKey` to reference a separately managed scraper credential in the same namespace. Grant it only GET on `/metrics`. Validate SCC admission and HTTPS scraping in the target OpenShift environment.

## GitOps and secret stores

Install the operator and its CRDs before applications. Preconfigure ESO and a SecretStore named vault or aws-secrets-manager with the appropriate provider, identity and permissions. Use one [Vault](examples/eso/vault.yaml) or [AWS Secrets Manager](examples/eso/aws-secrets-manager.yaml) example, adapting its remote path. The remote object should provide DATABASE_URL and DB_PASSWORD.

* Argo CD users can merge the [health check](examples/gitops/argocd-health.yaml) into argocd-cm. In one Application use wave -2 for ESO, wave -1 for [the contract](examples/external.yaml) and wave 0 for workloads. A stale generation remains Progressing. A failed validation can require a sync retry.
* Flux users can adapt the [Kustomizations](examples/gitops/flux.yaml) to their repository layout. The applications reconciliation depends on the contracts reconciliation. Use a Flux version supporting healthCheckExprs.

Keep workload requirements out of a pre-deployment contract to avoid circular dependencies. GitOps health checks affect synchronization. They do not suspend already running workloads.

## End-to-end tests

Run `make test-e2e` with Docker, Kind and kubectl. The suite creates a disposable cluster with an isolated kubeconfig, checks [Secret creation, deletion and recreation](examples/watch.yaml), then verifies authenticated metrics. Use a unique KIND_CLUSTER name. The test uses a self-signed metrics endpoint in the disposable cluster.

CI runs Kind with Kubernetes 1.35.5 and 1.36.1. Run `make test && python3 hack/coverage.py cover.out` for the per-package coverage gates. Unit tests, envtest and manager tests contribute to a single coverage profile.

Run `bash examples/integration.sh` or dispatch the Integration workflow to test real ESO generation, leader failover, concurrent rotations and a Helm configuration upgrade and rollback in an isolated cluster. Docker, Go, Kind, kubectl, Helm 3 and Python 3 are required. Optional `LOAD=1000` or `LOAD=10000` measures initial convergence against one active manager. `LOAD=sharded` distributes 10,000 contracts among ten namespace-scoped managers. Timing includes resource creation and polling. Use these results to compare test runs. Measure production capacity separately.

## Delivery

CI checks Go versions, generated files, race tests, lint, Helm and Kind. Dependabot tracks modules, container dependencies and workflow actions. The [release workflow](.github/workflows/release.yml) runs on semantic version tags, checks for fixable high and critical vulnerabilities and publishes a signed Linux amd64/arm64 GHCR image index, signed [Helm OCI chart](https://helm.sh/docs/topics/registries/) and per-platform CycloneDX SBOMs. A branch push does not publish a release.

For an OCI install with access to both GHCR packages, set `VERSION` to the chart version without the leading v. Follow the [distribution guide](docs/distribution.md) to verify the signed checksums, image index and chart. GitHub release downloads include both Linux image archives. For a private mirror use the [offline settings](examples/disconnected-values.yaml) and set `image.digest` to the verified destination digest. It takes precedence over `image.tag`.

```sh
VERSION=0.1.0
helm upgrade --install contracts oci://ghcr.io/alekpopovic/charts/secret-contract-operator \
  --version "${VERSION:?set a published chart version}" -n apps --create-namespace
```

## Workload consent and hardening

Before upgrading a mutating installation, annotate each workload's own metadata with `secret-contract.io/allow-mutation` listing exact comma-separated Secret names. This consent is required in addition to RBAC and both controller and contract opt-ins. Restrict access to that annotation. Remote grants always reject regex and JSON Schema rules. Use `--disable-patterns` to reject local patterns and JSON Schema too. If a shared template contains a prohibited rule, the controller checks for a corrected template every minute. Other validation outcomes remain sensitive.

[Hardened Helm settings](examples/secure-values.yaml) require cert-manager with CA injection and a trusted ClusterIssuer. Supply the API server source CIDR as observed by your CNI. Verify webhook connectivity before enabling enforcement. The ingress policy allows the metrics namespace on 8443 and the configured control plane on 9443 when enabled. Keep cluster egress to the API server available.

## Scaling

The manager indexes workload and ExternalSecret references and watches metadata. ESO discovery runs at startup. If installed later, restart the manager to enable its watch. Scheduled fallback checks run with up to 10% early jitter. Expiration deadlines take precedence. The REST client uses 20 QPS and a burst of 40. A bounded cache reuses up to 256 compiled patterns. Run `bash examples/profile.sh` for CPU and heap profiles of 1,000 and 10,000 local key validations. These timings exclude Kubernetes latency.

## Additional validation

[Advanced contract](examples/advanced.yaml) shows secretType, exact case-insensitive URI host and scheme lists, offline JSON Schema, a single non-null YAML document, Docker auths structure, OpenSSH authorized keys or unencrypted private keys, and PostgreSQL/MySQL/Redis connection URLs. No network connectivity is tested. Only allow trusted authors to supply schemas.

TLS checks support hostname, matching privateKey by key name and optional chain verification using system roots or a caKey in the same Secret. Trust in a bundled CA depends on the producer. JWT issuer and audience checks alone do not authenticate claims. Supply jwt.publicKey with a trusted PKIX public PEM for RS256, ES256 or EdDSA verification. Never store signing keys in the contract.

## Shared API rules

Use [namespaced templates and policies](examples/templates.yaml) or a [cluster template](examples/cluster-template.yaml). TemplateRef replaces inline requiredKeys and policyRef replaces inline policy. CEL rejects conflicting definitions. Missing, forbidden, terminating or unreadable dependencies produce separate Template or Policy reasons. Updates are checked within the next scheduled minute. The offline CLI requires inline rules.

A namespace Role cannot grant cluster template access. Explicitly bind a ClusterRole with get on selected clustersecretcontracttemplates via resourceNames, or use the cluster-wide installation. Restrict template editors like contract authors. The Go type for inline policy is now ValidationPolicy. The YAML policy fields are unchanged.

## Project documentation

Read the [changelog](CHANGELOG.md), [roadmap](ROADMAP.md) and [architecture decisions](docs/adr/0001-secret-access.md). Run `make docs` to regenerate the API reference and `make docs-site` for the searchable static site. See [Contributing](CONTRIBUTING.md) for dependencies and publication.

### Status conflicts and recovery

A status conflict schedules a fresh evaluation after one to two seconds. Readiness, expiry and last success metrics reflect the last accepted or unchanged status. Rejected static references recheck every ten minutes to distinguish rejection from a stalled controller. A workload consent change triggers a check even when its generation stays the same.

### Restricted validation

`--require-signed-jwt` (Helm `requireSignedJWT`) rejects JWT rules without a pinned public key. Configure only trusted keys. Admission covers namespaced policies and templates, plus cluster templates for cluster-wide installations. The controller checks resolved rules again. Remote grants require distinct namespaces and an exact Secret name. A scoped manager accepts grants originating only in its watched namespace.

YAML and schema-validated JSON documents are limited to 256 KiB, depth 32 and 8,192 nodes. YAML aliases are rejected. Inline schemas are limited to 8,192 bytes, depth 32 and 512 nodes. Restrict schema authors even with these limits. The [restricted example](examples/secure-values.yaml) narrows the optional patch Role to named workloads using `mutationResourceNames`. Empty lists retain release-namespace scope when mutation is enabled.

### Capacity tuning

Set `--kube-api-qps` (1–500) and `--kube-api-burst` (1–1000) for each manager. Defaults remain 20 and 40. The [load-test configuration](examples/scale-values.yaml) uses a higher budget in an isolated cluster. A 64-entry cache retains only public compiled schemas. Unchanged status writes are limited to once per five minutes.

Enable `--watch-shared-rules` with the additional generated rule-watch permissions, or set Helm `watchSharedRules=true`. This adds indexed metadata watches for local templates and policies, plus cluster templates for cluster-wide installations. Scheduled rechecks still run. Keep the option off when the operator should only read individually authorized rules.

See the [10,000-contract measurements](docs/benchmarks.md) for observed p95, p99 and resource usage. For a single-manager benchmark install a fresh Helm release named `load` in namespace `load` with the scaling file and a local image. In an isolated Kind context matching `kind-$KIND_CLUSTER` with a name starting `sco-ha-`, run `python3 hack/convergence.py`. It creates 10,000 contracts for one empty Secret, then invalidates and restores its rotation timestamp. Increase `ROTATION_CYCLES` for a soak test. The harness records transition percentiles and samples the kubelet CPU and memory summary when available. Only run it in a disposable cluster.

### Lifetime and dependent rules

[Beta lifetime example](examples/lifetime.yaml) shows `minRemaining`, which fails a certificate or JWT at or below the configured lifetime. `warnBefore` remains advisory. Set `tls.checkChainExpiry` to check all supplied PEM certificates and schedule the earliest expiry. Enable `verifyChain` for trust verification. The lifetime check covers the supplied bundle, including any extra certificates. It cannot inspect an intermediate absent from that bundle.

JWT rules support `subject`, `requireIssuedAt`, `requireNotBefore` and non-null `requiredClaims`. Pin a public verification key to authenticate claims. JSON and YAML rules accept `requiredFields` as dot-separated paths through objects. Null, missing and empty path segments fail. `requiresKeys` requires named sibling keys to exist whenever the checked key exists. DockerConfigJSON requires each nonempty registry name in auths to have a well-formed base64 login pair, an identity token or both username and password. Helper-only configurations and empty entries fail. No registry requests are made.

### Capacity metrics

`secretcontract_evaluations_total` counts readiness decisions before publication. `secretcontract_status_writes_total` distinguishes successful updates, conflicts and errors. An unchanged status can skip a write. `secretcontract_active_leader` identifies the manager running leader tasks. The [capacity dashboard](examples/monitoring/capacity.json) shows queue depth, p95/p99 processing time, CPU and memory. The [alerts](examples/monitoring/rules.yaml) include token expiry, loss of leadership, stalled work and failed status updates.

### Failover and outage tests

`bash examples/resilience.sh` creates a private three-node Kind cluster. It upgrades an existing alpha installation from a pinned revision, checks beta reads and rolls back with the same contract UID. It then evicts the leader through a selector-scoped node drain, checks the disruption budget, changes the rotation metadata and verifies the new Lease holder and pod template. It pauses the disposable control plane for 20 seconds and verifies recovery. The final loop checks each rollout for 120 seconds by default. Use `SOAK_SECONDS=3600` for an hour or choose a duration in the Integration workflow. Never point the helper at an existing application cluster.

After installing the OpenShift configuration in a dedicated test project, set `OPENSHIFT_CONTEXT`, `TEST_NAMESPACE` and `RELEASE` and run `bash hack/check-openshift.sh`. It inspects assigned UIDs, SCC, service CA injection and ServiceMonitor settings without reading Secret contents. Verify live target health separately in user workload monitoring.
