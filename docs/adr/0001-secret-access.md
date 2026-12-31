# 1. Limit Secret data in the controller

**Accepted**

The controller needs current contents for validation. Retaining every Secret in a long-lived informer increases exposure and memory use.

Watch metadata and index contracts by namespace and name. Read individual Secrets directly during reconciliation. Report rule names and fixed reasons. Exclude input bytes, parser error text and external provider messages from diagnostics. Secret creation, changes, rotation and recovery remain with the producer.

This costs a direct API read per evaluation. RBAC still allows full reads within scope. Validation outcomes can reveal information about content, so restrict rule authors and status readers. A cross-namespace check requires an exact grant and read permission.
