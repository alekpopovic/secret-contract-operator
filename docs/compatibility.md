# Version compatibility

The API server serves `secrets.platform.io/v1alpha1` and `v1beta1` for all four resources. Both use the same field definitions and defaults. Kubernetes uses its default None conversion strategy. Alpha remains the sole storage version. The controller reads and writes through alpha and the CLI handles both versions. Existing objects need no storage migration.

Update all CRDs and admission configuration before creating beta objects. Do not combine a policy reference with an inline policy or a template reference with a nonempty key list. Check existing manifests for these combinations before upgrading. Admission rejects them and reconciliation reports `RuleConflict` for previously stored conflicting rules.

Within a served version, additions should be optional and retain previous defaults. Schema parity, cross-version reads, writes, defaulting and status round trips are required checks for this compatibility period. A breaking representation change needs a new version, an explicit conversion strategy, migration and rollback tests. Announce removal in the changelog at least two minor releases in advance. Keep the old version served until readers have moved, objects have been migrated and the old version is absent from storedVersions. A controller rollback alone cannot revert a storage migration.
