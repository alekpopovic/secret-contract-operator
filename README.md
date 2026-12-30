# Secret Contract Operator

Define the keys an application needs in a Kubernetes Secret. Each SecretContract references a Secret in its own namespace. The controller must never copy Secret contents to diagnostics or write to Secrets. Restrict contract authoring to trusted operators because validation outcomes can reveal information about data.

[Basic contract](examples/basic.yaml) · [Complete specification](config/samples/secrets_v1alpha1_secretcontract.yaml)

Keys are required and non-empty by default. A missing optional key skips its checks. For present keys, explicit nonEmpty overrides policy.failIfKeyEmpty. Lengths count bytes, patterns use Go regexp syntax (anchor for full matches). JSON accepts any JSON value, URI requires an absolute URI and PEM expects nonempty encoded blocks. Format checks do not verify credentials, connectivity or trust.

Run the standalone rule tests with `go test ./internal/contract`.
