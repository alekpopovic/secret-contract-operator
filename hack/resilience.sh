#!/usr/bin/env bash
# Only for a disposable three-node Kind cluster owned by the calling test.
set -euo pipefail
[[ ${KIND_CLUSTER:-} == sco-ha-* && $(kubectl config current-context) == "kind-$KIND_CLUSTER" ]]
control="$KIND_CLUSTER-control-plane"
[[ $(kind get nodes --name "$KIND_CLUSTER" | wc -l) -eq 3 ]]
[[ $(docker inspect --format '{{index .Config.Labels "io.x-k8s.kind.cluster"}}' "$control") == "$KIND_CLUSTER" ]]
[[ $(kubectl get node "$control" -o name) == "node/$control" ]]
duration=${SOAK_SECONDS:-120}
[[ $duration =~ ^[0-9]+$ && $duration -le 21600 ]]
worker=""
paused=false
restore_cluster() {
  if $paused; then docker unpause "$control" >/dev/null || true; fi
  if [[ -n $worker ]]; then kubectl uncordon "$worker" >/dev/null || true; fi
}
trap restore_cluster EXIT
k() { kubectl -n resilience "$@"; }
helm install resilience charts/secret-contract-operator -n resilience --create-namespace --wait \
  --set image.repository=example.com/secret-contract-operator,image.tag="${TEST_TAG:-beta}",allowWorkloadMutation=true \
  --set 'mutationResourceNames[0]=consumer' --set watchSharedRules=true
identity=system:serviceaccount:resilience:resilience
k auth can-i patch deployments/consumer --as="$identity" >/dev/null
for action in "patch deployments/unrelated" "update secrets" "create secrets" "delete secrets"; do
  read -r verb resource <<<"$action"
  [[ $(k auth can-i "$verb" "$resource" --as="$identity") == no ]]
done
k create deployment consumer --image=registry.k8s.io/pause:3.10 --replicas=0
k annotate deployment consumer secret-contract.io/allow-mutation=source
k create secret generic source
k apply -f - <<'YAML'
apiVersion: secrets.platform.io/v1beta1
kind: SecretContract
metadata: {name: rotation}
spec:
  secretRef: {name: source}
  workloadRefs: [{kind: Deployment, name: consumer}]
  injection: {enabled: true, managed: true, mode: EnvFrom}
  rotation: {restartOnChange: true}
YAML
k wait --for=condition=Ready=True scn/rotation --timeout=90s
lease() { k get lease 75092368.platform.io -o jsonpath='{.spec.holderIdentity}'; }
rotate() { k annotate secret source test-rotation="$(date +%s%N)" --overwrite >/dev/null; }
verify_rotation() {
  local version
  version=$(k get secret source -o jsonpath='{.metadata.resourceVersion}')
  k wait --timeout=120s --for="jsonpath={.status.workloadStatuses[0].secretVersion}=$version" scn/rotation >/dev/null
  k get deployment consumer -o json | python3 -c '
import json,sys
annotations=json.load(sys.stdin)["spec"]["template"]["metadata"]["annotations"]
assert [v for key,v in annotations.items() if key.startswith("secret-contract.io/secret-resource-version-")]==[sys.argv[1]]
' "$version"
}
old=$(lease)
worker=$(k get pod "${old%_*}" -o jsonpath='{.spec.nodeName}')
[[ $worker == "$KIND_CLUSTER-worker"* ]]
k wait --for=jsonpath='{.status.disruptionsAllowed}'=1 pdb/resilience --timeout=90s
kubectl drain "$worker" --ignore-daemonsets --pod-selector=app.kubernetes.io/instance=resilience --timeout=120s &
drain_pid=$!
rotate
wait "$drain_pid"
kubectl uncordon "$worker"
worker=""
for _ in {1..45}; do
  new=$(lease)
  [[ -n $new && $new != "$old" ]] && break
  sleep 2
done
[[ -n $new && $new != "$old" ]]
verify_rotation
k rollout status deployment/resilience --timeout=120s
echo "Drain, lease transfer and rotation verified"
paused=true
docker pause "$control" >/dev/null
sleep 20
docker unpause "$control" >/dev/null
paused=false
kubectl wait node --all --for=condition=Ready --timeout=150s
rotate
verify_rotation
echo "Control plane recovered and rotation verified"
end=$((SECONDS+duration))
count=0
while (( SECONDS < end )); do
  rotate
  verify_rotation
  count=$((count+1))
  sleep 2
done
echo "Verified $count further rotations in a ${duration}s soak"
