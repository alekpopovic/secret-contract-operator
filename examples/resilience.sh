#!/usr/bin/env bash
set -euo pipefail
tmpdir=$(mktemp -d)
export KUBECONFIG="$tmpdir/config" KIND_CLUSTER="sco-ha-${tmpdir##*.}"
KIND_CLUSTER=${KIND_CLUSTER,,}
trap 'rm -rf "$tmpdir"' EXIT
kind create cluster --name "$KIND_CLUSTER" --config examples/kind-multi.yaml \
  --image kindest/node:v1.36.1@sha256:3489c7674813ba5d8b1a9977baea8a6e553784dab7b84759d1014dbd78f7ebd5 --wait 150s
trap 'kind delete cluster --name "$KIND_CLUSTER"; rm -rf "$tmpdir"' EXIT
image=example.com/secret-contract-operator:beta
make docker-build IMG="$image"
kind load docker-image "$image" --name "$KIND_CLUSTER"
bash hack/upgrade.sh
bash hack/resilience.sh
