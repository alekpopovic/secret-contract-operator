#!/usr/bin/env bash
set -euo pipefail
chart=charts/secret-contract-operator
helm lint "$chart"
for file in examples/{helm,ha,secure,openshift}-values.yaml; do
  helm template contracts "$chart" -n apps -f "$file" >/dev/null
done
ha=$(helm template contracts "$chart" -f examples/ha-values.yaml)
grep -q 'kind: PodDisruptionBudget' <<<"$ha"
grep -q 'minAvailable: 2' <<<"$ha"
grep -q 'topologySpreadConstraints:' <<<"$ha"
single=$(helm template contracts "$chart" --set replicaCount=1)
if grep -q 'kind: PodDisruptionBudget' <<<"$single"; then exit 1; fi
ocp=$(helm template contracts "$chart" -f examples/openshift-values.yaml)
grep -q 'service.beta.openshift.io/serving-cert-secret-name:' <<<"$ocp"
grep -q 'service.beta.openshift.io/inject-cabundle:' <<<"$ocp"
grep -q 'key: service-ca.crt' <<<"$ocp"
if grep -q 'runAsUser:' <<<"$ocp"; then exit 1; fi
for invalid in workers=33 replicaCount=0 metrics.serviceMonitor=true podDisruptionBudget.minAvailable=2 \
  admission.enabled=true 'remoteGrants[0]=invalid' unrecognizedField=true; do
  if helm template contracts "$chart" --set "$invalid" >/dev/null 2>&1; then
    echo "Accepted invalid chart settings ($invalid)" >&2
    exit 1
  fi
done
scoped=$(helm template contracts "$chart" --set allowWorkloadMutation=true -f examples/secure-values.yaml)
grep -q 'resourceNames:' <<<"$scoped"
grep -q -- '--require-signed-jwt' <<<"$scoped"
grep -q 'authorization:' <<<"$ocp"
if grep -q 'bearerTokenFile:' <<<"$ocp"; then exit 1; fi
digest=sha256:$(printf '%064d' 0)
pinned=$(helm template contracts "$chart" -f examples/disconnected-values.yaml --set image.tag=ignored --set-string image.digest="$digest")
grep -Fq "registry.example.org/platform/secret-contract-operator@$digest" <<<"$pinned"
if helm template contracts "$chart" -f examples/openshift-values.yaml --set metrics.bearerSecret="" >/dev/null 2>&1; then exit 1; fi
if helm template contracts "$chart" --set image.digest=incorrect >/dev/null 2>&1; then exit 1; fi
