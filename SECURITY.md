# Security

Use GitHub's private vulnerability reporting option when available, or contact the repository owner privately. Avoid public issues for undisclosed vulnerabilities. Include affected versions, permissions, impact and synthetic reproduction steps. Never attach Secret data, tokens, kubeconfigs or unfiltered logs.

## Trust boundaries

Contract authors can test arbitrary predicates against referenced data. Treat authoring as sensitive read access. Restrict read access to status, metrics and events too. A namespace grant applies to every contract author in that namespace. Do not grant remote access across trust boundaries.

The controller needs get/list/watch on Secrets. A metadata-only informer limits cached data, but the service account can still read full Secrets within RBAC scope. Use dedicated service accounts and namespace Roles. Do not grant writes to Secrets. Avoid verbose HTTP tracing and configure external audit systems to omit payloads.

Workload patches can expose credentials to containers. Keep mutation disabled unless all contract writers are authorized to administer the affected workloads. Scope patch permission to specific namespaces. Review existing environment variables and the effect of rollouts before enabling it.

Use trusted TLS for metrics and admission. Protect release tags and restrict workflow write access. Rotate credentials externally if exposure is suspected. Remove unintended workload references, disable mutation and review role bindings before restoring service.
