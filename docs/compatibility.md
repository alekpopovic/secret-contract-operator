# Version compatibility

The API server serves `secrets.platform.io/v1alpha1` and `v1beta1` for all four resources. Both use the same field definitions and defaults. Kubernetes uses its default None conversion strategy. Alpha remains the sole storage version. The controller reads and writes through alpha and the CLI handles both versions. Existing objects need no storage migration.

Update all CRDs and admission configuration before creating beta objects. Do not combine a policy reference with an inline policy or a template reference with a nonempty key list. Check existing manifests for these combinations before upgrading. Admission rejects them and reconciliation reports `RuleConflict` for previously stored conflicting rules.

Within a served version, additions should be optional and retain previous defaults. Schema parity, cross-version reads, writes, defaulting and status round trips are required checks for this compatibility period. A breaking representation change needs a new version, an explicit conversion strategy, migration and rollback tests. Announce removal in the changelog at least two minor releases in advance. Keep the old version served until readers have moved, objects have been migrated and the old version is absent from storedVersions. A controller rollback alone cannot revert a storage migration.

## v0.1.0 test matrix

| Target | Coverage |
| --- | --- |
| Kubernetes 1.35.5 and 1.36.1 | Kind end-to-end tests in CI, including Secret recreation and authenticated metrics |
| Kubernetes 1.36.1, three Kind nodes | Upgrade from alpha revision `01824f4`, rollback, disruption budget, leader transfer, 20-second control plane interruption and repeated rotation |
| External Secrets Operator chart 3.0.0 | Password generator, `external-secrets.io/v1` readiness, target matching, leader replacement and independent rotations on Kind 1.36.1 |
| External Secrets Operator v1beta1 API | Optional legacy read path. The live integration uses v1. |
| OpenShift | Helm rendering and configuration checks only. Live SCC, service CA renewal and monitoring qualification remain pending. |
| Linux amd64 and arm64 | Cross-builds, architecture and image scan checks. The local Kind workload runs on amd64. |

The [capacity test](benchmarks.md) describes a separate 10,000-contract run. Test results apply to the configurations listed here. Qualify your admission policies, API rate budget and monitoring stack before deploying.
