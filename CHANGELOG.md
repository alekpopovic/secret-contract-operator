# Changelog

## Unreleased

### Changes for existing installations

- Workload patches require the workload owner's `secret-contract.io/allow-mutation` annotation. Validation remains the default.
- The default rollout annotation uses a Secret-specific suffix. Rollout baselines survive transient reads and unavailable shared rules.
- ExternalSecret readiness checks verify the target Secret name. Cross-namespace checks reject regex and JSON Schema rules.
- Install the four current CRDs and refresh RBAC before upgrading. Go clients now use `ValidationPolicy` for inline rules. See the [migration guide](docs/migration.md).

### Features

- Shared namespace and cluster templates, namespaced policies and the standalone inline-rule checker.
- Secret type, URI allowlists, offline JSON Schema, YAML, Docker, SSH, database URL, TLS and JWT checks.
- Indexed workload and ESO watches, scheduled validation, freshness and expiry metrics, dashboards, alerts and operational guidance.
- Helm scheduling controls, voluntary disruption budgets, cert-manager, ingress policies and optional OpenShift Service CA integration.
- Kubernetes version matrix, package coverage gates, fuzzing, real ESO and failover tests, and a tagged release workflow for signed OCI artifacts and per-architecture SBOMs.
