#!/usr/bin/env bash
# Read only. Set the test context, namespace and Helm release explicitly.
set -euo pipefail
: "${OPENSHIFT_CONTEXT:?set the dedicated OpenShift test context}" "${TEST_NAMESPACE:?set the test namespace}" "${RELEASE:?set the Helm release}"
ocp() { kubectl --context "$OPENSHIFT_CONTEXT" -n "$TEST_NAMESPACE" "$@"; }
ocp get clusterversion version -o name >/dev/null
ocp rollout status "deployment/$RELEASE" --timeout=120s
ocp get pods -l "app.kubernetes.io/instance=$RELEASE" -o json | python3 -c '
import json,sys
pods=json.load(sys.stdin)["items"]
assert pods
for p in pods:
    assert p["metadata"]["annotations"]["openshift.io/scc"].startswith("restricted")
    assert all(c.get("securityContext",{}).get("runAsUser",p["spec"]["securityContext"].get("runAsUser",0)) > 0 for c in p["spec"]["containers"])
'
ocp get service "$RELEASE-metrics" -o json | python3 -c '
import json,sys
assert json.load(sys.stdin)["metadata"]["annotations"]["service.beta.openshift.io/serving-cert-secret-name"]
'
ca=$(ocp get servicemonitor "$RELEASE" -o json | python3 -c '
import json,sys
e=json.load(sys.stdin)["spec"]["endpoints"][0]
assert "bearerTokenFile" not in e and e["scheme"]=="https"
assert e["authorization"]["credentials"]["name"]
assert e["tlsConfig"]["ca"]["configMap"]["key"]=="service-ca.crt"
print(e["tlsConfig"]["ca"]["configMap"]["name"])
')
ocp get configmap "$ca" -o json | python3 -c '
import json,sys
assert json.load(sys.stdin)["data"]["service-ca.crt"]
'
echo "Restricted SCC, injected service CA and ServiceMonitor settings verified"
