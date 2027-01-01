# 02: Active Script singleton resource

**What to build:** A user can manage which **Sieve Script** is the **Active Script** on an **Alias** with a `forwardemail_sieve_active_script` resource (one instance per alias). Changing `script_name` switches activation — the API silently deactivates the previous script. Destroying the resource removes it from Terraform state only, with a warning diagnostic explaining the script remains active in Forward Email.

**Blocked by:** 01 (Sieve Script resource with full CRUD) — reuses the client conventions and the list method established there.

**Status:** ready-for-agent

- [ ] An `ActivateSieveScript` client method is added following the same conventions as ticket 01, with table-driven tests covering success and error cases (404, empty input validation).
- [ ] Resource schema: `domain_name` and `alias_name` required with RequiresReplace (identity is the alias); `script_name` required — the name of the **Sieve Script** to activate.
- [ ] Create and Update both POST to the activate endpoint; changing `script_name` activates the new script and the API deactivates the previous one automatically.
- [ ] Read lists the alias's scripts and finds the one with `is_active=true` (no get-active endpoint exists; list is the source of truth). If none is active, the resource is removed from state.
- [ ] Delete removes the resource from Terraform state ONLY and emits a warning diagnostic: the script remains active in Forward Email; to deactivate, activate a different script or use the dashboard.
- [ ] Import works via `<domain_name>/<alias_name>`, reading the currently active script via list; errors if none is active.
- [ ] Resource unit tests follow the existing `*_unit_test.go` patterns; the resource is registered in the provider; docs and examples are added, including the state-only-delete caveat.
