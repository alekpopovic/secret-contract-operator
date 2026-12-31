# Roadmap

The API is v1alpha1. These are proposed milestones, with no committed release date.

## Release qualification

- Repeat the integration suite against supported distribution policies and a multi-node cluster. Exercise a node drain with the disruption budget active.
- Test the OpenShift Service CA, restricted SCC and user workload monitoring together. Verify certificate renewal without losing scrape coverage.
- Measure single-controller convergence for 10,000 contracts, memory under sustained rotation and tail latency under API throttling. Publish methodology and limits.
- Verify a maintainer-approved release end to end, including signed digests, the Helm OCI install and Artifact Hub indexing.

## API stability

- Gather feedback on template scope, admission failure modes and migration from inline policy.
- Define compatibility guarantees, deprecation windows and conversion tests before promoting the API.
- Keep secret synchronization, credential issuance and provider-specific rotation outside the controller.
