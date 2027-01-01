# 03: Acceptance tests for both Sieve resources

**What to build:** `TF_ACC`-gated acceptance tests prove both resources work against the real Forward Email API: a **Sieve Script** can be created, updated, and destroyed, and the **Active Script** singleton can activate a script and switch activation to a different script on the same **Alias**.

**Blocked by:** 01 (Sieve Script resource with full CRUD), 02 (Active Script singleton resource).

**Status:** ready-for-agent

- [ ] Acceptance tests for `forwardemail_sieve_script` cover the full lifecycle: create, read, update (content and description), import, and delete.
- [ ] Acceptance tests for `forwardemail_sieve_active_script` cover create, switching `script_name` (verifying the previous script is deactivated), read, import, and the state-only delete behaviour.
- [ ] A test that destroys an active script verifies the clear error naming the remedy (activate a different script first) is surfaced.
- [ ] Tests are gated behind `TF_ACC` as usual and are skipped without it; the prerequisites — a real API key, an IMAP-enabled alias on an upgraded plan, non-catch-all — are documented in the test file and the resource docs so a runner knows what environment is needed.
- [ ] Tests clean up after themselves (sweepers or destroy-order handling that respects the cannot-delete-active constraint, e.g. activating a different script or deleting the singleton first).
