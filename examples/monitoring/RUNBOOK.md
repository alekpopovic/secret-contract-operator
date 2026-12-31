# Alert response

Find the contract by contract_namespace and contract. Inspect condition reasons and events. Keep Secret data out of incident records.

| Alert | Action |
|---|---|
| SecretContractOperatorMissing | Check target selection, replicas, serving certificate and scrape RBAC. Restore the endpoint before interpreting missing series. |
| SecretContractReconcileErrors | Check API connectivity, Lease holder and permissions. Resolve conflicts with other controllers. |
| SecretContractStale | Inspect queue depth, worker saturation and API throttling. Confirm the evaluation timestamp advances. |
| SecretContractNotReady | Inspect missing keys, failed rules, template availability and ESO target. Correct the producer or the contract and verify Ready. |
| SecretContractPatchFailures | Inspect workload reasons, consent, RBAC and field ownership. Verify the rollout annotation after recovery. |
| SecretContractCertificate30Days / 14Days | Schedule renewal with the certificate owner. Check the issuer and automation. |
| SecretContractCertificate7Days / 1Days | Escalate to on-call. Renew via the producer, verify expiry and confirm workloads serve the replacement. |

Proposed monthly objectives are 99.9% metrics endpoint availability and 99% of observed contracts evaluated in the preceding 15 minutes. Sample the following indicators every minute and average over the month. Count unavailable telemetry as downtime and compare against the expected contract inventory to detect absent series.

```promql
max(up{job=~".*secret-contract-operator.*"}) or vector(0)
avg((time() - secretcontract_last_evaluation_timestamp) < bool 900)
```

## Queue, leadership and token alerts

| Alert | Response |
| --- | --- |
| SecretContractJWTExpiring | Check the producer renewal schedule and confirm that the application can reload the replacement before expiration. |
| SecretContractJWTExpired | Renew through the producer and verify contract and application readiness. |
| SecretContractNoLeader | Check the Lease, controller replicas and API connectivity. A missing scrape target is handled separately. |
| SecretContractQueueStalled | Check worker saturation, stuck API calls, throttling and the oldest unprocessed work. |
| SecretContractStatusWritesFailing | Verify status RBAC and admission health. Compare evaluations with successful status writes and conflicts. |

The leader alert groups by namespace, job and service. Retain these labels or adapt the query for multiple installations. Set the JWT thresholds to fit your token lifetime. Use the [capacity dashboard](capacity.json) to distinguish a growing backlog from steady throughput. Run `python3 hack/check-alerts.py` with Docker and PyYAML to exercise every rule.
