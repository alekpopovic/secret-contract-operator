#!/usr/bin/env bash
# Exercise fan-out using an empty Secret in an isolated namespace.
set -euo pipefail
[[ ${KIND_CLUSTER:-} == sco-ha-* && $(kubectl config current-context) == "kind-$KIND_CLUSTER" ]]
n=${1:-1000}
[[ $n == 1000 || $n == 10000 ]]
kubectl -n "${LOAD_NAMESPACE:-apps}" create secret generic "load-$n" --dry-run=client -o yaml | kubectl -n "${LOAD_NAMESPACE:-apps}" apply --server-side -f -
python3 - "$n" <<'PY'
import os,concurrent.futures,json,subprocess,sys,time
n=int(sys.argv[1])
def create(i):
    obj={"apiVersion":"secrets.platform.io/v1alpha1","kind":"SecretContract","metadata":{"name":f"load-{n}-{i}","labels":{"load":str(n)}},"spec":{"secretRef":{"name":f"load-{n}"}}}
    return json.dumps(obj)
def batch(i):
    subprocess.run(["kubectl","-n",os.environ.get("LOAD_NAMESPACE","apps"),"apply","--server-side","-f","-"],input="\n".join(create(j) for j in range(i,i+100)),text=True,stdout=subprocess.DEVNULL,check=True)
start=time.monotonic()
with concurrent.futures.ThreadPoolExecutor(4) as pool:
    list(pool.map(batch,range(0,n,100)))
while time.monotonic()-start<3600:
    output=subprocess.check_output(["kubectl","-n",os.environ.get("LOAD_NAMESPACE","apps"),"get","scn","-l",f"load={n}","-o","json"])
    ready=sum(any(c["type"]=="Ready" and c["status"]=="True" for c in item.get("status",{}).get("conditions",[])) for item in json.loads(output)["items"])
    if ready==n:
        print(n, "contracts ready in",round(time.monotonic()-start,1),"seconds")
        break
    time.sleep(10)
else: sys.exit("readiness timeout")
PY
