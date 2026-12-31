#!/usr/bin/env bash
# Run after the docs build. Publish only verified, stable release charts.
set -euo pipefail
root=$PWD
target=$root/bin/docs-site/charts
mkdir -p "$target"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
repo=alekpopovic/secret-contract-operator
gh api --paginate "repos/$repo/releases" \
  --jq '.[] | select(.draft == false and .prerelease == false) | .tag_name' > "$tmpdir/tags"
while IFS= read -r tag; do
  [[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || continue
  chart=secret-contract-operator-${tag#v}.tgz
  gh release download "$tag" --repo "$repo" --dir "$tmpdir/$tag" \
    --pattern "$chart" --pattern SHA256SUMS --pattern checksums.sigstore.json
  (cd "$tmpdir/$tag" && bash "$root/hack/verify-release.sh" "$tag" --chart-only)
  cp "$tmpdir/$tag/$chart" "$target/"
done < "$tmpdir/tags"
compgen -G "$target/*.tgz" >/dev/null
helm repo index "$target"
