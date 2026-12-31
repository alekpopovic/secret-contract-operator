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

Use semantic versions. Document breaking API and migration steps before tagging. Review changes, CI results, image findings, monitoring and rollback plans. Only maintainers should push a protected tag matching vMAJOR.MINOR.PATCH. The release workflow runs the tests, builds Linux amd64 and arm64 images and scans each one before publication. It signs and verifies the multi-platform image index and Helm OCI manifest at immutable GHCR digests. The GitHub release includes a chart, both image archives, one CycloneDX SBOM per architecture, `chart.txt`, `image.txt`, checksums and a Sigstore bundle.

Run `bash hack/check-chart.sh` for positive and negative Helm cases. The disposable suite in `examples/resilience.sh` tests an upgrade from a pinned Git revision, checks compatibility and rolls back. Use a full checkout with history. Back up CRDs and contracts with an approved process before a real upgrade. Roll back only to a controller compatible with the installed schema. Deleting a CRD deletes its resources.

Follow the [distribution guide](docs/distribution.md) to verify release downloads with `hack/verify-release.sh` against the tag's workflow identity and GitHub Actions issuer. Confirm registry pull access from outside the publishing job. The visibility of each new package may need to be set separately. `make docker-buildx IMG=...` publishes to the specified registry using the active builder.

### Artifact Hub registration

After deploying documentation, verify that [the public index](https://www.alekpopovic.com/secret-contract-operator/charts/index.yaml) and its chart download work without registry credentials. A maintainer can register the Helm repository `https://www.alekpopovic.com/secret-contract-operator/charts/` on Artifact Hub. For an independently public GHCR package, the OCI repository is `oci://ghcr.io/alekpopovic/charts/secret-contract-operator`. The chart includes source, license and security links. For publisher verification, use the repository ID assigned by Artifact Hub and follow the [metadata instructions for the selected repository type](https://artifacthub.io/docs/topics/repositories/helm-charts/). Keep registration separate from the release workflow.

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

To publish, use GitHub Actions as the [Pages source](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages) and dispatch the Documentation workflow on main after publishing the release. The build runs `bash hack/index-charts.sh` to verify stable chart downloads against their signed checksums and create a Helm repository under `charts/`. Only the manual deployment job receives Pages write permission.
