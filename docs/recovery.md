# Disaster recovery

## Prepare

Keep reviewed CRDs, contract manifests, templates, policies, workload manifests, Helm values, image digests and RBAC in a controlled configuration repository. Record which namespace owns the active controller and the dependencies for ESO, admission and metrics. Assign a recovery owner and rehearse restoration against a disposable cluster.

Protect backups with the same access restrictions as the original resources. Keep actual Secret recovery in the producer's approved recovery process. Never export Secret payloads into this repository, incident reports or a documentation site.

## Restore

1. Confirm the target cluster and namespace. Pause conflicting automation and keep workload mutation disabled while restoring dependencies. If an existing webhook blocks contract changes, restore its Service, certificate trust and endpoints first.
2. Restore compatible CRDs and wait for them to be established. Restore namespace and cluster template permissions, policies and templates. Restore the secret producer and confirm that it can reconcile.
3. Start the verified controller image in validation-only mode. Restore reviewed contract specs. If the validating webhook rejects mutating specs, temporarily omit their managed injection and restart flags in the recovery configuration.
4. Verify the manager Lease, status updates and current generations. Check the producer status and the expected contract inventory. Use [troubleshooting](troubleshooting.md) for unexpected failures.
5. Review the workload state with application owners. Restore authorized opt-ins and bindings. A lost rollout baseline is initialized on the first valid observation. Check whether an explicit application rollout is needed for a rotation missed during the outage.
6. Confirm monitoring and alert routing, resume GitOps and record the elapsed time, outstanding exceptions and follow-up work.

## Roll back a controller release

Choose a known compatible revision. Review release history before changing the deployment. The following commands assume the release is named `contracts` in `apps`.

```sh
helm history contracts -n apps
helm rollback contracts "${REVISION:?set a compatible revision}" -n apps --wait --timeout 5m
kubectl -n apps rollout status deployment/contracts
kubectl -n apps get scn
```

Deleting a CRD deletes its custom resources. Keep the installed CRDs during a controller rollback unless a separate reviewed migration requires changes. Verify workload references and annotations against their own desired state. Removing a contract, downgrading the manager or disabling mutation leaves previous workload edits in place.
