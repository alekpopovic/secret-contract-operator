# Roadmap

The [first release](docs/release.md) serves v1beta1 and v1alpha1 with alpha storage. See the [compatibility policy](docs/compatibility.md) and [capacity measurements](docs/benchmarks.md).

## Distribution and operations

- Qualify Service CA injection, certificate renewal, restricted SCC and HTTPS scraping together on a dedicated OpenShift test cluster.
- Register the public chart repository on Artifact Hub and verify publisher ownership and indexing.
- Repeat the single-manager capacity test over longer rotation cycles with API throttling, more distinct Secrets and representative schema and certificate rules. Measure steady-state memory and queue recovery.
- Test native arm64 workloads and additional Kubernetes releases as clusters become available.

## API stability

- Gather feedback on template scope, admission failure modes and migration from inline policy.
- Exercise upgrades from the first tagged version before the next minor release. Review conversion, storage migration and rollback plans before changing storage versions.
- Keep secret synchronization, credential issuance and provider-specific rotation outside the controller.
