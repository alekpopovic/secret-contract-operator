"""Measure status transitions for one isolated, single-manager Kind installation."""
from concurrent.futures import ThreadPoolExecutor
import datetime
import json
import os
import subprocess
import sys
import time
from threading import Event, Thread

cluster = os.environ.get("KIND_CLUSTER", "")
namespace = "load"
count = 10000


def kube(*args, payload=None):
    return subprocess.run(["kubectl", "-n", namespace, *args], input=payload,
                          capture_output=True, text=True, check=True).stdout


def timestamp():
    return datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat()


def batch(offset):
    resources = []
    for index in range(offset, offset + 100):
        resources.append(json.dumps({
            "apiVersion": "secrets.platform.io/v1alpha1", "kind": "SecretContract",
            "metadata": {"name": f"fanout-{index}", "labels": {"test": "fanout"}},
            "spec": {"secretRef": {"name": "fanout"}, "rotation": {"maxAge": "24h"}}
        }))
    kube("create", "-f", "-", payload="\n".join(resources))


def measure(expected, start):
    while time.time() - start < 1800:
        rows = json.loads(kube("get", "scn", "-l", "test=fanout", "-o", "json"))["items"]
        times = sorted(max(0, datetime.datetime.fromisoformat(c["lastTransitionTime"].replace("Z","+00:00")).timestamp() - start)
                       for obj in rows for c in obj.get("status", {}).get("conditions", [])
                       if c["type"] == "Ready" and c["status"] == expected)
        if len(times) == count:
            print("Ready", expected, "contracts", count, "seconds p95/p99/last",
                  *(round(times[i], 1) for i in (9499, 9899, -1)), flush=True)
            return
        time.sleep(8)
    sys.exit("convergence timeout")


def sample(node, stop):
    cpu, memory = [], []
    while not stop.wait(4):
        try:
            stats = json.loads(kube("get", "--raw", f"/api/v1/nodes/{node}/proxy/stats/summary"))
            for pod in stats["pods"]:
                if pod["podRef"]["namespace"] == namespace:
                    cpu.append(pod["cpu"]["usageNanoCores"] / 1e6)
                    memory.append(pod["memory"]["workingSetBytes"] / 2**20)
        except (KeyError, subprocess.CalledProcessError):
            continue
    if cpu and memory:
        print("Sampled peak millicores/MiB", round(max(cpu)), round(max(memory)), flush=True)


if __name__ == "__main__":
    if not cluster.startswith("sco-ha-") or kube("config", "current-context").strip() != "kind-" + cluster:
        sys.exit("requires disposable sco-ha Kind context")
    pods = json.loads(kube("get", "pods", "-l", "app.kubernetes.io/instance=load", "-o", "json"))["items"]
    if len(pods) != 1:
        sys.exit("requires exactly one load manager")
    stop = Event()
    monitor = Thread(target=sample, args=(pods[0]["spec"]["nodeName"], stop), daemon=True)
    monitor.start()
    try:
        kube("create", "secret", "generic", "fanout")
        key = "secret-contract.io/rotated-at="
        kube("annotate", "secret", "fanout", key + timestamp())
        begin = time.time()
        with ThreadPoolExecutor(6) as pool:
            list(pool.map(batch, range(0, count, 100)))
        measure("True", begin)
        for _ in range(int(os.getenv("ROTATION_CYCLES", "1"))):
            for expected in ("False", "True"):
                begin = time.time()
                kube("annotate", "secret", "fanout", key + (timestamp() if expected == "True" else "invalid"), "--overwrite")
                measure(expected, begin)
    finally:
        stop.set()
        monitor.join(timeout=10)
