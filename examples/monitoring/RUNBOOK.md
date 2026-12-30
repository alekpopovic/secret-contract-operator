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
