# Sieve scripts support

Status: ready-for-agent

Design spec for adding Sieve script management to the provider: API client methods in `internal/forwardemail/sieve_scripts.go`, a `forwardemail_sieve_script` resource, and a `forwardemail_sieve_active_script` singleton resource. Produced by a grill-with-docs design session; implementation happens in a separate session executing against this spec.

## Domain language

See `GLOSSARY.md` (repo root): **Domain** → **Alias** → **Sieve Script**; at most one **Active Script** per **Alias**.

## API facts (authoritative)

The public docs (https://forwardemail.net/en/email-api) do NOT document sieve. The authoritative reference is the open-source server repo:

- Routes: https://github.com/forwardemail/forwardemail.net/blob/master/routes/api/v1/index.js#L745-L793
- Controller: https://github.com/forwardemail/forwardemail.net/blob/master/app/controllers/api/v1/sieve.js
- Model: https://github.com/forwardemail/forwardemail.net/blob/master/app/models/sieve-scripts.js

### Endpoints (API-token auth: Basic Auth username = API key, empty password — same as the existing client)

Base path: `/v1/domains/:domain_id/aliases/:alias_id/sieve`. `:domain_id`, `:alias_id` and `:script_id` each accept a name OR the Mongo ID, so the existing name-in-path convention works.

| Operation | Method & path | Body | Notes |
| --- | --- | --- | --- |
| List | `GET` base | — | items OMIT `content` |
| Create | `POST` base | `name` (req), `content` (req), `description`, `activate` | server validates syntax + security; duplicate name → 400; per-alias script limit |
| Retrieve | `GET` base/:script_id | — | includes `content` |
| Update | `PUT` base/:script_id | `content` (REQUIRED, full replace), `description`, `activate` | name NOT updatable; can only SET `is_active=true`, never false |
| Delete | `DELETE` base/:script_id | — | 400 `SIEVE_CANNOT_DELETE_ACTIVE` if the script is active |
| Activate | `POST` base/:script_id/activate | — | silently deactivates all other scripts on the alias |

There is NO deactivate endpoint and NO get-active-script endpoint in the API-token routes. The only way a script stops being active is another script being activated.

### Server-enforced constraints (surface as 400s)

- alias must have `has_imap` true (`SIEVE_REQUIRES_IMAP`)
- catch-all aliases (name `*` or starting with `*@`) rejected (`SIEVE_NOT_ALLOWED_FOR_CATCHALL`)
- content ≤ 64 KiB; name ≤ 128 chars, no control characters, no `/` or `\`
- duplicate script name per alias rejected (`SIEVE_SCRIPT_NAME_EXISTS`)
- per-alias script count limit (`config.sieve.maxScripts`)
- domain must be on an upgraded plan (`ensureUpgradedPlan` middleware)

### Response shapes

Retrieve: `object`, `id`, `name`, `content` (retrieve only — list/create/update omit it), `description`, `is_active`, `is_valid`, `required_capabilities`, `security_warnings`, `validation_errors`, `stats`, `created_at`, `updated_at`.
Delete: `{object, id, deleted: true}`. Activate: `{object, id, name, is_active}`.

## Resource 1: `forwardemail_sieve_script`

Identity: `(domain_name, alias_name, name)`. The Mongo `id` is a computed attribute.

Schema:

- `domain_name`: string, required, RequiresReplace
- `alias_name`: string, required, RequiresReplace
- `name`: string, required, RequiresReplace (immutable in the API)
- `content`: string, required (full script source; updates always send the full content — the API has no partial update)
- `description`: string, optional
- `id`: string, computed
- `is_active`: bool, computed (read-only observability; activation is managed by `forwardemail_sieve_active_script`)
- `is_valid`: bool, computed

Behavior:

- **Create**: POST with `name`/`content`/`description`. Do NOT pass `activate` — activation belongs to the singleton resource.
- **Read**: GET retrieve; 404 → remove from state. Detects drift on `content`/`description`/`is_active`.
- **Update**: PUT with the full current `content` plus `description`.
- **Delete**: DELETE. If the API returns `SIEVE_CANNOT_DELETE_ACTIVE`, fail with a clear error naming the remedy: activate a different script on the alias (via the singleton resource) or change it in the dashboard. No deactivate endpoint exists.
- **Import**: `terraform import forwardemail_sieve_script.x <domain_name>/<alias_name>/<name>`.

Prerequisites (IMAP-enabled alias, non-catch-all, upgraded plan): do NOT pre-validate with extra reads; surface API errors with added context and document the prerequisites in the resource docs.

## Resource 2: `forwardemail_sieve_active_script` (singleton per alias)

Identity: `(domain_name, alias_name)`. One instance per alias manages which script is the **Active Script**.

Schema:

- `domain_name`: string, required, RequiresReplace
- `alias_name`: string, required, RequiresReplace
- `script_name`: string, required (name of the **Sieve Script** to activate)

Behavior:

- **Create/Update**: POST `.../sieve/:script_name/activate`. Changing `script_name` activates the new script; the API deactivates the previous one automatically.
- **Read**: `ListSieveScripts` for the alias, find the item with `is_active=true` → `script_name`. (No get-active endpoint exists; list is the source of truth.) If none is active, remove from state.
- **Delete**: remove from Terraform state ONLY, and emit a warning diagnostic: the script remains active in Forward Email; to deactivate, activate a different script or use the dashboard. (No deactivate endpoint exists.)
- **Import**: `<domain_name>/<alias_name>` — reads the currently active script via list; errors if none is active.

## API client (`internal/forwardemail/sieve_scripts.go`)

Methods, following `aliases.go` conventions exactly (pointer-field Params struct, form-urlencoded bodies, trim + validate inputs, `url.PathEscape` path segments, sentinel errors in `errors.go`):

- `ListSieveScripts(ctx, domain, alias) ([]SieveScript, error)`
- `GetSieveScript(ctx, domain, alias, script) (*SieveScript, error)`
- `CreateSieveScript(ctx, domain, alias, params SieveScriptParameters) (*SieveScript, error)`
- `UpdateSieveScript(ctx, domain, alias, script, params SieveScriptParameters) (*SieveScript, error)`
- `DeleteSieveScript(ctx, domain, alias, script) error`
- `ActivateSieveScript(ctx, domain, alias, script) (*SieveScript, error)`

`SieveScript` struct mirrors the retrieve response shape (list items simply leave `content` empty).

## Tests

- Rewrite `internal/forwardemail/sieve_scripts_test.go` from scratch — the current draft tests a fictional API (typo `tt.wanrErr`, a 3-arg `GetSieveScript` call with no script param, response fields the real API never returns such as `alias`/`priority`). Table-driven `httptest` style like `aliases_test.go`. Cover: list (no content), retrieve, create, update, delete, activate, plus error cases (400 active-delete, 404, empty domain/alias/script validation).
- Resource unit tests in `forwardemail/` following the existing `*_unit_test.go` patterns (schema, RequiresReplace).
- Acceptance tests gated behind `TF_ACC` as usual; they require a real API key, an IMAP-enabled alias on an upgraded plan.
- Provider registration: add both resources to `Resources()` in `forwardemail/provider.go`; add docs under `docs/resources/` and examples under `examples/`.

## Out of scope

- Sieve validate/test/capabilities endpoints (not needed by the provider)
- Alias-auth `/v1/sieve-scripts` routes (different auth model)
- Managing `security_warnings`, `validation_errors`, `stats` in Terraform state

## Decisions log (grill-with-docs session)

1. One resource per script; identity `(domain_name, alias_name, name)`; Mongo `id` computed.
2. Activation modeled as a separate singleton resource per alias; script `is_active` is computed-only. (Supersedes an earlier per-script settable `is_active` idea, abandoned because the API has no deactivate endpoint and providers cannot see other resources' config.)
3. Design session only; implementation in a separate session against this spec.
4. Import supported for both resources.
5. WIP test file rewritten against the real API shape.
6. Destroy of an active script → clear error with the remedy in the message.
7. Prerequisites → surface API errors with context, document them; no provider-side pre-validation.
8. Singleton delete → state-only removal plus a warning diagnostic.
9. Singleton resource name: `forwardemail_sieve_active_script`.
10. Client method set as listed above.
