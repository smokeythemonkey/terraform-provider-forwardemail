# 01: Sieve Script resource with full CRUD

**What to build:** A user can manage a **Sieve Script** on an **Alias** end-to-end with a `forwardemail_sieve_script` resource: create it, see drift on content/description/activation in plan, update it (full content replace — the API has no partial update), delete it, and import an existing script by `<domain_name>/<alias_name>/<name>`.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] API client methods for list, retrieve, create, update, and delete follow the existing `aliases.go` conventions exactly: pointer-field Params struct, form-urlencoded bodies, trimmed + validated inputs, escaped path segments, sentinel errors. List items omit `content`; retrieve includes it. The Mongo `id` is exposed as a computed attribute; resource identity is `(domain_name, alias_name, name)`.
- [ ] The broken draft client test file is rewritten from scratch against the real API shape (the current draft tests a fictional API — wrong method signatures, response fields the real API never returns). Table-driven `httptest` style like the aliases tests, covering list/retrieve/create/update/delete plus error cases: 400 active-delete, 404, and empty domain/alias/script input validation.
- [ ] Resource schema: `domain_name`, `alias_name`, `name` required with RequiresReplace (name is immutable in the API); `content` required (updates always send the full content); `description` optional; `id`, `is_active`, `is_valid` computed. Create does NOT pass `activate` — activation belongs to ticket 02.
- [ ] Read removes the resource from state on 404 and detects drift on `content`/`description`/`is_active`.
- [ ] Delete surfaces the API's active-script rejection as a clear error naming the remedy: activate a different script on the alias (via the singleton resource) or change it in the dashboard. No deactivate endpoint exists.
- [ ] Prerequisites (IMAP-enabled alias, non-catch-all, upgraded plan) are NOT pre-validated with extra reads; API errors are surfaced with added context and the prerequisites are documented in the resource docs.
- [ ] Import works via `terraform import forwardemail_sieve_script.x <domain_name>/<alias_name>/<name>`.
- [ ] Resource unit tests follow the existing `*_unit_test.go` patterns (schema, RequiresReplace); both the new resource and its client are registered in the provider; docs and examples are added.

## Comments

- Implemented on branch `feat/sieve-script-resource` (PR in preparation). All acceptance criteria are covered by unit tests; `go build`, `go vet`, `golangci-lint`, and the docs regeneration check all pass. API facts were re-verified against the forwardemail.net server repo (routes, controller, model, error phrases) before implementing. Two server quirks discovered during verification and handled: the update endpoint ignores blank descriptions (clearing is impossible via the API, so the resource fails honestly with guidance instead), and the active-delete rejection carries no machine-readable code (detected via the default-locale error message, documented in `IsSieveScriptActiveDeleteError`). Acceptance tests remain in ticket 03.
