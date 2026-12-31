#!/usr/bin/env bash
# Run with a disposable Kind cluster and a separately installed ESO.
set -euo pipefail
[[ ${KIND_CLUSTER:-} == sco-ha-* && $(kubectl config current-context) == "kind-$KIND_CLUSTER" ]]
image=example.com/secret-contract-operator:v0.0.1
kind load docker-image --name "$KIND_CLUSTER" "$image"
chart=charts/secret-contract-operator
helm install contracts "$chart" -n apps --create-namespace --wait \
  --set image.repository="${image%:*}",image.tag="${image##*:}",allowWorkloadMutation=true
kubectl -n apps apply -f examples/templates.yaml
kubectl -n apps wait --for=condition=Ready=False scn/checkout --timeout=60s
kubectl -n apps apply -f - <<'YAML'
apiVersion: generators.external-secrets.io/v1alpha1
kind: Password
metadata: {name: generated}
spec: {length: 32}
---
apiVersion: external-secrets.io/v1
kind: ExternalSecret
metadata: {name: generated}
spec:
  refreshInterval: 1h
  dataFrom:
    - sourceRef:
        generatorRef:
          apiVersion: generators.external-secrets.io/v1alpha1
          kind: Password
          name: generated
---
apiVersion: secrets.platform.io/v1alpha1
kind: SecretContract
metadata: {name: generated}
spec:
  secretRef: {name: generated}
  requiredKeys: [{name: password, minLength: 16}]
  externalSecretRef: {name: generated}
  policy: {requireExternalSecretReady: true}
YAML
kubectl -n apps wait --for=condition=Ready=True scn/generated --timeout=120s
leader=$(kubectl -n apps get lease 75092368.platform.io -o jsonpath='{.spec.holderIdentity}')
kubectl -n apps delete pod "${leader%_*}" --wait=true
kubectl -n apps apply -f examples/watch.yaml
kubectl -n apps wait --for=condition=Ready=False scn/watch-smoke --timeout=75s
for _ in {1..45}; do
  holder=$(kubectl -n apps get lease 75092368.platform.io -o jsonpath='{.spec.holderIdentity}')
  [[ -n $holder && $holder != "$leader" ]] && break
  sleep 2
done
current=$(kubectl -n apps get lease 75092368.platform.io -o jsonpath='{.spec.holderIdentity}')
[[ -n $current && $current != "$leader" ]]
kubectl -n apps create secret generic watch-smoke
kubectl -n apps wait --for=condition=Ready=True scn/watch-smoke --timeout=60s
kubectl -n apps create deployment webapp --image=registry.k8s.io/pause:3.10 --replicas=0
kubectl -n apps annotate deployment webapp secret-contract.io/allow-mutation=one,two
for name in one two; do
  kubectl -n apps create secret generic "$name"
  kubectl -n apps apply -f - <<YAML
apiVersion: secrets.platform.io/v1alpha1
kind: SecretContract
metadata: {name: $name}
spec:
  secretRef: {name: $name}
  workloadRefs: [{kind: Deployment, name: webapp}]
  injection: {enabled: true, managed: true, mode: EnvFrom}
  rotation: {restartOnChange: true}
YAML
  kubectl -n apps wait --for=condition=Ready=True "scn/$name" --timeout=60s
done
for name in one two; do
  kubectl -n apps label secret "$name" smoke=updated &
done
wait
for name in one two; do
  rv=$(kubectl -n apps get secret "$name" -o jsonpath='{.metadata.resourceVersion}')
  kubectl -n apps wait --for="jsonpath={.status.workloadStatuses[0].secretVersion}=$rv" "scn/$name" --timeout=90s
done
kubectl -n apps get deployment webapp -o json | python3 -c '
import json,sys
a=json.load(sys.stdin)["spec"]["template"]["metadata"]["annotations"]
assert sum(k.startswith("secret-contract.io/secret-resource-version-") for k in a)==2'
helm upgrade contracts "$chart" -n apps --reuse-values --set workers=3 --wait
helm rollback contracts 1 -n apps --wait
kubectl -n apps rollout status deployment/contracts --timeout=90s
