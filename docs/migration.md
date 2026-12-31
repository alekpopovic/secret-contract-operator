# Upgrade and migration

These instructions cover upgrades to v0.1.0 from an earlier v1alpha1 checkout. Test on a disposable cluster with the same admission, RBAC and monitoring policies as the target environment.

## Before changing the cluster

1. Record the deployed controller digest, chart version, Helm revision and enabled features. Retain the declarative configuration and review [disaster recovery](recovery.md).
2. Check who can edit contracts, policies, templates and workload annotations. Identify every workload that depends on managed injection or automatic restart.
3. Obtain the workload owner's approval for each Secret name. Put the comma-separated names on the **workload's own metadata**. A Deployment for the rotation example would include the following fragment.

```yaml
metadata:
  annotations:
    secret-contract.io/allow-mutation: webapp-database
```

4. Check the [rotation example](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/rotation.yaml). The default restart key now includes a suffix derived from the public Secret name. Custom annotation keys must be unique for each independent rotation. The controller leaves older annotations in place. Removing a pod template annotation can itself trigger a rollout.
5. Verify that each ESO target matches the contract. Remote contracts cannot use regex or JSON Schema checks. A local manager started with `--disable-patterns` rejects both as well.

## Apply in dependency order

The Helm chart includes four CRDs. Update them explicitly before upgrading an existing release. Use the CRDs from the same revision as the target controller. Review the diff and investigate field ownership conflicts before applying.

```sh
kubectl config current-context
kubectl diff --server-side -f config/crd/bases/
```

A diff exit code of 1 indicates changes. After review, run the upgrade from the repository root with a complete reviewed values file including the intended image tag.

```sh
kubectl apply --server-side -f config/crd/bases/
kubectl wait --for=condition=Established -f config/crd/bases/ --timeout=90s
helm upgrade contracts charts/secret-contract-operator -n apps \
  -f "${VALUES:?set the reviewed values file}" --wait --timeout 5m
kubectl -n apps rollout status deployment/contracts
kubectl -n apps get scn,pdb
```

Avoid carrying old defaults forward with `--reuse-values` when the chart schema changes. Check the new metadata watch permissions, the Lease and the optional metrics and mutation bindings. Upgrade hand-managed Kustomize RBAC with the controller. Provide a narrowly scoped ClusterRole for any approved cluster template names when the controller uses a namespace Role.

## Validate and roll back

* Verify `observedGeneration`, the expected readiness, workload reasons and ESO targets. Test missing and restored dependencies with [the isolated suite](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/integration.sh).
* Confirm that validation-only workloads have unchanged pod templates. Check that any opted-in workloads have a valid baseline before testing a rotation in staging.
* A shared template replaces inline key rules, and a policy reference replaces inline policy. Keep one source for each. Go clients should use `ValidationPolicy` for inline policy. The new resource named `SecretContractPolicy` has its own metadata and spec.
* If the release must be reverted, check the installed schema against the previous controller first. Follow the [rollback procedure](recovery.md). Helm rollback leaves CRDs and external workload patches in place.

When upgrading from Helm-managed CRDs, server-side apply may report ownership of `spec.versions` by Helm. Inspect the current manager, version list, stored versions and diff for each CRD. Determine who should own CRD upgrades before migrating ownership. The disposable upgrade test explicitly takes over this field in its own cluster. An existing installation needs its own reviewed ownership decision.
