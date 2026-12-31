#!/usr/bin/env bash
# Creates its own cluster and kubeconfig. Run from the repository root.
set -euo pipefail
tmpdir=$(mktemp -d)
export KUBECONFIG="$tmpdir/config" KIND_CLUSTER="sco-ha-${tmpdir##*.}"
KIND_CLUSTER=${KIND_CLUSTER,,}
trap 'rm -rf "$tmpdir"' EXIT
kind create cluster --name "$KIND_CLUSTER" --image kindest/node:v1.36.1@sha256:3489c7674813ba5d8b1a9977baea8a6e553784dab7b84759d1014dbd78f7ebd5 --wait 120s
trap 'kind delete cluster --name "$KIND_CLUSTER"; rm -rf "$tmpdir"' EXIT
make docker-build IMG=example.com/secret-contract-operator:v0.0.1
helm install eso external-secrets --repo https://charts.external-secrets.io --version 3.0.0 \
  --namespace eso --create-namespace --wait --timeout 3m
bash hack/integration.sh
case ${LOAD:-none} in
  none) ;;
  1000|10000) bash hack/load.sh "$LOAD" ;;
  sharded) bash hack/scale.sh ;;
  *) echo "Use LOAD=none, 1000, 10000 or sharded" >&2; exit 2 ;;
esac
