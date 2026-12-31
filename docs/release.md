# Secret Contract Operator v0.1.0

This first versioned release serves v1beta1 and v1alpha1 for four Kubernetes resources. Existing data remains in v1alpha1 storage. The API is still evolving.

Start with validation-only mode. Workload changes require explicit authorization and workload consent. Before upgrading, review the four CRDs, exclusive template and policy rules, stricter Docker credential checks and the five-minute status refresh for unchanged results.

The GitHub release includes Linux amd64 and arm64 archives, a Helm package, per-platform SBOMs, OCI digest references and signed checksums. See the [distribution guide](https://github.com/alekpopovic/secret-contract-operator/blob/v0.1.0/docs/distribution.md) and [upgrade guide](https://github.com/alekpopovic/secret-contract-operator/blob/v0.1.0/docs/migration.md). OpenShift qualification is pending.
