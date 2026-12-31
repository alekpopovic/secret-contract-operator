#!/usr/bin/env bash
# Ten independent namespace-scoped managers, each validating 1,000 contracts.
set -euo pipefail
[[ ${KIND_CLUSTER:-} == sco-ha-* && $(kubectl config current-context) == "kind-$KIND_CLUSTER" ]]
pids=()
for i in {1..10}; do
  helm install "scale-$i" charts/secret-contract-operator -n "scale-$i" --create-namespace --skip-crds \
    --set replicaCount=1,image.repository=example.com/secret-contract-operator,image.tag=v0.0.1 >/dev/null
done
for i in {1..10}; do
  LOAD_NAMESPACE="scale-$i" bash hack/load.sh 1000 &
  pids+=("$!")
done
status=0
for pid in "${pids[@]}"; do wait "$pid" || status=1; done
exit "$status"
