#!/usr/bin/env bash
# Run inside a downloaded release directory. Trust only the selected upstream tag.
set -euo pipefail
version=${1:?pass the upstream vMAJOR.MINOR.PATCH tag}
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
repo=alekpopovic/secret-contract-operator
identity="https://github.com/$repo/.github/workflows/release.yml@refs/tags/$version"
identity_args=(--certificate-identity "$identity" --certificate-oidc-issuer https://token.actions.githubusercontent.com)
cosign verify-blob "${identity_args[@]}" --bundle checksums.sigstore.json SHA256SUMS
if [[ ${2:-} == --chart-only ]]; then
  chart=secret-contract-operator-${version#v}.tgz
  awk -v file="./$chart" '$2 == file { print $1 "  " file; ++n } END { if (n != 1) exit 1 }' SHA256SUMS |
    sha256sum --check --strict
  exit 0
fi
sha256sum --check --strict SHA256SUMS
if [[ ${2:-} == --assets-only ]]; then
  echo "Signed checksums and release assets verified for $version"
  exit 0
fi
image=$(cat image.txt)
chart=$(cat chart.txt)
[[ $image =~ ^ghcr\.io/alekpopovic/secret-contract-operator@sha256:[0-9a-f]{64}$ ]]
[[ $chart =~ ^ghcr\.io/alekpopovic/charts/secret-contract-operator@sha256:[0-9a-f]{64}$ ]]
cosign verify "${identity_args[@]}" "$image"
cosign verify "${identity_args[@]}" "$chart"
echo "Image, chart and release checksums verified for $version"
