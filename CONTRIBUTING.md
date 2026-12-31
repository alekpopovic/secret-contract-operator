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

The release job builds Linux amd64 and arm64 images. Each image must pass the scan before publication. The job signs the multi-platform image index and the Helm OCI manifest at their immutable digests. The release includes one SBOM per architecture, `chart.txt`, `image.txt` and checksums. Run `bash hack/check-chart.sh` for positive and negative Helm cases. `make docker-buildx IMG=...` publishes to the specified registry using the active builder.

### Artifact Hub registration

After publishing a public version, a maintainer can add the Helm repository `oci://ghcr.io/alekpopovic/charts/secret-contract-operator` to Artifact Hub. The chart includes source, license and security links. For publisher verification, use the repository ID assigned by Artifact Hub and follow the [OCI metadata instructions](https://artifacthub.io/docs/topics/repositories/helm-charts/). Keep registration separate from the release workflow.

## Documentation

Install Python 3, PyYAML and MkDocs. The [documentation workflow](.github/workflows/docs.yml) rebuilds the API reference from committed CRDs and verifies the site on pushes to main and pull requests.

```sh
python3 -m venv bin/docs-env
source bin/docs-env/bin/activate
python3 -m pip install -r docs-requirements.txt
make docs-site
python3 -m http.server --bind 127.0.0.1 --directory bin/docs-site 8000
```

Visit [the local site](http://127.0.0.1:8000/). Edit field descriptions in the API types, run `make generate docs` and commit both the generated CRDs and `docs/api.md`. Keep the site free of credentials, Secret payloads and cluster-specific records.

To publish, use GitHub Actions as the [Pages source](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages) and dispatch the Documentation workflow on main. Only the manual deployment job receives Pages write permission.
