# Secret Contract Operator

Define the keys an application needs in a Kubernetes Secret. Each SecretContract references a Secret in its own namespace. The controller must never copy Secret contents to diagnostics or write to Secrets. Restrict contract authoring to trusted operators because validation outcomes can reveal information about data.

[Basic contract](examples/basic.yaml) · [Complete specification](config/samples/secrets_v1alpha1_secretcontract.yaml)

Keys are required and non-empty by default. A missing optional key skips its checks. For present keys, explicit nonEmpty overrides policy.failIfKeyEmpty. Lengths count bytes, patterns use Go regexp syntax (anchor for full matches). JSON accepts any JSON value, URI requires an absolute URI and PEM expects nonempty encoded blocks. Format checks do not verify credentials, connectivity or trust.

Run the standalone rule tests with `go test ./internal/contract`.

## Run locally

With a development cluster as the current context, run `make install` and `make run`. In another terminal use `kubectl apply -f examples/basic.yaml`, then `kubectl describe scn webapp-database`. Inspect Ready, SecretExists, KeysValid, missingKeys and violations. Missing Secrets fail unless policy.failIfSecretMissing is false.

A metadata-only Secret watch uses a namespace-local reverse index. The controller fetches referenced objects directly, rechecks every ten minutes and emits Events on Ready transitions. lastCheckedTime records the last changed result. No Secret payload is stored in the informer cache. RBAC for listing Secrets still grants sensitive access. Run `make test` to install envtest binaries and exercise the API.
