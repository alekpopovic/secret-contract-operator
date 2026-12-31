# Secret Contract Operator

A Kubernetes Secret can exist while an application is missing a required key. A `SecretContract` describes what the application needs. The operator checks those requirements and reports a `Ready` condition that a deployment pipeline can wait for.

The [API versions](compatibility.md) are `secrets.platform.io/v1beta1` and `v1alpha1`. Start in a dedicated development namespace. The controller reads Secrets, so access to its service account and permission to author rules are sensitive. It never writes Secret contents. Your existing provider remains responsible for creating and rotating credentials.

## First check

Use a checkout of the [repository](https://github.com/alekpopovic/secret-contract-operator) with Go 1.27.5, kubectl and an isolated development cluster. Confirm the current context. The first terminal installs the four CRDs and runs the manager with the permissions of the current user.

```sh
kubectl config current-context
make install
go run ./cmd --watch-namespace=default
```

In a second terminal apply the example. It contains only a contract.

```sh
kubectl -n default apply -f examples/basic.yaml
kubectl -n default get scn webapp-database
kubectl -n default get scn webapp-database -o jsonpath='{range .status.conditions[*]}{.type}{" "}{.status}{" "}{.reason}{"\n"}{end}'
```

When the producer has not created the Secret, expect `SecretExists=False` and `Ready=False`. Once the producer supplies it, check `status.missingKeys` and `status.violations`. When the requirements pass, the controller reports `Ready=True`. To remove only the example contract, run `kubectl -n default delete -f examples/basic.yaml`.

## Choose a workflow

| Goal | Guide |
| --- | --- |
| Verify v0.1.0 downloads or use an offline registry | [Distribution](distribution.md) |
| Review the tested versions | [Compatibility](compatibility.md) |
| Estimate the impact of a high-fan-out rotation | [Capacity test](benchmarks.md) |
| Install with scoped permissions and two replicas | [Helm installation](https://github.com/alekpopovic/secret-contract-operator#install-with-helm) |
| Understand validation and rollout behavior | [Architecture](architecture.md) |
| Look up fields, limits and defaults | [Generated API reference](api.md) |
| Diagnose a failed contract | [Troubleshooting](troubleshooting.md) |
| Update an existing installation | [Migration](migration.md) |
| Restore service | [Disaster recovery](recovery.md) |

## Operational limits

A successful contract cannot establish that an external service accepts credentials or that a process has reloaded them. Static workload checks inspect regular containers. They cannot evaluate application behavior or environment precedence. A failing contract by itself does not suspend running workloads.

Use [examples](https://github.com/alekpopovic/secret-contract-operator/tree/main/examples) with reviewed RBAC. Review the [security policy](https://github.com/alekpopovic/secret-contract-operator/blob/main/SECURITY.md) before granting access to other namespaces or enabling workload patches.
