# 3. Give each rule set one owner

**Accepted**

Repeated contract definitions can drift. Combining multiple rule sources can silently relax a validation requirement.

Resolve one local or cluster template for key rules and one namespaced policy for behavior. Reject an inline definition when the equivalent reference is present. Resolve references before enforcing pattern restrictions. Keep the persisted contract spec unchanged.

Read shared objects directly and recheck on a timer. This avoids granting list and watch for those resources. Updates can take a minute to appear under normal load. An unavailable dependency prevents a successful evaluation. Template editors can change many contracts, so restrict their permissions.
