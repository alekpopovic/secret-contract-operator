#!/usr/bin/env bash
# Test only the dedicated upgrade release created by the disposable harness.
set -euo pipefail
[[ ${KIND_CLUSTER:-} == sco-ha-* && $(kubectl config current-context) == "kind-$KIND_CLUSTER" ]]
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
base=${BASE_REVISION:-01824f45b467630ec18c625556bc2445d6b2cdd2}
[[ $base =~ ^[0-9a-f]{40}$ ]]
repo=example.com/secret-contract-operator
git archive "$base" | tar -x -C "$tmpdir"
docker build -t "$repo:pre-beta" "$tmpdir"
kind load docker-image --name "$KIND_CLUSTER" "$repo:pre-beta"
helm install upgrade "$tmpdir/charts/secret-contract-operator" -n upgrade --create-namespace \
  --set image.repository="$repo",image.tag=pre-beta --wait
kubectl -n upgrade apply -f examples/watch.yaml
kubectl -n upgrade wait --for=condition=Ready=False scn/watch-smoke --timeout=90s
before=$(kubectl -n upgrade get scn/watch-smoke -o jsonpath='{.metadata.uid}')
# The throwaway cluster contains only the chart's CRDs from the previous test revision.
kubectl apply --server-side --force-conflicts -f config/crd/bases/
kubectl wait --for=condition=Established -f config/crd/bases/ --timeout=90s
helm package charts/secret-contract-operator --destination "$tmpdir" --version 0.1.0 --app-version beta
helm upgrade upgrade "$tmpdir"/*.tgz -n upgrade --set image.repository="$repo",watchSharedRules=true --wait
kubectl -n upgrade apply -f examples/beta.yaml
kubectl -n upgrade wait --for=condition=Ready=False scn/checkout --timeout=90s
kubectl -n upgrade create secret generic watch-smoke
kubectl -n upgrade wait --for=condition=Ready=True scn/watch-smoke --timeout=90s
helm rollback upgrade 1 -n upgrade --wait
kubectl -n upgrade delete secret watch-smoke
kubectl -n upgrade wait --for=condition=Ready=False scn/watch-smoke --timeout=90s
[[ $before == "$(kubectl -n upgrade get scn/watch-smoke -o jsonpath='{.metadata.uid}')" ]]
kubectl -n upgrade get secretcontracts.v1beta1.secrets.platform.io checkout -o name
echo 'Alpha contract identity, beta reads and reconciliation after rollback verified'
