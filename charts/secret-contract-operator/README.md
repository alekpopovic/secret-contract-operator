# Secret Contract Operator

Validate Kubernetes Secrets against application requirements. The operator watches the release namespace by default. It never writes Secrets. Workload changes require explicit consent.

See the [installation guide](https://github.com/alekpopovic/secret-contract-operator#install-with-helm), [examples](https://github.com/alekpopovic/secret-contract-operator/tree/main/examples) and [security policy](https://github.com/alekpopovic/secret-contract-operator/blob/main/SECURITY.md).

Install the four CRDs before upgrading the chart. Review RBAC, workload consent and scheduled validation before enabling mutation. Helm rollback leaves CRDs and previous workload changes in place.
