# Troubleshooting

Start with the contract and the controller in the expected namespace. Compare `metadata.generation` with `status.observedGeneration` before acting on a result. Inspect only the fields needed for the incident.

```sh
kubectl -n apps get scn
kubectl -n apps get scn webapp-database -o jsonpath='{.metadata.generation}{" "}{.status.observedGeneration}{"\n"}{range .status.conditions[*]}{.type}{" "}{.reason}{"\n"}{end}'
kubectl -n apps get deploy/contracts
kubectl -n apps get lease 75092368.platform.io
```

## Interpret the reason

| Signal | What to verify |
| --- | --- |
| Missing or stale status | Confirm the selected namespace, Lease holder, CRDs and permission to update the status subresource. Check controller queue depth and API throttling. |
| `ReferenceDenied` | Check the exact namespace grant and whether regex or JSON Schema rules are allowed. Inspect the selected template too. Remote references cannot use ESO or workloads. |
| `RuleConflict`, `TemplateMissing`, `PolicyMissing`, `TemplateForbidden` or `PolicyForbidden` | Confirm that the template and policy exist and the manager can read them. Remove conflicting inline fields. A namespaced Role does not grant cluster template access. |
| `ReadFailed` | Check API connectivity and read permission with the controller identity. A read outage can leave the previous workload baseline in status. |
| `SecretMissing` | Verify the producer, target name and namespace. Check whether policy intentionally allows absence. |
| `ValidationFailed` | Use key names and rule names from `status.violations`. Check byte lengths, key spelling and format settings with the producer. |
| `TargetMismatch` or `NotReady` | Compare the ESO target name with the contract and inspect the producer’s readiness. An omitted target defaults to the ExternalSecret name. |
| `InvalidRotationTime` or `RotationOverdue` | Ask the producer to confirm its rotation timestamp, clock and schedule. Validate the configured annotation name and duration. |
| `ConsentRequired` or `MutationDisabled` | Check the workload metadata annotation, controller flag, binding and contract opt-in. Keep writes disabled until the workload owner authorizes them. |
| `PatchConflict` or `PatchRetry` | Allow backoff. If conflicts persist, identify other field owners and reconcile their desired state. |
| `PatchForbidden`, `PatchInvalid` or `InjectionConflict` | Review namespace-scoped patch permission, admission policies and existing variable names. Resolve the conflict at its source. |
| Admission unavailable | Verify the webhook Service endpoints, serving certificate SAN, CA injection and ingress from the API server. A fail-closed webhook blocks affected contract writes. |

## Check permissions

For a Helm release named `contracts` in `apps`, a cluster administrator with impersonation permission can check the effective access without reading Secret data.

```sh
identity=system:serviceaccount:apps:contracts
kubectl auth can-i get secrets/webapp-database -n apps --as="$identity"
kubectl auth can-i update secretcontracts --subresource=status -n apps --as="$identity"
kubectl auth can-i patch deployments -n apps --as="$identity"
```

The final check should return `no` for validation-only operation. Keep Secret payloads, credentials, raw request traces and unreviewed logs out of tickets. Confirm recovery with a current generation and the expected conditions.
