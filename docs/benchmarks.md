# Single-manager convergence

How long does it take a single active manager to update 10,000 contracts after one change? In a local Kind run, all 10,000 recorded the invalid rotation timestamp within about 66 seconds. After restoring the timestamp, all 10,000 recorded success within about 65 seconds.

| Operation | Ready | p95 (s) | p99 (s) | Last (s) |
| --- | --- | ---: | ---: | ---: |
| Create contracts | True | 61.8 | 63.8 | 64.8 |
| Invalidate timestamp | False | 61.5 | 64.5 | 65.5 |
| Restore timestamp | True | 62.0 | 64.0 | 65.0 |

The highest observed manager pod samples were 435 millicores and 202 MiB of working set. The harness reads the kubelet summary about every four seconds. Shorter peaks can go unobserved.

## Setup and interpretation

* Development build for [the capacity changes](https://github.com/alekpopovic/secret-contract-operator/commit/3226636), Go 1.27.5, Kubernetes 1.36.1 in Kind on one Linux workstation with 12 logical CPUs and about 30 GiB of RAM. One control plane and two workers shared the host.
* The [capacity settings](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/scale-values.yaml) enable one replica with 12 workers, client limits of 150 QPS and burst 200, a two-CPU limit and 1 GiB memory limit. Default deployments use lower limits.
* Six clients created batches of 100 alpha contracts in a single namespace. Each checked the same empty Secret with a 24-hour rotation age limit. Only the rotation annotation changed. No application workload was restarted.
* Each row measures elapsed wall time from the start of that operation to the Ready condition transition recorded by the manager for each contract. The first row includes creation time. The condition timestamps have one-second precision and precede API acknowledgement. Treat the numbers as approximate.
* These percentiles describe an entire queue of work. Individual reconcile latency, workload rollout time and steady-state throughput require separate measurements. This single run cannot establish a production SLO. Certificate checks, schemas, API contention, resource limits and the number of distinct Secrets can all change the results.

## Repeat the measurement

Use a fresh, disposable Kind cluster with an isolated kubeconfig. Run from the repository root with Docker, Kind, Helm, kubectl and Python 3 available. The test creates four CRDs and 10,000 contracts. The kubelet summary requires node proxy access for the test runner only. The manager does not need that access.

```sh
(
  set -eu
  tmpdir=$(mktemp -d)
  export KUBECONFIG="$tmpdir/config" KIND_CLUSTER="sco-ha-load-$$"
  trap 'rm -rf "$tmpdir"' EXIT
  kind create cluster --name "$KIND_CLUSTER" --config examples/kind-multi.yaml \
    --image kindest/node:v1.36.1@sha256:3489c7674813ba5d8b1a9977baea8a6e553784dab7b84759d1014dbd78f7ebd5 --wait 150s
  trap 'kind delete cluster --name "$KIND_CLUSTER"; rm -rf "$tmpdir"' EXIT
  image=example.com/secret-contract-operator:load
  make docker-build IMG="$image"
  kind load docker-image --name "$KIND_CLUSTER" "$image"
  helm install load charts/secret-contract-operator -n load --create-namespace \
    -f examples/scale-values.yaml --set image.repository="${image%:*}",image.tag=load --wait
  python3 hack/convergence.py
)
```

Set `ROTATION_CYCLES` to repeat the invalidation and recovery phases. Compare runs with the same configuration. For sustained tests also monitor queue depth, retries and memory over time with the [capacity dashboard](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/monitoring/capacity.json).
