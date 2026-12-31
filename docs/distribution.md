# Distribution and offline installation

The tag workflow runs tests before publishing. It scans both Linux platform images and checks their architectures, signs the multi-platform image index and the Helm manifest by digest, then verifies the [Cosign identity](https://docs.sigstore.dev/cosign/verifying/verify/) and GitHub Actions issuer. The GitHub release includes the packaged chart, image references, per-platform image archives, CycloneDX SBOMs and signed checksums.

## Verify before transfer

Run from a trusted checkout with the GitHub CLI and Cosign 3 installed. Use an empty destination. Verify the checksum signature and every file on the connected side before transferring them.

```sh
tag=v0.1.0
mkdir -p bin/release
gh release download "$tag" --repo alekpopovic/secret-contract-operator --dir bin/release
(cd bin/release && bash ../../hack/verify-release.sh "$tag")
```

The full check requires read access to both GHCR packages. When only GitHub release downloads are available, the following verifies all downloaded files against the signed checksum bundle. It skips the separate OCI registry lookups.

```sh
(cd bin/release && bash ../../hack/verify-release.sh "$tag" --assets-only)
```

## Public Helm repository

The [Helm index](https://www.alekpopovic.com/secret-contract-operator/charts/index.yaml) serves the same packaged chart as the GitHub release. To verify only the chart, download `SHA256SUMS` and `checksums.sigstore.json` from the corresponding release alongside it.

```sh
helm repo add secret-contract https://www.alekpopovic.com/secret-contract-operator/charts/
helm pull secret-contract/secret-contract-operator --version 0.1.0 --destination bin/release
(cd bin/release && bash ../../hack/verify-release.sh v0.1.0 --chart-only)
```

The operator image requires GHCR pull access or a private mirror of the verified archive. Check access from the cluster before installation.

## Private registry

Transfer the verified files via the approved channel. Keep the authenticated checksum list protected and check the hashes again at the destination. Choose the archive for the target nodes. For mixed architectures mirror both images as a multi-platform index, or mirror the verified original index using your registry tooling.

```sh
cd bin/release
sha256sum -c --strict SHA256SUMS
arch=amd64
tag=v0.1.0
repo=registry.example.org/platform/secret-contract-operator
docker load -i "manager-linux-$arch.tar.gz"
docker tag "ghcr.io/alekpopovic/secret-contract-operator:$tag-$arch" "$repo:$tag-$arch"
docker push "$repo:$tag-$arch"
```

Capture the destination digest from the approved registry. An individual platform image has a different digest from its parent index. Configure node pull access through the destination platform. Set `DIGEST` to the approved destination digest before running Helm. The digest takes priority over any image tag.

```sh
helm upgrade --install contracts "secret-contract-operator-${tag#v}.tgz" \
  -n apps --create-namespace -f ../../examples/disconnected-values.yaml \
  --set image.repository="$repo" --set-string image.digest="${DIGEST:?set the verified destination digest}"
```

## OpenShift

Use [the OpenShift values](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/openshift-values.yaml). Provision a dedicated scraper credential with only GET on `/metrics` through the cluster's credential manager. Set `metrics.bearerSecret` and `metrics.bearerKey` to its local reference. The ServiceMonitor uses a Secret selector to comply with [user workload monitoring restrictions](https://docs.redhat.com/en/documentation/red_hat_openshift_service_on_aws/4/html/monitoring/configuring-user-workload-monitoring). Do not reuse a manager credential. Verify service CA injection, SCC admission, live scrape health and renewal in the target cluster.
