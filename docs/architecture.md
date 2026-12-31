# Architecture

The manager elects one active reconciler using a Kubernetes Lease. Helm scopes watches to its namespace by default. The standalone binary watches all namespaces unless configured with `--watch-namespace`. A narrower cache still requires matching RBAC.

## Reconciliation

```text
SecretContract generation ───────────┐
Secret metadata ── namespace/name ───┤
Workload metadata ── kind/name ──────┼─> queue ─> read contract
ExternalSecret metadata ─────────────┤                  │
Scheduled recheck ───────────────────┘                  v
                                               authorize reference
                                               resolve shared rules
                                                        │
                                                        v
                                             read Secret directly
                                             evaluate requirements
                                                        │
                                      ┌─────────────────┴─────────────┐
                                      v                               v
                             opted-in workload patch          record conditions,
                             after successful checks          metrics and events
```

1. A generation change or indexed dependency event enqueues the contract. The Secret informer holds metadata. Workload updates use a generation predicate. ESO discovery runs when the manager starts.
2. The controller checks namespace grants and reads any selected template or policy into a working copy. It evaluates rule restrictions before reading Secret contents. See [Secret access](adr/0001-secret-access.md) and [shared rules](adr/0003-shared-rules.md).
3. A direct API read supplies the current object. Validation checks key presence, byte lengths, formats and configured semantic checks. The controller also evaluates rotation age, ESO readiness and workload references when requested.
4. Only an explicitly enabled, authorized workload can receive an additive reference or a restart annotation. See [workload consent](adr/0002-mutation.md). A successful patch does not guarantee rollout completion.
5. Status reports the evaluated generation, condition reasons and key names. Transitions produce events. Stable results update `lastCheckedTime` at most once every five minutes, while `lastChangedTime` tracks changes in results. The status update does not increment the spec generation.

## Timing and failure modes

Simple local contracts recheck approximately every ten minutes. References to a workload, ESO, shared rules or a remote Secret shorten the interval to approximately one minute. Normal timers use up to 10% early jitter. Warning, expiration and rotation deadlines can trigger earlier checks. Delays under API throttling and queue pressure remain possible.

A read outage preserves the last valid restart baseline. The queue retries transient read errors and patch conflicts with backoff. A failed dependency can block readiness without a controller error. A missing or forbidden shared template is polled again. Install ESO before starting the manager or restart the manager after installation for its metadata watch.

## Cost and monitoring

The default client budget is 20 requests per second with a burst of 40 and two workers. Measure client throttling, queue depth, API latency and reconcile time before increasing workers. A Secret shared by many contracts causes a separate evaluation per contract. A leader change resets process-local counters and last-success gauges.

See the [monitoring runbook](https://github.com/alekpopovic/secret-contract-operator/blob/main/examples/monitoring/RUNBOOK.md) for suggested objectives, alert handling and monitoring gaps. Restrict access to telemetry and contract status.
