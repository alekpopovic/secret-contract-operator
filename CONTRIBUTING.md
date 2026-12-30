# Contributing

Install the Go version in .go-version. Keep changes focused and add a regression test for each fix. Use generated synthetic inputs and assert on rule metadata. Never print input data, including on test failures.

```sh
go mod tidy
make generate manifests
make test
make lint
go test -race ./internal/...
helm lint charts/secret-contract-operator
make test-e2e
```

The end-to-end suite needs Docker, Kind and kubectl. Use a unique cluster name. Commit source markers, generated CRDs, DeepCopy methods and Helm assets together. Document behavior in README.md with an example. Keep key checks pure, maintain namespace isolation and explain any permission changes.

## Releases

Use semantic versions. Document breaking API and migration steps before tagging. Review changes, CI results, image findings, monitoring and rollback plans. Only maintainers should push a protected tag matching vMAJOR.MINOR.PATCH. The release workflow verifies tests, builds the image and chart, scans the image, generates a CycloneDX SBOM, publishes to GHCR and signs the immutable image digest with Cosign. GitHub release assets include the chart, image reference, checksums and SBOM.

Before promotion, verify the signature against this repository's release workflow identity and GitHub Actions OIDC issuer. Test upgrades on a disposable cluster. Back up CRDs and contracts with an approved process. Roll back the controller image or Helm release only to a version compatible with the installed schema. Deleting the CRD deletes all contracts.
