# Secret Contract Operator

Define the keys an application needs in a Kubernetes Secret. Each SecretContract references a Secret in its own namespace. The controller must never copy Secret contents to diagnostics or write to Secrets. Restrict contract authoring to trusted operators because validation outcomes can reveal information about data.

[Basic contract](examples/basic.yaml) · [Complete specification](config/samples/secrets_v1alpha1_secretcontract.yaml)

Keys are required and non-empty by default. A missing optional key skips its checks. For present keys, explicit nonEmpty overrides policy.failIfKeyEmpty. Lengths count bytes, patterns use Go regexp syntax (anchor for full matches). JSON accepts any JSON value, URI requires an absolute URI and PEM expects nonempty encoded blocks. Format checks do not verify credentials, connectivity or trust.

Run the standalone rule tests with `go test ./internal/contract`.

## Run locally

With a development cluster as the current context, run `make install` and `make run`. In another terminal use `kubectl apply -f examples/basic.yaml`, then `kubectl describe scn webapp-database`. Inspect Ready, SecretExists, KeysValid, missingKeys and violations. Missing Secrets fail unless policy.failIfSecretMissing is false.

A metadata-only Secret watch uses a namespace-local reverse index. The controller fetches referenced objects directly, rechecks every ten minutes and emits Events on Ready transitions. lastCheckedTime records the last changed result. No Secret payload is stored in the informer cache. RBAC for listing Secrets still grants sensitive access. Run `make test` to install envtest binaries and exercise the API.

## External Secrets Operator

[Require ESO readiness](examples/external.yaml) when a Secret is populated by an ExternalSecret. Only external-secrets.io/v1 (default) and v1beta1 ExternalSecret objects in the same namespace are read. Ready=True is checked every minute when configured. Missing ESO, missing resources or read failures block Ready only with requireExternalSecretReady. Provider messages are discarded. The controller neither syncs data nor verifies that ESO targets this particular Secret.

## Workloads

[Validate several workloads](examples/workloads.yaml). Each apps/v1 Deployment, StatefulSet or DaemonSet is read at most a minute after a change under normal conditions. WorkloadsConfigured reports the result. Set policy.requireWorkloadReference to gate Ready. Every regular container must reference the Secret unless injection.enabled selects a containerName. With injection enabled choose EnvFrom, EnvVars or Volume. Otherwise any combination works. Only non-optional references count. Explicit key selections must cover all required keys. Volume checks require a mount and support Secret and projected sources. These are static reference checks only. They do not resolve subPath, environment overrides or actual application use.
