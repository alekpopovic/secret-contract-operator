# 2. Require workload owner consent

**Accepted**

Adding an environment reference can grant an application access to credentials. Changing a pod template can restart an application.

Default to validation only. Require an enabled controller, scoped patch RBAC, an explicit contract policy and a workload annotation naming the approved Secret before writing. Apply additive references using an optimistic patch. Never overwrite a conflicting environment variable.

Track the workload UID and Secret resourceVersion. Record a baseline on first success. Use a name-specific restart key and resourceVersion for later rotations. Metadata-only updates can cause a rollout. Removing a contract leaves application configuration in the workload owner's control.
