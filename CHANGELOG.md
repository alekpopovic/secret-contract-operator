# Changelog

## [v0.1.0](https://github.com/alekpopovic/secret-contract-operator/releases/tag/v0.1.0)

### Changes for existing installations

- All four resources serve v1beta1 and v1alpha1 with v1alpha1 storage. Shared policy and template references exclude their inline alternatives.
- Review the stricter Docker credentials and bounded document checks. Unchanged results now refresh status at most once every five minutes. [Review compatibility](docs/compatibility.md) before upgrading.
- Workload patches require the workload owner's `secret-contract.io/allow-mutation` annotation. Validation remains the default.
- The default rollout annotation uses a Secret-specific suffix. Rollout baselines survive transient reads and unavailable shared rules.
- ExternalSecret readiness checks verify the target Secret name. Cross-namespace checks reject regex and JSON Schema rules.
- Install the four current CRDs and refresh RBAC before upgrading. Go clients now use `ValidationPolicy` for inline rules. See the [migration guide](docs/migration.md).

### Features

- Optional signed JWT enforcement, minimum lifetimes, chain expiry, required document fields and dependent keys.
- Indexed shared-rule watches, tunable API limits, scoped workload mutation permissions and conflict recovery.
- Tested monitoring rules, [capacity measurements](docs/benchmarks.md), multi-node failover and upgrade checks.
- [Signed release downloads](docs/distribution.md), per-platform image archives, digest pinning and offline installation.
- Shared namespace and cluster templates, namespaced policies and the standalone inline-rule checker.
- Secret type, URI allowlists, offline JSON Schema, YAML, Docker, SSH, database URL, TLS and JWT checks.
- Indexed workload and ESO watches, scheduled validation, freshness and expiry metrics, dashboards, alerts and operational guidance.
- Helm scheduling controls, voluntary disruption budgets, cert-manager, ingress policies and optional OpenShift Service CA integration.
- Kubernetes version matrix, package coverage gates, fuzzing, real ESO and failover tests, and a tagged release workflow for signed OCI artifacts and per-architecture SBOMs.
