# API reference

Generated from the served Kubernetes CRDs by `make docs`. Each required field applies when its parent is present. Array entries use `[]`. The controller owns status.

## SecretContract v1alpha1

`secrets.platform.io/v1alpha1` · Namespaced · `secretcontracts`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | spec defines the desired state of SecretContract<br>CEL check <code>!has(self.policy) &#124;&#124; !has(self.policy.requireExternalSecretReady) &#124;&#124; !self.policy.requireExternalSecretReady &#124;&#124; has(self.externalSecretRef)</code><br>CEL check <code>!has(self.rotation) &#124;&#124; !has(self.rotation.restartOnChange) &#124;&#124; !self.rotation.restartOnChange &#124;&#124; (has(self.workloadRefs) &amp;&amp; size(self.workloadRefs)&gt;0)</code><br>CEL check <code>!has(self.injection) &#124;&#124; !has(self.injection.managed) &#124;&#124; !self.injection.managed &#124;&#124; (self.injection.enabled &amp;&amp; self.injection.mode in &#91;&#x27;EnvVars&#x27;,&#x27;EnvFrom&#x27;&#93; &amp;&amp; has(self.workloadRefs) &amp;&amp; size(self.workloadRefs)&gt;0)</code><br>CEL check <code>!has(self.templateRef) &#124;&#124; !has(self.requiredKeys) &#124;&#124; size(self.requiredKeys) == 0</code><br>CEL check <code>!has(self.policyRef) &#124;&#124; !has(self.policy)</code> |
| `spec.externalSecretRef` | object | No | externalSecretRef optionally references an ExternalSecret-like object to check for readiness. The operator uses unstructured objects for this integration and does not import provider APIs. |
| `spec.externalSecretRef.apiVersion` | string | No | apiVersion is the API version of the ExternalSecret-like object.<br>Default `"external-secrets.io/v1"` |
| `spec.externalSecretRef.kind` | string | No | kind is the kind of the ExternalSecret-like object.<br>Default `"ExternalSecret"` |
| `spec.externalSecretRef.name` | string | Yes | name is the ExternalSecret-like object name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `spec.injection` | object | No | injection configures optional workload reference validation or mutation. Validation-only behavior is the default. |
| `spec.injection.containerName` | string | No | containerName scopes validation or mutation to one container. If empty, all containers are checked. |
| `spec.injection.enabled` | boolean | No | enabled controls whether workload injection checks are enabled.<br>Default `false` |
| `spec.injection.managed` | boolean | No | managed controls whether the operator may patch workload env or envFrom references. If false, behavior is validation-only.<br>Default `false` |
| `spec.injection.mode` | string | No | mode is the expected workload Secret reference mode.<br>Default `"None"`<br>One of `None`, `EnvFrom`, `EnvVars`, `Volume` |
| `spec.policy` | object | No | policy configures high-level validation behavior. |
| `spec.policy.failIfKeyEmpty` | boolean | No | failIfKeyEmpty marks the contract invalid when a required key has an empty value.<br>Default `true` |
| `spec.policy.failIfSecretMissing` | boolean | No | failIfSecretMissing marks the contract invalid when the referenced Secret does not exist.<br>Default `true` |
| `spec.policy.requireExternalSecretReady` | boolean | No | requireExternalSecretReady marks the contract invalid when externalSecretRef is not ready.<br>Default `false` |
| `spec.policy.requireWorkloadReference` | boolean | No | requireWorkloadReference marks the contract invalid when workload references are not configured.<br>Default `false` |
| `spec.policyRef` | object | No | Use a SecretContractPolicy from this namespace instead of inline policy. |
| `spec.policyRef.name` | string | Yes | Name of a policy in the contract namespace.<br>Min length <code>1</code> |
| `spec.requiredKeys` | object[] | No | requiredKeys defines the Secret keys and rules this contract validates.<br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |
| `spec.rotation` | object | No | rotation configures optional rotation checks and opt-in workload restarts. Restart annotations must use Secret metadata such as resourceVersion, not Secret data hashes.<br>CEL check <code>!has(self.maxAge) &#124;&#124; duration(self.maxAge) &gt; duration(&#x27;0s&#x27;)</code> |
| `spec.rotation.maxAge` | string | No | maxAge is the maximum allowed age since the last known rotation. |
| `spec.rotation.restartAnnotation` | string | No | restartAnnotation is the workload pod-template annotation used for opt-in restarts. The default key is suffixed with a digest of the Secret name. The value is the Secret resourceVersion.<br>Default `"secret-contract.io/secret-resource-version"` |
| `spec.rotation.restartOnChange` | boolean | No | restartOnChange controls whether referenced workloads may be restarted when the Secret changes.<br>Default `false` |
| `spec.rotation.rotatedAtAnnotation` | string | No | rotatedAtAnnotation identifies the producer-managed timestamp read by the controller.<br>Default `"secret-contract.io/rotated-at"` |
| `spec.secretRef` | object | Yes | secretRef references the Kubernetes Secret that must satisfy this contract. Cross-namespace validation requires a specific administrator grant. |
| `spec.secretRef.name` | string | Yes | name is the local Kubernetes Secret name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `spec.secretRef.namespace` | string | No | namespace allows explicitly authorized read-only checks.<br>Max length <code>63</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?$</code> |
| `spec.secretType` | string | No | Expected Kubernetes Secret type. |
| `spec.templateRef` | object | No | Select a shared key rule set instead of inline requiredKeys. |
| `spec.templateRef.kind` | string | No | Choose the local namespace or cluster scope.<br>Default `"SecretContractTemplate"`<br>One of `SecretContractTemplate`, `ClusterSecretContractTemplate` |
| `spec.templateRef.name` | string | Yes | Name of the selected rule template.<br>Min length <code>1</code> |
| `spec.workloadRefs` | object[] | No | workloadRefs optionally identifies workloads that should reference this Secret.<br>Max items <code>32</code> |
| `spec.workloadRefs[].apiVersion` | string | No | apiVersion is the workload API version.<br>Default `"apps/v1"` |
| `spec.workloadRefs[].kind` | string | Yes | kind is the supported workload kind.<br>Default `"Deployment"`<br>One of `Deployment`, `StatefulSet`, `DaemonSet` |
| `spec.workloadRefs[].name` | string | Yes | name is the workload name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `status` | object | No | status defines the observed state of SecretContract |
| `status.conditions` | object[] | No | conditions represent the current state of the SecretContract resource. Each condition has a unique type and reflects the status of a specific aspect of the resource. The status of each condition is one of True, False, or Unknown. |
| `status.conditions[].lastTransitionTime` | string | Yes | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable.<br>Format <code>date-time</code> |
| `status.conditions[].message` | string | Yes | message is a human readable message indicating details about the transition. This may be an empty string.<br>Max length <code>32768</code> |
| `status.conditions[].observedGeneration` | integer | No | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance.<br>Format <code>int64</code><br>Minimum <code>0</code> |
| `status.conditions[].reason` | string | Yes | reason contains a programmatic identifier indicating the reason for the condition&#x27;s last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty.<br>Min length <code>1</code><br>Max length <code>1024</code><br>Pattern <code>^&#91;A-Za-z&#93;(&#91;A-Za-z0-9&#95;,:&#93;&#42;&#91;A-Za-z0-9&#95;&#93;)?$</code> |
| `status.conditions[].status` | string | Yes | status of the condition, one of True, False, Unknown.<br>One of `True`, `False`, `Unknown` |
| `status.conditions[].type` | string | Yes | type of condition in CamelCase or in foo.example.com/CamelCase.<br>Max length <code>316</code><br>Pattern <code>^(&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;/)?((&#91;A-Za-z0-9&#93;&#91;-A-Za-z0-9&#95;.&#93;&#42;)?&#91;A-Za-z0-9&#93;)$</code> |
| `status.externalSecretStatus` | object | No | externalSecretStatus describes the optional ExternalSecret-like object status. |
| `status.externalSecretStatus.message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.externalSecretStatus.name` | string | Yes | name is the ExternalSecret-like object name. |
| `status.externalSecretStatus.ready` | boolean | Yes | ready indicates whether the ExternalSecret-like object is ready. |
| `status.externalSecretStatus.reason` | string | No | reason is a short machine-readable reason. |
| `status.lastChangedTime` | string | No | LastChangedTime records changes to validation results.<br>Format <code>date-time</code> |
| `status.lastCheckedTime` | string | No | lastCheckedTime records a completed evaluation. Unchanged results update at most once every five minutes.<br>Format <code>date-time</code> |
| `status.missingKeys` | string[] | No | missingKeys contains required key names that were not present. |
| `status.observedGeneration` | integer | No | observedGeneration is the most recent generation observed by the controller.<br>Format <code>int64</code> |
| `status.secretName` | string | No | secretName is the referenced Secret name observed by the controller. |
| `status.violations` | object[] | No | violations describes contract validation failures. Secret values must never be included. |
| `status.violations[].key` | string | No | key is the Secret key name associated with the violation. |
| `status.violations[].message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.violations[].reason` | string | Yes | reason is a short machine-readable reason.<br>Min length <code>1</code> |
| `status.violations[].rule` | string | Yes | rule is the rule that failed.<br>Min length <code>1</code> |
| `status.workloadStatuses` | object[] | No | workloadStatuses describes referenced workload validation state. |
| `status.workloadStatuses[].apiVersion` | string | Yes | apiVersion is the workload API version. |
| `status.workloadStatuses[].configured` | boolean | Yes | configured indicates whether the workload references the Secret as required. |
| `status.workloadStatuses[].kind` | string | Yes | kind is the workload kind.<br>One of `Deployment`, `StatefulSet`, `DaemonSet` |
| `status.workloadStatuses[].message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.workloadStatuses[].name` | string | Yes | name is the workload name. |
| `status.workloadStatuses[].reason` | string | No | reason is a short machine-readable reason. |
| `status.workloadStatuses[].secretVersion` | string | No | Last valid Secret resourceVersion processed for opt-in restarts. |
| `status.workloadStatuses[].workloadUID` | string | No | Workload identity associated with the last processed Secret version. |

## SecretContract v1beta1

`secrets.platform.io/v1beta1` · Namespaced · `secretcontracts`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | spec defines the desired state of SecretContract<br>CEL check <code>!has(self.policy) &#124;&#124; !has(self.policy.requireExternalSecretReady) &#124;&#124; !self.policy.requireExternalSecretReady &#124;&#124; has(self.externalSecretRef)</code><br>CEL check <code>!has(self.rotation) &#124;&#124; !has(self.rotation.restartOnChange) &#124;&#124; !self.rotation.restartOnChange &#124;&#124; (has(self.workloadRefs) &amp;&amp; size(self.workloadRefs)&gt;0)</code><br>CEL check <code>!has(self.injection) &#124;&#124; !has(self.injection.managed) &#124;&#124; !self.injection.managed &#124;&#124; (self.injection.enabled &amp;&amp; self.injection.mode in &#91;&#x27;EnvVars&#x27;,&#x27;EnvFrom&#x27;&#93; &amp;&amp; has(self.workloadRefs) &amp;&amp; size(self.workloadRefs)&gt;0)</code><br>CEL check <code>!has(self.templateRef) &#124;&#124; !has(self.requiredKeys) &#124;&#124; size(self.requiredKeys) == 0</code><br>CEL check <code>!has(self.policyRef) &#124;&#124; !has(self.policy)</code> |
| `spec.externalSecretRef` | object | No | externalSecretRef optionally references an ExternalSecret-like object to check for readiness. The operator uses unstructured objects for this integration and does not import provider APIs. |
| `spec.externalSecretRef.apiVersion` | string | No | apiVersion is the API version of the ExternalSecret-like object.<br>Default `"external-secrets.io/v1"` |
| `spec.externalSecretRef.kind` | string | No | kind is the kind of the ExternalSecret-like object.<br>Default `"ExternalSecret"` |
| `spec.externalSecretRef.name` | string | Yes | name is the ExternalSecret-like object name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `spec.injection` | object | No | injection configures optional workload reference validation or mutation. Validation-only behavior is the default. |
| `spec.injection.containerName` | string | No | containerName scopes validation or mutation to one container. If empty, all containers are checked. |
| `spec.injection.enabled` | boolean | No | enabled controls whether workload injection checks are enabled.<br>Default `false` |
| `spec.injection.managed` | boolean | No | managed controls whether the operator may patch workload env or envFrom references. If false, behavior is validation-only.<br>Default `false` |
| `spec.injection.mode` | string | No | mode is the expected workload Secret reference mode.<br>Default `"None"`<br>One of `None`, `EnvFrom`, `EnvVars`, `Volume` |
| `spec.policy` | object | No | policy configures high-level validation behavior. |
| `spec.policy.failIfKeyEmpty` | boolean | No | failIfKeyEmpty marks the contract invalid when a required key has an empty value.<br>Default `true` |
| `spec.policy.failIfSecretMissing` | boolean | No | failIfSecretMissing marks the contract invalid when the referenced Secret does not exist.<br>Default `true` |
| `spec.policy.requireExternalSecretReady` | boolean | No | requireExternalSecretReady marks the contract invalid when externalSecretRef is not ready.<br>Default `false` |
| `spec.policy.requireWorkloadReference` | boolean | No | requireWorkloadReference marks the contract invalid when workload references are not configured.<br>Default `false` |
| `spec.policyRef` | object | No | Use a SecretContractPolicy from this namespace instead of inline policy. |
| `spec.policyRef.name` | string | Yes | Name of a policy in the contract namespace.<br>Min length <code>1</code> |
| `spec.requiredKeys` | object[] | No | requiredKeys defines the Secret keys and rules this contract validates.<br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |
| `spec.rotation` | object | No | rotation configures optional rotation checks and opt-in workload restarts. Restart annotations must use Secret metadata such as resourceVersion, not Secret data hashes.<br>CEL check <code>!has(self.maxAge) &#124;&#124; duration(self.maxAge) &gt; duration(&#x27;0s&#x27;)</code> |
| `spec.rotation.maxAge` | string | No | maxAge is the maximum allowed age since the last known rotation. |
| `spec.rotation.restartAnnotation` | string | No | restartAnnotation is the workload pod-template annotation used for opt-in restarts. The default key is suffixed with a digest of the Secret name. The value is the Secret resourceVersion.<br>Default `"secret-contract.io/secret-resource-version"` |
| `spec.rotation.restartOnChange` | boolean | No | restartOnChange controls whether referenced workloads may be restarted when the Secret changes.<br>Default `false` |
| `spec.rotation.rotatedAtAnnotation` | string | No | rotatedAtAnnotation identifies the producer-managed timestamp read by the controller.<br>Default `"secret-contract.io/rotated-at"` |
| `spec.secretRef` | object | Yes | secretRef references the Kubernetes Secret that must satisfy this contract. Cross-namespace validation requires a specific administrator grant. |
| `spec.secretRef.name` | string | Yes | name is the local Kubernetes Secret name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `spec.secretRef.namespace` | string | No | namespace allows explicitly authorized read-only checks.<br>Max length <code>63</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?$</code> |
| `spec.secretType` | string | No | Expected Kubernetes Secret type. |
| `spec.templateRef` | object | No | Select a shared key rule set instead of inline requiredKeys. |
| `spec.templateRef.kind` | string | No | Choose the local namespace or cluster scope.<br>Default `"SecretContractTemplate"`<br>One of `SecretContractTemplate`, `ClusterSecretContractTemplate` |
| `spec.templateRef.name` | string | Yes | Name of the selected rule template.<br>Min length <code>1</code> |
| `spec.workloadRefs` | object[] | No | workloadRefs optionally identifies workloads that should reference this Secret.<br>Max items <code>32</code> |
| `spec.workloadRefs[].apiVersion` | string | No | apiVersion is the workload API version.<br>Default `"apps/v1"` |
| `spec.workloadRefs[].kind` | string | Yes | kind is the supported workload kind.<br>Default `"Deployment"`<br>One of `Deployment`, `StatefulSet`, `DaemonSet` |
| `spec.workloadRefs[].name` | string | Yes | name is the workload name.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;$</code> |
| `status` | object | No | status defines the observed state of SecretContract |
| `status.conditions` | object[] | No | conditions represent the current state of the SecretContract resource. Each condition has a unique type and reflects the status of a specific aspect of the resource. The status of each condition is one of True, False, or Unknown. |
| `status.conditions[].lastTransitionTime` | string | Yes | lastTransitionTime is the last time the condition transitioned from one status to another. This should be when the underlying condition changed. If that is not known, then using the time when the API field changed is acceptable.<br>Format <code>date-time</code> |
| `status.conditions[].message` | string | Yes | message is a human readable message indicating details about the transition. This may be an empty string.<br>Max length <code>32768</code> |
| `status.conditions[].observedGeneration` | integer | No | observedGeneration represents the .metadata.generation that the condition was set based upon. For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date with respect to the current state of the instance.<br>Format <code>int64</code><br>Minimum <code>0</code> |
| `status.conditions[].reason` | string | Yes | reason contains a programmatic identifier indicating the reason for the condition&#x27;s last transition. Producers of specific condition types may define expected values and meanings for this field, and whether the values are considered a guaranteed API. The value should be a CamelCase string. This field may not be empty.<br>Min length <code>1</code><br>Max length <code>1024</code><br>Pattern <code>^&#91;A-Za-z&#93;(&#91;A-Za-z0-9&#95;,:&#93;&#42;&#91;A-Za-z0-9&#95;&#93;)?$</code> |
| `status.conditions[].status` | string | Yes | status of the condition, one of True, False, Unknown.<br>One of `True`, `False`, `Unknown` |
| `status.conditions[].type` | string | Yes | type of condition in CamelCase or in foo.example.com/CamelCase.<br>Max length <code>316</code><br>Pattern <code>^(&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?(&#92;.&#91;a-z0-9&#93;(&#91;-a-z0-9&#93;&#42;&#91;a-z0-9&#93;)?)&#42;/)?((&#91;A-Za-z0-9&#93;&#91;-A-Za-z0-9&#95;.&#93;&#42;)?&#91;A-Za-z0-9&#93;)$</code> |
| `status.externalSecretStatus` | object | No | externalSecretStatus describes the optional ExternalSecret-like object status. |
| `status.externalSecretStatus.message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.externalSecretStatus.name` | string | Yes | name is the ExternalSecret-like object name. |
| `status.externalSecretStatus.ready` | boolean | Yes | ready indicates whether the ExternalSecret-like object is ready. |
| `status.externalSecretStatus.reason` | string | No | reason is a short machine-readable reason. |
| `status.lastChangedTime` | string | No | LastChangedTime records changes to validation results.<br>Format <code>date-time</code> |
| `status.lastCheckedTime` | string | No | lastCheckedTime records a completed evaluation. Unchanged results update at most once every five minutes.<br>Format <code>date-time</code> |
| `status.missingKeys` | string[] | No | missingKeys contains required key names that were not present. |
| `status.observedGeneration` | integer | No | observedGeneration is the most recent generation observed by the controller.<br>Format <code>int64</code> |
| `status.secretName` | string | No | secretName is the referenced Secret name observed by the controller. |
| `status.violations` | object[] | No | violations describes contract validation failures. Secret values must never be included. |
| `status.violations[].key` | string | No | key is the Secret key name associated with the violation. |
| `status.violations[].message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.violations[].reason` | string | Yes | reason is a short machine-readable reason.<br>Min length <code>1</code> |
| `status.violations[].rule` | string | Yes | rule is the rule that failed.<br>Min length <code>1</code> |
| `status.workloadStatuses` | object[] | No | workloadStatuses describes referenced workload validation state. |
| `status.workloadStatuses[].apiVersion` | string | Yes | apiVersion is the workload API version. |
| `status.workloadStatuses[].configured` | boolean | Yes | configured indicates whether the workload references the Secret as required. |
| `status.workloadStatuses[].kind` | string | Yes | kind is the workload kind.<br>One of `Deployment`, `StatefulSet`, `DaemonSet` |
| `status.workloadStatuses[].message` | string | No | message is a human-readable explanation. It must never include Secret values. |
| `status.workloadStatuses[].name` | string | Yes | name is the workload name. |
| `status.workloadStatuses[].reason` | string | No | reason is a short machine-readable reason. |
| `status.workloadStatuses[].secretVersion` | string | No | Last valid Secret resourceVersion processed for opt-in restarts. |
| `status.workloadStatuses[].workloadUID` | string | No | Workload identity associated with the last processed Secret version. |

## ClusterSecretContractTemplate v1alpha1

`secrets.platform.io/v1alpha1` · Cluster · `clustersecretcontracttemplates`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | TemplateSpec defines reusable key requirements. |
| `spec.requiredKeys` | object[] | Yes | Key rules copied into the in-memory validation request.<br>Min items <code>1</code><br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |

## ClusterSecretContractTemplate v1beta1

`secrets.platform.io/v1beta1` · Cluster · `clustersecretcontracttemplates`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | TemplateSpec defines reusable key requirements. |
| `spec.requiredKeys` | object[] | Yes | Key rules copied into the in-memory validation request.<br>Min items <code>1</code><br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |

## SecretContractPolicy v1alpha1

`secrets.platform.io/v1alpha1` · Namespaced · `secretcontractpolicies`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | ValidationPolicy configures high-level behavior flags. |
| `spec.failIfKeyEmpty` | boolean | No | failIfKeyEmpty marks the contract invalid when a required key has an empty value.<br>Default `true` |
| `spec.failIfSecretMissing` | boolean | No | failIfSecretMissing marks the contract invalid when the referenced Secret does not exist.<br>Default `true` |
| `spec.requireExternalSecretReady` | boolean | No | requireExternalSecretReady marks the contract invalid when externalSecretRef is not ready.<br>Default `false` |
| `spec.requireWorkloadReference` | boolean | No | requireWorkloadReference marks the contract invalid when workload references are not configured.<br>Default `false` |

## SecretContractPolicy v1beta1

`secrets.platform.io/v1beta1` · Namespaced · `secretcontractpolicies`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | ValidationPolicy configures high-level behavior flags. |
| `spec.failIfKeyEmpty` | boolean | No | failIfKeyEmpty marks the contract invalid when a required key has an empty value.<br>Default `true` |
| `spec.failIfSecretMissing` | boolean | No | failIfSecretMissing marks the contract invalid when the referenced Secret does not exist.<br>Default `true` |
| `spec.requireExternalSecretReady` | boolean | No | requireExternalSecretReady marks the contract invalid when externalSecretRef is not ready.<br>Default `false` |
| `spec.requireWorkloadReference` | boolean | No | requireWorkloadReference marks the contract invalid when workload references are not configured.<br>Default `false` |

## SecretContractTemplate v1alpha1

`secrets.platform.io/v1alpha1` · Namespaced · `secretcontracttemplates`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | TemplateSpec defines reusable key requirements. |
| `spec.requiredKeys` | object[] | Yes | Key rules copied into the in-memory validation request.<br>Min items <code>1</code><br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |

## SecretContractTemplate v1beta1

`secrets.platform.io/v1beta1` · Namespaced · `secretcontracttemplates`

| Field | Type | Required | Meaning and constraints |
| --- | --- | --- | --- |
| `spec` | object | Yes | TemplateSpec defines reusable key requirements. |
| `spec.requiredKeys` | object[] | Yes | Key rules copied into the in-memory validation request.<br>Min items <code>1</code><br>Max items <code>128</code><br>CEL check <code>!has(self.minLength) &#124;&#124; !has(self.maxLength) &#124;&#124; self.minLength &lt;= self.maxLength</code><br>CEL check <code>!has(self.warnBefore) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.warnBefore) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.minRemaining) &#124;&#124; (self.format in &#91;&#x27;TLSCertificate&#x27;,&#x27;JWT&#x27;&#93; &amp;&amp; duration(self.minRemaining) &gt; duration(&#x27;0s&#x27;))</code><br>CEL check <code>!has(self.requiredFields) &#124;&#124; self.format in &#91;&#x27;JSON&#x27;,&#x27;YAML&#x27;&#93;</code> |
| `spec.requiredKeys[].allowedHosts` | string[] | No | Allow only these exact URI hostnames without ports, compared case-insensitively. |
| `spec.requiredKeys[].allowedSchemes` | string[] | No | Allow only these absolute URI schemes, compared case-insensitively. |
| `spec.requiredKeys[].format` | string | No | format is an optional semantic value format check.<br>Default `"None"`<br>One of `None`, `JSON`, `URI`, `PEM`, `TLSCertificate`, `JWT`, `YAML`, `DockerConfigJSON`, `SSH`, `ConnectionString` |
| `spec.requiredKeys[].jsonSchema` | string | No | Inline JSON Schema. Remote references are disabled.<br>Max length <code>8192</code> |
| `spec.requiredKeys[].jwt` | object | No | JWTChecks selects claims and an optional pinned public verification key. |
| `spec.requiredKeys[].jwt.audience` | string | No | Require this audience among the token audiences. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.issuer` | string | No | Require the exact issuer claim. Authentication also requires publicKey. |
| `spec.requiredKeys[].jwt.publicKey` | string | No | Public PKIX PEM only. Never put signing material in a contract. |
| `spec.requiredKeys[].jwt.requireIssuedAt` | boolean | No | Require a valid issuance time and reject future issuance. |
| `spec.requiredKeys[].jwt.requireNotBefore` | boolean | No | Require a valid not-before timestamp. |
| `spec.requiredKeys[].jwt.requiredClaims` | string[] | No | Additional claim names required to be present and non-null.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>128</code> |
| `spec.requiredKeys[].jwt.subject` | string | No | Require a specific subject. |
| `spec.requiredKeys[].maxLength` | integer | No | maxLength is the maximum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minLength` | integer | No | minLength is the minimum allowed value length in bytes.<br>Format <code>int32</code><br>Minimum <code>0</code> |
| `spec.requiredKeys[].minRemaining` | string | No | Reject certificates or tokens at or below this remaining lifetime. |
| `spec.requiredKeys[].name` | string | Yes | name is the Secret key name to validate.<br>Min length <code>1</code><br>Max length <code>253</code><br>Pattern <code>^&#91;A-Za-z0-9&#95;.-&#93;+$</code> |
| `spec.requiredKeys[].nonEmpty` | boolean | No | nonEmpty controls whether the key value must be non-empty when present. Defaults to policy.failIfKeyEmpty (true). |
| `spec.requiredKeys[].pattern` | string | No | pattern is an optional regular expression the value must match.<br>Max length <code>1024</code> |
| `spec.requiredKeys[].required` | boolean | No | required controls whether the key must exist.<br>Default `true` |
| `spec.requiredKeys[].requiredFields` | string[] | No | Non-null nested object fields separated by dots.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>256</code> |
| `spec.requiredKeys[].requiresKeys` | string[] | No | Other Secret keys that must exist when this key is present.<br>Max items <code>32</code><br>Min length <code>1</code><br>Max length <code>253</code> |
| `spec.requiredKeys[].tls` | object | No | TLSChecks selects certificate validation beyond checking dates. |
| `spec.requiredKeys[].tls.caKey` | string | No | Key name containing trusted CA certificates in this Secret. Setting it enables chain verification. |
| `spec.requiredKeys[].tls.checkChainExpiry` | boolean | No | Include supplied intermediate certificates in lifetime checks. |
| `spec.requiredKeys[].tls.hostname` | string | No | Check the leaf certificate against this DNS name or IP address. |
| `spec.requiredKeys[].tls.privateKey` | string | No | Key name in this Secret containing the private key to match with the leaf certificate. |
| `spec.requiredKeys[].tls.verifyChain` | boolean | No | Verify the chain for server authentication using system roots unless caKey is set. |
| `spec.requiredKeys[].warnBefore` | string | No | warnBefore requests an early warning for TLSCertificate or JWT expiration. |
